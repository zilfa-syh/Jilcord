package social

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type VoiceInvites struct{}

const voiceInviteLifetime = 30 * time.Second

type incomingVoiceInvite struct {
	ConversationID int64              `json:"conversation_id,string"`
	SenderID       int64              `json:"sender_id,string"`
	CallID         string             `json:"call_id"`
	Kind           string             `json:"kind"`
	Sender         events.VoiceCaller `json:"sender"`
	ExpiresAt      time.Time          `json:"expires_at"`
}

func (VoiceInvites) Index(r *web.Request) *web.Response {
	rows, err := db.Select[struct {
		ConversationID int64
		SenderID       int64
		CallID         string
		Name           string
		Username       string
		ExpiresAt      time.Time
	}](db.Writer(r), `select i.conversation_id,i.sender_id,i.call_id,i.expires_at,u.name,u.username
		from voice_invites i
		join users u on u.id=i.sender_id
		join conversations c on c.id=i.conversation_id and c.direct_key is not null
		join conversation_members sender on sender.conversation_id=c.id and sender.user_id=i.sender_id
		join conversation_members recipient on recipient.conversation_id=c.id and recipient.user_id=i.recipient_id
		where i.recipient_id=? and i.pending=true and i.expires_at>?
		and exists (select 1 from friendships f where f.accepted=true and
			((f.first_id=i.sender_id and f.second_id=i.recipient_id) or (f.first_id=i.recipient_id and f.second_id=i.sender_id)))
		and not exists (select 1 from user_blocks b where
			(b.user_id=i.sender_id and b.blocked_id=i.recipient_id) or (b.user_id=i.recipient_id and b.blocked_id=i.sender_id))
		order by i.expires_at desc, i.id desc limit 20`, models.CurrentUser(r).ID, date.Now(r).UTC())
	if err != nil {
		return web.Fail(err)
	}
	invites := make([]incomingVoiceInvite, 0, len(rows))
	for _, row := range rows {
		invites = append(invites, incomingVoiceInvite{
			ConversationID: row.ConversationID, SenderID: row.SenderID, CallID: row.CallID,
			Kind: "invite", ExpiresAt: row.ExpiresAt,
			Sender: events.VoiceCaller{ID: row.SenderID, Name: row.Name, Username: row.Username},
		})
	}
	return web.JSON(invites).WithHeader("Cache-Control", "no-store")
}

func updateVoiceInvite(ctx context.Context, signal *events.VoiceSignal, user *models.User) error {
	now := date.Now(ctx).UTC()
	switch signal.Kind {
	case "invite":
		if err := pruneVoiceInvites(ctx, now); err != nil {
			return err
		}
		saved, err := db.SelectOne[struct{ ExpiresAt time.Time }](ctx, `insert into voice_invites(conversation_id,call_id,sender_id,recipient_id,expires_at)
			values(?,?,?,?,?) on conflict(conversation_id,call_id) do update set expires_at=voice_invites.expires_at
			where voice_invites.pending=true and voice_invites.sender_id=? and voice_invites.expires_at>?
			returning expires_at`, signal.ConversationID, signal.CallID, signal.SenderID, signal.RecipientID,
			now.Add(voiceInviteLifetime), signal.SenderID, now)
		if db.IsNotFound(err) {
			return &web.Error{Status: 409}
		}
		if err != nil {
			return err
		}
		signal.ExpiresAt = &saved.ExpiresAt
		signal.Sender = &events.VoiceCaller{ID: user.ID, Name: user.Name, Username: user.Username}
	case "accept":
		_, err := db.SelectOne[int64](ctx, `update voice_invites set pending=false
			where conversation_id=? and call_id=? and sender_id=? and recipient_id=? and pending=true and expires_at>?
			returning id`, signal.ConversationID, signal.CallID, signal.RecipientID, signal.SenderID, now)
		if db.IsNotFound(err) {
			return &web.Error{Status: 409}
		}
		return err
	case "end":
		if err := pruneVoiceInvites(ctx, now); err != nil {
			return err
		}
		// Keep a short-lived closed row so a delayed invite cannot ring after a hang-up.
		_, err := db.Exec(ctx, `insert into voice_invites(conversation_id,call_id,sender_id,recipient_id,expires_at,pending)
			values(?,?,?,?,?,false) on conflict(conversation_id,call_id) do update set pending=false`,
			signal.ConversationID, signal.CallID, signal.SenderID, signal.RecipientID, now.Add(voiceInviteLifetime))
		return err
	}
	return nil
}

func pruneVoiceInvites(ctx context.Context, now time.Time) error {
	_, err := db.Exec(ctx, `delete from voice_invites where id in (
		select id from voice_invites where expires_at<=? order by expires_at,id limit 100
	)`, now)
	return err
}

func dismissVoiceInvites(ctx context.Context, uid, other int64) error {
	_, err := db.Exec(ctx, `update voice_invites set pending=false where pending=true and
		((sender_id=? and recipient_id=?) or (sender_id=? and recipient_id=?))`, uid, other, other, uid)
	return err
}
