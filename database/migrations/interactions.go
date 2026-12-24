package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addInteractions(ctx context.Context) error {
	if err := schema.Create(ctx, "message_replies", func(t *schema.Blueprint) {
		t.ForeignID("message_id").References("messages").CascadeOnDelete()
		t.ForeignID("parent_id").References("messages").CascadeOnDelete()
		t.Primary("message_id")
		t.Index("parent_id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "message_pins", func(t *schema.Blueprint) {
		t.ForeignID("message_id").References("messages").CascadeOnDelete()
		t.ForeignID("channel_id").References("channels").CascadeOnDelete()
		t.Timestamp("created_at").UseCurrent()
		t.Primary("message_id")
		t.Index("channel_id", "created_at")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "message_reactions", func(t *schema.Blueprint) {
		t.ForeignID("message_id").References("messages").CascadeOnDelete()
		t.ForeignID("user_id").References("users").CascadeOnDelete()
		t.String("emoji").Length(12)
		t.Primary("message_id", "emoji", "user_id")
		t.Index("user_id")
	})
}
