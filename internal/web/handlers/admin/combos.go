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

	getComboSubstitutions := func(w http.ResponseWriter, r *http.Request) {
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

		subs, err := qtx.GetComboSubstitutions(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get combo substitutions", zap.Error(err))
			http.Error(w, "Failed to get substitutions", http.StatusInternalServerError)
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

		admin.ComboSubstitutions(int32(id), subs, allItems).Render(r.Context(), w)
	}

	addComboSubstitution := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		r.ParseForm()
		origID, err := strconv.Atoi(r.FormValue("original_item_id"))
		if err != nil {
			http.Error(w, "Invalid original item", http.StatusBadRequest)
			return
		}
		subID, err := strconv.Atoi(r.FormValue("substitute_item_id"))
		if err != nil {
			http.Error(w, "Invalid substitute item", http.StatusBadRequest)
			return
		}
		delta, err := strconv.Atoi(r.FormValue("price_delta"))
		if err != nil {
			http.Error(w, "Invalid price delta", http.StatusBadRequest)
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

		if err := qtx.AddComboSubstitution(r.Context(), repository.AddComboSubstitutionParams{
			ComboID:          int32(id),
			OriginalItemID:   int32(origID),
			SubstituteItemID: int32(subID),
			PriceDelta:       int32(delta),
		}); err != nil {
			logger.Error("Failed to add combo substitution", zap.Error(err))
			http.Error(w, "Failed to add substitution", http.StatusInternalServerError)
			return
		}

		allSubs, err := qtx.GetComboSubstitutions(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Failed to get substitutions", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		for _, s := range allSubs {
			if s.OriginalItemID == int32(origID) && s.SubstituteItemID == int32(subID) {
				admin.ComboSubstitutionRow(int32(id), s).Render(r.Context(), w)
				return
			}
		}
	}

	deleteComboSubstitution := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		origID, err := strconv.Atoi(r.PathValue("orig_id"))
		if err != nil {
			http.Error(w, "Invalid original item ID", http.StatusBadRequest)
			return
		}
		subID, err := strconv.Atoi(r.PathValue("sub_id"))
		if err != nil {
			http.Error(w, "Invalid substitute item ID", http.StatusBadRequest)
			return
		}
		if err := queries.DeleteComboSubstitution(r.Context(), repository.DeleteComboSubstitutionParams{
			ComboID:          int32(id),
			OriginalItemID:   int32(origID),
			SubstituteItemID: int32(subID),
		}); err != nil {
			logger.Error("Failed to delete combo substitution", zap.Error(err))
			http.Error(w, "Failed to remove substitution", http.StatusInternalServerError)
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
		web.NewRoute("GET /admin/combos/{id}/substitutions", getComboSubstitutions),
		web.NewRoute("POST /admin/combos/{id}/substitutions", addComboSubstitution),
		web.NewRoute("DELETE /admin/combos/{id}/substitutions/{orig_id}/{sub_id}", deleteComboSubstitution),
		web.NewRoute("GET /admin/combos/{id}", getRow),
		web.NewRoute("PUT /admin/combos/{id}", update),
		web.NewRoute("DELETE /admin/combos/{id}", del),
	}
}
