package community

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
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

type Invites struct{}

func hashToken(token string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(token))) }

func (Invites) Store(r *web.Request) *web.Response {
	cid, err := r.PathInt("community")
	if err != nil {
		return web.Fail(err)
	}
	return change(r, cid, true, func(ctx context.Context, c models.Community) *web.Response {
		if err := auth.Authorize(r, models.ManageCommunity(c)); err != nil {
			return web.Fail(err)
		}
		token := rand.Text()
		uid := models.CurrentUser(r).ID
		id, err := db.SelectOne[int64](ctx, `insert into invites(community_id,created_by,token_hash,expires_at) values(?,?,?,?) returning id`, cid, uid, hashToken(token), date.Now(ctx).UTC().Add(7*24*time.Hour))
		if err != nil {
			return web.Fail(err)
		}
		if err := audit(ctx, cid, uid, "invite.created", id); err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]string{"token": token, "id": strconv.FormatInt(id, 10)}).WithHeader("Cache-Control", "no-store")
	})
}

func (Invites) Destroy(r *web.Request) *web.Response {
	cid, err := r.PathInt("community")
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("invite")
	if err != nil {
		return web.Fail(err)
	}
	return change(r, cid, true, func(ctx context.Context, c models.Community) *web.Response {
		if err := auth.Authorize(r, models.ManageCommunity(c)); err != nil {
			return web.Fail(err)
		}
		_, err := db.SelectOne[int64](ctx, "update invites set revoked_at=current_timestamp where id=? and community_id=? returning id", id, cid)
		if err != nil {
			return web.Fail(err)
		}
		if err := audit(ctx, cid, models.CurrentUser(r).ID, "invite.revoked", id); err != nil {
			return web.Fail(err)
		}
		return web.NoContent()
	})
}

type joinForm struct {
	Token string `json:"token"`
}

func (f *joinForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.Max(128)))
}

func (Members) Store(r *web.Request) *web.Response {
	form, err := r.Validate[joinForm]()
	if err != nil {
		return web.Fail(err)
	}
	uid := models.CurrentUser(r).ID
	token := hashToken(form.Token)
	cid, err := db.TransactionValue(r, func(ctx context.Context) (int64, error) {
		cid, err := db.SelectOne[int64](ctx, "select community_id from invites where token_hash=?", token)
		if err != nil {
			return 0, err
		}
		epoch, err := db.Table("communities").WhereEq("id", cid).LockForUpdate().Value[int64](ctx, "access_epoch")
		if err != nil {
			return 0, err
		}
		joined, err := db.Table("community_members").WhereEq("community_id", cid).WhereEq("user_id", uid).Exists(ctx)
		if err != nil || joined {
			return cid, err
		}
		_, err = db.SelectOne[int64](ctx, `update invites set uses=uses+1 where token_hash=? and revoked_at is null and uses<max_uses
            and expires_at>? and not exists(select 1 from community_bans where community_id=? and user_id=?) returning id`, token, date.Now(ctx).UTC(), cid, uid)
		if err != nil {
			return 0, err
		}
		if _, err := db.Exec(ctx, "insert into community_members(community_id,user_id) values(?,?)", cid, uid); err != nil {
			return 0, err
		}
		return cid, events.CommunityChanged(ctx, cid, epoch)
	})
	if db.IsNotFound(err) {
		return web.Invalid("token", "That invitation is invalid or unavailable.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(communityURL(cid)).WithStatus(303)
}
