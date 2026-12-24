package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Media *LiveKit
	Voice VoiceICE
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{Media: newLiveKit(env), Voice: newVoiceICE(env)}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
