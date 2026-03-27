package main

import (
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
	"jessnuko.dev/nottacobell/availability/internal/database"
	"jessnuko.dev/nottacobell/availability/internal/repository"
	"jessnuko.dev/nottacobell/availability/internal/web"
	"jessnuko.dev/nottacobell/availability/internal/web/handlers/admin"
)

func AsRoutes(f any) any {
	return fx.Annotate(
		f,
		fx.ResultTags(`group:"routes,flatten"`),
	)
}

func main() {
	fx.New(
		fx.Provide(
			zap.NewProduction,
			AsRoutes(admin.NewIngredientHandlers),
			AsRoutes(admin.NewTagHandlers),
		),
		database.Module,
		repository.Module,
		web.Module,
		fx.WithLogger(func(logger *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: logger}
		}),
	).Run()
}
