package greader

import (
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/felix/weir/internal/api/feedbridge"
	"github.com/felix/weir/internal/urlhash"
	"github.com/google/uuid"
)

// SubscriptionEdit handles subscribe/unsubscribe/edit.
func (a *API) SubscriptionEdit(w http.ResponseWriter, r *http.Request) {
	if !a.requireEditToken(w, r) {
		return
	}
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	ac := formOrQuery(r, "ac")
	sParam := formOrQuery(r, "s")
	title := strings.TrimSpace(formOrQuery(r, "t"))
	addLabel := formOrQuery(r, "a")
	removeLabel := formOrQuery(r, "r")

	switch ac {
	case "subscribe":
		feedURL, err := a.resolveEditFeedURL(r, p.UserID, sParam, true)
		if err != nil {
			http.Error(w, "Error=Unknown", http.StatusBadRequest)
			return
		}
		if err := a.doSubscribe(r, p.UserID, feedURL, title, addLabel); err != nil {
			slog.Error("greader subscribe", "err", err)
			http.Error(w, "Error=Unknown", http.StatusBadRequest)
			return
		}
	case "unsubscribe":
		feedURL, err := a.resolveEditFeedURL(r, p.UserID, sParam, false)
		if err != nil || feedURL == "" {
			writePlain(w, http.StatusOK, "OK")
			return
		}
		if err := a.doUnsubscribe(r, p.UserID, feedURL); err != nil {
			slog.Error("greader unsubscribe", "err", err)
			http.Error(w, "Error=Unknown", http.StatusBadRequest)
			return
		}
	case "edit":
		subs, _ := a.Store.ListSubscriptionsByUser(r.Context(), p.UserID)
		sub := resolveSubscriptionFromStream(sParam, subs)
		if sub == nil {
			// Also accept bare URL.
			if u, ok := ParseFeedStreamID(sParam); ok {
				sub = subForURL(subs, u)
			} else if !strings.HasPrefix(sParam, "feed/") {
				sub = subForURL(subs, sParam)
			}
		}
		if sub == nil {
			writePlain(w, http.StatusOK, "OK") // success no-op
			return
		}
		if title != "" {
			if _, err := a.Store.UpdateSubscriptionTitle(r.Context(), p.UserID, sub.ID, title); err != nil {
				slog.Error("greader edit title", "err", err)
				http.Error(w, "Error=Unknown", http.StatusBadRequest)
				return
			}
		}
		if err := a.applyFolderLabels(r, p.UserID, sub.ID, addLabel, removeLabel); err != nil {
			slog.Error("greader edit folder", "err", err)
			http.Error(w, "Error=Unknown", http.StatusBadRequest)
			return
		}
	default:
		http.Error(w, "Error=Unknown", http.StatusBadRequest)
		return
	}
	writePlain(w, http.StatusOK, "OK")
}

func (a *API) resolveEditFeedURL(r *http.Request, userID uuid.UUID, sParam string, requireURL bool) (string, error) {
	if u, ok := ParseFeedStreamID(sParam); ok {
		return u, nil
	}
	if id, ok := ParseNumericFeedStream(sParam); ok {
		subs, _ := a.Store.ListSubscriptionsByUser(r.Context(), userID)
		if u, ok := resolveFeedURLFromStream("feed/"+strconv.FormatInt(id, 10), subs); ok {
			return u, nil
		}
		if requireURL {
			return "", errInvalidURL
		}
		return "", nil
	}
	return sParam, nil
}

func (a *API) doSubscribe(r *http.Request, userID uuid.UUID, raw, title, addLabel string) error {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errInvalidURL
	}
	normalized, feedName, err := urlhash.NameFromURL(raw)
	if err != nil {
		return err
	}
	var folderID *uuid.UUID
	if label := parseLabelName(addLabel); label != "" {
		f, err := a.Store.EnsureFolderByName(r.Context(), userID, label)
		if err != nil {
			return err
		}
		folderID = &f.ID
	}
	var titlePtr *string
	if title != "" {
		titlePtr = &title
	}
	_, _, err = a.Store.CreateSubscriptionWithMeta(r.Context(), userID, raw, normalized, feedName, folderID, titlePtr, nil)
	if err != nil {
		return err
	}
	if a.Bridge == nil {
		return errBridge
	}
	if _, _, err := a.Bridge.EnsureFeed(r.Context(), raw); err != nil {
		return err
	}
	return nil
}

func (a *API) doUnsubscribe(r *http.Request, userID uuid.UUID, raw string) error {
	sub, err := a.Store.GetSubscriptionByUserFeedURL(r.Context(), userID, raw)
	if err != nil {
		return err
	}
	if sub == nil {
		return nil // success no-op / isolation
	}
	normalized, deleted, err := a.Store.DeleteSubscriptionByIDForUser(r.Context(), userID, sub.ID)
	if err != nil {
		return err
	}
	if !deleted {
		return nil
	}
	n, err := a.Store.CountSubscriptionsByNormalizedURL(r.Context(), normalized)
	if err != nil {
		return err
	}
	if n == 0 && a.Bridge != nil {
		crCount, err := feedbridge.CountCRSubscriptions(r.Context(), a.Bridge.Client, a.Bridge.Namespace, normalized)
		if err != nil {
			return err
		}
		if crCount == 0 {
			if err := a.Bridge.DeleteFeed(r.Context(), urlhash.Name(normalized)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *API) applyFolderLabels(r *http.Request, userID, subID uuid.UUID, addLabel, removeLabel string) error {
	if rem := parseLabelName(removeLabel); rem != "" {
		sub, err := a.Store.GetSubscriptionByIDForUser(r.Context(), userID, subID)
		if err != nil || sub == nil {
			return err
		}
		if sub.FolderID != nil {
			f, err := a.Store.GetFolderByIDForUser(r.Context(), userID, *sub.FolderID)
			if err != nil {
				return err
			}
			if f != nil && f.Name == rem {
				if _, err := a.Store.SetSubscriptionFolder(r.Context(), userID, subID, nil); err != nil {
					return err
				}
			}
		}
	}
	if add := parseLabelName(addLabel); add != "" {
		f, err := a.Store.EnsureFolderByName(r.Context(), userID, add)
		if err != nil {
			return err
		}
		if _, err := a.Store.SetSubscriptionFolder(r.Context(), userID, subID, &f.ID); err != nil {
			return err
		}
	}
	return nil
}

func parseLabelName(stream string) string {
	stream = strings.TrimSpace(stream)
	const p = "user/-/label/"
	if strings.HasPrefix(stream, p) {
		return strings.TrimSpace(strings.TrimPrefix(stream, p))
	}
	// Also accept user/<id>/label/Name
	if i := strings.Index(stream, "/label/"); i >= 0 && strings.HasPrefix(stream, "user/") {
		return strings.TrimSpace(stream[i+len("/label/"):])
	}
	return ""
}

var (
	errInvalidURL = errString("invalid url")
	errBridge     = errString("feed control plane unavailable")
)

type errString string

func (e errString) Error() string { return string(e) }
