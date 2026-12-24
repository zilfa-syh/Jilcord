package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/tests"
)

func TestJilcordSessionAndCrossSiteWrites(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Get("/app").AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertAuthenticatedAs(&user)
	client.WithHeader("Sec-Fetch-Site", "cross-site").
		Post("/communities", url.Values{"name": {"Unexpected"}}).
		AssertForbidden().AssertHeader("X-CSRF-Error", "token-mismatch")
	client.AssertDatabaseCount("communities", 0)
	client.Get("/app").AssertInertia("Workspace").
		AssertProp("auth.user.email", user.Email).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token")
	client.Post("/logout", nil).AssertGuest()
	client.Get("/app").AssertRedirect("/login")
}

func TestJilcordBroadcastsOnlyPrivateChangeSignals(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	owner := client.ActingAs(&user)
	home := owner.Post("/communities", url.Values{"name": {"Night club"}}).AssertInertia("Workspace")
	channel := "/channels/" + home.Prop[string]("channel.id")
	destination := fmt.Sprintf("communities.%s.%d", home.Prop[string]("community.id"), home.Prop[int]("community.access_epoch"))
	recorded := broadcasttest.New(client)
	owner.PostJSON(channel+"/messages", map[string]string{
		"body": "Only members can read this", "client_id": "4572b880-711d-46e6-b949-78dfbf24790e",
	}).AssertOK()
	recorded.AssertBroadcasted(func(_ events.CommunityUpdate, b broadcasttest.Broadcast) bool {
		return len(b.Channels) == 1 && b.Channels[0] == broadcast.Private(destination) && len(b.Payload()) == 0
	})
}

func TestJilcordRevokeOtherDevicesRequiresPassword(t *testing.T) {
	laptop := tests.New(t)
	phone := laptop.NewBrowser()
	user := laptop.Create(factories.User)
	login := url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"true"}}
	laptop.Post("/login", login).AssertAuthenticatedAs(&user)
	phone.Post("/login", login).AssertAuthenticatedAs(&user)

	laptop.From("/profile").Post("/logout-others", url.Values{"password": {"invalid"}}).
		AssertRedirectBackWithErrors("password")
	phone.Get("/app").AssertOK().AssertInertia("Workspace")

	laptop.Post("/logout-others", url.Values{"password": {"password"}}).AssertRedirect("/profile")
	laptop.Get("/app").AssertOK().AssertInertia("Workspace")
	phone.Get("/app").AssertRedirect("/login").AssertGuest()
}

func TestJilcordCommunityIsolation(t *testing.T) {
	client := tests.New(t)
	alex := client.Create(factories.User)
	rani := client.Create(factories.User)
	owner := client.ActingAs(&alex)
	other := client.NewBrowser().ActingAs(&rani)
	home := owner.Post("/communities", url.Values{"name": {"Private group"}}).AssertInertia("Workspace")
	group := "/communities/" + home.Prop[string]("community.id")
	channel := "/channels/" + home.Prop[string]("channel.id")
	messages := channel + "/messages"
	input := map[string]string{"body": "A member-only discussion", "client_id": "bb28fda9-dc91-423b-9913-428b09b84be4"}
	result := owner.PostJSON(messages, input).AssertSuccessful()
	id := result.JSON[struct {
		Message struct {
			ID string `json:"id"`
		} `json:"message"`
	}]().Message.ID
	path := "/messages/" + id

	other.Get(group).AssertNotFound()
	other.Get(channel).AssertNotFound()
	other.GetJSON(messages).AssertNotFound()
	other.PostJSON(messages, input).AssertNotFound()
	other.PostJSON(group+"/invites", nil).AssertNotFound()
	other.PostJSON(channel+"/read", map[string]string{"message_id": id}).AssertNotFound()
	other.PatchJSON(path, map[string]string{"body": "Modified"}).AssertNotFound()
	other.DeleteJSON(path).AssertNotFound()
	client.AssertDatabaseCount("messages", 1)
	client.AssertDatabaseHas("messages", db.Values{"body": input["body"], "author_id": alex.ID, "deleted_at": nil})

	token := owner.PostJSON(group+"/invites", nil).AssertSuccessful().JSON[map[string]string]()["token"]
	other.Post("/join", url.Values{"token": {token}, "role": {"admin"}}).AssertInertia("Workspace").
		AssertProp("community.role", "member").
		AssertProp("messages.0.body", input["body"]).
		AssertPropMissing("messages.0.author.email").
		AssertDontSee(alex.Email)
	other.PatchJSON(path, map[string]string{"body": "Modified"}).AssertForbidden()
	other.DeleteJSON(path).AssertForbidden()
	other.PostJSON(group+"/invites", nil).AssertForbidden()
	other.Delete(group + "/members/" + alex.AuthIdentifier()).AssertForbidden()
	other.Delete(channel).AssertForbidden()
	client.AssertDatabaseHas("messages", db.Values{"body": input["body"], "deleted_at": nil})

	member := group + "/members/" + rani.AuthIdentifier()
	other.Patch(member, url.Values{"role": {"admin"}}).AssertForbidden()
	owner.Patch(member, url.Values{"role": {"admin"}}).AssertRedirect(group)
	other.Get(group).AssertProp("community.role", "admin")
	other.Patch(member, url.Values{"role": {"owner"}}).AssertForbidden()
	other.Post(group+"/bans/"+alex.AuthIdentifier(), nil).AssertForbidden()
	other.Delete(group).AssertForbidden()

	second := owner.Post(group+"/channels", url.Values{"name": {"news"}}).AssertInertia("Workspace")
	secondID := second.Prop[string]("channel.id")
	other.PostJSON("/channels/"+secondID+"/read", map[string]string{"message_id": id}).AssertNotFound()
	client.AssertDatabaseMissing("channel_reads", db.Values{"channel_id": secondID, "user_id": rani.ID})
}

func TestJilcordPrivateSubscriptionsFollowMembership(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "test",
		"REVERB_APP_SECRET":    "test",
		"REVERB_HOST":          "127.0.0.1",
		"REVERB_PORT":          "8080",
		"REVERB_SCHEME":        "http",
	}))
	queuetest.New(client)
	alex := client.Create(factories.User)
	rani := client.Create(factories.User)
	owner := client.ActingAs(&alex)
	member := client.NewBrowser().ActingAs(&rani)
	home := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	groupID := home.Prop[string]("community.id")
	group := "/communities/" + groupID
	channel := "/channels/" + home.Prop[string]("channel.id")
	checkAccess := func(browser *laraveltest.Client, epoch, status int) {
		t.Helper()
		for _, prefix := range []string{"private-communities", "presence-members"} {
			name := fmt.Sprintf("%s.%s.%d", prefix, groupID, epoch)
			browser.WithHeader("Accept", "application/json").Post("/broadcasting/auth", url.Values{"socket_id": {"12.34"}, "channel_name": {name}}).
				AssertStatus(status).AssertDontSee(alex.Email).AssertDontSee(rani.Email)
		}
	}
	initial := home.Prop[int]("community.access_epoch")
	checkAccess(client.NewBrowser(), initial, 403)
	checkAccess(member, initial, 403)
	checkAccess(owner, initial, 200)
	token := owner.PostJSON(group+"/invites", nil).AssertSuccessful().JSON[map[string]string]()["token"]
	workspace := member.Post("/join", url.Values{"token": {token}}).AssertInertia("Workspace")
	allowed := workspace.Prop[int]("community.access_epoch")
	checkAccess(member, allowed, 200)
	owner.Delete(group + "/members/" + rani.AuthIdentifier()).AssertSuccessful()
	member.GetJSON(channel + "/messages").AssertNotFound()
	checkAccess(member, allowed, 403)
	checkAccess(owner, allowed, 403)
	current := owner.Get(group).Prop[int]("community.access_epoch")
	checkAccess(member, current, 403)
	checkAccess(owner, current, 200)
}
