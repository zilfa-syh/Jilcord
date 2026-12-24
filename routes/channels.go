package routes

import (
	"app/models"
	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"strconv"
)

func Channels(channel *routing.Channels) {
	channel.Private("users.{id}", func(r *web.Request, user *models.User) (bool, error) {
		return user.AuthIdentifier() == r.PathValue("id"), nil
	})
	channel.Private("communities.{id}.{epoch}", authorizeCommunity)
	channel.Presence("members.{id}.{epoch}", func(r *web.Request, user *models.User) (*broadcast.Member, error) {
		allowed, err := authorizeCommunity(r, user)
		if !allowed || err != nil {
			return nil, err
		}
		id := user.AuthIdentifier()
		return &broadcast.Member{ID: id, Info: map[string]string{"id": id}}, nil
	})
}

func authorizeCommunity(r *web.Request, user *models.User) (bool, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return false, nil
	}
	epoch, err := strconv.ParseInt(r.PathValue("epoch"), 10, 64)
	if err != nil || epoch <= 0 {
		return false, nil
	}
	return db.Table("community_members").Join("communities", "communities.id", "=", "community_members.community_id").WhereEq("community_id", id).WhereEq("user_id", user.ID).WhereEq("access_epoch", epoch).Exists(r)
}
