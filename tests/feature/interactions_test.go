package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestInteractionRepliesRespectDeletionAndRetry(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	actor := client.ActingAs(&user)
	page := actor.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	channel := "/channels/" + page.Prop[string]("channel.id")
	endpoint := channel + "/messages"
	actor.PostJSON(endpoint, map[string]string{"client_id": "fb846b66-a34a-4550-bfc1-ef3d2394a555", "body": "Original text"}).AssertOK()
	id := actor.Get(channel).Prop[string]("messages.0.id")
	reply := map[string]string{"client_id": "db8611a2-6789-4284-aeb6-4ce710783b00", "body": "Response", "reply_to_id": id}
	actor.PostJSON(endpoint, reply).AssertOK().AssertJSONPath("message.reply.body", "Original text").AssertJSONPath("message.reply.name", user.Name)
	actor.PostJSON(endpoint, reply).AssertOK()
	client.AssertDatabaseCount("messages", 2)
	client.AssertDatabaseCount("message_replies", 1)
	second := actor.Post("/communities/"+page.Prop[string]("community.id")+"/channels", url.Values{"name": {"music"}}).Prop[string]("channel.id")
	actor.PostJSON("/channels/"+second+"/messages", reply).AssertUnprocessable()
	path := "/messages/" + id
	actor.PatchJSON(path, map[string]string{"body": "Updated text"}).AssertOK()
	actor.GetJSON(endpoint).AssertJSONPath("messages.1.reply.body", "Updated text")
	actor.DeleteJSON(path).AssertOK()
	actor.GetJSON(endpoint).AssertJSONPath("messages.1.reply.deleted", true).AssertJSONPath("messages.1.reply.body", "")
	actor.PostJSON(endpoint, reply).AssertOK().AssertJSONPath("message.reply.deleted", true)
	reply["client_id"] = "ad5085c6-3f83-4cf9-b4fb-50b73a62dc85"
	actor.PostJSON(endpoint, reply).AssertUnprocessable()
	client.AssertDatabaseCount("messages", 2)
}

func TestInteractionPinsAndReactions(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.User), client.Create(factories.User)
	owner := client.ActingAs(&a)
	member := client.NewBrowser().ActingAs(&b)
	page := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	group := "/communities/" + page.Prop[string]("community.id")
	channel := "/channels/" + page.Prop[string]("channel.id")
	token := owner.PostJSON(group+"/invites", nil).JSON[map[string]string]()["token"]
	member.Post("/join", url.Values{"token": {token}}).AssertInertia("Workspace")
	member.PostJSON(channel+"/messages", map[string]string{"body": "hello", "client_id": "fb846b66-a34a-4550-bfc1-ef3d2394a555"}).AssertOK()
	id := owner.Get(channel).Prop[string]("messages.0.id")
	path := "/messages/" + id
	heart := path + "/reactions/" + url.PathEscape("❤️")
	member.PutJSON(path+"/pin", nil).AssertForbidden()
	owner.PutJSON(path+"/pin", nil).AssertOK().AssertJSONPath("message.pinned", true)
	owner.PutJSON(path+"/pin", nil).AssertOK()
	client.AssertDatabaseCount("message_pins", 1)
	member.PutJSON(path+"/reactions/no", nil).AssertUnprocessable()
	member.PutJSON(heart, nil).AssertOK().AssertJSONPath("message.reactions.0.mine", true)
	member.PutJSON(heart, nil).AssertOK().AssertJSONPath("message.reactions.0.count", 1)
	owner.PutJSON(heart, nil).AssertOK().AssertJSONPath("message.reactions.0.count", 2)
	member.DeleteJSON(heart).AssertOK().AssertJSONPath("message.reactions.0.mine", false)
	member.Get(channel).AssertInertia("Workspace").AssertProp("pins.0.reactions.0.count", 1).AssertProp("pins.0.reactions.0.mine", false)
	owner.DeleteJSON(path+"/pin").AssertOK().AssertJSONPath("message.pinned", false)
	owner.Get(channel).AssertPropCount("pins", 0)
	owner.PutJSON(path+"/pin", nil).AssertOK()
	owner.DeleteJSON(path).AssertOK().AssertJSONPath("message.pinned", false).AssertJSONCount("message.reactions", 0)
	member.PutJSON(heart, nil).AssertNotFound()
	owner.PutJSON(path+"/pin", nil).AssertNotFound()
	client.AssertDatabaseCount("message_pins", 0)
	client.AssertDatabaseCount("message_reactions", 0)
}
