package main

import (
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
	"jessnuko.dev/nottacobell/availability/internal/database"
	"jessnuko.dev/nottacobell/availability/internal/repository"
	"jessnuko.dev/nottacobell/availability/internal/web"
	"jessnuko.dev/nottacobell/availability/internal/web/handlers/admin"
	"jessnuko.dev/nottacobell/availability/internal/web/handlers/menu"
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
			func() *zap.Logger {
				cfg := zap.NewProductionConfig()
				cfg.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
				logger, err := cfg.Build()
				if err != nil {
					panic(err)
				}
				return logger
			},
			AsRoutes(admin.NewIngredientHandlers),
			AsRoutes(admin.NewTagHandlers),
			AsRoutes(admin.NewItemHandlers),
			AsRoutes(admin.NewStoreHandlers),
			AsRoutes(admin.NewUtensilHandlers),
			AsRoutes(admin.NewComboHandlers),
			AsRoutes(menu.NewMenuHandlers),
		),
		database.Module,
		repository.Module,
		web.Module,
		fx.WithLogger(func(logger *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: logger}
		}),
	).Run()
}
