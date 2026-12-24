package community

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/handlers/voice"
	"app/models"
	"app/services"
)

type VoiceRoom struct{}

type roomRequest struct {
	SessionID     string `json:"session_id"`
	TargetSession string `json:"target_session"`
	Kind          string `json:"kind"`
	SDP           string `json:"sdp"`
}

func (f *roomRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SessionID, rule.Required, rule.UUID),
		rule.Field(&f.TargetSession, rule.UUID),
		rule.Field(&f.Kind, rule.In("offer", "answer")),
	)
}

type participant struct {
	ID        int64  `json:"id,string"`
	Name      string `json:"name"`
	Username  string `json:"username"`
	SessionID string `json:"session_id"`
}

const roomLease = 30 * time.Second

func (VoiceRoom) Store(r *web.Request) *web.Response {
	if !r.IsJSON() || !r.ExpectsJSON() {
		return web.Abort(415)
	}
	ch, err := r.PathInt("channel")
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[roomRequest]()
	if err != nil {
		return web.Fail(err)
	}
	action := r.PathValue("action")
	switch action {
	case "join", "pulse", "leave":
		if f.TargetSession != "" || f.Kind != "" || f.SDP != "" {
			return web.Abort(422)
		}
	case "signal":
		f.SDP += "\r\n"
		if f.TargetSession == "" || f.TargetSession == f.SessionID || f.Kind == "" || !voice.AudioSDP(f.SDP) {
			return web.Abort(422)
		}
	default:
		return web.Abort(404)
	}
	if action != "leave" && services.From(r).Media != nil {
		return web.Abort(409)
	}

	uid := models.CurrentUser(r).ID
	var participants []participant
	err = db.TransactionWithAttempts(r, 5, func(ctx context.Context) error {
		// Serialize capacity checks even for the first join into an empty room.
		channel := db.Table("channels").WhereEq("id", ch).WhereEq("type", "text")
		if action == "join" {
			channel = channel.LockForUpdate()
		}
		cid, err := channel.Value[int64](ctx, "community_id")
		if err != nil {
			return err
		}
		member, err := db.Table("community_members").WhereEq("community_id", cid).WhereEq("user_id", uid).
			SharedLock().Value[int64](ctx, "id")
		if err != nil {
			return err
		}
		now := date.Now(ctx).UTC()
		switch action {
		case "join":
			if err := joinRoom(ctx, ch, member, f.SessionID, now); err != nil {
				return err
			}
		case "pulse":
			_, err := db.SelectOne[int64](ctx, `update voice_sessions set expires_at=?
				where channel_id=? and member_id=? and session_id=? and expires_at>? returning member_id`,
				now.Add(roomLease), ch, member, f.SessionID, now)
			if err != nil {
				return err
			}
		case "leave":
			_, err := db.Exec(ctx, "delete from voice_sessions where channel_id=? and member_id=? and session_id=?", ch, member, f.SessionID)
			return err
		case "signal":
			return signalPeer(ctx, ch, member, uid, f, now)
		}
		participants, err = db.Select[participant](ctx, `select u.id,u.name,u.username,s.session_id
			from voice_sessions s join community_members m on m.id=s.member_id join users u on u.id=m.user_id
			where s.channel_id=? and s.expires_at>? order by u.id`, ch, now)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	if action == "leave" || action == "signal" {
		return web.NoContent()
	}
	return web.JSON(map[string][]participant{"participants": participants})
}

func joinRoom(ctx context.Context, ch, member int64, session string, now time.Time) error {
	if _, err := db.Exec(ctx, "delete from voice_sessions where channel_id=? and expires_at<=?", ch, now); err != nil {
		return err
	}
	count, err := db.Table("voice_sessions").WhereEq("channel_id", ch).Count(ctx)
	if err != nil {
		return err
	}
	if count >= models.ChannelVoiceCapacity {
		return web.Abort(409).Cause()
	}
	_, err = db.Exec(ctx, "insert into voice_sessions(channel_id,member_id,session_id,expires_at) values(?,?,?,?)", ch, member, session, now.Add(roomLease))
	if db.IsUniqueViolation(err) {
		return web.Abort(409).Cause()
	}
	return err
}

func signalPeer(ctx context.Context, ch, member, uid int64, f roomRequest, now time.Time) error {
	peer, err := db.SelectOne[int64](ctx, `select m.user_id from voice_sessions sender
		join voice_sessions target on sender.channel_id=target.channel_id
		join community_members m on m.id=target.member_id
		where sender.channel_id=? and sender.member_id=? and sender.session_id=? and sender.expires_at>?
		and target.session_id=? and target.expires_at>?`, ch, member, f.SessionID, now, f.TargetSession, now)
	if err != nil {
		return err
	}
	return event.Dispatch(ctx, events.RoomSignal{
		RecipientID: peer, SenderID: uid, ChannelID: ch,
		SessionID: f.SessionID, TargetSession: f.TargetSession, Kind: f.Kind, SDP: f.SDP,
	})
}
