package handlers

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Folders handles folder routes.
type Folders struct {
	Store *store.Store
}

func (h *Folders) List(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	list, err := h.Store.ListFoldersByUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	items := make([]any, 0, len(list))
	for _, f := range list {
		items = append(items, folderJSON(f))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Folders) Create(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if strings.TrimSpace(body.Name) == "" {
		writeError(w, http.StatusBadRequest, "name required")
		return
	}
	f, err := h.Store.CreateFolder(r.Context(), p.UserID, body.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, folderJSON(*f))
}

func (h *Folders) Get(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	f, err := h.Store.GetFolderByIDForUser(r.Context(), p.UserID, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if f == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, folderJSON(*f))
}

func (h *Folders) Patch(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	existing, err := h.Store.GetFolderByIDForUser(r.Context(), p.UserID, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if existing == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name required")
		return
	}
	if utf8.RuneCountInString(name) > 200 && name != existing.Name {
		writeError(w, http.StatusBadRequest, "name is too long")
		return
	}
	f, err := h.Store.RenameFolder(r.Context(), p.UserID, id, name)
	if err != nil {
		if err.Error() == "name required" || err.Error() == "name already used" {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if f == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, folderJSON(*f))
}

func (h *Folders) Delete(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	okDel, err := h.Store.DeleteFolder(r.Context(), p.UserID, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !okDel {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func folderJSON(f store.Folder) map[string]any {
	return map[string]any{
		"id":        f.ID.String(),
		"name":      f.Name,
		"createdAt": f.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		"updatedAt": f.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
}
