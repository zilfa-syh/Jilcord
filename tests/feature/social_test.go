package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSocialRequestsAndBlocks(t *testing.T) {
	client := tests.New(t)
	a := client.Create(factories.User, func(u *models.User) { u.Username = "fani" })
	b := client.Create(factories.User, func(u *models.User) { u.Username = "deni" })
	one, two := client.ActingAs(&a), client.NewBrowser().ActingAs(&b)
	request := url.Values{"username": {"DENI"}}
	one.PostJSON("/friends", map[string]string{"username": a.Username}).AssertUnprocessable()
	one.Post("/friends", request).AssertInertia("Social").AssertProp("outgoing.0.id", b.AuthIdentifier())
	one.PostJSON("/friends", map[string]string{"username": b.Username}).AssertUnprocessable()
	two.Get("/social").AssertProp("incoming.0.id", a.AuthIdentifier()).AssertProp("notifications.0.kind", "request").AssertProp("notifications.0.read", false)
	two.Delete("/friends/"+a.AuthIdentifier()).AssertPropCount("incoming", 0).AssertPropCount("notifications", 0)
	one.Post("/friends", request).AssertSuccessful()
	one.Delete("/friends/"+b.AuthIdentifier()).AssertPropCount("outgoing", 0)
	one.Post("/friends", request).AssertSuccessful()
	two.Patch("/friends/"+a.AuthIdentifier(), nil).AssertProp("friends.0.id", a.AuthIdentifier())
	one.Get("/social").AssertProp("notifications.0.kind", "accepted")
	one.Post("/notifications/read", nil).AssertProp("notifications.0.read", true).AssertProp("unread_social", 0)
	two.Post("/blocks/"+a.AuthIdentifier(), nil).AssertProp("blocks.0.id", a.AuthIdentifier()).AssertPropCount("friends", 0)
	one.Get("/social").AssertPropCount("notifications", 0).AssertPropCount("blocks", 0)
	one.Delete("/blocks/" + b.AuthIdentifier()).AssertNotFound()
	two.Delete("/blocks/"+a.AuthIdentifier()).AssertPropCount("blocks", 0).AssertPropCount("friends", 0)
	one.Post("/friends", request).AssertPropCount("outgoing", 1)
}

func TestSocialDirectReuseDeliveryAndUnread(t *testing.T) {
	client := tests.New(t)
	a := client.Create(factories.User)
	b := client.Create(factories.User, func(u *models.User) { u.Username = "dion" })
	one, two := client.ActingAs(&a), client.NewBrowser().ActingAs(&b)
	people := url.Values{"members[]": {b.AuthIdentifier()}}
	one.Post("/conversations", people).AssertForbidden()
	one.Post("/friends", url.Values{"username": {b.Username}}).AssertSuccessful()
	two.Patch("/friends/"+a.AuthIdentifier(), nil).AssertSuccessful()
	page := one.Post("/conversations", people).AssertProp("conversation.name", b.Name).AssertProp("conversation.group", false)
	id := page.Prop[string]("conversation.id")
	two.Post("/conversations", url.Values{"members[]": {a.AuthIdentifier()}}).AssertProp("conversation.id", id)
	client.AssertDatabaseCount("conversations", 1)
	path := "/conversations/" + id
	one.PostJSON(path+"/messages", map[string]string{"body": "bad", "client_id": "x"}).AssertUnprocessable()
	var ids []string
	for i := range 2 {
		input := map[string]string{"client_id": fmt.Sprintf("18651a6d-7ed4-462d-9087-%012d", i), "body": fmt.Sprintf("Message %d", i)}
		sent := one.PostJSON(path+"/messages", input).AssertOK()
		mid := sent.JSON[struct {
			Message struct {
				ID string `json:"id"`
			} `json:"message"`
		}]().Message.ID
		ids = append(ids, mid)
		one.PostJSON(path+"/messages", input).AssertOK().AssertJSONPath("message.id", mid)
	}
	client.AssertDatabaseCount("direct_messages", 2)
	two.Get("/social/"+id).AssertProp("conversation.unread", true).AssertProp("unread_social", 2).AssertProp("notifications.0.conversation_id", id).AssertPropCount("messages", 2)
	two.GetJSON(path+"/messages?before="+ids[1]).AssertJSONCount("messages", 1).AssertJSONPath("messages.0.id", ids[0])
	for _, mid := range []string{ids[1], ids[0]} {
		two.PostJSON(path+"/read", map[string]string{"message_id": mid}).AssertNoContent()
	}
	client.AssertDatabaseHas("conversation_members", db.Values{"user_id": b.ID, "conversation_id": id, "last_read": ids[1]})
	two.Get("/social/"+id).AssertProp("conversation.unread", false).AssertProp("unread_social", 0)
	one.Delete("/friends/"+b.AuthIdentifier()).AssertPropCount("friends", 0)
	two.PostJSON(path+"/messages", map[string]string{"body": "after", "client_id": "70f9b8d1-ea5c-4d33-9fd1-8911ed784604"}).AssertForbidden()
	one.Get("/social/"+id).AssertProp("conversation.can_send", false).AssertPropCount("messages", 2)
}
