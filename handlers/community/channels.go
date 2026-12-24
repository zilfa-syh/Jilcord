package community

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Channels struct{}

func channelIDs(r *web.Request) (int64, int64, error) {
	ch, err := r.PathInt("channel")
	if err != nil {
		return 0, 0, err
	}
	cid, err := db.SelectOne[int64](r, "select community_id from channels where id=?", ch)
	return ch, cid, err
}

type channelForm struct {
	Name  string  `json:"name"`
	Topic *string `json:"topic"`
}

func (f *channelForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(64)), rule.Field(&f.Topic, rule.Max(500)))
}

func (Channels) Store(r *web.Request) *web.Response {
	cid, err := r.PathInt("community")
	if err != nil {
		return web.Fail(err)
	}
	return saveChannel(r, cid, 0)
}

func (Channels) Update(r *web.Request) *web.Response {
	ch, cid, err := channelIDs(r)
	if err != nil {
		return web.Fail(err)
	}
	return saveChannel(r, cid, ch)
}

func saveChannel(r *web.Request, cid, ch int64) *web.Response {
	form, err := r.Validate[channelForm]()
	if err != nil {
		return web.Fail(err)
	}
	return change(r, cid, true, func(ctx context.Context, c models.Community) *web.Response {
		if err := auth.Authorize(r, models.ManageCommunity(c)); err != nil {
			return web.Fail(err)
		}
		action := "channel.updated"
		if ch == 0 {
			action = "channel.created"
			ch, err = db.SelectOne[int64](ctx, `insert into channels(community_id,name,topic) values(?,?,coalesce(?,'')) returning id`, cid, form.Name, form.Topic)
		} else {
			_, err = db.Exec(ctx, `update channels set name=?,topic=coalesce(?,''),updated_at=current_timestamp where id=?`, form.Name, form.Topic, ch)
		}
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "That channel already exists.")
		}
		if err != nil {
			return web.Fail(err)
		}
		if err := audit(ctx, cid, models.CurrentUser(r).ID, action, ch); err != nil {
			return web.Fail(err)
		}
		return web.Redirect(channelURL(ch)).WithStatus(303)
	})
}

func (Channels) Destroy(r *web.Request) *web.Response {
	ch, cid, err := channelIDs(r)
	if err != nil {
		return web.Fail(err)
	}
	return change(r, cid, true, func(ctx context.Context, c models.Community) *web.Response {
		if err := auth.Authorize(r, models.ManageCommunity(c)); err != nil {
			return web.Fail(err)
		}
		count, err := db.Table("channels").WhereEq("community_id", cid).Count(ctx)
		if err != nil {
			return web.Fail(err)
		}
		if count <= 1 {
			return invalidDelete(r, "channel", "A community needs at least one channel.")
		}
		if _, err := db.Exec(ctx, "delete from channels where id=?", ch); err != nil {
			return web.Fail(err)
		}
		if err := audit(ctx, cid, models.CurrentUser(r).ID, "channel.deleted", ch); err != nil {
			return web.Fail(err)
		}
		if err := closeMediaRooms(ctx, c, ch); err != nil {
			return web.Fail(err)
		}
		return web.Redirect(communityURL(cid)).WithStatus(303)
	})
}
