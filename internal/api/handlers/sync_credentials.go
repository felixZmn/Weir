package handlers

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/secrethash"
	"github.com/felix/weir/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// SyncCredentials mints/lists/revokes delegated API tokens for greader ClientLogin.
// These are not account passwords (constitution IX).
type SyncCredentials struct {
	Store *store.Store
}

func (h *SyncCredentials) List(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	items, err := h.Store.ListSyncCredentialsByUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	out := make([]any, 0, len(items))
	for _, m := range items {
		out = append(out, syncCredMetaJSON(m))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *SyncCredentials) Create(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var body struct {
		Label *string `json:"label"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		_ = decodeJSON(r, &body)
	}
	secret, err := secrethash.Random(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	m, err := h.Store.CreateSyncCredential(r.Context(), p.UserID, body.Label, secret)
	if err != nil {
		slog.Error("sync credential mint failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	resp := syncCredMetaJSON(*m)
	resp["secret"] = secret
	writeJSON(w, http.StatusCreated, resp)
}

func (h *SyncCredentials) Delete(w http.ResponseWriter, r *http.Request) {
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
	okDel, err := h.Store.RevokeSyncCredential(r.Context(), p.UserID, id)
	if err != nil {
		slog.Error("sync credential revoke failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !okDel {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func syncCredMetaJSON(m store.SyncCredentialMeta) map[string]any {
	out := map[string]any{
		"id":         m.ID.String(),
		"created_at": m.CreatedAt.UTC().Format(time.RFC3339),
	}
	if m.Label != nil {
		out["label"] = *m.Label
	}
	if m.RevokedAt != nil {
		out["revoked_at"] = m.RevokedAt.UTC().Format(time.RFC3339)
	} else {
		out["revoked_at"] = nil
	}
	return out
}
