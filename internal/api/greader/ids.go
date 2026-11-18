package greader

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"github.com/felix/weir/internal/urlhash"
)

const itemIDPrefix = "tag:google.com,2005:reader/item/"

// EncodeItemID maps items.id to the long tag: form used in stream contents.
func EncodeItemID(id int64) string {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(id))
	return itemIDPrefix + hex.EncodeToString(b[:])
}

// EncodeItemRefID maps items.id to the decimal string FreshRSS/FeedMe expect in itemRefs.
func EncodeItemRefID(id int64) string {
	return strconv.FormatInt(id, 10)
}

// DecodeItemID parses a greader item id (tag: hex, bare hex, or decimal) into items.id.
func DecodeItemID(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty item id")
	}
	if strings.HasPrefix(s, itemIDPrefix) {
		h := strings.TrimPrefix(s, itemIDPrefix)
		if len(h) != 16 {
			return 0, fmt.Errorf("invalid item id length")
		}
		b, err := hex.DecodeString(h)
		if err != nil {
			return 0, err
		}
		return int64(binary.BigEndian.Uint64(b)), nil
	}
	// Bare 16-char hex (some clients strip the tag prefix).
	if len(s) == 16 {
		if b, err := hex.DecodeString(s); err == nil {
			return int64(binary.BigEndian.Uint64(b)), nil
		}
	}
	// FreshRSS / FeedMe short form: decimal string.
	if id, err := strconv.ParseInt(s, 10, 64); err == nil {
		return id, nil
	}
	return 0, fmt.Errorf("invalid item id")
}

// FeedNumericID returns a stable positive int64 for a feed URL.
// FreshRSS/Miniflux/FeedMe expect subscription and origin stream ids as feed/<number>,
// not feed/<url> (URL form leaves FeedMe feeds empty after sync).
func FeedNumericID(rawURL string) int64 {
	key := strings.TrimSpace(rawURL)
	if norm, err := urlhash.Normalize(rawURL); err == nil {
		key = norm
	}
	sum := sha256.Sum256([]byte(key))
	n := binary.BigEndian.Uint64(sum[:8]) & 0x7fffffffffffffff
	if n == 0 {
		n = 1
	}
	return int64(n)
}

// FeedStreamID builds the canonical feed/<numeric> stream id (FreshRSS/FeedMe shape).
func FeedStreamID(rawURL string) string {
	return "feed/" + strconv.FormatInt(FeedNumericID(rawURL), 10)
}

// ParseFeedStreamID extracts a URL from feed/<url>, repairing http(s):/ collapse.
// Numeric feed/<id> forms return ok=false (resolve via subscription lookup instead).
func ParseFeedStreamID(s string) (string, bool) {
	const p = "feed/"
	if !strings.HasPrefix(s, p) {
		return "", false
	}
	rest := strings.TrimPrefix(s, p)
	if _, err := strconv.ParseInt(rest, 10, 64); err == nil {
		return "", false
	}
	u := repairCollapsedURL(rest)
	if u == "" || (!strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://")) {
		return "", false
	}
	return u, true
}

// ParseNumericFeedStream extracts the numeric id from feed/<id>.
func ParseNumericFeedStream(s string) (int64, bool) {
	const p = "feed/"
	if !strings.HasPrefix(s, p) {
		return 0, false
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(s, p), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// repairCollapsedURL fixes "https:/host" → "https://host" after path normalization.
func repairCollapsedURL(u string) string {
	u = strings.TrimSpace(u)
	switch {
	case strings.HasPrefix(u, "https://"), strings.HasPrefix(u, "http://"):
		return u
	case strings.HasPrefix(u, "https:/"):
		return "https://" + strings.TrimPrefix(u, "https:/")
	case strings.HasPrefix(u, "http:/"):
		return "http://" + strings.TrimPrefix(u, "http:/")
	default:
		return u
	}
}
