package community

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type summary struct {
	ID   int64  `json:"id,string"`
	Name string `json:"name"`
}

type person struct {
	ID       int64  `json:"id,string"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Role     string `json:"role,omitempty"`
}

type channel struct {
	HistoryRevision int64  `json:"history_revision"`
	ID              int64  `json:"id,string"`
	Name            string `json:"name"`
	Topic           string `json:"topic"`
	Unread          bool   `json:"unread"`
}

func Show(r *web.Request) *web.Response {
	uid := models.CurrentUser(r).ID
	list, err := db.Select[summary](r, `select c.id,c.name from communities c join community_members cm on c.id=cm.community_id where cm.user_id=? order by cm.id`, uid)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"communities": list, "community": nil, "channel": nil, "channels": []channel{}, "members": []person{}, "bans": []person{}, "messages": []message{}, "pins": []message{}, "has_more": false}
	if len(list) == 0 && r.PathValue("channel") == "" && r.PathValue("community") == "" {
		return inertia.Render("Workspace", props)
	}
	var cid, active int64
	if r.PathValue("channel") != "" {
		active, err = r.PathInt("channel")
		if err != nil {
			return web.Fail(err)
		}
		cid, err = db.SelectOne[int64](r, "select community_id from channels where id=?", active)
	} else if r.PathValue("community") != "" {
		cid, err = r.PathInt("community")
	} else {
		cid = list[0].ID
	}
	if err != nil {
		return web.Fail(err)
	}
	c, err := models.CommunityFor(r, cid, uid)
	if err != nil {
		return web.Fail(err)
	}
	channels, err := db.Select[channel](r, `select ch.id,ch.name,ch.topic,ch.history_revision,
        exists(select 1 from messages m where m.channel_id=ch.id and m.id>coalesce(cr.last_read_message_id,0) and m.deleted_at is null and m.author_id<>?) as unread
        from channels ch left join channel_reads cr on cr.channel_id=ch.id and cr.user_id=?
        where ch.community_id=? order by ch.position,ch.id`, uid, uid, cid)
	if err != nil {
		return web.Fail(err)
	}
	members, err := db.Select[person](r, `select u.id,u.name,u.username,case when u.id=? then 'owner' else cm.role end as role
        from community_members cm join users u on u.id=cm.user_id where cm.community_id=? order by cm.id limit 200`, c.OwnerID, cid)
	if err != nil {
		return web.Fail(err)
	}
	props["community"], props["channels"], props["members"] = c, channels, members
	if c.Role == "owner" || c.Role == "admin" {
		bans, err := db.Select[person](r, "select u.id,u.name,u.username from community_bans b join users u on u.id=b.user_id where b.community_id=? order by b.id desc limit 200", cid)
		if err != nil {
			return web.Fail(err)
		}
		props["bans"] = bans
	}
	for _, ch := range channels {
		if active != 0 && ch.ID != active {
			continue
		}
		messages, more, err := history(r, ch.ID, 0, uid)
		if err != nil {
			return web.Fail(err)
		}
		pins, err := pinnedMessages(r, ch.ID, uid)
		if err != nil {
			return web.Fail(err)
		}
		props["pins"] = pins
		props["channel"], props["messages"], props["has_more"] = ch, messages, more
		break
	}
	if active != 0 && props["channel"] == nil {
		return web.Abort(404)
	}
	return inertia.Render("Workspace", props)
}

func communityURL(id int64) string { return fmt.Sprintf("/communities/%d", id) }
func channelURL(id int64) string   { return fmt.Sprintf("/channels/%d", id) }

// Changes to membership and channels take an exclusive lock. Message writes
// share this lock so a revoked membership cannot authorize a later write.
func change(r *web.Request, cid int64, exclusive bool, fn func(context.Context, models.Community) *web.Response) *web.Response {
	response, err := db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
		lock := db.Table("communities").WhereEq("id", cid)
		if exclusive {
			lock = lock.LockForUpdate()
		} else {
			lock = lock.SharedLock()
		}
		if _, err := lock.Value[int64](ctx, "id"); err != nil {
			return nil, err
		}
		c, err := models.CommunityFor(ctx, cid, models.CurrentUser(r).ID)
		if err != nil {
			return nil, err
		}
		res := fn(ctx, c)
		if err := res.Cause(); err != nil {
			return nil, err
		}
		return res, events.CommunityChanged(ctx, c.ID, c.AccessEpoch)
	})
	if err != nil {
		return web.Fail(err)
	}
	return response
}

func audit(ctx context.Context, cid, uid int64, action string, target int64) error {
	_, err := db.Exec(ctx, `insert into audit_logs(community_id,actor_id,action,target_id) values(?,?,?,?)`, cid, uid, action, target)
	return err
}

// Outside Inertia a validation redirect can replay DELETE on the referring page.
func invalidDelete(r *web.Request, field, message string) *web.Response {
	if r.Header.Get("X-Inertia") == "true" {
		return web.Invalid(field, message)
	}
	return web.Abortf(422, "%s", message)
}
