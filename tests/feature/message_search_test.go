package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestChannelMessageSearchUsesCurrentAccessAndVisibleText(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.User), client.Create(factories.User)
	owner := client.ActingAs(&a)
	member := client.NewBrowser().ActingAs(&b)
	page := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	group := "/communities/" + page.Prop[string]("community.id")
	channel := "/channels/" + page.Prop[string]("channel.id")
	endpoint := channel + "/messages/search?q="
	search := endpoint + url.QueryEscape("  !KarTu_%  ")
	client.NewBrowser().GetJSON(search).AssertUnauthorized()
	member.GetJSON(search).AssertNotFound()
	invite := owner.PostJSON(group+"/invites", nil).JSON[map[string]string]()["token"]
	member.Post("/join", url.Values{"token": {invite}}).AssertInertia("Workspace")

	msg := map[string]string{"client_id": "fb846b66-a34a-4550-bfc1-ef3d2394a555", "body": "Pakai !kartu_% di sini."}
	member.PostJSON(channel+"/messages", msg).AssertOK()
	second := owner.Post(group+"/channels", url.Values{"name": {"musik"}}).Prop[string]("channel.id")
	owner.PostJSON("/channels/"+second+"/messages", msg).AssertOK()
	owner.PostJSON(channel+"/messages", map[string]string{"client_id": msg["client_id"], "body": "Pakai !kartu42."}).AssertOK()
	member.GetJSON(search).AssertOK().AssertJSONCount("messages", 1).
		AssertJSONPath("messages.0.author.name", b.Name).AssertJSONPath("messages.0.body", msg["body"])
	msgURL := "/messages/" + member.Get(channel).Prop[string]("messages.0.id")
	member.PatchJSON(msgURL, map[string]string{"body": "Revisi teks"}).AssertOK()
	member.GetJSON(search).AssertOK().AssertJSONPath("messages", []any{})
	member.GetJSON(endpoint+"revisi").AssertOK().AssertJSONCount("messages", 1)
	member.DeleteJSON(msgURL).AssertOK()
	member.GetJSON(endpoint+"revisi").AssertOK().AssertJSONCount("messages", 0)
	for _, term := range []string{" ", "x", strings.Repeat("é", 121)} {
		member.GetJSON(endpoint + url.QueryEscape(term)).AssertUnprocessable()
	}
	owner.Delete(group + "/members/" + b.AuthIdentifier()).AssertInertia("Workspace")
	member.GetJSON(search).AssertNotFound()
}

func TestChannelMessageSearchReturnsNewestThirtyMatches(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	actor := client.ActingAs(&user)
	page := actor.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	channel := "/channels/" + page.Prop[string]("channel.id")
	for i := range 52 {
		actor.PostJSON(channel+"/messages", map[string]string{
			"client_id": fmt.Sprintf("fb846b66-a34a-4550-bfc1-%012d", i),
			"body":      fmt.Sprintf("Rapat %d", i),
		}).AssertOK()
	}
	actor.GetJSON(channel+"/messages/search?q=rapat").AssertOK().AssertJSONCount("messages", 30).
		AssertJSONPath("messages.0.body", "Rapat 51").AssertJSONPath("messages.29.body", "Rapat 22")
	actor.GetJSON(channel+"/messages").AssertJSONCount("messages", 50).AssertJSONPath("messages.0.body", "Rapat 2")
	actor.GetJSON(channel+"/messages/search?q=Rapat+0").AssertOK().AssertJSONCount("messages", 1).
		AssertJSONPath("messages.0.body", "Rapat 0")
}
