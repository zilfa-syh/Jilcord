package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVoiceInvites(ctx context.Context) error {
	return schema.Create(ctx, "voice_invites", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("conversation_id").References("conversations").CascadeOnDelete()
		t.ForeignID("sender_id").References("users").CascadeOnDelete()
		t.ForeignID("recipient_id").References("users").CascadeOnDelete()
		t.String("call_id").Length(36)
		t.Boolean("pending").Default(true)
		t.Timestamp("expires_at")
		t.Unique("conversation_id", "call_id")
		t.Index("recipient_id", "pending", "expires_at", "id")
		t.Index("expires_at", "id")
	})
}
