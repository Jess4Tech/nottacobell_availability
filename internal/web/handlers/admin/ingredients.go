package admin

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"go.uber.org/zap"
	"jessnuko.dev/nottacobell/availability/internal/repository"
	"jessnuko.dev/nottacobell/availability/internal/web"
	"jessnuko.dev/nottacobell/availability/internal/web/views/admin"
)

func NewIngredientHandlers(db *sql.DB, queries *repository.Queries, logger *zap.Logger) []web.Route {
	fetchFilteredIngredients := func(r *http.Request, q *repository.Queries) ([]repository.GetIngredientsRow, error) {
		allIngs, err := q.GetIngredients(r.Context())
		if err != nil {
			return nil, err
		}

		r.ParseForm()
		filterTags := r.Form["tag"]

		if len(filterTags) == 0 {
			return allIngs, nil
		}

		var filtered []repository.GetIngredientsRow
		for _, ing := range allIngs {
			match := false
			for _, ftStr := range filterTags {
				ft, err := strconv.Atoi(ftStr)
				if err != nil {
					return nil, fmt.Errorf("Invalid tag id")
				}

				for _, ingTagID := range ing.TagIds {
					if ingTagID == int32(ft) {
						match = true
						break
					}
				}
				if match {
					break
				}
			}
			if match {
				filtered = append(filtered, ing)
			}
		}
		return filtered, nil
	}

	getIngredientsPage := func(w http.ResponseWriter, r *http.Request) {
		tx, err := db.BeginTx(r.Context(), &sql.TxOptions{ReadOnly: true})
		if err != nil {
			logger.Error("Failed to start transaction", zap.Error(err))
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		qtx := queries.WithTx(tx)

		tags, err := qtx.GetTags(r.Context())
		if err != nil {
			logger.Error("Failed to get tags", zap.Error(err))
			http.Error(w, "Failed to get tags", http.StatusInternalServerError)
			return
		}

		ings, err := fetchFilteredIngredients(r, qtx)
		if err != nil {
			logger.Error("Failed to filter ingredients", zap.Error(err))
			http.Error(w, "Failed to filter ingredients", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		admin.Layout("Ingredients", admin.IngredientPage(ings, tags)).Render(r.Context(), w)
	}

	getIngredientsList := func(w http.ResponseWriter, r *http.Request) {
		tx, err := db.BeginTx(r.Context(), &sql.TxOptions{ReadOnly: true})
		if err != nil {
			logger.Error("Failed to start transaction", zap.Error(err))
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		qtx := queries.WithTx(tx)

		tags, err := qtx.GetTags(r.Context())
		if err != nil {
			logger.Error("Failed to get tags", zap.Error(err))
			http.Error(w, "Failed to get tags", http.StatusInternalServerError)
			return
		}

		ings, err := fetchFilteredIngredients(r, qtx)
		if err != nil {
			logger.Error("Failed to filter ingredients", zap.Error(err))
			http.Error(w, "Failed to filter ingredients", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		admin.IngredientTable(ings, tags).Render(r.Context(), w)
	}

	createIngredient := func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()

		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil {
			logger.Error("Failed to start transaction", zap.Error(err))
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		qtx := queries.WithTx(tx)

		newID, err := qtx.CreateIngredient(r.Context(), repository.CreateIngredientParams{
			Name:   r.FormValue("name"),
			Active: r.FormValue("active") == "true",
		})
		if err != nil {
			logger.Error("Failed to create ingredient", zap.Error(err))
			http.Error(w, "Failed to create ingredient", http.StatusInternalServerError)
			return
		}

		for _, tagIDStr := range r.Form["tags"] {
			tagID, err := strconv.Atoi(tagIDStr)
			if err != nil {
				http.Error(w, "Invalid tag id", http.StatusBadRequest)
				return
			}

			err = qtx.AddIngredientTag(r.Context(), repository.AddIngredientTagParams{
				IngredientID: newID,
				TagID:        int32(tagID),
			})
			if err != nil {
				logger.Error("Failed to add ingredient tag", zap.Error(err))
				http.Error(w, "Failed to add ingredient tag", http.StatusInternalServerError)
				return
			}
		}

		newIng, err := qtx.GetIngredient(r.Context(), newID)
		if err != nil {
			logger.Error("Failed to get ingredient", zap.Error(err))
			http.Error(w, "Failed to get ingredient", http.StatusInternalServerError)
			return
		}

		allTags, err := qtx.GetTags(r.Context())
		if err != nil {
			logger.Error("Failed to get tags", zap.Error(err))
			http.Error(w, "Failed to get tags", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		admin.IngredientRow(toIngredientsRow(newIng), allTags).Render(r.Context(), w)
	}

	getIngredientEdit := func(w http.ResponseWriter, r *http.Request) {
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

		ing, err := qtx.GetIngredient(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get ingredients", zap.Error(err))
			http.Error(w, "Failed to get ingredients", http.StatusInternalServerError)
			return
		}

		allTags, err := qtx.GetTags(r.Context())
		if err != nil {
			logger.Error("Failed to get tags", zap.Error(err))
			http.Error(w, "Failed to get tags", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		admin.IngredientEditRow(toIngredientsRow(ing), allTags).Render(r.Context(), w)
	}

	getIngredientRow := func(w http.ResponseWriter, r *http.Request) {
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

		ing, err := qtx.GetIngredient(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get ingredients", zap.Error(err))
			http.Error(w, "Failed to get ingredients", http.StatusInternalServerError)
			return
		}

		allTags, err := qtx.GetTags(r.Context())
		if err != nil {
			logger.Error("Failed to get tags", zap.Error(err))
			http.Error(w, "Failed to get tags", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		admin.IngredientRow(toIngredientsRow(ing), allTags).Render(r.Context(), w)
	}

	updateIngredient := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid id", http.StatusBadRequest)
			return
		}

		ingID := int32(id)
		r.ParseForm()

		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil {
			logger.Error("Failed to start transaction", zap.Error(err))
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		qtx := queries.WithTx(tx)

		err = qtx.UpdateIngredient(r.Context(), repository.UpdateIngredientParams{
			ID:     ingID,
			Name:   r.FormValue("name"),
			Active: r.FormValue("active") == "true",
		})
		if err != nil {
			logger.Error("Failed to update ingredient", zap.Error(err))
			http.Error(w, "Failed to update ingredient", http.StatusInternalServerError)
			return
		}

		err = qtx.ClearIngredientTags(r.Context(), ingID)
		if err != nil {
			logger.Error("Failed to clear tags", zap.Error(err))
			http.Error(w, "Failed to clear tags", http.StatusInternalServerError)
			return
		}

		for _, tagIDStr := range r.Form["tags"] {
			tagID, err := strconv.Atoi(tagIDStr)
			if err != nil {
				http.Error(w, "Invalid id", http.StatusBadRequest)
				return
			}

			err = qtx.AddIngredientTag(r.Context(), repository.AddIngredientTagParams{
				IngredientID: ingID,
				TagID:        int32(tagID),
			})
			if err != nil {
				logger.Error("Failed to set tag", zap.Error(err))
				http.Error(w, "Failed to set tag", http.StatusInternalServerError)
				return
			}
		}

		updatedIng, err := qtx.GetIngredient(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to get ingredients", zap.Error(err))
			http.Error(w, "Failed to get ingredients", http.StatusInternalServerError)
			return
		}

		allTags, err := qtx.GetTags(r.Context())
		if err != nil {
			logger.Error("Failed to get tags", zap.Error(err))
			http.Error(w, "Failed to get tags", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		admin.IngredientRow(toIngredientsRow(updatedIng), allTags).Render(r.Context(), w)
	}

	deleteIngredient := func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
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

		err = qtx.ClearIngredientTags(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to clear ingredient tags", zap.Error(err))
			http.Error(w, "Failed to clear ingredient tags", http.StatusInternalServerError)
			return
		}

		err = qtx.DeleteIngredient(r.Context(), int32(id))
		if err != nil {
			logger.Error("Failed to delete ingredient", zap.Error(err))
			http.Error(w, "Failed to delete ingredient", http.StatusInternalServerError)
			return
		}

		if err = tx.Commit(); err != nil {
			logger.Error("Failed to commit transaction", zap.Error(err))
			http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

	return []web.Route{
		web.NewRoute("GET /admin/ingredients", getIngredientsPage),
		web.NewRoute("GET /admin/ingredients/list", getIngredientsList),
		web.NewRoute("POST /admin/ingredients", createIngredient),
		web.NewRoute("GET /admin/ingredients/{id}/edit", getIngredientEdit),
		web.NewRoute("GET /admin/ingredients/{id}", getIngredientRow),
		web.NewRoute("PUT /admin/ingredients/{id}", updateIngredient),
		web.NewRoute("DELETE /admin/ingredients/{id}", deleteIngredient),
	}
}

func toIngredientsRow(ing repository.GetIngredientRow) repository.GetIngredientsRow {
	return repository.GetIngredientsRow{
		ID:       ing.ID,
		Name:     ing.Name,
		Active:   ing.Active,
		TagIds:   ing.TagIds,
		TagNames: ing.TagNames,
	}
}
