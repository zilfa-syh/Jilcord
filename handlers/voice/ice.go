package voice

import (
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func ICE(r *web.Request) *web.Response {
	identity := models.CurrentUser(r).AuthIdentifier()
	servers := services.From(r).Voice.Servers(r, identity)
	return web.JSON(struct {
		Servers []services.ICEServer `json:"iceServers"`
	}{Servers: servers}).WithHeader("Cache-Control", "no-store")
}
