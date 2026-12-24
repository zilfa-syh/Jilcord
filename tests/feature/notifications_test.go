package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestNotificationReadsArePrivateAndIdempotent(t *testing.T) {
	client := tests.New(t)
	a := client.Create(factories.User)
	b := client.Create(factories.User, func(u *models.User) { u.Username = "sinta" })
	c := client.Create(factories.User, func(u *models.User) { u.Username = "rika" })
	sender := client.NewBrowser().ActingAs(&a)
	owner := client.NewBrowser().ActingAs(&b)
	other := client.NewBrowser().ActingAs(&c)

	sender.Post("/friends", url.Values{"username": {b.Username}}).AssertSuccessful()
	sender.Post("/friends", url.Values{"username": {c.Username}}).AssertSuccessful()
	other.Post("/friends", url.Values{"username": {b.Username}}).AssertSuccessful()
	page := owner.Get("/social").AssertProp("unread_social", 2)
	path := "/notifications/" + page.Prop[string]("notifications.1.id") + "/read"
	recorded := broadcasttest.New(client)

	client.PostJSON(path, nil).AssertUnauthorized()
	client.PostJSON("/notifications/read", nil).AssertUnauthorized()
	other.PostJSON(path, nil).AssertNotFound()
	owner.WithHeader("Sec-Fetch-Site", "cross-site").Post(path, nil).AssertForbidden()
	for _, id := range []string{"0", "-1", "abc", "9223372036854775807", "9223372036854775808"} {
		owner.PostJSON("/notifications/"+id+"/read", nil).AssertNotFound()
	}
	owner.Get("/social").AssertProp("unread_social", 2)
	recorded.AssertNothingBroadcasted()

	owner.PostJSON(path, nil).AssertNoContent()
	owner.PostJSON(path, nil).AssertNoContent()
	owner.Get("/social").AssertProp("unread_social", 1).
		AssertProp("notifications.0.read", false).AssertProp("notifications.1.read", true)
	recorded.AssertBroadcastedTimes[events.SocialUpdate](1)
	recorded.AssertBroadcasted(func(_ events.SocialUpdate, bcast broadcasttest.Broadcast) bool {
		return len(bcast.Channels) == 1 && bcast.Channels[0] == broadcast.Private("users."+b.AuthIdentifier())
	})

	owner.PostJSON("/notifications/read", nil).AssertNoContent()
	owner.PostJSON("/notifications/read", nil).AssertNoContent()
	owner.Get("/social").AssertProp("unread_social", 0)
	other.Get("/social").AssertProp("unread_social", 1).AssertProp("notifications.0.read", false)
	owner.WithoutRedirects().Post(path, nil).AssertStatus(303).AssertRedirect("/social")
	owner.WithoutRedirects().Post("/notifications/read", nil).AssertStatus(303).AssertRedirect("/social")
	recorded.AssertBroadcastedTimes[events.SocialUpdate](2)
}
