package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/support/media"
)

type Services struct {
	Media media.Library
}

func New(env *config.Env, _ *laravel.App) Services {
	return Services{Media: media.FromEnv(env)}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
