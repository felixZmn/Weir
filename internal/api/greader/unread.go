package greader

import (
	"net/http"
	"strconv"
)

// UnreadCount returns unread counts matching FreshRSS/FeedHQ shape.
// FeedMe syncs per-feed using unreadcounts entries with id=feed/<url>.
func (a *API) UnreadCount(w http.ResponseWriter, r *http.Request) {
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	rows, err := a.Store.ListUnreadCountsForUser(r.Context(), p.UserID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	var total int64
	var newestUsec int64
	counts := make([]map[string]any, 0, len(rows)+1)
	for _, row := range rows {
		total += row.Count
		usec := int64(0)
		if row.NewestPublished != nil {
			usec = row.NewestPublished.UnixMicro()
			if usec > newestUsec {
				newestUsec = usec
			}
		}
		counts = append(counts, map[string]any{
			"id":                        FeedStreamID(row.URL),
			"count":                     row.Count,
			"newestItemTimestampUsec": strconv.FormatInt(usec, 10),
		})
	}
	counts = append(counts, map[string]any{
		"id":                        "user/-/state/com.google/reading-list",
		"count":                     total,
		"newestItemTimestampUsec": strconv.FormatInt(newestUsec, 10),
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"max":          total,
		"unreadcounts": counts,
	})
}
