package social

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type VoiceSignals struct{}

type voiceSignal struct {
	CallID string `json:"call_id"`
	Kind   string `json:"kind"`
	SDP    string `json:"sdp"`
}

func (f *voiceSignal) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CallID, rule.Required, rule.UUID),
		rule.Field(&f.Kind, rule.Required, rule.In("invite", "accept", "offer", "answer", "end")),
	)
}

func (VoiceSignals) Store(r *web.Request) *web.Response {
	if !r.IsJSON() || !r.ExpectsJSON() {
		return web.Abort(415)
	}
	cid, err := conversationID(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[voiceSignal]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Kind == "offer" || f.Kind == "answer" {
		// Laravel trims the final CRLF required by WebRTC.
		f.SDP += "\r\n"
		if !audioSDP(f.SDP) {
			return web.Invalid("sdp", "Deskripsi sesi audio tidak valid.")
		}
	} else if f.SDP != "" {
		return web.Invalid("sdp", "Sinyal ini tidak memerlukan deskripsi sesi.")
	}

	uid := models.CurrentUser(r).ID
	if f.Kind == "invite" {
		if _, err := rate.Attempt(r, fmt.Sprintf("voice-invites:%d", uid), rate.PerMinute(5)); err != nil {
			return web.Fail(err)
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		peer, err := db.SelectOne[int64](ctx, `select cm.user_id from conversation_members cm
			join conversations c on c.id=cm.conversation_id
			where cm.conversation_id=? and c.direct_key is not null and cm.user_id<>?`, cid, uid)
		if err != nil {
			return err
		}
		ids := []int64{uid, peer}
		if err := models.LockParticipants(ctx, ids); err != nil {
			return err
		}
		if err := auth.Authorize(ctx, models.StartConversation(ids)); err != nil {
			return err
		}
		return event.Dispatch(ctx, events.VoiceSignal{
			RecipientID: peer, SenderID: uid, ConversationID: cid,
			CallID: f.CallID, Kind: f.Kind, SDP: f.SDP,
		})
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func audioSDP(s string) bool {
	if len(s) > 8192 || !strings.HasPrefix(s, "v=0\r\n") {
		return false
	}
	audio := false
	for line := range strings.SplitSeq(s, "\r\n") {
		if strings.ContainsAny(line, "\x00\r\n") {
			return false
		}
		if strings.HasPrefix(line, "m=") {
			if audio || !strings.HasPrefix(line, "m=audio ") {
				return false
			}
			audio = true
		}
	}
	return audio
}
