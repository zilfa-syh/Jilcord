package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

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
			fields := 5
			if kind == "invite" {
				fields = 7
				sender, ok := payload["sender"].(map[string]any)
				if !ok || len(sender) != 3 || sender["id"] != from.AuthIdentifier() ||
					sender["name"] != from.Name || sender["username"] != from.Username || payload["expires_at"] == nil {
					return false
				}
			}
			return signal.Name == "voice.signal" && !signal.Queued && signal.Connection == "reverb" &&
				len(signal.Channels) == 1 && signal.Channels[0] == broadcast.Private("users."+to.AuthIdentifier()) &&
				len(payload) == fields && payload["sender_id"] == from.AuthIdentifier() && payload["conversation_id"] == cid &&
				payload["call_id"] == voiceCallID && payload["kind"] == kind && payload["sdp"] == data["sdp"]
		})
	}
	client.AssertDatabaseCount("direct_messages", 0)
}

func TestPendingVoiceInviteSurvivesWithoutRealtimeDeliveryAndExpires(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	a, b, c := client.Create(factories.User), client.Create(factories.User), client.Create(factories.User)
	caller := client.NewBrowser().ActingAs(&a)
	peer := client.NewBrowser().ActingAs(&b)
	other := client.NewBrowser().ActingAs(&c)
	cid := voiceDM(client, a, b)
	path := "/conversations/" + cid + "/voice"
	invite := map[string]string{"kind": "invite", "call_id": voiceCallID}
	accept := map[string]string{"kind": "accept", "call_id": voiceCallID}
	const inbox = "/voice/incoming"

	client.NewBrowser().GetJSON(inbox).AssertUnauthorized()
	caller.PostJSON(path, invite).AssertNoContent()
	caller.GetJSON(inbox).AssertOK().AssertJSONPath("", []any{})
	other.GetJSON(inbox).AssertOK().AssertJSONPath("", []any{})
	expires := client.Now().UTC().Add(30 * time.Second).Format(time.RFC3339)
	peer.GetJSON(inbox).AssertOK().AssertHeader("Cache-Control", "no-store").AssertJSONCount("", 1).
		AssertJSONPath("0.kind", "invite").AssertJSONPath("0.conversation_id", cid).
		AssertJSONPath("0.call_id", voiceCallID).AssertJSONPath("0.sender_id", a.AuthIdentifier()).
		AssertJSONPath("0.sender.id", a.AuthIdentifier()).AssertJSONPath("0.sender.name", a.Name).
		AssertJSONPath("0.sender.username", a.Username).AssertJSONPath("0.expires_at", expires).
		AssertJSONMissingPath("0.sender.email").AssertJSONMissingPath("0.sdp").AssertJSONMissingPath("0.candidate")
	caller.PostJSON(path, accept).AssertStatus(409)
	other.PostJSON(path, accept).AssertNotFound()

	client.Travel(29 * time.Second)
	caller.PostJSON(path, invite).AssertNoContent()
	peer.GetJSON(inbox).AssertOK().AssertJSONPath("0.expires_at", expires)
	client.Travel(2 * time.Second)
	peer.GetJSON(inbox).AssertOK().AssertJSONPath("", []any{})
	peer.PostJSON(path, accept).AssertStatus(409)
}

func TestPendingVoiceInviteClearsOnAcceptEndAndBlock(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	a, b := client.Create(factories.User), client.Create(factories.User)
	caller := client.NewBrowser().ActingAs(&a)
	peer := client.NewBrowser().ActingAs(&b)
	path := "/conversations/" + voiceDM(client, a, b) + "/voice"
	const inbox = "/voice/incoming"

	request := map[string]string{"kind": "invite", "call_id": voiceCallID}
	caller.PostJSON(path, request).AssertNoContent()
	peer.GetJSON(inbox).AssertOK().AssertJSONCount("", 1)
	request["kind"] = "accept"
	peer.PostJSON(path, request).AssertNoContent()
	peer.GetJSON(inbox).AssertOK().AssertJSONPath("", []any{})
	peer.PostJSON(path, request).AssertStatus(409)

	request["call_id"] = "27dbe43e-d227-4520-a1d8-80f63cc6341a"
	request["kind"] = "invite"
	caller.PostJSON(path, request).AssertNoContent()
	peer.GetJSON(inbox).AssertOK().AssertJSONCount("", 1)
	request["kind"] = "end"
	caller.PostJSON(path, request).AssertNoContent()
	peer.GetJSON(inbox).AssertOK().AssertJSONPath("", []any{})
	request["kind"] = "invite"
	caller.PostJSON(path, request).AssertStatus(409)
	peer.GetJSON(inbox).AssertOK().AssertJSONPath("", []any{})

	request["call_id"] = "bdf25ae7-7466-41c3-aacb-58b86bc0c7f4"
	request["kind"] = "invite"
	caller.PostJSON(path, request).AssertNoContent()
	peer.GetJSON(inbox).AssertOK().AssertJSONCount("", 1)
	peer.Post("/blocks/"+a.AuthIdentifier(), nil).AssertSuccessful()
	peer.GetJSON(inbox).AssertOK().AssertJSONPath("", []any{})
	request["kind"] = "accept"
	peer.PostJSON(path, request).AssertForbidden()
}

func TestVoiceCandidateValidationAndPrivateDelivery(t *testing.T) {
	client := tests.New(t).Freeze()
	a, b, c := client.Create(factories.User), client.Create(factories.User), client.Create(factories.User)
	cid := voiceDM(client, a, b)
	path := "/conversations/" + cid + "/voice"
	caller := client.NewBrowser().ActingAs(&a)
	peer := client.NewBrowser().ActingAs(&b)
	recorded := broadcasttest.New(client)
	const candidate = "candidate:1 1 UDP 2122260223 192.0.2.10 34567 typ host"
	for _, invalid := range []any{
		nil,
		map[string]any{"sdpMid": "0"},
		map[string]any{"candidate": candidate},
		map[string]any{"candidate": "invalid", "sdpMid": "0"},
		map[string]any{"candidate": candidate, "sdpMLineIndex": -1},
		map[string]any{"candidate": "candidate:" + strings.Repeat("x", 2048), "sdpMLineIndex": 0},
	} {
		caller.PostJSON(path, map[string]any{"kind": "candidate", "call_id": voiceCallID, "candidate": invalid}).AssertUnprocessable()
	}
	valid := map[string]any{"candidate": candidate, "sdpMLineIndex": 0, "sdpMid": "0", "usernameFragment": "abcd"}
	caller.PostJSON(path, map[string]any{"kind": "candidate", "call_id": voiceCallID, "candidate": valid, "sdp": voiceSDP}).AssertUnprocessable()
	caller.PostJSON(path, map[string]any{"kind": "end", "call_id": voiceCallID, "candidate": valid}).AssertUnprocessable()
	input := map[string]any{"kind": "candidate", "call_id": voiceCallID, "candidate": valid}
	client.NewBrowser().ActingAs(&c).PostJSON(path, input).AssertNotFound()
	recorded.AssertNotBroadcasted[events.VoiceSignal]()
	caller.PostJSON(path, input).AssertNoContent()
	recorded.AssertBroadcasted(func(_ events.VoiceSignal, signal broadcasttest.Broadcast) bool {
		payload := signal.Payload()
		got, ok := payload["candidate"].(map[string]any)
		return ok && len(got) == 4 && got["candidate"] == candidate && got["sdpMid"] == "0" &&
			got["sdpMLineIndex"] == 0.0 && got["usernameFragment"] == "abcd" && payload["sdp"] == "" &&
			payload["kind"] == "candidate" && payload["call_id"] == voiceCallID && payload["conversation_id"] == cid &&
			payload["sender_id"] == a.AuthIdentifier() && signal.Name == "voice.signal" && !signal.Queued &&
			signal.Connection == "reverb" && len(signal.Channels) == 1 && signal.Channels[0] == broadcast.Private("users."+b.AuthIdentifier())
	})
	peer.Post("/blocks/"+a.AuthIdentifier(), nil).AssertSuccessful()
	caller.PostJSON(path, input).AssertForbidden()
	recorded.AssertBroadcastedTimes[events.VoiceSignal](1)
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
	access := path + "/access"
	client.GetJSON(access).AssertUnauthorized()
	caller.GetJSON(access).AssertNoContent().AssertHeader("Cache-Control", "no-store")
	peer.GetJSON(access).AssertNoContent()
	client.NewBrowser().ActingAs(&c).GetJSON(access).AssertNotFound()
	caller.GetJSON("/conversations/" + group.Prop[string]("conversation.id") + "/voice/access").AssertNotFound()
	client.PostJSON(path, data).AssertUnauthorized()
	caller.WithHeader("Sec-Fetch-Site", "cross-site").PostJSON(path, data).AssertForbidden()
	client.NewBrowser().ActingAs(&c).PostJSON(path, data).AssertNotFound()
	caller.PostJSON("/conversations/"+group.Prop[string]("conversation.id")+"/voice", data).AssertNotFound()
	peer.Post("/blocks/"+a.AuthIdentifier(), nil).AssertSuccessful()
	caller.GetJSON(access).AssertForbidden()
	peer.GetJSON(access).AssertForbidden()
	caller.PostJSON(path, data).AssertForbidden()
	peer.PostJSON(path, data).AssertForbidden()
	peer.Delete("/blocks/" + a.AuthIdentifier()).AssertSuccessful()
	caller.GetJSON(access).AssertForbidden()
	caller.PostJSON(path, data).AssertForbidden()
	recorded.AssertNotBroadcasted[events.VoiceSignal]()
}

func TestVoiceSignalValidationAndThrottling(t *testing.T) {
	client := tests.New(t).Freeze()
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
