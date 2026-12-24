package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestCommunityMessageLifecycle(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	actor := client.ActingAs(&member)
	actor.Get("/app").AssertInertia("Workspace").AssertProp("communities", []any{})
	page := actor.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace").AssertProp("community.role", "owner").AssertProp("channel.name", "general").AssertProp("messages", []any{}).AssertProp("bans", []any{})
	ch := "/channels/" + page.Prop[string]("channel.id")
	messages := ch + "/messages"
	api := client.ActingAs(&member)
	form := map[string]string{"client_id": "bd774c55-aaab-469f-b95d-49bd44fec72c", "body": "First"}
	api.PostJSON(messages, form).AssertOK().AssertJSONPath("message.author.username", member.Username)
	api.PostJSON(messages, form).AssertOK()
	client.AssertDatabaseCount("messages", 1)
	result := api.GetJSON(messages).AssertOK().AssertJSONPath("messages.0.body", "First").AssertJSONPath("has_more", false)
	id := result.JSON[struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}]().Messages[0].ID
	path := "/messages/" + id
	api.PostJSON(ch+"/read", map[string]string{"message_id": id}).AssertNoContent()
	api.PatchJSON(path, map[string]string{"body": "Updated"}).AssertOK().AssertJSONPath("message.version", 2).AssertJSONPath("message.body", "Updated")
	api.DeleteJSON(path).AssertOK().AssertJSONPath("message.version", 3).AssertJSONPath("message.body", "")
	api.PatchJSON(path, map[string]string{"body": "Restored"}).AssertNotFound()
	actor.Get(ch).AssertInertia("Workspace").AssertProp("channel.history_revision", 2)
	client.AssertDatabaseHas("messages", db.Values{"id": id, "body": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"target_id": id, "action": "message.deleted"})
}

func TestCommunityHistoryCursorAndReadMarker(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	actor := client.ActingAs(&member)
	page := actor.Post("/communities", url.Values{"name": {"Café"}}).AssertInertia("Workspace")
	ch := page.Prop[string]("channel.id")
	var ids []int64
	for i := range 52 {
		id, err := db.SelectOne[int64](client.Context(), "insert into messages(channel_id,author_id,body,client_id) values(?,?,?,?) returning id", ch, member.ID, fmt.Sprint(i), fmt.Sprint(i))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	path := "/channels/" + ch
	actor.GetJSON(path+"/messages").AssertOK().AssertJSONCount("messages", 50).AssertJSONPath("messages.0.body", "2").AssertJSONPath("has_more", true)
	actor.GetJSON(fmt.Sprintf("%s/messages?before=%d", path, ids[2])).AssertOK().AssertJSONCount("messages", 2).AssertJSONPath("messages.1.body", "1").AssertJSONPath("has_more", false)
	for _, id := range []int64{ids[50], ids[20]} {
		actor.PostJSON(path+"/read", map[string]string{"message_id": fmt.Sprint(id)}).AssertNoContent()
	}
	client.AssertDatabaseHas("channel_reads", db.Values{"user_id": member.ID, "last_read_message_id": ids[50]})
}

func TestCommunityMembershipLifecycle(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.User), client.Create(factories.User)
	owner := client.ActingAs(&a)
	member := client.NewBrowser().ActingAs(&b)
	home := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	group := "/communities/" + home.Prop[string]("community.id")
	token := owner.PostJSON(group+"/invites", nil).AssertOK().JSON[map[string]string]()["token"]
	join := url.Values{"token": {token}}
	member.Post("/join", join).AssertInertia("Workspace").AssertProp("community.role", "member")
	member.Post("/join", join).AssertInertia("Workspace")
	client.AssertDatabaseHas("invites", db.Values{"uses": 1})
	ban := group + "/bans/" + b.AuthIdentifier()
	owner.Post(ban, nil).AssertInertia("Workspace").AssertProp("bans.0.id", b.AuthIdentifier())
	member.Get(group).AssertNotFound()
	member.PostJSON("/join", map[string]string{"token": token}).AssertUnprocessable()
	owner.Delete(ban).AssertInertia("Workspace")
	member.Post("/join", join).AssertInertia("Workspace")
	owner.Patch(group+"/members/"+b.AuthIdentifier(), url.Values{"role": {"owner"}}).AssertInertia("Workspace").AssertProp("community.role", "member")
	owner.Delete(group).AssertForbidden()
	member.Delete(group).AssertInertia("Workspace")
	client.AssertDatabaseCount("communities", 0)
}

func TestCommunityDeadInvites(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.User), client.Create(factories.User)
	owner := client.ActingAs(&a)
	other := client.NewBrowser().ActingAs(&b)
	home := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	invites := "/communities/" + home.Prop[string]("community.id") + "/invites"
	revoked := owner.PostJSON(invites, nil).AssertOK().JSON[map[string]string]()
	owner.DeleteJSON(invites + "/" + revoked["id"]).AssertNoContent()
	other.PostJSON("/join", map[string]string{"token": revoked["token"]}).AssertUnprocessable()
	expired := owner.PostJSON(invites, nil).AssertOK().JSON[map[string]string]()
	other.Travel(8 * 24 * time.Hour)
	other.PostJSON("/join", map[string]string{"token": expired["token"]}).AssertUnprocessable()
	client.AssertDatabaseCount("community_members", 1)
}

func TestCommunityModerationHierarchy(t *testing.T) {
	client := tests.New(t)
	a, b, c := client.Create(factories.User), client.Create(factories.User), client.Create(factories.User)
	owner := client.ActingAs(&a)
	admin := client.NewBrowser().ActingAs(&b)
	member := client.NewBrowser().ActingAs(&c)
	home := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	group := "/communities/" + home.Prop[string]("community.id")
	ch := "/channels/" + home.Prop[string]("channel.id")
	token := owner.PostJSON(group+"/invites", nil).AssertOK().JSON[map[string]string]()["token"]
	admin.Post("/join", url.Values{"token": {token}}).AssertInertia("Workspace")
	member.Post("/join", url.Values{"token": {token}}).AssertInertia("Workspace")
	owner.Patch(group+"/members/"+b.AuthIdentifier(), url.Values{"role": {"admin"}}).AssertInertia("Workspace")
	admin.Post(group+"/bans/"+a.AuthIdentifier(), nil).AssertForbidden()
	admin.Patch(group+"/members/"+c.AuthIdentifier(), url.Values{"role": {"admin"}}).AssertForbidden()
	input := map[string]string{"body": "Hello", "client_id": "c1e3782b-a340-4291-ba7b-e7015fc16c6e"}
	owner.PostJSON(ch+"/messages", input).AssertOK()
	member.PostJSON(ch+"/messages", input).AssertOK()
	page := admin.Get(ch).AssertInertia("Workspace")
	admin.DeleteJSON("/messages/" + page.Prop[string]("messages.0.id")).AssertForbidden()
	path := "/messages/" + page.Prop[string]("messages.1.id")
	admin.PatchJSON(path, map[string]string{"body": "Altered"}).AssertForbidden()
	admin.DeleteJSON(path).AssertOK()
	owner.Patch(group+"/members/"+c.AuthIdentifier(), url.Values{"role": {"admin"}}).AssertInertia("Workspace")
	admin.Delete(group + "/members/" + c.AuthIdentifier()).AssertForbidden()
}

func TestCommunityChannelChanges(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	owner := client.ActingAs(&user)
	home := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	group := "/communities/" + home.Prop[string]("community.id")
	ch := "/channels/" + home.Prop[string]("channel.id")
	owner.DeleteJSON(ch).AssertUnprocessable()
	owner.PostJSON(group+"/channels", map[string]string{"name": "general"}).AssertUnprocessable()
	owner.PostJSON(ch+"/messages", map[string]string{"body": "   ", "client_id": "invalid"}).AssertUnprocessable()
	page := owner.Post(group+"/channels", url.Values{"name": {"chat"}}).AssertInertia("Workspace")
	path := "/channels/" + page.Prop[string]("channel.id")
	owner.Patch(path, url.Values{"name": {"tech"}, "topic": {"New tools"}}).AssertInertia("Workspace").AssertProp("channel.topic", "New tools")
	owner.Delete(path).AssertInertia("Workspace").AssertProp("channel.name", "general")
	owner.Patch(group, url.Values{"name": {"Science"}}).AssertInertia("Workspace").AssertProp("community.name", "Science")
}

func TestCommunityDeleteRedirectUsesGET(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.User), client.Create(factories.User)
	owner := client.ActingAs(&a)
	member := client.NewBrowser().ActingAs(&b)
	home := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	group := "/communities/" + home.Prop[string]("community.id")
	ch := "/channels/" + home.Prop[string]("channel.id")
	token := owner.PostJSON(group+"/invites", nil).AssertOK().JSON[map[string]string]()["token"]
	member.Post("/join", url.Values{"token": {token}}).AssertInertia("Workspace")
	request := owner.From(group).WithoutRedirects()
	request.Delete(group + "/members/" + a.AuthIdentifier()).AssertUnprocessable()
	request.Delete(ch).AssertUnprocessable()
	request.Delete(group + "/members/" + b.AuthIdentifier()).AssertStatus(303).AssertRedirect(group)
	client.AssertDatabaseCount("communities", 1)
	client.AssertDatabaseCount("community_members", 1)
}
