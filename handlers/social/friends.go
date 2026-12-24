package social

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type Friends struct{}
type Blocks struct{}
type friendRequest struct {
	Username string `json:"username" transform:"lowercase"`
}

func (f *friendRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Username, rule.Required, rule.Max(32)))
}

func changeContact(r *web.Request, other int64, change func(context.Context, int64, int64) error) *web.Response {
	uid := models.CurrentUser(r).ID
	if uid == other {
		return web.Abort(422)
	}
	err := db.Transaction(r, func(ctx context.Context) error {
		if err := models.LockParticipants(ctx, []int64{uid, other}); err != nil {
			return err
		}
		if err := change(ctx, uid, other); err != nil {
			return err
		}
		return events.SocialChanged(ctx, uid, other)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/social").WithStatus(303)
}

func (Friends) Store(r *web.Request) *web.Response {
	form, err := r.Validate[friendRequest]()
	if err != nil {
		return web.Fail(err)
	}
	other, err := db.Table("users").WhereEq("username", form.Username).Value[int64](r, "id")
	const unavailable = "Permintaan pertemanan tidak dapat dikirim."
	if db.IsNotFound(err) || other == models.CurrentUser(r).ID {
		return web.Invalid("username", unavailable)
	}
	if err != nil {
		return web.Fail(err)
	}
	return changeContact(r, other, func(ctx context.Context, uid, other int64) error {
		_, err := db.SelectOne[int64](ctx, `insert into friendships(first_id,second_id,requester_id)
  select ?,?,? where not exists(select 1 from user_blocks where (user_id=? and blocked_id=?) or (user_id=? and blocked_id=?))
  on conflict(first_id,second_id) do nothing returning requester_id`, min(uid, other), max(uid, other), uid, uid, other, other, uid)
		if db.IsNotFound(err) {
			return web.Invalid("username", unavailable).Cause()
		}
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, "insert into social_notifications(user_id,actor_id,kind) values(?,?,'request')", other, uid)
		return err
	})
}

func (Friends) Update(r *web.Request) *web.Response {
	other, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	return changeContact(r, other, func(ctx context.Context, uid, other int64) error {
		_, err := db.SelectOne[int64](ctx, `update friendships set accepted=true where first_id=? and second_id=? and requester_id=? and accepted=false returning requester_id`, min(uid, other), max(uid, other), other)
		if err != nil {
			return err
		}
		if _, err = db.Exec(ctx, "delete from social_notifications where user_id=? and actor_id=? and kind='request'", uid, other); err != nil {
			return err
		}
		_, err = db.Exec(ctx, "insert into social_notifications(user_id,actor_id,kind) values(?,?,'accepted')", other, uid)
		return err
	})
}

func (Friends) Destroy(r *web.Request) *web.Response {
	other, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	return changeContact(r, other, func(ctx context.Context, uid, other int64) error {
		if _, err := db.SelectOne[int64](ctx, "delete from friendships where first_id=? and second_id=? returning requester_id", min(uid, other), max(uid, other)); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `delete from social_notifications where kind in ('request','accepted') and
    ((user_id=? and actor_id=?) or (user_id=? and actor_id=?))`, uid, other, other, uid)
		return err
	})
}

func (Blocks) Store(r *web.Request) *web.Response {
	other, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	return changeContact(r, other, func(ctx context.Context, uid, other int64) error {
		if _, err := db.Exec(ctx, `insert into user_blocks(user_id,blocked_id) values(?,?) on conflict do nothing`, uid, other); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "delete from friendships where first_id=? and second_id=?", min(uid, other), max(uid, other)); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `delete from social_notifications where (user_id=? and actor_id=?) or (user_id=? and actor_id=?)`, uid, other, other, uid)
		return err
	})
}

func (Blocks) Destroy(r *web.Request) *web.Response {
	other, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	return changeContact(r, other, func(ctx context.Context, uid, other int64) error {
		_, err := db.SelectOne[int64](ctx, "delete from user_blocks where user_id=? and blocked_id=? returning user_id", uid, other)
		return err
	})
}
