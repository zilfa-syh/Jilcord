package media

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type request struct {
	CallID string `json:"call_id"`
}

func (f *request) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CallID, rule.UUID))
}

func Store(r *web.Request) *web.Response {
	if !r.IsJSON() || !r.ExpectsJSON() {
		return web.Abort(415)
	}
	media := services.From(r).Media
	if media == nil {
		return web.Abort(503)
	}
	form, err := r.Validate[request]()
	if err != nil {
		return web.Fail(err)
	}
	if form.CallID != "" {
		return web.Abort(422)
	}
	user := models.CurrentUser(r)
	// Keep authorization locked through provisioning so access changes can close the old room before committing.
	access, err := db.TransactionValue(r, func(ctx context.Context) (services.MediaAccess, error) {
		var room string
		var err error
		capacity := models.GroupMemberLimit
		if r.PathValue("channel") != "" {
			capacity = models.ChannelVoiceCapacity
			room, err = channelRoom(ctx, r, user.ID)
		} else {
			room, err = conversationRoom(ctx, r, user.ID)
		}
		if err != nil {
			return services.MediaAccess{}, err
		}
		access, err := media.Join(ctx, room, user.AuthIdentifier(), user.Name, capacity)
		if err != nil {
			return services.MediaAccess{}, &web.Error{Status: 503, Err: err}
		}
		return access, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(access).WithHeader("Cache-Control", "no-store")
}

func channelRoom(ctx context.Context, r *web.Request, uid int64) (string, error) {
	id, err := r.PathInt("channel")
	if err != nil {
		return "", err
	}
	cid, err := db.Table("channels").WhereEq("id", id).Value[int64](ctx, "community_id")
	if err != nil {
		return "", err
	}
	epoch, err := db.Table("communities").WhereEq("id", cid).SharedLock().Value[int64](ctx, "access_epoch")
	if err != nil {
		return "", err
	}
	if _, err := db.SelectOne[int64](ctx, `select ch.id from channels ch
		join community_members m on m.community_id=ch.community_id
		where ch.id=? and ch.community_id=? and ch.type='text' and m.user_id=?`, id, cid, uid); err != nil {
		return "", err
	}
	return services.ChannelMediaRoom(id, epoch), nil
}

func conversationRoom(ctx context.Context, r *web.Request, uid int64) (string, error) {
	id, err := r.PathInt("conversation")
	if err != nil {
		return "", err
	}
	ids, err := db.Table("conversation_members").WhereEq("conversation_id", id).OrderBy("user_id").Pluck[int64](ctx, "user_id")
	if err != nil {
		return "", err
	}
	if !slices.Contains(ids, uid) {
		return "", web.Abort(404).Cause()
	}
	if err := models.LockParticipants(ctx, ids); err != nil {
		return "", err
	}
	c, err := db.SelectOne[struct {
		Direct     bool
		MediaEpoch int64
	}](ctx, "select direct_key is not null as direct, media_epoch from conversations where id=?", id)
	if err != nil {
		return "", err
	}
	if c.Direct {
		return "", web.Abort(403).Cause()
	}
	blocked, err := db.Table("user_blocks").WhereIn("user_id", ids).WhereIn("blocked_id", ids).Exists(ctx)
	if err != nil {
		return "", err
	}
	if blocked {
		return "", web.Abort(403).Cause()
	}
	return services.GroupMediaRoom(id, c.MediaEpoch), nil
}
