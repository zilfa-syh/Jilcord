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

type details struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (f *details) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(80)), rule.Field(&f.Description, rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[details]()
	if err != nil {
		return web.Fail(err)
	}
	uid := models.CurrentUser(r).ID
	cid, err := db.TransactionValue(r, func(ctx context.Context) (int64, error) {
		cid, err := db.SelectOne[int64](ctx, `insert into communities(owner_id,name,description) values(?,?,coalesce(?,'')) returning id`, uid, form.Name, form.Description)
		if err != nil {
			return 0, err
		}
		if _, err := db.Exec(ctx, "insert into community_members(community_id,user_id) values(?,?)", cid, uid); err != nil {
			return 0, err
		}
		_, err = db.Exec(ctx, "insert into channels(community_id,name) values(?,'general')", cid)
		return cid, err
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(communityURL(cid)).WithStatus(303)
}

func Update(r *web.Request) *web.Response {
	cid, err := r.PathInt("community")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[details]()
	if err != nil {
		return web.Fail(err)
	}
	return change(r, cid, true, func(ctx context.Context, c models.Community) *web.Response {
		if err := auth.Authorize(r, models.ManageCommunity(c)); err != nil {
			return web.Fail(err)
		}
		_, err := db.Exec(ctx, `update communities set name=?,description=coalesce(?,''),updated_at=current_timestamp where id=?`, form.Name, form.Description, cid)
		if err != nil {
			return web.Fail(err)
		}
		if err := audit(ctx, cid, models.CurrentUser(r).ID, "community.updated", cid); err != nil {
			return web.Fail(err)
		}
		return web.Redirect(communityURL(cid)).WithStatus(303)
	})
}

func Destroy(r *web.Request) *web.Response {
	cid, err := r.PathInt("community")
	if err != nil {
		return web.Fail(err)
	}
	return change(r, cid, true, func(ctx context.Context, c models.Community) *web.Response {
		if c.OwnerID != models.CurrentUser(r).ID {
			return web.Abort(403)
		}
		if err := closeMediaRooms(ctx, c); err != nil {
			return web.Fail(err)
		}
		if _, err := db.Exec(ctx, "delete from communities where id=?", cid); err != nil {
			return web.Fail(err)
		}
		return web.Redirect("/app").WithStatus(303)
	})
}
