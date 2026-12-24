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
	"app/handlers/voice"
	"app/models"
)

type VoiceSignals struct{}
type VoiceAccess struct{}

type voiceSignal struct {
	CallID    string               `json:"call_id"`
	Kind      string               `json:"kind"`
	SDP       string               `json:"sdp"`
	Candidate *events.ICECandidate `json:"candidate"`
}

func (f *voiceSignal) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CallID, rule.Required, rule.UUID),
		rule.Field(&f.Kind, rule.Required, rule.In("invite", "accept", "offer", "answer", "candidate", "end")),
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
		if !voice.AudioSDP(f.SDP) {
			return web.Invalid("sdp", "Deskripsi sesi audio tidak valid.")
		}
	} else if f.SDP != "" {
		return web.Invalid("sdp", "Sinyal ini tidak memerlukan deskripsi sesi.")
	}
	if f.Kind == "candidate" {
		if !validCandidate(f.Candidate) {
			return web.Invalid("candidate", "Kandidat jaringan tidak valid.")
		}
	} else if f.Candidate != nil {
		return web.Invalid("candidate", "Sinyal ini tidak memerlukan kandidat jaringan.")
	}

	user := models.CurrentUser(r)
	uid := user.ID
	if f.Kind == "invite" {
		if _, err := rate.Attempt(r, fmt.Sprintf("voice-invites:%d", uid), rate.PerMinute(5)); err != nil {
			return web.Fail(err)
		}
	}

	err = db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		peer, err := authorizeVoicePeer(ctx, cid, uid)
		if err != nil {
			return err
		}
		signal := events.VoiceSignal{
			RecipientID: peer, SenderID: uid, ConversationID: cid,
			CallID: f.CallID, Kind: f.Kind, SDP: f.SDP, Candidate: f.Candidate,
		}
		if err := updateVoiceInvite(ctx, &signal, user); err != nil {
			return err
		}
		return event.Dispatch(ctx, signal)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func (VoiceAccess) Show(r *web.Request) *web.Response {
	cid, err := conversationID(r)
	if err != nil {
		return web.Fail(err).WithHeader("Cache-Control", "no-store")
	}
	uid := models.CurrentUser(r).ID
	if err := db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		_, err := authorizeVoicePeer(ctx, cid, uid)
		return err
	}); err != nil {
		return web.Fail(err).WithHeader("Cache-Control", "no-store")
	}
	return web.NoContent().WithHeader("Cache-Control", "no-store")
}

func authorizeVoicePeer(ctx context.Context, cid, uid int64) (int64, error) {
	peer, err := db.SelectOne[int64](ctx, `select peer.user_id from conversations c
		join conversation_members caller on caller.conversation_id=c.id and caller.user_id=?
		join conversation_members peer on peer.conversation_id=c.id and peer.user_id<>caller.user_id
		where c.id=? and c.direct_key is not null`, uid, cid)
	if err != nil {
		return 0, err
	}
	ids := []int64{uid, peer}
	if err := models.LockParticipants(ctx, ids); err != nil {
		return 0, err
	}
	return peer, auth.Authorize(ctx, models.StartConversation(ids))
}

func validCandidate(candidate *events.ICECandidate) bool {
	if candidate == nil || candidate.Candidate == nil || (candidate.SDPMid == nil && candidate.SDPMLineIndex == nil) {
		return false
	}
	value := *candidate.Candidate
	return (value == "" || strings.HasPrefix(value, "candidate:")) && shortICEText(candidate.Candidate, 2048) &&
		shortICEText(candidate.SDPMid, 64) && shortICEText(candidate.UsernameFragment, 256)
}

func shortICEText(value *string, limit int) bool {
	return value == nil || (len(*value) <= limit && strings.IndexFunc(*value, func(r rune) bool {
		return r < ' ' || r > '~'
	}) < 0)
}
