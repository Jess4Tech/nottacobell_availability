package admin

import (
	"net/http"
	"strconv"

	"jessnuko.dev/nottacobell/availability/internal/repository"
	"jessnuko.dev/nottacobell/availability/internal/web"
	"jessnuko.dev/nottacobell/availability/internal/web/views/admin"
)

func NewTagHandlers(queries *repository.Queries) []web.Route {
	getTags := func(w http.ResponseWriter, r *http.Request) {
		tags, err := queries.GetTags(r.Context())
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		admin.Layout("Tags", admin.TagList(tags)).Render(r.Context(), w)
	}

	createTag := func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		name := r.FormValue("name")

		newTag, err := queries.CreateTag(r.Context(), name)
		if err != nil {
			http.Error(w, "Failed to create tag", http.StatusInternalServerError)
			return
		}

		admin.TagRow(newTag).Render(r.Context(), w)
	}

	editTag := func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))

		tag, err := queries.GetTag(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Tag not found", http.StatusNotFound)
			return
		}

		admin.TagEditRow(tag).Render(r.Context(), w)
	}

	getTag := func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))

		tag, err := queries.GetTag(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Tag not found", http.StatusNotFound)
			return
		}

		admin.TagRow(tag).Render(r.Context(), w)
	}

	updateTag := func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		r.ParseForm()
		name := r.FormValue("name")

		updatedTag, err := queries.UpdateTag(r.Context(), repository.UpdateTagParams{
			ID:   int32(id),
			Name: name,
		})
		if err != nil {
			http.Error(w, "Failed to update tag", http.StatusInternalServerError)
			return
		}

		admin.TagRow(updatedTag).Render(r.Context(), w)
	}

	deleteTag := func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))

		err := queries.DeleteTag(r.Context(), int32(id))
		if err != nil {
			http.Error(w, "Failed to delete tag", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

	return []web.Route{
		web.NewRoute("GET /admin/tags", getTags),
		web.NewRoute("POST /admin/tags", createTag),
		web.NewRoute("GET /admin/tags/{id}/edit", editTag),
		web.NewRoute("GET /admin/tags/{id}", getTag),
		web.NewRoute("PUT /admin/tags/{id}", updateTag),
		web.NewRoute("DELETE /admin/tags/{id}", deleteTag),
	}
}
