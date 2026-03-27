package web

import (
	"context"
	"net/http"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

func StartHTTPServer(lc fx.Lifecycle, mux *http.ServeMux, logger *zap.Logger) {
	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Starting HTTP server at http://localhost:8080")
			go srv.ListenAndServe()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Stopping HTTP server")
			return srv.Shutdown(ctx)
		},
	})
}

var Module = fx.Module("Web",
	fx.Provide(NewMux),
	fx.Invoke(StartHTTPServer),
)
