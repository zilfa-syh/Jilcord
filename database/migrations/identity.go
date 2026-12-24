package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addIdentity(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("username").Length(32).Nullable()
		table.String("bio").Length(300).Nullable()
	}); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "update users set username = 'user_' || cast(id as text) where username is null"); err != nil {
		return err
	}
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("username").Length(32).Change()
		table.Unique("username")
	})
}
