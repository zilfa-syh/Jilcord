package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityTables(ctx context.Context) error {
	if err := schema.Create(ctx, "communities", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("owner_id").References("users")
		t.String("name").Length(80)
		t.String("description").Length(500).Default("")
		t.BigInteger("access_epoch").Default(1)
		t.Timestamp("created_at").UseCurrent()
		t.Timestamp("updated_at").UseCurrent()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "community_members", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("community_id").References("communities").CascadeOnDelete()
		t.ForeignID("user_id").References("users").CascadeOnDelete()
		t.String("role").Length(20).Default("member")
		t.Timestamp("joined_at").UseCurrent()
		t.Unique("community_id", "user_id")
		t.Index("user_id", "community_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "channels", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("community_id").References("communities").CascadeOnDelete()
		t.String("name").Length(64)
		t.String("topic").Length(500).Default("")
		t.String("type").Length(20).Default("text")
		t.Integer("position").Default(0)
		t.Timestamp("created_at").UseCurrent()
		t.Timestamp("updated_at").UseCurrent()
		t.Unique("community_id", "name")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "messages", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("channel_id").References("channels").CascadeOnDelete()
		t.ForeignID("author_id").References("users")
		t.String("client_id").Length(36)
		t.Text("body").Nullable()
		t.Integer("version").Default(1)
		t.Timestamp("created_at").UseCurrent()
		t.Timestamp("edited_at").Nullable()
		t.Timestamp("deleted_at").Nullable()
		t.Index("channel_id", "id")
		t.Unique("channel_id", "author_id", "client_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "channel_reads", func(t *schema.Blueprint) {
		t.ForeignID("user_id").References("users").CascadeOnDelete()
		t.ForeignID("channel_id").References("channels").CascadeOnDelete()
		t.ForeignID("last_read_message_id").References("messages").CascadeOnDelete()
		t.Timestamp("updated_at").UseCurrent()
		t.Primary("user_id", "channel_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "invites", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("community_id").References("communities").CascadeOnDelete()
		t.ForeignID("created_by").References("users")
		t.String("token_hash").Length(64).Unique()
		t.Integer("uses").Default(0)
		t.Integer("max_uses").Default(25)
		t.Timestamp("expires_at")
		t.Timestamp("revoked_at").Nullable()
		t.Timestamp("created_at").UseCurrent()
		t.Index("community_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "community_bans", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("community_id").References("communities").CascadeOnDelete()
		t.ForeignID("user_id").References("users")
		t.ForeignID("banned_by").References("users")
		t.Timestamp("created_at").UseCurrent()
		t.Unique("community_id", "user_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "audit_logs", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("community_id").References("communities").CascadeOnDelete()
		t.ForeignID("actor_id").References("users")
		t.String("action").Length(64)
		t.BigInteger("target_id")
		t.Timestamp("created_at").UseCurrent()
		t.Index("community_id", "id")
	})
}

func addHistoryRevision(ctx context.Context) error {
	return schema.Alter(ctx, "channels", func(t *schema.Blueprint) {
		t.BigInteger("history_revision").Default(0)
	})
}
