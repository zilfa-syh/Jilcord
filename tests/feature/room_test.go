package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"

	"app/database/factories"
	"app/events"
	"app/tests"
)

func roomSession(index int) map[string]string {
	return map[string]string{"session_id": fmt.Sprintf("41563653-bfcd-4426-9e78-%012d", index)}
}

func TestRoomCapacityAndLease(t *testing.T) {
	client := tests.New(t)
	a := client.Create(factories.User)
	owner := client.NewBrowser().ActingAs(&a)
	page := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	room := "/channels/" + page.Prop[string]("channel.id") + "/voice/"
	community := page.Prop[string]("community.id")

	client.PostJSON(room+"join", roomSession(0)).AssertUnauthorized()
	owner.WithHeader("Sec-Fetch-Site", "cross-site").PostJSON(room+"join", roomSession(0)).AssertForbidden()
	owner.PostJSON(room+"join", map[string]string{"session_id": "bad"}).AssertUnprocessable()
	owner.PostJSON(room+"join", roomSession(0)).AssertOK().AssertJSONCount("participants", 1).
		AssertJSONPath("participants.0.id", a.AuthIdentifier()).AssertJSONPath("participants.0.name", a.Name).
		AssertJSONPath("participants.0.username", a.Username).AssertJSONPath("participants.0.session_id", roomSession(0)["session_id"]).
		AssertDontSee(a.Email)
	owner.PostJSON(room+"join", roomSession(0)).AssertStatus(409)
	owner.PostJSON(room+"join", roomSession(9)).AssertStatus(409)
	for i := 1; i <= 4; i++ {
		user := client.Create(factories.User)
		if _, err := db.Exec(client.Context(), "insert into community_members(community_id,user_id) values(?,?)", community, user.ID); err != nil {
			t.Fatal(err)
		}
		member := client.NewBrowser().ActingAs(&user)
		if i == 4 {
			member.PostJSON(room+"join", roomSession(i)).AssertStatus(409)
			continue
		}
		member.PostJSON(room+"join", roomSession(i)).AssertOK().AssertJSONCount("participants", i+1).
			AssertJSONPath(fmt.Sprintf("participants.%d.id", i), user.AuthIdentifier())
	}
	owner.PostJSON(room+"pulse", roomSession(1)).AssertNotFound()
	owner.PostJSON(room+"leave", roomSession(1)).AssertNoContent()
	owner.Travel(20 * time.Second)
	owner.PostJSON(room+"pulse", roomSession(0)).AssertOK().AssertJSONCount("participants", 4)
	owner.Travel(15 * time.Second)
	owner.PostJSON(room+"pulse", roomSession(0)).AssertOK().AssertJSONCount("participants", 1)
	owner.Travel(31 * time.Second)
	owner.PostJSON(room+"pulse", roomSession(0)).AssertNotFound()
	owner.PostJSON(room+"join", roomSession(5)).AssertOK().AssertJSONCount("participants", 1)
	client.AssertDatabaseCount("voice_sessions", 1)
	owner.PostJSON(room+"leave", roomSession(0)).AssertNoContent()
	owner.PostJSON(room+"pulse", roomSession(5)).AssertOK()
	owner.PostJSON(room+"leave", roomSession(5)).AssertNoContent()
	owner.PostJSON(room+"leave", roomSession(5)).AssertNoContent()
	client.AssertDatabaseCount("voice_sessions", 0)
}

func TestRoomSignalsRequireActiveMembershipAndMatchingSessions(t *testing.T) {
	client := tests.New(t)
	a, b, c := client.Create(factories.User), client.Create(factories.User), client.Create(factories.User)
	owner := client.NewBrowser().ActingAs(&a)
	peer := client.NewBrowser().ActingAs(&b)
	other := client.NewBrowser().ActingAs(&c)
	page := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	group := "/communities/" + page.Prop[string]("community.id")
	ch := page.Prop[string]("channel.id")
	room := "/channels/" + ch + "/voice/"
	second := owner.Post(group+"/channels", url.Values{"name": {"other"}}).AssertInertia("Workspace")
	secondChannel := "/channels/" + second.Prop[string]("channel.id")
	token := owner.PostJSON(group+"/invites", nil).AssertOK().JSON[map[string]string]()["token"]
	peer.Post("/join", url.Values{"token": {token}}).AssertSuccessful()
	recorded := broadcasttest.New(client)

	data := roomSession(1)
	data["target_session"] = roomSession(2)["session_id"]
	data["kind"] = "offer"
	data["sdp"] = voiceSDP
	other.PostJSON(room+"join", roomSession(1)).AssertNotFound()
	owner.PostJSON(room+"join", roomSession(1)).AssertOK()
	peer.PostJSON(secondChannel+"/voice/join", roomSession(2)).AssertOK()
	owner.PostJSON(room+"signal", data).AssertNotFound()
	peer.PostJSON(room+"join", roomSession(1)).AssertStatus(409)
	peer.PostJSON(room+"join", roomSession(2)).AssertOK()
	peer.PostJSON(room+"signal", data).AssertNotFound()
	other.PostJSON(room+"signal", data).AssertNotFound()
	owner.PostJSON(room+"signal", roomSession(1)).AssertUnprocessable()
	data["kind"] = "invite"
	owner.PostJSON(room+"signal", data).AssertUnprocessable()
	data["kind"] = "offer"
	data["sdp"] = "invalid"
	owner.PostJSON(room+"signal", data).AssertUnprocessable()
	data["sdp"] = voiceSDP
	recorded.AssertNotBroadcasted[events.RoomSignal]()
	owner.PostJSON(room+"signal", data).AssertNoContent()
	recorded.AssertBroadcasted(func(_ events.RoomSignal, signal broadcasttest.Broadcast) bool {
		p := signal.Payload()
		return !signal.Queued && signal.Name == "room.signal" && signal.Connection == "reverb" && len(signal.Channels) == 1 &&
			signal.Channels[0] == broadcast.Private("users."+b.AuthIdentifier()) && len(p) == 6 &&
			p["sender_id"] == a.AuthIdentifier() && p["channel_id"] == ch && p["session_id"] == data["session_id"] &&
			p["target_session"] == data["target_session"] && p["kind"] == "offer" && p["sdp"] == voiceSDP
	})

	owner.Travel(20 * time.Second)
	owner.PostJSON(room+"pulse", roomSession(1)).AssertOK()
	owner.Travel(15 * time.Second)
	owner.PostJSON(room+"signal", data).AssertNotFound()
	peer.PostJSON(room+"join", roomSession(3)).AssertOK()
	owner.Delete(secondChannel).AssertSuccessful()
	client.AssertDatabaseCount("voice_sessions", 2)
	owner.Delete(group + "/members/" + b.AuthIdentifier()).AssertSuccessful()
	client.AssertDatabaseCount("voice_sessions", 1)
	data["target_session"] = roomSession(3)["session_id"]
	owner.PostJSON(room+"signal", data).AssertNotFound()
	peer.PostJSON(room+"pulse", roomSession(3)).AssertNotFound()
	peer.PostJSON(room+"join", roomSession(3)).AssertNotFound()
	recorded.AssertBroadcastedTimes[events.RoomSignal](1)
}
