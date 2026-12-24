package community

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func closeMediaRooms(ctx context.Context, c models.Community, channels ...int64) error {
	media := services.From(ctx).Media
	if media == nil {
		return nil
	}
	if len(channels) == 0 {
		var err error
		channels, err = db.Table("channels").WhereEq("community_id", c.ID).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}
	}
	names := make([]string, 0, len(channels))
	for _, channel := range channels {
		names = append(names, services.ChannelMediaRoom(channel, c.AccessEpoch))
	}
	if err := media.CloseRooms(ctx, names); err != nil {
		return &web.Error{Status: 503, Err: err}
	}
	return nil
}
