package community

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

type reply struct {
	ID      int64  `json:"id,string"`
	Name    string `json:"name"`
	Body    string `json:"body"`
	Deleted bool   `json:"deleted"`
}

type reaction struct {
	MessageID int64  `json:"-"`
	Emoji     string `json:"emoji"`
	Count     int64  `json:"count"`
	Mine      bool   `json:"mine"`
}

func populateMessages(ctx context.Context, rows []message, uid int64) error {
	if len(rows) == 0 {
		return nil
	}
	ids := make([]int64, len(rows))
	index := make(map[int64]*message, len(rows))
	for i := range rows {
		m := &rows[i]
		m.Author = person{ID: m.AuthorID, Name: m.Name, Username: m.Username}
		if m.ReplyID != 0 {
			m.Reply = &reply{ID: m.ReplyID, Name: m.ReplyName, Body: m.ReplyBody, Deleted: m.ReplyDeleted}
		}
		m.Reactions = []reaction{}
		ids[i] = m.ID
		index[m.ID] = m
	}
	reactions, err := db.Select[reaction](ctx, `select message_id,emoji,count(*) as count,
    max(case when user_id=? then 1 else 0 end)=1 as mine
    from message_reactions where message_id in (?) group by message_id,emoji order by message_id,emoji`, uid, db.In(ids))
	if err != nil {
		return err
	}
	for _, item := range reactions {
		m := index[item.MessageID]
		m.Reactions = append(m.Reactions, item)
	}
	return nil
}

func pinnedMessages(ctx context.Context, channelID, uid int64) ([]message, error) {
	rows, err := db.Select[message](ctx, messageQuery+`join channels ch on ch.id=m.channel_id
    join community_members cm on cm.community_id=ch.community_id
    where cm.user_id=? and p.channel_id=? and m.channel_id=p.channel_id and m.deleted_at is null
    order by p.created_at desc,m.id desc limit 50`, uid, channelID)
	if err != nil {
		return nil, err
	}
	return rows, populateMessages(ctx, rows, uid)
}

func invalidateHistory(ctx context.Context, id int64) error {
	_, err := db.Exec(ctx, "update channels set history_revision=history_revision+1 where id=(select channel_id from messages where id=?)", id)
	return err
}

type Reactions struct{}
type Pins struct{}

func (Reactions) Update(r *web.Request) *web.Response  { return react(r, true) }
func (Reactions) Destroy(r *web.Request) *web.Response { return react(r, false) }
func (Pins) Update(r *web.Request) *web.Response       { return pin(r, true) }
func (Pins) Destroy(r *web.Request) *web.Response      { return pin(r, false) }

func react(r *web.Request, add bool) *web.Response {
	emoji := r.PathValue("emoji")
	if !slices.Contains([]string{"👍", "❤️", "😂", "🎉", "😮", "😢", "🔥", "👀"}, emoji) {
		return web.Abort(http.StatusUnprocessableEntity)
	}
	uid := models.CurrentUser(r).ID
	return interact(r, false, func(ctx context.Context, c models.Community, id, ch int64) *web.Response {
		if add {
			return finishInteraction(ctx, id, "insert into message_reactions(message_id,user_id,emoji) values(?,?,?) on conflict do nothing", id, uid, emoji)
		}
		return finishInteraction(ctx, id, "delete from message_reactions where message_id=? and user_id=? and emoji=?", id, uid, emoji)
	})
}

func pin(r *web.Request, add bool) *web.Response {
	return interact(r, true, func(ctx context.Context, c models.Community, id, ch int64) *web.Response {
		if err := auth.Authorize(ctx, models.ManageCommunity(c)); err != nil {
			return web.Fail(err)
		}
		if add {
			count, err := db.SelectOne[int64](ctx, "select count(*) from message_pins where channel_id=? and message_id<>?", ch, id)
			if err != nil {
				return web.Fail(err)
			}
			if count >= 50 {
				return web.Abortf(http.StatusUnprocessableEntity, "Kanal sudah memiliki 50 sematan.")
			}
			return finishInteraction(ctx, id, "insert into message_pins(message_id,channel_id) values(?,?) on conflict do nothing", id, ch)
		}
		return finishInteraction(ctx, id, "delete from message_pins where message_id=?", id)
	})
}

// Serialize pin quota checks with other pin writes. Ordinary reactions only need the message lock.
func interact(r *web.Request, exclusive bool, apply func(context.Context, models.Community, int64, int64) *web.Response) *web.Response {
	id, err := r.PathInt("message")
	if err != nil {
		return web.Fail(err)
	}
	cid, err := db.SelectOne[int64](r, "select ch.community_id from channels ch join messages m on m.channel_id=ch.id where m.id=?", id)
	if err != nil {
		return web.Fail(err)
	}
	return change(r, cid, exclusive, func(ctx context.Context, c models.Community) *web.Response {
		ch, err := db.Table("messages").WhereEq("id", id).WhereNull("deleted_at").LockForUpdate().Value[int64](ctx, "channel_id")
		if err != nil {
			return web.Fail(err)
		}
		return apply(ctx, c, id, ch)
	})
}

func finishInteraction(ctx context.Context, id int64, query string, args ...any) *web.Response {
	res, err := db.Exec(ctx, query, args...)
	if err != nil {
		return web.Fail(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return web.Fail(err)
	}
	if n > 0 {
		if _, err := db.Exec(ctx, "update messages set version=version+1 where id=?", id); err != nil {
			return web.Fail(err)
		}
		if err := invalidateHistory(ctx, id); err != nil {
			return web.Fail(err)
		}
	}
	return messageResponse(ctx, "m.id=?", id)
}
