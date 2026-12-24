package feature_test

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func TestVoiceICEIssuesExpiringAuthenticatedTURNCredentials(t *testing.T) {
	const secret = "test-turn-secret-at-least-32-bytes-long"
	client := tests.New(t, laraveltest.Env(map[string]string{
		"STUN_URLS":        "stun:ice.example.test:3478,https://unsupported.example.test",
		"TURN_URLS":        "turn:relay.example.test:3478?transport=udp,turns:relay.example.test:5349?transport=tcp,turn:user:password@invalid.example.test",
		"TURN_AUTH_SECRET": secret,
	})).FreezeSecond()
	user := client.Create(factories.User)
	client.GetJSON("/voice/ice").AssertUnauthorized()
	username := fmt.Sprintf("%d:%s", client.Now().Add(time.Hour).Unix(), user.AuthIdentifier())
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write([]byte(username))
	client.ActingAs(&user).GetJSON("/voice/ice").AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertDontSee(secret).AssertDontSee("password").AssertJSONCount("iceServers", 2).
		AssertJSONPath("iceServers.0.urls", []string{"stun:ice.example.test:3478"}).
		AssertJSONMissingPath("iceServers.0.credential").
		AssertJSONPath("iceServers.1.urls", []string{"turn:relay.example.test:3478?transport=udp", "turns:relay.example.test:5349?transport=tcp"}).
		AssertJSONPath("iceServers.1.username", username).
		AssertJSONPath("iceServers.1.credential", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
}

func TestVoiceICEOmitsTURNWithoutValidSecret(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"STUN_URLS":        "",
		"TURN_URLS":        "turn:relay.example.test:3478",
		"TURN_AUTH_SECRET": "short",
	}))
	user := client.Create(factories.User)
	client.ActingAs(&user).GetJSON("/voice/ice").AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("iceServers", []any{})
}
