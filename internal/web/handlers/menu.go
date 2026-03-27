package handlers

import (
	"net/http"

	"jessnuko.dev/nottacobell/availability/internal/repository"
	"jessnuko.dev/nottacobell/availability/internal/web"
	"jessnuko.dev/nottacobell/availability/internal/web/views"
)

func NewMenuHandler(queries *repository.Queries) web.AsRoute {
	return web.AsRoute{
		Route: web.Route{
			Pattern: "GET /menu",
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				items, err := queries.GetActiveStoreItems(r.Context(), 1)
				if err != nil {
					http.Error(w, "Failed to load menu", http.StatusInternalServerError)
					return
				}

				component := views.StoreMenu("Downtown Indianapolis", items)

				// 3. Render it directly to the http.ResponseWriter
				w.Header().Set("Content-Type", "text/html")
				err = component.Render(r.Context(), w)
				if err != nil {
					http.Error(w, "Failed to render view", http.StatusInternalServerError)
				}
			}),
		},
	}
}
