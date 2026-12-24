package services

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.laravel.com/config"
	"go.laravel.com/date"
)

type LiveKit struct {
	url    string
	api    string
	key    string
	secret []byte
}

type MediaAccess struct {
	Token string `json:"token"`
	URL   string `json:"url"`
	Room  string `json:"room"`
}

const liveKitTimeout = 4 * time.Second

var liveKitHTTP = &http.Client{
	Timeout: liveKitTimeout,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

var errLiveKitRoomMissing = errors.New("livekit room does not exist")

func ChannelMediaRoom(id, epoch int64) string { return fmt.Sprintf("channel-%d-%d", id, epoch) }
func GroupMediaRoom(id, epoch int64) string   { return fmt.Sprintf("group-%d-%d", id, epoch) }

func newLiveKit(env *config.Env) *LiveKit {
	raw := strings.TrimSpace(env.String("LIVEKIT_URL"))
	key := strings.TrimSpace(env.String("LIVEKIT_API_KEY"))
	secret := env.String("LIVEKIT_API_SECRET")
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || key == "" || len(strings.TrimSpace(secret)) < 32 {
		return nil
	}
	local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
	if u.Scheme != "wss" && !(local && u.Scheme == "ws") {
		return nil
	}
	if u.Scheme == "wss" {
		u.Scheme = "https"
	} else {
		u.Scheme = "http"
	}
	return &LiveKit{url: raw, api: strings.TrimRight(u.String(), "/"), key: key, secret: []byte(secret)}
}

func (l *LiveKit) Join(ctx context.Context, room, identity, name string, capacity int) (MediaAccess, error) {
	var created struct {
		Name            string `json:"name"`
		MaxParticipants int    `json:"maxParticipants,case:ignore"`
	}
	if err := l.roomRequest(ctx, "CreateRoom", "roomCreate", map[string]any{
		"name": room, "max_participants": capacity, "empty_timeout": 60, "departure_timeout": 20,
	}, &created); err != nil {
		return MediaAccess{}, err
	}
	if created.Name != room || created.MaxParticipants != capacity {
		return MediaAccess{}, errors.New("livekit returned unexpected room settings")
	}
	token, err := l.sign(ctx, jwt.MapClaims{
		"sub": identity, "name": name,
		"video": map[string]any{
			"room": room, "roomJoin": true, "canSubscribe": true, "canPublish": true,
			"canPublishData":    false,
			"canPublishSources": []string{"microphone", "camera", "screen_share", "screen_share_audio"},
		},
	})
	if err != nil {
		return MediaAccess{}, err
	}
	return MediaAccess{Token: token, URL: l.url, Room: room}, nil
}

func (l *LiveKit) CloseRooms(ctx context.Context, names []string) error {
	if len(names) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, liveKitTimeout)
	defer cancel()
	if len(names) > 1 {
		var listed struct {
			Rooms []struct {
				Name string `json:"name"`
			} `json:"rooms"`
		}
		if err := l.roomRequest(ctx, "ListRooms", "roomList", map[string][]string{"names": names}, &listed); err != nil {
			return err
		}
		active := make([]string, 0, len(listed.Rooms))
		for _, room := range listed.Rooms {
			if slices.Contains(names, room.Name) {
				active = append(active, room.Name)
			}
		}
		names = active
	}
	for _, name := range names {
		err := l.roomRequest(ctx, "DeleteRoom", "roomCreate", map[string]string{"room": name}, nil)
		if err != nil && !errors.Is(err, errLiveKitRoomMissing) {
			return err
		}
	}
	return nil
}

func (l *LiveKit) roomRequest(ctx context.Context, method, grant string, input, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("encode livekit %s request: %w", method, err)
	}
	token, err := l.sign(ctx, jwt.MapClaims{"video": map[string]bool{grant: true}})
	if err != nil {
		return fmt.Errorf("sign livekit %s request: %w", method, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, l.api+"/twirp/livekit.RoomService/"+method, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build livekit %s request: %w", method, err)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	response, err := liveKitHTTP.Do(request)
	if err != nil {
		return fmt.Errorf("call livekit %s: %w", method, err)
	}
	defer response.Body.Close()
	limited := io.LimitReader(response.Body, 1<<20)
	if response.StatusCode != http.StatusOK {
		if response.StatusCode == http.StatusNotFound {
			var problem struct {
				Code string `json:"code"`
			}
			if json.UnmarshalRead(limited, &problem) == nil && problem.Code == "not_found" {
				return errLiveKitRoomMissing
			}
		}
		return fmt.Errorf("livekit %s returned HTTP %d", method, response.StatusCode)
	}
	if output == nil {
		output = &struct{}{}
	}
	if err := json.UnmarshalRead(limited, output); err != nil {
		return fmt.Errorf("decode livekit %s response: %w", method, err)
	}
	return nil
}

func (l *LiveKit) sign(ctx context.Context, claims jwt.MapClaims) (string, error) {
	now := date.Now(ctx)
	claims["iss"] = l.key
	claims["iat"] = now.Unix()
	claims["nbf"] = now.Add(-5 * time.Second).Unix()
	claims["exp"] = now.Add(time.Minute).Unix()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(l.secret)
}
