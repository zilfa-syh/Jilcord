package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

const GroupMemberLimit = 10

// Serialize contact changes and message delivery in the same order, even for
// competing group sends and blocks involving overlapping sets of accounts.
func LockParticipants(ctx context.Context, ids []int64) error {
	users, err := db.Table("users").WhereIn("id", ids).OrderBy("id").LockForUpdate().Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	if len(users) != len(ids) {
		return &db.NotFoundError{Table: "users"}
	}
	return nil
}

func StartConversation(ids []int64) auth.Ability[User] {
	return func(ctx context.Context, u *User) error {
		count, err := db.SelectOne[int64](ctx, `select count(*) from friendships where accepted=true and
   ((first_id=? and second_id in (?)) or (second_id=? and first_id in (?)))`, u.ID, db.In(ids), u.ID, db.In(ids))
		if err != nil {
			return err
		}
		if count != int64(len(ids)-1) {
			return auth.Allow(false)
		}
		blocked, err := db.Table("user_blocks").WhereIn("user_id", ids).WhereIn("blocked_id", ids).Exists(ctx)
		if err != nil {
			return err
		}
		return auth.Allow(!blocked)
	}
}
