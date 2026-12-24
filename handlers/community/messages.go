package community

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Messages struct{}
type Reads struct{}

type message struct {
	Reply        *reply     `json:"reply" db:"-"`
	ReplyID      int64      `json:"-"`
	ReplyBody    string     `json:"-"`
	ReplyName    string     `json:"-"`
	ReplyDeleted bool       `json:"-"`
	Reactions    []reaction `json:"reactions" db:"-"`
	Pinned       bool       `json:"pinned"`
	ID           int64      `json:"id,string"`
	Author       person     `json:"author" db:"-"`
	AuthorID     int64      `json:"-"`
	Name         string     `json:"-"`
	Username     string     `json:"-"`
	ClientID     string     `json:"client_id"`
	Body         string     `json:"body"`
	Version      int        `json:"version"`
	CreatedAt    time.Time  `json:"created_at"`
	EditedAt     *time.Time `json:"edited_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

const messageQuery = `select m.id,m.author_id,m.client_id,coalesce(m.body,'') as body,m.version,m.created_at,m.edited_at,m.deleted_at,u.name,u.username,
    p.message_id is not null as pinned,coalesce(parent.id,0) as reply_id,
    case when parent.deleted_at is null then coalesce(substr(parent.body,1,200),'') else '' end as reply_body,coalesce(sender.name,'') as reply_name,parent.deleted_at is not null as reply_deleted
    from messages m join users u on u.id=m.author_id
    left join message_pins p on p.message_id=m.id
    left join message_replies rel on rel.message_id=m.id
    left join messages parent on parent.id=rel.parent_id and parent.channel_id=m.channel_id
    left join users sender on sender.id=parent.author_id `

func history(ctx context.Context, channelID, before, uid int64) ([]message, bool, error) {
	query := messageQuery + `join channels ch on ch.id=m.channel_id
        join community_members cm on cm.community_id=ch.community_id
        where cm.user_id=? and m.channel_id=?`
	args := []any{uid, channelID}
	if before > 0 {
		query += " and m.id<?"
		args = append(args, before)
	}
	rows, err := db.Select[message](ctx, query+" order by m.id desc limit 51", args...)
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > 50
	if more {
		rows = rows[:50]
	}
	slices.Reverse(rows)
	return rows, more, populateMessages(ctx, rows, uid)
}

func (Messages) Index(r *web.Request) *web.Response {
	ch, cid, err := channelIDs(r)
	if err != nil {
		return web.Fail(err)
	}
	uid := models.CurrentUser(r).ID
	if _, err := models.CommunityFor(r, cid, uid); err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[struct {
		Before int64 `json:"before"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	rows, more, err := history(r, ch, query.Before, uid)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"messages": rows, "has_more": more})
}

type sendMessage struct {
	ReplyToID *string `json:"reply_to_id"`
	Body      string  `json:"body"`
	ClientID  string  `json:"client_id"`
}

func (f *sendMessage) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(4000)), rule.Field(&f.ClientID, rule.Required, rule.UUID), rule.Field(&f.ReplyToID, rule.Max(19)))
}

func (Messages) Store(r *web.Request) *web.Response {
	ch, cid, err := channelIDs(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[sendMessage]()
	if err != nil {
		return web.Fail(err)
	}
	uid := models.CurrentUser(r).ID
	return change(r, cid, false, func(ctx context.Context, c models.Community) *web.Response {
		var parent int64
		if form.ReplyToID != nil {
			target, err := strconv.ParseInt(*form.ReplyToID, 10, 64)
			if err != nil || target <= 0 {
				return web.Invalid("reply_to_id", "Pesan tidak tersedia.")
			}
			parent, err = db.Table("messages").WhereEq("id", target).WhereEq("channel_id", ch).WhereNull("deleted_at").SharedLock().Value[int64](ctx, "id")
			if db.IsNotFound(err) {
				// A retry may arrive after the original parent was removed.
				existing, err := db.Table("messages").WhereEq("channel_id", ch).WhereEq("author_id", uid).WhereEq("client_id", form.ClientID).Value[int64](ctx, "id")
				if db.IsNotFound(err) {
					return web.Invalid("reply_to_id", "Pesan tidak tersedia.")
				}
				if err != nil {
					return web.Fail(err)
				}
				return messageResponse(ctx, "m.id=?", existing)
			}
			if err != nil {
				return web.Fail(err)
			}
		}
		id, err := db.SelectOne[int64](ctx, `insert into messages(channel_id,author_id,client_id,body,created_at)
        select id,?,?,?,? from channels where id=? and community_id=?
        on conflict(channel_id,author_id,client_id) do nothing returning id`, uid, form.ClientID, form.Body, date.Now(ctx).UTC(), ch, c.ID)
		if err != nil && !db.IsNotFound(err) {
			return web.Fail(err)
		}
		if id > 0 && parent > 0 {
			if _, err := db.Exec(ctx, "insert into message_replies(message_id,parent_id) values(?,?)", id, parent); err != nil {
				return web.Fail(err)
			}
		}
		return messageResponse(ctx, "m.channel_id=? and m.author_id=? and m.client_id=?", ch, uid, form.ClientID)
	})
}

func messageResponse(ctx context.Context, condition string, args ...any) *web.Response {
	m, err := db.SelectOne[message](ctx, messageQuery+"where "+condition, args...)
	if err != nil {
		return web.Fail(err)
	}
	rows := []message{m}
	if err := populateMessages(ctx, rows, models.CurrentUser(ctx).ID); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]message{"message": rows[0]})
}

type editMessage struct {
	Body string `json:"body"`
}

func (f *editMessage) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(4000)))
}

func (Messages) Update(r *web.Request) *web.Response {
	form, err := r.Validate[editMessage]()
	if err != nil {
		return web.Fail(err)
	}
	return modifyMessage(r, form.Body, false)
}

func (Messages) Destroy(r *web.Request) *web.Response { return modifyMessage(r, "", true) }

func modifyMessage(r *web.Request, body string, remove bool) *web.Response {
	id, err := r.PathInt("message")
	if err != nil {
		return web.Fail(err)
	}
	cid, err := db.SelectOne[int64](r, "select ch.community_id from channels ch join messages m on m.channel_id=ch.id where m.id=?", id)
	if err != nil {
		return web.Fail(err)
	}
	return change(r, cid, false, func(ctx context.Context, c models.Community) *web.Response {
		author, err := db.Table("messages").WhereEq("id", id).WhereNull("deleted_at").LockForUpdate().Value[int64](ctx, "author_id")
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Authorize(ctx, models.ChangeMessage(c, author, remove)); err != nil {
			return web.Fail(err)
		}
		if remove {
			if _, err := db.Exec(ctx, "delete from message_pins where message_id=?", id); err != nil {
				return web.Fail(err)
			}
			if _, err := db.Exec(ctx, "delete from message_reactions where message_id=?", id); err != nil {
				return web.Fail(err)
			}
			if _, err := db.Exec(ctx, "delete from message_replies where message_id=?", id); err != nil {
				return web.Fail(err)
			}
			_, err = db.Exec(ctx, "update messages set body=null,deleted_at=?,version=version+1 where id=?", date.Now(ctx).UTC(), id)
			if err == nil {
				err = audit(ctx, c.ID, models.CurrentUser(r).ID, "message.deleted", id)
			}
		} else {
			_, err = db.Exec(ctx, "update messages set body=?,edited_at=?,version=version+1 where id=?", body, date.Now(ctx).UTC(), id)
		}
		if err != nil {
			return web.Fail(err)
		}
		// Invalidate previously fetched history even when the changed message is outside the latest page.
		if err := invalidateHistory(ctx, id); err != nil {
			return web.Fail(err)
		}
		return messageResponse(ctx, "m.id=?", id)
	})
}

type markRead struct {
	MessageID string `json:"message_id"`
}

func (f *markRead) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.MessageID, rule.Required, rule.Max(19)))
}

func (Reads) Store(r *web.Request) *web.Response {
	ch, err := r.PathInt("channel")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[markRead]()
	if err != nil {
		return web.Fail(err)
	}
	mid, err := strconv.ParseInt(form.MessageID, 10, 64)
	if err != nil || mid < 1 {
		return web.Invalid("message_id", "Choose a valid message.")
	}
	uid := models.CurrentUser(r).ID
	_, err = db.SelectOne[int64](r, `insert into channel_reads(user_id,channel_id,last_read_message_id)
        select cm.user_id,m.channel_id,m.id from messages m join channels ch on ch.id=m.channel_id
        join community_members cm on cm.community_id=ch.community_id where cm.user_id=? and m.channel_id=? and m.id=?
        on conflict(user_id,channel_id) do update set updated_at=current_timestamp,last_read_message_id=
        case when excluded.last_read_message_id>channel_reads.last_read_message_id then excluded.last_read_message_id else channel_reads.last_read_message_id end returning channel_id`, uid, ch, mid)
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
