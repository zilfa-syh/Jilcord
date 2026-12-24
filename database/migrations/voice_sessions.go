package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVoiceSessions(ctx context.Context) error {
	return schema.Create(ctx, "voice_sessions", func(t *schema.Blueprint) {
		t.ForeignID("channel_id").References("channels").CascadeOnDelete()
		t.ForeignID("member_id").References("community_members").CascadeOnDelete()
		t.String("session_id").Length(36)
		t.Timestamp("expires_at")
		t.Primary("channel_id", "member_id")
		t.Unique("channel_id", "session_id")
		t.Index("member_id")
	})
}
