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

func NewStoreHandlers(db *sql.DB, queries *repository.Queries, logger *zap.Logger) []web.Route {
	getStoresPage := func(w http.ResponseWriter, r *http.Request) {
		stores, err := queries.GetStores(r.Context())
		if err != nil {
			logger.Error("Failed to get stores", zap.Error(err))
			http.Error(w, "Failed to get stores", http.StatusInternalServerError)
			return
		}
		admin.Layout("Stores", admin.StorePage(stores)).Render(r.Context(), w)
	}

	createStore := func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		store, err := queries.CreateStore(r.Context(), r.FormValue("address"))
		if err != nil {
			logger.Error("Failed to create store", zap.Error(err))
			http.Error(w, "Failed to create store", http.StatusInternalServerError)
			return
		}
		admin.StoreRow(store).Render(r.Context(), w)
	}

	getStoreEdit := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		store, err := queries.GetStore(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get store", zap.Error(err))
			http.Error(w, "Store not found", http.StatusNotFound)
			return
		}

		admin.StoreEditRow(store).Render(r.Context(), w)
	}

	getStoreRow := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		store, err := queries.GetStore(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get store", zap.Error(err))
			http.Error(w, "Store not found", http.StatusNotFound)
			return
		}

		admin.StoreRow(store).Render(r.Context(), w)
	}

	updateStore := func(w http.ResponseWriter, r *http.Request) {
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

		err = qtx.UpdateStore(r.Context(), repository.UpdateStoreParams{
			ID:      int32(id),
			Address: r.FormValue("address"),
		})
		if err != nil {
			logger.Error("Failed to update store", zap.Error(err))
			http.Error(w, "Failed to update store", http.StatusInternalServerError)
			return
		}

		store, err := qtx.GetStore(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get store", zap.Error(err))
			http.Error(w, "Failed to get store", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		admin.StoreRow(store).Render(r.Context(), w)
	}

	deleteStore := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		if err := queries.DeleteStore(r.Context(), int32(id)); err != nil {
			logger.Error("Failed to delete store", zap.Error(err))
			http.Error(w, "Failed to delete store", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

	getStoreItemAvailability := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		items, err := queries.GetStoreItemAvailability(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get store item availability", zap.Error(err))
			http.Error(w, "Failed to get store items", http.StatusInternalServerError)
			return
		}

		admin.StoreItemAvailability(int32(id), items).Render(r.Context(), w)
	}

	setStoreItemAvailability := func(w http.ResponseWriter, r *http.Request) {
		storeID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid store ID", http.StatusBadRequest)
			return
		}

		itemID, err := strconv.Atoi(r.PathValue("item_id"))
		if err != nil {
			http.Error(w, "Invalid item ID", http.StatusBadRequest)
			return
		}

		r.ParseForm()
		active := r.FormValue("active") == "true"

		err = queries.SetStoreItemAvailability(r.Context(), repository.SetStoreItemAvailabilityParams{
			StoreID: int32(storeID),
			ItemID:  int32(itemID),
			Active:  active,
		})
		if err != nil {
			logger.Error("Failed to set store item availability", zap.Error(err))
			http.Error(w, "Failed to set item availability", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

	return []web.Route{
		web.NewRoute("GET /admin/stores", getStoresPage),
		web.NewRoute("POST /admin/stores", createStore),
		web.NewRoute("GET /admin/stores/{id}/edit", getStoreEdit),
		web.NewRoute("GET /admin/stores/{id}", getStoreRow),
		web.NewRoute("PUT /admin/stores/{id}", updateStore),
		web.NewRoute("DELETE /admin/stores/{id}", deleteStore),
		web.NewRoute("GET /admin/stores/{id}/items", getStoreItemAvailability),
		web.NewRoute("POST /admin/stores/{id}/items/{item_id}", setStoreItemAvailability),
	}
}
