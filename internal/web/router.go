package web

import (
	"net/http"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

type Route interface {
	http.Handler
	Pattern() string
}

type RouterParams struct {
	fx.In
	Routes []Route `group:"routes"`
	Logger *zap.Logger
}

func NewMux(p RouterParams) *http.ServeMux {
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("./assets"))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", fs))

	for _, r := range p.Routes {
		p.Logger.Info("Registering route", zap.String("pattern", r.Pattern()))

		mux.Handle(r.Pattern(), r)
	}

	return mux
}

type genericRoute struct {
	pattern string
	handler http.Handler
}

func (r genericRoute) Pattern() string {
	return r.pattern
}

func (r genericRoute) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.handler.ServeHTTP(w, req)
}

func NewRoute(pattern string, handler http.HandlerFunc) Route {
	return genericRoute{
		pattern: pattern,
		handler: handler,
	}
}
