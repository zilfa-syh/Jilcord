package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

const ChannelVoiceCapacity = 4

type Community struct {
	ID          int64  `json:"id,string"`
	OwnerID     int64  `json:"-"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Role        string `json:"role"`
	AccessEpoch int64  `json:"access_epoch"`
}

func CommunityFor(ctx context.Context, id, userID int64) (Community, error) {
	return db.SelectOne[Community](ctx, `select c.id, c.owner_id, c.name, c.description, c.access_epoch,
        case when c.owner_id=m.user_id then 'owner' else m.role end as role
        from communities c join community_members m on m.community_id=c.id where c.id=? and m.user_id=?`, id, userID)
}

func ManageCommunity(c Community) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(c.OwnerID == u.ID || c.Role == "admin")
	}
}

func ModerateMember(c Community, target int64, role string) auth.Ability[User] {
	return func(_ context.Context, u *User) error {
		return auth.Allow(target != c.OwnerID && (u.ID == c.OwnerID || (c.Role == "admin" && role == "member")))
	}
}

func ChangeMessage(c Community, authorID int64, remove bool) auth.Ability[User] {
	return func(ctx context.Context, u *User) error {
		if authorID == u.ID {
			return nil
		}
		if !remove || authorID == c.OwnerID {
			return auth.Allow(false)
		}
		if u.ID == c.OwnerID {
			return nil
		}
		if c.Role != "admin" {
			return auth.Allow(false)
		}
		peer, err := db.Table("community_members").WhereEq("community_id", c.ID).
			WhereEq("user_id", authorID).WhereEq("role", "admin").Exists(ctx)
		if err != nil {
			return err
		}
		return auth.Allow(!peer)
	}
}
