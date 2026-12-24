package events

import (
	"context"
	"fmt"
	"go.laravel.com/broadcast"
	"go.laravel.com/event"
)

type CommunityUpdate struct {
	ID    int64
	Epoch int64
}

func (e CommunityUpdate) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("communities.%d.%d", e.ID, e.Epoch))}
}

func (CommunityUpdate) BroadcastWith() any  { return struct{}{} }
func (CommunityUpdate) BroadcastAs() string { return "community.changed" }

func CommunityChanged(ctx context.Context, communityID, epoch int64) error {
	return event.Dispatch(ctx, CommunityUpdate{ID: communityID, Epoch: epoch})
}
