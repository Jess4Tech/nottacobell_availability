package menu

import (
	"database/sql"
	"net/http"
	"strconv"

	"go.uber.org/zap"
	"jessnuko.dev/nottacobell/availability/internal/repository"
	"jessnuko.dev/nottacobell/availability/internal/web"
	"jessnuko.dev/nottacobell/availability/internal/web/views"
)

func NewMenuHandlers(db *sql.DB, queries *repository.Queries, logger *zap.Logger) []web.Route {
	getIndex := func(w http.ResponseWriter, r *http.Request) {
		storeIDStr := r.URL.Query().Get("id")
		if storeIDStr == "" {
			http.Error(w, "Missing store id: use ?id=<store_id>", http.StatusBadRequest)
			return
		}
		storeID, err := strconv.Atoi(storeIDStr)
		if err != nil {
			http.Error(w, "Invalid store id", http.StatusBadRequest)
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

		store, err := qtx.GetStore(r.Context(), int32(storeID))
		if err != nil {
			logger.Error("Store not found", zap.Error(err))
			http.Error(w, "Store not found", http.StatusNotFound)
			return
		}

		storeItems, err := qtx.GetActiveStoreItems(r.Context(), int32(storeID))
		if err != nil {
			logger.Error("Failed to get store items", zap.Error(err))
			http.Error(w, "Failed to get items", http.StatusInternalServerError)
			return
		}

		menuItems := make([]views.MenuItemWithSubs, 0, len(storeItems))
		for _, item := range storeItems {
			subs, err := qtx.GetAvailableIngredientSubstitutions(r.Context(), repository.GetAvailableIngredientSubstitutionsParams{
				ItemID:  item.ID,
				StoreID: int32(storeID),
			})
			if err != nil {
				logger.Error("Failed to get item substitutions", zap.Error(err), zap.Int32("item_id", item.ID))
				http.Error(w, "Failed to get substitutions", http.StatusInternalServerError)
				return
			}
			menuItems = append(menuItems, views.MenuItemWithSubs{
				Item: item,
				Subs: subs,
			})
		}

		combos, err := qtx.GetCombos(r.Context())
		if err != nil {
			logger.Error("Failed to get combos", zap.Error(err))
			http.Error(w, "Failed to get combos", http.StatusInternalServerError)
			return
		}

		menuCombos := make([]views.MenuComboWithDetails, 0, len(combos))
		for _, combo := range combos {
			items, err := qtx.GetComboItemsAdmin(r.Context(), combo.ID)
			if err != nil {
				logger.Error("Failed to get combo items", zap.Error(err), zap.Int32("combo_id", combo.ID))
				http.Error(w, "Failed to get combo items", http.StatusInternalServerError)
				return
			}
			subs, err := qtx.GetComboSubstitutions(r.Context(), combo.ID)
			if err != nil {
				logger.Error("Failed to get combo substitutions", zap.Error(err), zap.Int32("combo_id", combo.ID))
				http.Error(w, "Failed to get combo substitutions", http.StatusInternalServerError)
				return
			}
			menuCombos = append(menuCombos, views.MenuComboWithDetails{
				Combo: combo,
				Items: items,
				Subs:  subs,
			})
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		views.IndexPage(store.Address, menuItems, menuCombos).Render(r.Context(), w)
	}

	return []web.Route{
		web.NewRoute("GET /", getIndex),
	}
}
