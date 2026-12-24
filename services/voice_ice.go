package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
)

type VoiceICE struct {
	stun   []string
	turn   []string
	secret []byte
}

type ICEServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

func newVoiceICE(env *config.Env) VoiceICE {
	ice := VoiceICE{stun: iceURLs(env.List("STUN_URLS"), "stun")}
	secret := strings.TrimSpace(env.String("TURN_AUTH_SECRET"))
	if len(secret) >= 32 {
		ice.turn = iceURLs(env.List("TURN_URLS"), "turn")
		ice.secret = []byte(secret)
	}
	return ice
}

func (ice VoiceICE) Servers(ctx context.Context, identity string) []ICEServer {
	servers := make([]ICEServer, 0, 2)
	if len(ice.stun) != 0 {
		servers = append(servers, ICEServer{URLs: ice.stun})
	}
	if len(ice.turn) != 0 {
		username := strconv.FormatInt(date.Now(ctx).Add(time.Hour).Unix(), 10) + ":" + identity
		// Coturn REST authentication uses HMAC-SHA1 over the expiring username.
		mac := hmac.New(sha1.New, ice.secret)
		mac.Write([]byte(username))
		servers = append(servers, ICEServer{
			URLs: ice.turn, Username: username, Credential: base64.StdEncoding.EncodeToString(mac.Sum(nil)),
		})
	}
	return servers
}

func iceURLs(values []string, protocol string) []string {
	var urls []string
	for _, value := range values {
		address, err := url.Parse(value)
		if err == nil && (address.Scheme == protocol || address.Scheme == protocol+"s") &&
			address.Opaque != "" && address.Fragment == "" && !strings.ContainsAny(address.Opaque, "/@ \\%") {
			urls = append(urls, value)
		}
	}
	return urls
}
