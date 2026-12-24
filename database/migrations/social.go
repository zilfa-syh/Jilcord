package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSocialTables(ctx context.Context) error {
	if err := schema.Create(ctx, "friendships", func(t *schema.Blueprint) {
		t.ForeignID("first_id").References("users").CascadeOnDelete()
		t.ForeignID("second_id").References("users").CascadeOnDelete()
		t.ForeignID("requester_id").References("users").CascadeOnDelete()
		t.Boolean("accepted").Default(false)
		t.Primary("first_id", "second_id")
		t.Index("second_id", "first_id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "user_blocks", func(t *schema.Blueprint) {
		t.ForeignID("user_id").References("users").CascadeOnDelete()
		t.ForeignID("blocked_id").References("users").CascadeOnDelete()
		t.Primary("user_id", "blocked_id")
		t.Index("blocked_id", "user_id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "conversations", func(t *schema.Blueprint) {
		t.ID()
		t.String("direct_key").Length(40).Nullable().Unique()
		t.String("name").Length(64)
		t.Timestamp("created_at").UseCurrent()
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "conversation_members", func(t *schema.Blueprint) {
		t.ForeignID("conversation_id").References("conversations").CascadeOnDelete()
		t.ForeignID("user_id").References("users").CascadeOnDelete()
		t.BigInteger("last_read").Default(0)
		t.Primary("conversation_id", "user_id")
		t.Index("user_id", "conversation_id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "direct_messages", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("conversation_id").References("conversations").CascadeOnDelete()
		t.ForeignID("author_id").References("users")
		t.String("client_id").Length(36)
		t.Text("body")
		t.Timestamp("created_at").UseCurrent()
		t.Unique("conversation_id", "author_id", "client_id")
	}); err != nil {
		return err
	}
	// Snapshot the audience at send time so unblocking cannot expose previously withheld messages.
	if err := schema.Create(ctx, "message_deliveries", func(t *schema.Blueprint) {
		t.ForeignID("message_id").References("direct_messages").CascadeOnDelete()
		t.ForeignID("conversation_id").References("conversations").CascadeOnDelete()
		t.ForeignID("user_id").References("users").CascadeOnDelete()
		t.Primary("message_id", "user_id")
		t.Index("user_id", "conversation_id", "message_id")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "social_notifications", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").References("users").CascadeOnDelete()
		t.ForeignID("actor_id").References("users").CascadeOnDelete()
		t.ForeignID("conversation_id").Nullable().References("conversations").CascadeOnDelete()
		t.ForeignID("message_id").Nullable().References("direct_messages").CascadeOnDelete()
		t.String("kind").Length(16)
		t.Timestamp("read_at").Nullable()
		t.Timestamp("created_at").UseCurrent()
		t.Index("user_id", "id")
		t.Index("user_id", "read_at")
		t.Index("user_id", "actor_id")
	})
}
