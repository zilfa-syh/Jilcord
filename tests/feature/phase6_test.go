package feature_test

import (
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestPhase6PersonalChannelRequiresItsOwnUser(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "test",
		"REVERB_APP_SECRET":    "test",
		"REVERB_HOST":          "127.0.0.1",
		"REVERB_PORT":          "8080",
		"REVERB_SCHEME":        "http",
	}))
	a, b := client.Create(factories.User), client.Create(factories.User)
	form := url.Values{"socket_id": {"12.34"}, "channel_name": {"private-users." + a.AuthIdentifier()}}
	client.Post("/broadcasting/auth", form).AssertForbidden()
	client.NewBrowser().ActingAs(&b).Post("/broadcasting/auth", form).AssertForbidden()
	client.NewBrowser().ActingAs(&a).Post("/broadcasting/auth", form).AssertOK()
}

func TestPhase6CommunityInteractionsAreScoped(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.User), client.Create(factories.User)
	owner := client.ActingAs(&a)
	other := client.NewBrowser().ActingAs(&b)
	private := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	group := "/communities/" + private.Prop[string]("community.id")
	channel := "/channels/" + private.Prop[string]("channel.id")
	input := map[string]string{"body": "Studio news", "client_id": "4962068e-21de-4bd1-a7a7-e919671a9893"}
	owner.PostJSON(channel+"/messages", input).AssertOK()
	id := owner.Get(channel).Prop[string]("messages.0.id")
	path := "/messages/" + id
	reaction := path + "/reactions/" + url.PathEscape("👍")
	other.PutJSON(path+"/pin", nil).AssertNotFound()
	other.PutJSON(reaction, nil).AssertNotFound()
	owner.PutJSON(path+"/pin", nil).AssertOK()
	owner.PutJSON(reaction, nil).AssertOK()
	other.DeleteJSON(path + "/pin").AssertNotFound()
	other.DeleteJSON(reaction).AssertNotFound()

	own := other.Post("/communities", url.Values{"name": {"Other"}}).AssertInertia("Workspace")
	ownChannel := "/channels/" + own.Prop[string]("channel.id")
	other.PostJSON(ownChannel+"/messages", map[string]string{"reply_to_id": id, "body": "Reply", "client_id": input["client_id"]}).AssertUnprocessable()
	other.Get(ownChannel).AssertInertia("Workspace").AssertPropCount("pins", 0).AssertDontSee(input["body"])
	client.AssertDatabaseCount("messages", 1)

	token := owner.PostJSON(group+"/invites", nil).AssertOK().JSON[map[string]string]()["token"]
	other.Post("/join", url.Values{"token": {token}}).AssertInertia("Workspace")
	other.DeleteJSON(path + "/pin").AssertForbidden()
	other.Get(channel).AssertInertia("Workspace").AssertProp("pins.0.id", id).
		AssertProp("messages.0.reactions.0.mine", false).AssertProp("messages.0.reactions.0.count", 1).
		AssertPropMissing("pins.0.author.email")
	owner.Delete(group + "/members/" + b.AuthIdentifier()).AssertSuccessful()
	other.PutJSON(reaction, nil).AssertNotFound()
	other.Get(channel).AssertNotFound().AssertDontSee(input["body"])
}

func TestPhase6DirectMessagePrivacy(t *testing.T) {
	client := tests.New(t)
	a := client.Create(factories.User, func(u *models.User) { u.Username = "alex" })
	b := client.Create(factories.User, func(u *models.User) { u.Username = "rani" })
	c := client.Create(factories.User)
	sender := client.NewBrowser().ActingAs(&a)
	recipient := client.NewBrowser().ActingAs(&b)
	stranger := client.NewBrowser().ActingAs(&c)
	client.Get("/social").AssertRedirect("/login")
	sender.WithHeader("Sec-Fetch-Site", "cross-site").Post("/friends", url.Values{"username": {b.Username}}).AssertForbidden()
	recipient.Get("/social").AssertPropCount("incoming", 0)
	sender.Post("/friends", url.Values{"username": {b.Username}}).AssertSuccessful()
	sender.Patch("/friends/"+b.AuthIdentifier(), nil).AssertNotFound()
	stranger.Patch("/friends/"+a.AuthIdentifier(), nil).AssertNotFound()
	recipient.Patch("/friends/"+a.AuthIdentifier(), nil).AssertSuccessful()
	chat := sender.Post("/conversations", url.Values{"members[]": {b.AuthIdentifier()}}).AssertInertia("Social")
	id := chat.Prop[string]("conversation.id")
	path := "/conversations/" + id
	messages := path + "/messages"
	content := map[string]string{"client_id": "bf41c8ff-a5dd-4577-98fd-ffe6551e3466", "body": "Shared history"}
	recorded := broadcasttest.New(client)
	sender.PostJSON(messages, content).AssertSuccessful()
	recorded.AssertBroadcasted(func(_ events.SocialUpdate, signal broadcasttest.Broadcast) bool {
		return len(signal.Payload()) == 0 && slices.Contains(signal.Channels, broadcast.Private("users."+b.AuthIdentifier())) &&
			!slices.Contains(signal.Channels, broadcast.Private("users."+c.AuthIdentifier()))
	})
	inbox := recipient.Get("/social/"+id).AssertInertia("Social").
		AssertProp("messages.0.body", content["body"]).AssertPropMissing("messages.0.author.email").AssertDontSee(a.Email)
	stranger.Get("/social/" + id).AssertNotFound().AssertDontSee(content["body"])
	stranger.GetJSON(messages).AssertNotFound().AssertDontSee(content["body"])
	stranger.PostJSON(messages, content).AssertNotFound()
	stranger.PostJSON(path+"/read", map[string]string{"message_id": inbox.Prop[string]("messages.0.id")}).AssertNotFound()
	stranger.Get("/social").AssertPropCount("notifications", 0).AssertPropCount("conversations", 0)
	stranger.Post("/notifications/read", nil).AssertSuccessful()
	recipient.Get("/social").AssertProp("unread_social", 1)

	recipient.Post("/blocks/"+a.AuthIdentifier(), nil).AssertSuccessful()
	content["body"] = "Unwelcome"
	content["client_id"] = "333f420a-f7c9-4ebb-92d8-c45fb4d1664b"
	sender.PostJSON(messages, content).AssertForbidden()
	recipient.PostJSON(messages, content).AssertForbidden()
	sender.PostJSON("/friends", map[string]string{"username": b.Username}).AssertUnprocessable()
	sender.Get("/social/"+id).AssertProp("conversation.can_send", false).AssertPropCount("friends", 0)
	recipient.GetJSON(messages).AssertOK().AssertJSONCount("messages", 1).AssertJSONPath("messages.0.body", "Shared history")
}

func TestPhase6BlockedGroupMessagesDoNotNotify(t *testing.T) {
	client := tests.New(t)
	a := client.Create(factories.User, func(u *models.User) { u.Username = "alex" })
	b := client.Create(factories.User, func(u *models.User) { u.Username = "rani" })
	c := client.Create(factories.User, func(u *models.User) { u.Username = "chandra" })
	host := client.ActingAs(&c)
	sender := client.NewBrowser().ActingAs(&a)
	recipient := client.NewBrowser().ActingAs(&b)
	for _, user := range []models.User{a, b} {
		host.Post("/friends", url.Values{"username": {user.Username}}).AssertSuccessful()
		client.NewBrowser().ActingAs(&user).Patch("/friends/"+c.AuthIdentifier(), nil).AssertSuccessful()
	}
	chat := host.Post("/conversations", url.Values{"name": {"Studio"}, "members[]": {a.AuthIdentifier(), b.AuthIdentifier()}}).AssertInertia("Social")
	id := chat.Prop[string]("conversation.id")
	path := "/conversations/" + id + "/messages"
	recipient.Post("/blocks/"+a.AuthIdentifier(), nil).AssertSuccessful()
	host.Post("/conversations", url.Values{"name": {"Second"}, "members[]": {a.AuthIdentifier(), b.AuthIdentifier()}}).AssertForbidden()
	recorded := broadcasttest.New(client)
	body := "Group message after block"
	sender.PostJSON(path, map[string]string{"client_id": "23c95d2a-8f61-41d4-89bf-178914618ad4", "body": body}).AssertSuccessful()
	host.GetJSON(path).AssertOK().AssertJSONPath("messages.0.body", body)
	withheldID := host.Get("/social/" + id).Prop[string]("messages.0.id")
	recipient.PostJSON("/conversations/"+id+"/read", map[string]string{"message_id": withheldID}).AssertNotFound()
	recipient.GetJSON(path).AssertOK().AssertJSONCount("messages", 0)
	recipient.Get("/social/" + id).AssertInertia("Social").AssertDontSee(body)
	client.AssertDatabaseMissing("social_notifications", db.Values{"user_id": b.ID, "actor_id": a.ID, "kind": "message"})
	for _, signal := range recorded.Broadcasted[events.SocialUpdate]() {
		if slices.Contains(signal.Channels, broadcast.Private("users."+b.AuthIdentifier())) {
			t.Error("blocked user received a group message signal")
		}
	}
	recipient.Delete("/blocks/" + a.AuthIdentifier()).AssertSuccessful()
	recipient.GetJSON(path).AssertOK().AssertJSONCount("messages", 0)
}
