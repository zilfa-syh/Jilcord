package social

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type Conversations struct{}
type conversationForm struct {
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

func (f *conversationForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Max(64)), rule.Field(&f.Members, rule.Required, rule.Max(models.GroupMemberLimit-1)))
}

func (Conversations) Store(r *web.Request) *web.Response {
	f, err := r.Validate[conversationForm]()
	if err != nil {
		return web.Fail(err)
	}
	uid := models.CurrentUser(r).ID
	ids := []int64{uid}
	for _, raw := range f.Members {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id < 1 || slices.Contains(ids, id) {
			return web.Invalid("members", "Pilih teman yang berbeda.")
		}
		ids = append(ids, id)
	}
	if len(ids) < 2 || len(ids) > models.GroupMemberLimit {
		return web.Invalid("members", "Pilih 1 sampai 9 teman.")
	}
	name := strings.TrimSpace(f.Name)
	group := len(ids) > 2
	if group && name == "" {
		return web.Invalid("name", "Masukkan nama grup.")
	}
	cid, err := db.TransactionValue(r, func(ctx context.Context) (int64, error) {
		if err := models.LockParticipants(ctx, ids); err != nil {
			return 0, err
		}
		if err := auth.Authorize(ctx, models.StartConversation(ids)); err != nil {
			return 0, err
		}
		var key *string
		if !group {
			direct := fmt.Sprintf("%d:%d", min(uid, ids[1]), max(uid, ids[1]))
			existing, err := db.Table("conversations").WhereEq("direct_key", direct).Value[int64](ctx, "id")
			if !db.IsNotFound(err) {
				return existing, err
			}
			name = ""
			key = &direct
		}
		cid, err := db.SelectOne[int64](ctx, "insert into conversations(name,direct_key) values(?,?) returning id", name, key)
		if err != nil {
			return 0, err
		}
		for _, id := range ids {
			if _, err := db.Exec(ctx, "insert into conversation_members(conversation_id,user_id) values(?,?)", cid, id); err != nil {
				return 0, err
			}
		}
		if group {
			if _, err := db.Exec(ctx, `insert into social_notifications(user_id,actor_id,kind,conversation_id)
    select user_id,?,'group',conversation_id from conversation_members where conversation_id=? and user_id<>?`, uid, cid, uid); err != nil {
				return 0, err
			}
		}
		return cid, events.SocialChanged(ctx, ids...)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/social/%d", cid)).WithStatus(303)
}
