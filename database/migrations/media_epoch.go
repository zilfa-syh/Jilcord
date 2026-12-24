package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addMediaEpoch(ctx context.Context) error {
	return schema.Alter(ctx, "conversations", func(t *schema.Blueprint) {
		t.BigInteger("media_epoch").Default(1)
	})
}
