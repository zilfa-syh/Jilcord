package social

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

	"app/events"
	"app/models"
)

type Messages struct{}
type Reads struct{}
type Notifications struct{}
type person struct {
	ID       int64  `json:"id,string"`
	Name     string `json:"name"`
	Username string `json:"username"`
}
type message struct {
	ID        int64     `json:"id,string"`
	Author    person    `json:"author" db:"-"`
	AuthorID  int64     `json:"-"`
	Name      string    `json:"-"`
	Username  string    `json:"-"`
	Body      string    `json:"body"`
	ClientID  string    `json:"client_id"`
	CreatedAt time.Time `json:"created_at"`
}

const messageQuery = `select m.id,m.author_id,u.name,u.username,m.body,m.client_id,m.created_at
 from direct_messages m join users u on u.id=m.author_id `

func history(ctx context.Context, uid, cid, before int64) ([]message, bool, error) {
	q := messageQuery + `join message_deliveries d on d.message_id=m.id where d.user_id=? and d.conversation_id=?`
	args := []any{uid, cid}
	if before > 0 {
		q += " and d.message_id<?"
		args = append(args, before)
	}
	rows, err := db.Select[message](ctx, q+" order by d.message_id desc limit 51", args...)
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > 50
	if more {
		rows = rows[:50]
	}
	slices.Reverse(rows)
	for i, m := range rows {
		rows[i].Author = person{m.AuthorID, m.Name, m.Username}
	}
	return rows, more, nil
}

func conversationID(r *web.Request) (int64, error) {
	cid, err := r.PathInt("conversation")
	if err != nil {
		return 0, err
	}
	return db.Table("conversation_members").WhereEq("conversation_id", cid).WhereEq("user_id", models.CurrentUser(r).ID).Value[int64](r, "conversation_id")
}
func (Messages) Index(r *web.Request) *web.Response {
	cid, err := conversationID(r)
	if err != nil {
		return web.Fail(err)
	}
	q, err := r.Query[struct {
		Before int64 `json:"before"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	messages, more, err := history(r, models.CurrentUser(r).ID, cid, q.Before)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"messages": messages, "has_more": more})
}

type send struct {
	Body     string `json:"body"`
	ClientID string `json:"client_id"`
}

func (f *send) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(4000)), rule.Field(&f.ClientID, rule.Required, rule.UUID))
}

func (Messages) Store(r *web.Request) *web.Response {
	cid, err := conversationID(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[send]()
	if err != nil {
		return web.Fail(err)
	}
	uid := models.CurrentUser(r).ID
	m, err := db.TransactionValue(r, func(ctx context.Context) (message, error) {
		ids, err := db.Table("conversation_members").WhereEq("conversation_id", cid).Pluck[int64](ctx, "user_id")
		if err != nil {
			return message{}, err
		}
		if err := models.LockParticipants(ctx, ids); err != nil {
			return message{}, err
		}
		if len(ids) == 2 {
			if err := auth.Authorize(ctx, models.StartConversation(ids)); err != nil {
				return message{}, err
			}
		}
		result, err := db.Exec(ctx, `insert into direct_messages(conversation_id,author_id,body,client_id,created_at)
     values(?,?,?,?,?) on conflict(conversation_id,author_id,client_id) do nothing`, cid, uid, f.Body, f.ClientID, date.Now(ctx).UTC())
		if err != nil {
			return message{}, err
		}
		inserted, err := result.RowsAffected()
		if err != nil {
			return message{}, err
		}
		m, err := db.SelectOne[message](ctx, messageQuery+" where m.conversation_id=? and m.author_id=? and m.client_id=?", cid, uid, f.ClientID)
		if err != nil {
			return message{}, err
		}
		m.Author = person{m.AuthorID, m.Name, m.Username}
		if inserted == 0 {
			return m, nil
		}
		return m, deliver(ctx, m.ID, cid, uid)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]message{"message": m})
}

func deliver(ctx context.Context, mid, cid, uid int64) error {
	ids, err := db.Select[int64](ctx, `insert into message_deliveries(message_id,conversation_id,user_id)
  select ?,cm.conversation_id,cm.user_id from conversation_members cm where cm.conversation_id=? and not exists
  (select 1 from user_blocks b where (b.user_id=cm.user_id and b.blocked_id=?) or (b.user_id=? and b.blocked_id=cm.user_id))
  returning user_id`, mid, cid, uid, uid)
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `insert into social_notifications(user_id,actor_id,kind,conversation_id,message_id)
  select user_id,?,'message',conversation_id,message_id from message_deliveries where message_id=? and user_id<>?`, uid, mid, uid); err != nil {
		return err
	}
	return events.SocialChanged(ctx, ids...)
}

type read struct {
	MessageID string `json:"message_id"`
}

func (f *read) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.MessageID, rule.Required, rule.Max(19)))
}
func (Reads) Store(r *web.Request) *web.Response {
	cid, err := conversationID(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[read]()
	if err != nil {
		return web.Fail(err)
	}
	mid, err := strconv.ParseInt(f.MessageID, 10, 64)
	if err != nil || mid <= 0 {
		return web.Invalid("message_id", "Pesan tidak valid.")
	}
	uid := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, "select message_id from message_deliveries where user_id=? and conversation_id=? and message_id=?", uid, cid, mid); err != nil {
			return err
		}
		result, err := db.Exec(ctx, `update conversation_members set last_read=? where user_id=? and conversation_id=? and last_read<?`, mid, uid, cid, mid)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil || n == 0 {
			return err
		}
		if _, err := db.Exec(ctx, `update social_notifications set read_at=current_timestamp where user_id=? and conversation_id=? and read_at is null and (message_id<=? or kind='group')`, uid, cid, mid); err != nil {
			return err
		}
		return events.SocialChanged(ctx, uid)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func (Notifications) Store(r *web.Request) *web.Response {
	uid := models.CurrentUser(r).ID
	notices := db.Table("social_notifications").WhereEq("user_id", uid)
	single := r.PathValue("notification") != ""
	if single {
		id, err := r.PathInt("notification")
		if err != nil || id <= 0 {
			return web.Abort(404)
		}
		notices = notices.WhereEq("id", id)
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		changed, err := notices.WhereNull("read_at").Update(ctx, db.Values{"read_at": db.Raw("current_timestamp")})
		if err != nil {
			return err
		}
		if changed > 0 {
			return events.SocialChanged(ctx, uid)
		}
		if single {
			_, err = notices.Value[int64](ctx, "id")
			return err
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Redirect("/social").WithStatus(303)
}
