package community

import (
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

type MessageSearch struct{}

type searchMatch struct {
	ID        int64     `json:"id,string"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	Name      string    `json:"-"`
	Author    struct {
		Name string `json:"name"`
	} `json:"author" db:"-"`
}

var likeEscapes = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")

func (MessageSearch) Index(r *web.Request) *web.Response {
	channel, community, err := channelIDs(r)
	if err != nil {
		return web.Fail(err)
	}
	uid := models.CurrentUser(r).ID
	if _, err := models.CommunityFor(r, community, uid); err != nil {
		return web.Fail(err)
	}

	params, err := r.Query[struct {
		Q string `json:"q"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	term := strings.TrimSpace(params.Q)
	if length := utf8.RuneCountInString(term); length < 2 || length > 120 || !utf8.ValidString(term) || strings.ContainsRune(term, 0) {
		return web.Invalid("q", "Gunakan kata kunci sepanjang 2–120 karakter.")
	}

	rows, err := db.Select[searchMatch](r, `select m.id,m.body,m.created_at,u.name
		from messages m join users u on u.id=m.author_id
		join channels ch on ch.id=m.channel_id
		join community_members cm on cm.community_id=ch.community_id
		where m.channel_id=? and cm.user_id=? and m.deleted_at is null
		and lower(m.body) like lower(?) escape '!'
		order by m.id desc limit 30`, channel, uid, "%"+likeEscapes.Replace(term)+"%")
	if err != nil {
		return web.Fail(err)
	}
	for i := range rows {
		rows[i].Author.Name = rows[i].Name
	}
	return web.JSON(map[string]any{"messages": rows}).WithHeader("Cache-Control", "no-store")
}
