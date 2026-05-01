package admin

import (
	"database/sql"
	"net/http"
	"strconv"

	"go.uber.org/zap"
	"jessnuko.dev/nottacobell/availability/internal/repository"
	"jessnuko.dev/nottacobell/availability/internal/web"
	"jessnuko.dev/nottacobell/availability/internal/web/views/admin"
)

func NewUtensilHandlers(db *sql.DB, queries *repository.Queries, logger *zap.Logger) []web.Route {
	getPage := func(w http.ResponseWriter, r *http.Request) {
		utensils, err := queries.GetUtensils(r.Context())
		if err != nil {
			logger.Error("Failed to get utensils", zap.Error(err))
			http.Error(w, "Failed to get utensils", http.StatusInternalServerError)
			return
		}
		admin.Layout("Utensils", admin.UtensilPage(utensils)).Render(r.Context(), w)
	}

	create := func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		u, err := queries.CreateUtensil(r.Context(), repository.CreateUtensilParams{
			Name:   r.FormValue("name"),
			Active: r.FormValue("active") == "true",
		})
		if err != nil {
			logger.Error("Failed to create utensil", zap.Error(err))
			http.Error(w, "Failed to create utensil", http.StatusInternalServerError)
			return
		}
		admin.UtensilRow(u).Render(r.Context(), w)
	}

	getEdit := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		u, err := queries.GetUtensil(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		admin.UtensilEditRow(u).Render(r.Context(), w)
	}

	getRow := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		u, err := queries.GetUtensil(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		admin.UtensilRow(u).Render(r.Context(), w)
	}

	update := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		r.ParseForm()

		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil {
			logger.Error("Failed to start transaction", zap.Error(err))
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		qtx := queries.WithTx(tx)

		if err := qtx.UpdateUtensil(r.Context(), repository.UpdateUtensilParams{
			ID:     int32(id),
			Name:   r.FormValue("name"),
			Active: r.FormValue("active") == "true",
		}); err != nil {
			logger.Error("Failed to update utensil", zap.Error(err))
			http.Error(w, "Failed to update", http.StatusInternalServerError)
			return
		}
		u, err := qtx.GetUtensil(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		admin.UtensilRow(u).Render(r.Context(), w)
	}

	del := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		if err := queries.DeleteUtensil(r.Context(), int32(id)); err != nil {
			logger.Error("Failed to delete utensil", zap.Error(err))
			http.Error(w, "Failed to delete", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}

	return []web.Route{
		web.NewRoute("GET /admin/utensils", getPage),
		web.NewRoute("POST /admin/utensils", create),
		web.NewRoute("GET /admin/utensils/{id}/edit", getEdit),
		web.NewRoute("GET /admin/utensils/{id}", getRow),
		web.NewRoute("PUT /admin/utensils/{id}", update),
		web.NewRoute("DELETE /admin/utensils/{id}", del),
	}
}
