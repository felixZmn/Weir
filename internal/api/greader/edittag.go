package greader

import (
	"net/http"
	"strings"
)

// EditTag marks items read/starred via article_states.
func (a *API) EditTag(w http.ResponseWriter, r *http.Request) {
	if !a.requireEditToken(w, r) {
		return
	}
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	_ = r.ParseForm()
	ids := r.Form["i"]
	if len(ids) == 0 {
		if v := formOrQuery(r, "i"); v != "" {
			ids = []string{v}
		}
	}
	adds := r.Form["a"]
	rems := r.Form["r"]
	if len(adds) == 0 {
		if v := formOrQuery(r, "a"); v != "" {
			adds = []string{v}
		}
	}
	if len(rems) == 0 {
		if v := formOrQuery(r, "r"); v != "" {
			rems = []string{v}
		}
	}

	for _, raw := range ids {
		itemID, err := DecodeItemID(raw)
		if err != nil {
			continue // success no-op for unparseable
		}
		can, err := a.Store.UserCanAccessItem(r.Context(), p.UserID, itemID)
		if err != nil || !can {
			continue // success no-op
		}
		var read, starred *bool
		for _, tag := range adds {
			switch {
			case strings.Contains(tag, "state/com.google/read"):
				v := true
				read = &v
			case strings.Contains(tag, "state/com.google/starred"):
				v := true
				starred = &v
			}
		}
		for _, tag := range rems {
			switch {
			case strings.Contains(tag, "state/com.google/read"):
				v := false
				read = &v
			case strings.Contains(tag, "state/com.google/starred"):
				v := false
				starred = &v
			}
		}
		if read == nil && starred == nil {
			continue
		}
		if _, err := a.Store.UpsertArticleState(r.Context(), p.UserID, itemID, read, starred); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}
	writePlain(w, http.StatusOK, "OK")
}
