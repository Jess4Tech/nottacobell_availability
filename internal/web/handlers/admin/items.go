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

func NewItemHandlers(queries *repository.Queries, logger *zap.Logger) []web.Route {
	getItemsPage := func(w http.ResponseWriter, r *http.Request) {
		items, err := queries.GetItems(r.Context())
		if err != nil {
			logger.Error("Failed to get items", zap.Error(err))
			http.Error(w, "Failed to get items", http.StatusInternalServerError)
			return
		}
		admin.Layout("Items", admin.ItemPage(items)).Render(r.Context(), w)
	}

	createItem := func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()

		var price sql.NullInt64
		if p := r.FormValue("price"); p != "" {
			v, err := strconv.ParseInt(p, 10, 64)
			if err != nil {
				http.Error(w, "Invalid price", http.StatusBadRequest)
				return
			}
			price = sql.NullInt64{Int64: v, Valid: true}
		}

		logger.Debug("Creating item", zap.String("name", r.FormValue("name")), zap.Int64("price", price.Int64), zap.Bool("active", r.FormValue("active") == "true"))

		item, err := queries.CreateItem(r.Context(), repository.CreateItemParams{
			Name:   r.FormValue("name"),
			Active: r.FormValue("active") == "true",
			Price:  price,
		})
		if err != nil {
			logger.Error("Failed to create item", zap.Error(err))
			http.Error(w, "Failed to create item", http.StatusInternalServerError)
			return
		}

		admin.ItemRow(item).Render(r.Context(), w)
	}

	getItemEdit := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		item, err := queries.GetItem(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get item", zap.Error(err))
			http.Error(w, "Item not found", http.StatusNotFound)
			return
		}

		admin.ItemEditRow(item).Render(r.Context(), w)
	}

	getItemRow := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		item, err := queries.GetItem(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get item", zap.Error(err))
			http.Error(w, "Item not found", http.StatusNotFound)
			return
		}

		admin.ItemRow(item).Render(r.Context(), w)
	}

	updateItem := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		r.ParseForm()

		var price sql.NullInt64
		if p := r.FormValue("price"); p != "" {
			v, err := strconv.ParseInt(p, 10, 64)
			if err != nil {
				http.Error(w, "Invalid price", http.StatusBadRequest)
				return
			}
			price = sql.NullInt64{Int64: v, Valid: true}
		}

		err = queries.UpdateItem(r.Context(), repository.UpdateItemParams{
			ID:     int32(id),
			Name:   r.FormValue("name"),
			Active: r.FormValue("active") == "true",
			Price:  price,
		})
		if err != nil {
			logger.Error("Failed to update item", zap.Error(err))
			http.Error(w, "Failed to update item", http.StatusInternalServerError)
			return
		}

		item, err := queries.GetItem(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get item", zap.Error(err))
			http.Error(w, "Failed to get item", http.StatusInternalServerError)
			return
		}

		admin.ItemRow(item).Render(r.Context(), w)
	}

	deleteItem := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		if err := queries.DeleteItem(r.Context(), int32(id)); err != nil {
			logger.Error("Failed to delete item", zap.Error(err))
			http.Error(w, "Failed to delete item", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

	getItemSteps := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		steps, err := queries.GetItemSteps(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get item steps", zap.Error(err))
			http.Error(w, "Failed to get steps", http.StatusInternalServerError)
			return
		}

		ings, err := queries.GetIngredients(r.Context())
		if err != nil {
			logger.Error("Failed to get ingredients", zap.Error(err))
			http.Error(w, "Failed to get ingredients", http.StatusInternalServerError)
			return
		}

		utensils, err := queries.GetUtensils(r.Context())
		if err != nil {
			logger.Error("Failed to get utensils", zap.Error(err))
			http.Error(w, "Failed to get utensils", http.StatusInternalServerError)
			return
		}

		admin.ItemSteps(int32(id), steps, ings, utensils).Render(r.Context(), w)
	}

	// helper: insert step then return the new row as HTML
	renderNewStep := func(w http.ResponseWriter, r *http.Request, itemID int32, newID int32) {
		steps, err := queries.GetItemSteps(r.Context(), itemID)
		if err != nil {
			logger.Error("Failed to get steps", zap.Error(err))
			http.Error(w, "Failed to get steps", http.StatusInternalServerError)
			return
		}
		for _, s := range steps {
			if s.ID == newID {
				admin.ItemStepRow(s).Render(r.Context(), w)
				return
			}
		}
	}

	addIngredientStep := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		r.ParseForm()
		ingID, err := strconv.Atoi(r.FormValue("ingredient_id"))
		if err != nil {
			http.Error(w, "Invalid ingredient", http.StatusBadRequest)
			return
		}
		var qty sql.NullInt32
		if q := r.FormValue("quantity"); q != "" {
			v, _ := strconv.ParseInt(q, 10, 32)
			qty = sql.NullInt32{Int32: int32(v), Valid: true}
		}
		var utensilID sql.NullInt32
		if u := r.FormValue("utensil_id"); u != "" {
			v, err := strconv.Atoi(u)
			if err == nil {
				utensilID = sql.NullInt32{Int32: int32(v), Valid: true}
			}
		}
		row, err := queries.AddItemIngredientStep(r.Context(), repository.AddItemIngredientStepParams{
			ItemID:       int32(id),
			IngredientID: sql.NullInt32{Int32: int32(ingID), Valid: true},
			Quantity:     qty,
			UtensilID:    utensilID,
		})
		if err != nil {
			logger.Error("Failed to add ingredient step", zap.Error(err))
			http.Error(w, "Failed to add step", http.StatusInternalServerError)
			return
		}
		renderNewStep(w, r, int32(id), row.ID)
	}

	addUtensilStep := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		r.ParseForm()
		uID, err := strconv.Atoi(r.FormValue("utensil_id"))
		if err != nil {
			http.Error(w, "Invalid utensil", http.StatusBadRequest)
			return
		}
		row, err := queries.AddItemUtensilStep(r.Context(), repository.AddItemUtensilStepParams{
			ItemID:    int32(id),
			UtensilID: sql.NullInt32{Int32: int32(uID), Valid: true},
		})
		if err != nil {
			logger.Error("Failed to add utensil step", zap.Error(err))
			http.Error(w, "Failed to add step", http.StatusInternalServerError)
			return
		}
		renderNewStep(w, r, int32(id), row.ID)
	}

	addActionStep := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		r.ParseForm()
		action := r.FormValue("action_name")
		if action == "" {
			http.Error(w, "Action name required", http.StatusBadRequest)
			return
		}
		row, err := queries.AddItemActionStep(r.Context(), repository.AddItemActionStepParams{
			ItemID:     int32(id),
			ActionName: sql.NullString{String: action, Valid: true},
		})
		if err != nil {
			logger.Error("Failed to add action step", zap.Error(err))
			http.Error(w, "Failed to add step", http.StatusInternalServerError)
			return
		}
		renderNewStep(w, r, int32(id), row.ID)
	}

	deleteItemStep := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("step_id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		if err := queries.DeleteItemStep(r.Context(), int32(id)); err != nil {
			logger.Error("Failed to delete item step", zap.Error(err))
			http.Error(w, "Failed to remove step", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}

	return []web.Route{
		web.NewRoute("GET /admin/items", getItemsPage),
		web.NewRoute("POST /admin/items", createItem),
		web.NewRoute("GET /admin/items/{id}/edit", getItemEdit),
		web.NewRoute("GET /admin/items/{id}/steps", getItemSteps),
		web.NewRoute("POST /admin/items/{id}/steps/ingredient", addIngredientStep),
		web.NewRoute("POST /admin/items/{id}/steps/utensil", addUtensilStep),
		web.NewRoute("POST /admin/items/{id}/steps/action", addActionStep),
		web.NewRoute("DELETE /admin/items/steps/{step_id}", deleteItemStep),
		web.NewRoute("GET /admin/items/{id}", getItemRow),
		web.NewRoute("PUT /admin/items/{id}", updateItem),
		web.NewRoute("DELETE /admin/items/{id}", deleteItem),
	}
}
