package web

import (
	"net/http"

	"go.uber.org/fx"
	"go.uber.org/zap"
	"jessnuko.dev/nottacobell/availability/assets"
)

type Route struct {
	Pattern string
	Handler http.Handler
}

type AsRoute struct {
	fx.Out
	Route Route `group:"routes"`
}

type RouterParams struct {
	fx.In
	Routes []Route `group:"routes"`
	Logger *zap.Logger
}

// NewMux receives the slice of routes and registers them all
func NewMux(p RouterParams) *http.ServeMux {
	mux := http.NewServeMux()

	fs := http.FileServer(http.FS(assets.FS))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", fs))

	for _, route := range p.Routes {
		p.Logger.Info("Registering route", zap.String("pattern", route.Pattern))
		mux.Handle(route.Pattern, route.Handler)
	}

	return mux
}
