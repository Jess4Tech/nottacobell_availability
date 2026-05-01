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

func NewComboHandlers(db *sql.DB, queries *repository.Queries, logger *zap.Logger) []web.Route {
	getPage := func(w http.ResponseWriter, r *http.Request) {
		combos, err := queries.GetCombos(r.Context())
		if err != nil {
			logger.Error("Failed to get combos", zap.Error(err))
			http.Error(w, "Failed to get combos", http.StatusInternalServerError)
			return
		}
		admin.Layout("Combos", admin.ComboPage(combos)).Render(r.Context(), w)
	}

	create := func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		price, err := strconv.ParseInt(r.FormValue("price"), 10, 64)
		if err != nil {
			http.Error(w, "Invalid price", http.StatusBadRequest)
			return
		}
		c, err := queries.CreateCombo(r.Context(), repository.CreateComboParams{
			Name:  r.FormValue("name"),
			Price: price,
		})
		if err != nil {
			logger.Error("Failed to create combo", zap.Error(err))
			http.Error(w, "Failed to create combo", http.StatusInternalServerError)
			return
		}
		admin.ComboRow(c).Render(r.Context(), w)
	}

	getEdit := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		c, err := queries.GetCombo(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		admin.ComboEditRow(c).Render(r.Context(), w)
	}

	getRow := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		c, err := queries.GetCombo(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		admin.ComboRow(c).Render(r.Context(), w)
	}

	update := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		r.ParseForm()
		price, err := strconv.ParseInt(r.FormValue("price"), 10, 64)
		if err != nil {
			http.Error(w, "Invalid price", http.StatusBadRequest)
			return
		}

		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil {
			logger.Error("Failed to start transaction", zap.Error(err))
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		qtx := queries.WithTx(tx)

		if err := qtx.UpdateCombo(r.Context(), repository.UpdateComboParams{
			ID:    int32(id),
			Name:  r.FormValue("name"),
			Price: price,
		}); err != nil {
			logger.Error("Failed to update combo", zap.Error(err))
			http.Error(w, "Failed to update", http.StatusInternalServerError)
			return
		}
		c, err := qtx.GetCombo(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		admin.ComboRow(c).Render(r.Context(), w)
	}

	del := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		if err := queries.DeleteCombo(r.Context(), int32(id)); err != nil {
			logger.Error("Failed to delete combo", zap.Error(err))
			http.Error(w, "Failed to delete", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}

	getComboItems := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		tx, err := db.BeginTx(r.Context(), &sql.TxOptions{ReadOnly: true})
		if err != nil {
			logger.Error("Failed to start transaction", zap.Error(err))
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		qtx := queries.WithTx(tx)

		items, err := qtx.GetComboItemsAdmin(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get combo items", zap.Error(err))
			http.Error(w, "Failed to get combo items", http.StatusInternalServerError)
			return
		}
		allItems, err := qtx.GetItems(r.Context())
		if err != nil {
			logger.Error("Failed to get items", zap.Error(err))
			http.Error(w, "Failed to get items", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		admin.ComboItems(int32(id), items, allItems).Render(r.Context(), w)
	}

	addComboItem := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		r.ParseForm()
		itemID, err := strconv.Atoi(r.FormValue("item_id"))
		if err != nil {
			http.Error(w, "Invalid item", http.StatusBadRequest)
			return
		}
		qty, err := strconv.Atoi(r.FormValue("quantity"))
		if err != nil || qty < 1 {
			qty = 1
		}

		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil {
			logger.Error("Failed to start transaction", zap.Error(err))
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		qtx := queries.WithTx(tx)

		if err := qtx.AddComboItem(r.Context(), repository.AddComboItemParams{
			ComboID:  int32(id),
			ItemID:   int32(itemID),
			Quantity: int32(qty),
		}); err != nil {
			logger.Error("Failed to add combo item", zap.Error(err))
			http.Error(w, "Failed to add item", http.StatusInternalServerError)
			return
		}
		// Re-fetch and return just this row
		allComboItems, err := qtx.GetComboItemsAdmin(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Failed to get combo items", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		for _, ci := range allComboItems {
			if ci.ItemID == int32(itemID) {
				admin.ComboItemRow(int32(id), ci).Render(r.Context(), w)
				return
			}
		}
	}

	deleteComboItem := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		itemID, err := strconv.Atoi(r.PathValue("item_id"))
		if err != nil {
			http.Error(w, "Invalid item ID", http.StatusBadRequest)
			return
		}
		if err := queries.DeleteComboItem(r.Context(), repository.DeleteComboItemParams{
			ComboID: int32(id),
			ItemID:  int32(itemID),
		}); err != nil {
			logger.Error("Failed to delete combo item", zap.Error(err))
			http.Error(w, "Failed to remove item", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}

	return []web.Route{
		web.NewRoute("GET /admin/combos", getPage),
		web.NewRoute("POST /admin/combos", create),
		web.NewRoute("GET /admin/combos/{id}/edit", getEdit),
		web.NewRoute("GET /admin/combos/{id}/items", getComboItems),
		web.NewRoute("POST /admin/combos/{id}/items", addComboItem),
		web.NewRoute("DELETE /admin/combos/{id}/items/{item_id}", deleteComboItem),
		web.NewRoute("GET /admin/combos/{id}", getRow),
		web.NewRoute("PUT /admin/combos/{id}", update),
		web.NewRoute("DELETE /admin/combos/{id}", del),
	}
}
