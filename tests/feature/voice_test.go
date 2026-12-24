package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

const voiceCallID = "f24020bd-4095-4941-a17c-ca76c12424af"
const voiceSDP = "v=0\r\no=- 1 2 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\nm=audio 9 UDP/TLS/RTP/SAVPF 111\r\n"

func voiceDM(client *laraveltest.Client, a, b models.User) string {
	caller := client.NewBrowser().ActingAs(&a)
	caller.Post("/friends", url.Values{"username": {b.Username}}).AssertSuccessful()
	client.NewBrowser().ActingAs(&b).Patch("/friends/"+a.AuthIdentifier(), nil).AssertSuccessful()
	page := caller.Post("/conversations", url.Values{"members[]": {b.AuthIdentifier()}}).AssertInertia("Social")
	return page.Prop[string]("conversation.id")
}

func TestVoiceSignalsOnlyReachThePeerImmediately(t *testing.T) {
	client := tests.New(t)
	a := client.Create(factories.User)
	b := client.Create(factories.User, func(u *models.User) { u.Username = "sinta" })
	cid := voiceDM(client, a, b)
	path := "/conversations/" + cid + "/voice"
	recorded := broadcasttest.New(client)
	for i, kind := range []string{"invite", "accept", "offer", "answer", "end"} {
		from, to := a, b
		if i%2 == 1 {
			from, to = b, a
		}
		data := map[string]string{"kind": kind, "call_id": voiceCallID, "sender_id": to.AuthIdentifier(), "recipient_id": from.AuthIdentifier()}
		if kind == "offer" || kind == "answer" {
			data["sdp"] = voiceSDP
		}
		client.NewBrowser().ActingAs(&from).PostJSON(path, data).AssertNoContent()
		recorded.AssertBroadcastedTimes[events.VoiceSignal](i + 1)
		recorded.AssertBroadcasted(func(_ events.VoiceSignal, signal broadcasttest.Broadcast) bool {
			payload := signal.Payload()
			return signal.Name == "voice.signal" && !signal.Queued && signal.Connection == "reverb" &&
				len(signal.Channels) == 1 && signal.Channels[0] == broadcast.Private("users."+to.AuthIdentifier()) &&
				len(payload) == 5 && payload["sender_id"] == from.AuthIdentifier() && payload["conversation_id"] == cid &&
				payload["call_id"] == voiceCallID && payload["kind"] == kind && payload["sdp"] == data["sdp"]
		})
	}
	client.AssertDatabaseCount("direct_messages", 0)
}

func TestVoiceRequiresDirectFriendship(t *testing.T) {
	client := tests.New(t)
	a := client.Create(factories.User)
	b := client.Create(factories.User, func(u *models.User) { u.Username = "sinta" })
	c := client.Create(factories.User, func(u *models.User) { u.Username = "yani" })
	path := "/conversations/" + voiceDM(client, a, b) + "/voice"
	voiceDM(client, a, c)
	caller := client.NewBrowser().ActingAs(&a)
	peer := client.NewBrowser().ActingAs(&b)
	group := caller.Post("/conversations", url.Values{"name": {"Teman"}, "members[]": {b.AuthIdentifier(), c.AuthIdentifier()}}).AssertInertia("Social")
	recorded := broadcasttest.New(client)
	data := map[string]string{"kind": "invite", "call_id": voiceCallID}
	client.PostJSON(path, data).AssertUnauthorized()
	caller.WithHeader("Sec-Fetch-Site", "cross-site").PostJSON(path, data).AssertForbidden()
	client.NewBrowser().ActingAs(&c).PostJSON(path, data).AssertNotFound()
	caller.PostJSON("/conversations/"+group.Prop[string]("conversation.id")+"/voice", data).AssertNotFound()
	peer.Post("/blocks/"+a.AuthIdentifier(), nil).AssertSuccessful()
	caller.PostJSON(path, data).AssertForbidden()
	peer.PostJSON(path, data).AssertForbidden()
	peer.Delete("/blocks/" + a.AuthIdentifier()).AssertSuccessful()
	caller.PostJSON(path, data).AssertForbidden()
	recorded.AssertNotBroadcasted[events.VoiceSignal]()
}

func TestVoiceSignalValidationAndThrottling(t *testing.T) {
	client := tests.New(t)
	a := client.Create(factories.User)
	b := client.Create(factories.User, func(u *models.User) { u.Username = "sinta" })
	path := "/conversations/" + voiceDM(client, a, b) + "/voice"
	caller := client.NewBrowser().ActingAs(&a)
	recorded := broadcasttest.New(client)
	caller.Post(path, url.Values{"kind": {"invite"}, "call_id": {voiceCallID}}).AssertStatus(415)
	caller.PostJSON(path, map[string]string{
		"kind": "offer", "call_id": voiceCallID, "sdp": strings.Repeat("a", 16<<10),
	}).AssertStatus(413)
	for _, data := range []map[string]string{
		{"kind": "accept", "call_id": "invalid"},
		{"kind": "unknown", "call_id": voiceCallID},
		{"kind": "invite", "call_id": voiceCallID, "sdp": voiceSDP},
		{"kind": "offer", "call_id": voiceCallID},
		{"kind": "answer", "call_id": voiceCallID, "sdp": "invalid"},
		{"kind": "offer", "call_id": voiceCallID, "sdp": voiceSDP + "m=video 9 UDP/TLS/RTP/SAVPF 96\r\n"},
		{"kind": "answer", "call_id": voiceCallID, "sdp": voiceSDP + strings.Repeat("a", 8192)},
	} {
		caller.PostJSON(path, data).AssertUnprocessable()
	}
	recorded.AssertNothingBroadcasted()
	invite := map[string]string{"kind": "invite", "call_id": voiceCallID}
	for range 5 {
		caller.PostJSON(path, invite).AssertNoContent()
	}
	caller.PostJSON(path, invite).AssertStatus(429)
	recorded.AssertBroadcastedTimes[events.VoiceSignal](5)

	peer := client.NewBrowser().ActingAs(&b)
	end := map[string]string{"kind": "end", "call_id": voiceCallID}
	for range 60 {
		peer.PostJSON(path, end).AssertNoContent()
	}
	peer.PostJSON(path, end).AssertStatus(429)
	recorded.AssertBroadcastedTimes[events.VoiceSignal](65)
}
