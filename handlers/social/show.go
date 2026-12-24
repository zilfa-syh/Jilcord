package social

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type contact struct {
	ID          int64
	Name        string
	Username    string
	RequesterID int64
	Accepted    bool
}
type conversation struct {
	ID      int64    `json:"id,string"`
	Name    string   `json:"name"`
	IsGroup bool     `json:"group"`
	Members []person `json:"members" db:"-"`
	CanSend bool     `json:"can_send" db:"-"`
	Unread  bool     `json:"unread"`
}
type member struct {
	ConversationID int64
	ID             int64
	Name           string
	Username       string
}
type notification struct {
	ID             int64     `json:"id,string"`
	Kind           string    `json:"kind"`
	Actor          person    `json:"actor" db:"-"`
	ActorID        int64     `json:"-"`
	Name           string    `json:"-"`
	Username       string    `json:"-"`
	ConversationID *int64    `json:"conversation_id,string"`
	Seen           bool      `json:"read"`
	CreatedAt      time.Time `json:"created_at"`
}

func Show(r *web.Request) *web.Response {
	uid := models.CurrentUser(r).ID
	contacts, err := db.Select[contact](r, `select u.id,u.name,u.username,f.accepted,f.requester_id from friendships f
 join users u on u.id=case when f.first_id=? then f.second_id else f.first_id end
 where f.first_id=? or f.second_id=? order by u.name,u.id`, uid, uid, uid)
	if err != nil {
		return web.Fail(err)
	}
	friends, incoming, outgoing := []person{}, []person{}, []person{}
	accepted := map[int64]bool{}
	for _, c := range contacts {
		p := person{c.ID, c.Name, c.Username}
		switch {
		case c.Accepted:
			friends = append(friends, p)
			accepted[p.ID] = true
		case c.RequesterID == uid:
			outgoing = append(outgoing, p)
		default:
			incoming = append(incoming, p)
		}
	}
	blocks, err := db.Select[person](r, "select u.id,u.name,u.username from users u join user_blocks b on u.id=b.blocked_id where b.user_id=? order by u.name,u.id", uid)
	if err != nil {
		return web.Fail(err)
	}
	notices, err := db.Select[notification](r, `select n.id,n.actor_id,u.name,u.username,n.kind,n.conversation_id,n.read_at is not null as seen,n.created_at
 from social_notifications n join users u on u.id=n.actor_id where n.user_id=? order by n.id desc limit 50`, uid)
	if err != nil {
		return web.Fail(err)
	}
	for i, n := range notices {
		notices[i].Actor = person{n.ActorID, n.Name, n.Username}
	}
	var active int64
	if r.PathValue("conversation") != "" {
		active, err = conversationID(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	list, err := conversations(r, uid, active, accepted)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"friends": friends, "incoming": incoming, "outgoing": outgoing, "blocks": blocks, "notifications": notices,
		"conversations": list, "conversation": nil, "messages": []message{}, "has_more": false}
	if active != 0 {
		index := slices.IndexFunc(list, func(c conversation) bool { return c.ID == active })
		if index < 0 {
			return web.Abort(404)
		}
		messages, more, err := history(r, uid, active, 0)
		if err != nil {
			return web.Fail(err)
		}
		props["conversation"], props["messages"], props["has_more"] = list[index], messages, more
	}
	return inertia.Render("Social", props)
}

func conversations(ctx context.Context, uid, active int64, friends map[int64]bool) ([]conversation, error) {
	list, err := db.Select[conversation](ctx, `select c.id,c.name,c.direct_key is null as is_group,
 exists(select 1 from message_deliveries d join direct_messages m on d.message_id=m.id
 where d.user_id=cm.user_id and d.conversation_id=c.id and d.message_id>cm.last_read and m.author_id<>cm.user_id) as unread
 from conversations c join conversation_members cm on cm.conversation_id=c.id
 where cm.user_id=? order by case when c.id=? then 0 else 1 end,
 coalesce((select max(d.message_id) from message_deliveries d where d.user_id=cm.user_id and d.conversation_id=c.id),0) desc,c.id desc limit 100`, uid, active)
	if err != nil || len(list) == 0 {
		return list, err
	}
	ids := make([]int64, len(list))
	byID := map[int64]*conversation{}
	for i, c := range list {
		ids[i] = c.ID
		list[i].CanSend = c.IsGroup
		byID[c.ID] = &list[i]
	}
	members, err := db.Select[member](ctx, `select cm.conversation_id,u.id,u.name,u.username from conversation_members cm
 join users u on u.id=cm.user_id where cm.conversation_id in (?) order by cm.conversation_id,u.name,u.id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	for _, m := range members {
		c := byID[m.ConversationID]
		c.Members = append(c.Members, person{m.ID, m.Name, m.Username})
		if !c.IsGroup && m.ID != uid {
			c.Name = m.Name
			c.CanSend = friends[m.ID]
		}
	}
	return list, nil
}
