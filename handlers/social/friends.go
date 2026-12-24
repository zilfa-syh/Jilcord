package social

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/services"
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
		if err := dismissVoiceInvites(ctx, uid, other); err != nil {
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
		_, err := db.SelectOne[int64](ctx, `insert into user_blocks(user_id,blocked_id) values(?,?)
			on conflict do nothing returning user_id`, uid, other)
		added := !db.IsNotFound(err)
		if added && err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "delete from friendships where first_id=? and second_id=?", min(uid, other), max(uid, other)); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `delete from social_notifications where (user_id=? and actor_id=?) or (user_id=? and actor_id=?)`, uid, other, other, uid); err != nil {
			return err
		}
		if !added {
			return nil
		}
		if err := dismissVoiceInvites(ctx, uid, other); err != nil {
			return err
		}
		return closeBlockedGroupRooms(ctx, uid, other)
	})
}

func closeBlockedGroupRooms(ctx context.Context, uid, other int64) error {
	rooms, err := db.Select[struct {
		ID         int64
		MediaEpoch int64
	}](ctx, `update conversations set media_epoch=media_epoch+1
		where direct_key is null and id in (
			select a.conversation_id from conversation_members a
			join conversation_members b on b.conversation_id=a.conversation_id
			where a.user_id=? and b.user_id=?
		) returning id, media_epoch`, uid, other)
	if err != nil {
		return err
	}
	media := services.From(ctx).Media
	if media == nil {
		return nil
	}
	names := make([]string, 0, len(rooms))
	for _, room := range rooms {
		names = append(names, services.GroupMediaRoom(room.ID, room.MediaEpoch-1))
	}
	if err := media.CloseRooms(ctx, names); err != nil {
		return &web.Error{Status: 503, Err: err}
	}
	return nil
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
