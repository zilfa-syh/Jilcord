package events

import (
	"context"
	"fmt"

	"go.laravel.com/broadcast"
	"go.laravel.com/event"
)

// Only signal invalidation. The next HTTP request rechecks blocks and membership.
type SocialUpdate struct {
	Recipients []int64
}

func (e SocialUpdate) BroadcastOn() []broadcast.Channel {
	channels := make([]broadcast.Channel, 0, len(e.Recipients))
	seen := make(map[int64]bool)
	for _, id := range e.Recipients {
		if id > 0 && !seen[id] {
			channels = append(channels, broadcast.Private(fmt.Sprintf("users.%d", id)))
			seen[id] = true
		}
	}
	return channels
}
func (SocialUpdate) BroadcastWith() any  { return struct{}{} }
func (SocialUpdate) BroadcastAs() string { return "social.changed" }

func SocialChanged(ctx context.Context, userIDs ...int64) error {
	if len(userIDs) == 0 {
		return nil
	}
	return event.Dispatch(ctx, SocialUpdate{Recipients: userIDs})
}
