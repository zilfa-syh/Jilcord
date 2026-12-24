package community

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type Members struct{}
type Bans struct{}

type roleForm struct {
	Role string `json:"role"`
}

func (f *roleForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Role, rule.Required, rule.In("member", "admin", "owner")))
}

func (Members) Update(r *web.Request) *web.Response {
	cid, err := r.PathInt("community")
	if err != nil {
		return web.Fail(err)
	}
	target, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[roleForm]()
	if err != nil {
		return web.Fail(err)
	}
	return change(r, cid, true, func(ctx context.Context, c models.Community) *web.Response {
		if c.OwnerID != models.CurrentUser(r).ID || target == c.OwnerID {
			return web.Abort(403)
		}
		role := form.Role
		if role == "owner" {
			role = "member"
		}
		_, err := db.SelectOne[int64](ctx, `update community_members set role=? where community_id=? and user_id=? returning id`, role, cid, target)
		if err != nil {
			return web.Fail(err)
		}
		if form.Role == "owner" {
			if _, err := db.Exec(ctx, "update communities set owner_id=? where id=?", target, cid); err != nil {
				return web.Fail(err)
			}
		}
		if err := audit(ctx, cid, c.OwnerID, "role."+form.Role, target); err != nil {
			return web.Fail(err)
		}
		return web.Redirect(communityURL(cid)).WithStatus(303)
	})
}

func (Members) Destroy(r *web.Request) *web.Response { return remove(r, false) }
func (Bans) Store(r *web.Request) *web.Response      { return remove(r, true) }

func remove(r *web.Request, ban bool) *web.Response {
	cid, err := r.PathInt("community")
	if err != nil {
		return web.Fail(err)
	}
	target, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	uid := models.CurrentUser(r).ID
	return change(r, cid, true, func(ctx context.Context, c models.Community) *web.Response {
		role, err := db.SelectOne[string](ctx, `select role from community_members where community_id=? and user_id=?`, cid, target)
		if err != nil {
			return web.Fail(err)
		}
		if uid != target || ban {
			if err := auth.Authorize(r, models.ModerateMember(c, target, role)); err != nil {
				return web.Fail(err)
			}
		} else if target == c.OwnerID {
			return invalidDelete(r, "community", "Transfer ownership before leaving.")
		}
		action := "member.removed"
		if ban {
			action = "member.banned"
			if _, err := db.Exec(ctx, "insert into community_bans(community_id,user_id,banned_by) values(?,?,?)", cid, target, uid); err != nil {
				return web.Fail(err)
			}
		}
		if _, err := db.Exec(ctx, "delete from community_members where community_id=? and user_id=?", cid, target); err != nil {
			return web.Fail(err)
		}
		if _, err := db.Exec(ctx, "update invites set revoked_at=current_timestamp where community_id=? and created_by=? and revoked_at is null", cid, target); err != nil {
			return web.Fail(err)
		}
		if _, err := db.Exec(ctx, "update communities set access_epoch=access_epoch+1 where id=?", cid); err != nil {
			return web.Fail(err)
		}
		if err := audit(ctx, cid, uid, action, target); err != nil {
			return web.Fail(err)
		}
		if err := events.CommunityChanged(ctx, cid, c.AccessEpoch+1); err != nil {
			return web.Fail(err)
		}
		if err := closeMediaRooms(ctx, c); err != nil {
			return web.Fail(err)
		}
		if uid == target {
			return web.Redirect("/app").WithStatus(303)
		}
		return web.Redirect(communityURL(cid)).WithStatus(303)
	})
}

func (Bans) Destroy(r *web.Request) *web.Response {
	cid, err := r.PathInt("community")
	if err != nil {
		return web.Fail(err)
	}
	target, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	return change(r, cid, true, func(ctx context.Context, c models.Community) *web.Response {
		if err := auth.Authorize(r, models.ManageCommunity(c)); err != nil {
			return web.Fail(err)
		}
		if _, err := db.SelectOne[int64](ctx, `delete from community_bans where community_id=? and user_id=? returning id`, cid, target); err != nil {
			return web.Fail(err)
		}
		if err := audit(ctx, cid, models.CurrentUser(r).ID, "member.unbanned", target); err != nil {
			return web.Fail(err)
		}
		return web.Redirect(communityURL(cid)).WithStatus(303)
	})
}
