package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const mediaKey = "test-livekit-key"
const mediaSecret = "test-livekit-secret-at-least-32-bytes"

type mediaAccess struct {
	URL   string `json:"url"`
	Token string `json:"token"`
	Room  string `json:"room"`
}

func TestMediaDisabledWithoutLiveKit(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LIVEKIT_URL": ""}))
	user := client.Create(factories.User)
	owner := client.ActingAs(&user)
	workspace := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace").
		AssertProp("media_enabled", false)
	path := "/channels/" + workspace.Prop[string]("channel.id") + "/media"
	owner.PostJSON(path, map[string]string{}).AssertStatus(503)
}

func TestChannelMediaRequiresCurrentMembershipAndIssuesScopedGrants(t *testing.T) {
	client, sfu := mediaClient(t)
	a := client.Create(factories.User)
	b := client.Create(factories.User)
	owner := client.NewBrowser().ActingAs(&a)
	member := client.NewBrowser().ActingAs(&b)
	workspace := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace").
		AssertProp("media_enabled", true).
		AssertDontSee(mediaSecret)
	community := "/communities/" + workspace.Prop[string]("community.id")
	channel := "/channels/" + workspace.Prop[string]("channel.id")
	path := channel + "/media"
	input := map[string]string{}

	client.NewBrowser().PostJSON(path, input).AssertUnauthorized()
	owner.WithHeader("Sec-Fetch-Site", "cross-site").PostJSON(path, input).AssertForbidden()
	owner.Post(path, nil).AssertStatus(415)
	owner.PostJSON(path, map[string]string{"call_id": "invalid"}).AssertUnprocessable().AssertInvalid("call_id")
	owner.PostJSON(path, map[string]string{"call_id": voiceCallID}).AssertUnprocessable()
	owner.PostJSON(path, map[string]string{"call_id": strings.Repeat("a", 1024)}).AssertStatus(413)
	member.PostJSON(path, input).AssertNotFound()

	invite := owner.PostJSON(community+"/invites", nil).AssertOK().JSON[map[string]string]()["token"]
	member.Post("/join", url.Values{"token": {invite}}).AssertSuccessful()
	aRoom := assertMediaGrant(t, owner, owner.PostJSON(path, input), a, sfu.url)
	bRoom := assertMediaGrant(t, member, member.PostJSON(path, input), b, sfu.url)
	if aRoom == "" || bRoom != aRoom {
		t.Fatal("channel members must receive access to the same non-empty room")
	}
	sfu.assertCapacity(t, aRoom, 4)
	owner.PostJSON(channel+"/voice/join", roomSession(0)).AssertStatus(409)
	second := owner.Post(community+"/channels", url.Values{"name": {"other"}}).AssertInertia("Workspace")
	secondPath := "/channels/" + second.Prop[string]("channel.id") + "/media"
	secondRoom := assertMediaGrant(t, owner, owner.PostJSON(secondPath, input), a, sfu.url)
	if secondRoom == aRoom {
		t.Fatal("different channels must receive different media rooms")
	}

	owner.Delete(community + "/members/" + b.AuthIdentifier()).AssertSuccessful()
	member.PostJSON(path, input).AssertNotFound()
	sfu.assertCapacity(t, aRoom, 0)
	sfu.assertCapacity(t, secondRoom, 0)
	if currentRoom := assertMediaGrant(t, owner, owner.PostJSON(path, input), a, sfu.url); currentRoom == aRoom {
		t.Error("expected membership removal to rotate the channel media room")
	}
}

func TestGroupMediaRequiresMembershipAndHonorsBlocks(t *testing.T) {
	client, sfu := mediaClient(t)
	a, b, c, d := client.Create(factories.User), client.Create(factories.User), client.Create(factories.User), client.Create(factories.User)
	direct := voiceDM(client, a, b)
	voiceDM(client, a, c)
	owner := client.NewBrowser().ActingAs(&a)
	member := client.NewBrowser().ActingAs(&b)
	group := owner.Post("/conversations", url.Values{
		"name": {"Teman"}, "members[]": {b.AuthIdentifier(), c.AuthIdentifier()},
	}).AssertInertia("Social")
	path := "/conversations/" + group.Prop[string]("conversation.id") + "/media"
	input := map[string]string{}

	client.NewBrowser().ActingAs(&d).PostJSON(path, input).AssertNotFound()
	owner.PostJSON(path, map[string]string{"call_id": voiceCallID}).AssertUnprocessable()
	owner.PostJSON("/conversations/"+direct+"/media", input).AssertForbidden()
	aRoom := assertMediaGrant(t, owner, owner.PostJSON(path, input), a, sfu.url)
	if bRoom := assertMediaGrant(t, member, member.PostJSON(path, input), b, sfu.url); aRoom == "" || bRoom != aRoom {
		t.Fatal("group members must receive access to the same non-empty room")
	}
	sfu.assertCapacity(t, aRoom, 10)

	member.Post("/blocks/"+a.AuthIdentifier(), nil).AssertSuccessful()
	sfu.assertCapacity(t, aRoom, 0)
	owner.PostJSON(path, input).AssertForbidden()
	member.PostJSON(path, input).AssertForbidden()
	client.NewBrowser().ActingAs(&c).PostJSON(path, input).AssertForbidden()
	member.Delete("/blocks/" + a.AuthIdentifier()).AssertSuccessful()
	if currentRoom := assertMediaGrant(t, owner, owner.PostJSON(path, input), a, sfu.url); currentRoom == aRoom {
		t.Error("expected blocking to rotate the group media room")
	}
}

func TestMediaProviderFailuresDoNotIssueGrantsOrConfirmRevocation(t *testing.T) {
	client, sfu := mediaClient(t)
	a, b := client.Create(factories.User), client.Create(factories.User)
	owner := client.NewBrowser().ActingAs(&a)
	member := client.NewBrowser().ActingAs(&b)
	workspace := owner.Post("/communities", url.Values{"name": {"Studio"}}).AssertInertia("Workspace")
	community := "/communities/" + workspace.Prop[string]("community.id")
	channel := "/channels/" + workspace.Prop[string]("channel.id")
	path := channel + "/media"
	invite := owner.PostJSON(community+"/invites", nil).AssertOK().JSON[map[string]string]()["token"]
	member.Post("/join", url.Values{"token": {invite}}).AssertSuccessful()

	sfu.failMethod("CreateRoom")
	owner.PostJSON(path, map[string]string{}).AssertStatus(503).AssertDontSee(mediaSecret).AssertDontSee(`"token":`)
	sfu.failMethod("")
	room := assertMediaGrant(t, member, member.PostJSON(path, map[string]string{}), b, sfu.url)

	sfu.failMethod("DeleteRoom")
	membership := community + "/members/" + b.AuthIdentifier()
	owner.Delete(membership).AssertStatus(503)
	member.Get(channel).AssertOK()
	sfu.assertCapacity(t, room, 4)

	sfu.failMethod("")
	owner.Delete(membership).AssertSuccessful()
	member.Get(channel).AssertNotFound()
	sfu.assertCapacity(t, room, 0)
}

type testSFU struct {
	url     string
	mu      sync.Mutex
	rooms   map[string]int
	failing string
}

func mediaClient(t *testing.T) (*laraveltest.Client, *testSFU) {
	t.Helper()
	sfu := &testSFU{rooms: make(map[string]int)}
	server := httptest.NewServer(http.HandlerFunc(sfu.serve))
	t.Cleanup(server.Close)
	sfu.url = strings.Replace(server.URL, "http://", "ws://", 1)
	return tests.New(t, laraveltest.Env(map[string]string{
		"LIVEKIT_URL":        sfu.url,
		"LIVEKIT_API_KEY":    mediaKey,
		"LIVEKIT_API_SECRET": mediaSecret,
	})), sfu
}

func (s *testSFU) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var input struct {
		Name            string   `json:"name"`
		Names           []string `json:"names"`
		Room            string   `json:"room"`
		MaxParticipants int      `json:"max_participants"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	method, valid := strings.CutPrefix(r.URL.Path, "/twirp/livekit.RoomService/")
	if !valid || method == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if method == s.failing {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	switch method {
	case "CreateRoom":
		if s.rooms[input.Name] == 0 {
			s.rooms[input.Name] = input.MaxParticipants
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"name": input.Name, "maxParticipants": s.rooms[input.Name]})
	case "DeleteRoom":
		delete(s.rooms, input.Room)
		_, _ = w.Write([]byte(`{}`))
	case "ListRooms":
		rooms := make([]map[string]any, 0, len(input.Names))
		for _, name := range input.Names {
			if capacity, ok := s.rooms[name]; ok {
				rooms = append(rooms, map[string]any{"name": name, "maxParticipants": capacity})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"rooms": rooms})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (s *testSFU) failMethod(method string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failing = method
}

func (s *testSFU) assertCapacity(t *testing.T, room string, want int) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if got := s.rooms[room]; got != want {
		t.Errorf("SFU room %q has capacity %d, want %d", room, got, want)
	}
}

func assertMediaGrant(t *testing.T, client *laraveltest.Client, response *webtest.Response, user models.User, serverURL string) string {
	t.Helper()
	access := response.AssertOK().AssertHeader("Cache-Control", "no-store").AssertDontSee(mediaSecret).JSON[mediaAccess]()
	if access.URL != serverURL || access.Token == "" {
		t.Fatal("response must provide the configured media URL and a token")
	}
	claims := jwt.MapClaims{}
	now := date.Now(client.Context())
	_, err := jwt.ParseWithClaims(access.Token, claims, func(*jwt.Token) (any, error) {
		return []byte(mediaSecret), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(mediaKey), jwt.WithSubject(user.AuthIdentifier()),
		jwt.WithExpirationRequired(), jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil {
		t.Fatalf("invalid media grant: %v", err)
	}
	expires, err := claims.GetExpirationTime()
	if err != nil || expires == nil || expires.Sub(now) > time.Minute {
		t.Error("expected the media grant to expire within one minute")
	}
	if claims["name"] != user.Name || claims["email"] != nil {
		t.Error("media grant must use the display name and omit account email")
	}
	video, _ := claims["video"].(map[string]any)
	if video["room"] != access.Room || video["roomJoin"] != true || video["canPublish"] != true ||
		video["canSubscribe"] != true || video["canPublishData"] != false || video["roomAdmin"] == true || video["roomCreate"] == true {
		t.Error("expected a room-scoped media-only grant")
	}
	return access.Room
}
