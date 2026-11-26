package icon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
)

const (
	ResultStored = "stored"
	ResultKept   = "kept"
	ResultAbsent = "absent"
)

// Getter fetches one http(s) URL. A non-picture or refused address returns an error.
type Getter interface {
	Get(ctx context.Context, rawURL string) ([]byte, error)
}

// Row is the picture and replay list for one feed.
type Row struct {
	Content    []byte
	MediaType  string
	SourceKind string
	SourceURL  string
	Hash       string
	WebsiteURL string
	Candidates []StoredCandidate
}

// Collect reads a full document when replay is false, or walks prev.Candidates
// when replay is true. A failed candidate is skipped. The returned row is what
// should be saved; Hash is empty when no picture is stored.
func Collect(ctx context.Context, get Getter, feedURL string, body []byte, prev *Row, replay bool) (Row, string) {
	if replay {
		return replayCandidates(ctx, get, prev)
	}
	cands, website := ScanDocument(body, feedURL)
	var stored []StoredCandidate
	var found *foundPic
	for _, c := range cands {
		if ctx.Err() != nil {
			break
		}
		stored = append(stored, storeCand(c))
		if found != nil {
			continue
		}
		if pic, ok := take(ctx, get, c); ok {
			found = &pic
		}
	}
	if found == nil && ctx.Err() == nil && website != "" {
		if c, pic, ok := favicon(ctx, get, website, KindSiteFavicon); ok {
			stored = append(stored, storeCand(c))
			found = &pic
		} else if c.URL != "" || c.Embedded {
			stored = append(stored, storeCand(c))
		}
	}
	feedOrigin := Origin(feedURL)
	webOrigin := Origin(website)
	if found == nil && ctx.Err() == nil && feedOrigin != "" && feedOrigin != webOrigin {
		if c, pic, ok := favicon(ctx, get, feedOrigin, KindHostFavicon); ok {
			stored = append(stored, storeCand(c))
			found = &pic
		} else if c.URL != "" {
			stored = append(stored, storeCand(c))
		}
	}
	row := Row{WebsiteURL: website, Candidates: stored}
	if found != nil {
		row.Content = found.data
		row.MediaType = found.media
		row.SourceKind = found.kind
		row.SourceURL = found.url
		row.Hash = hashBytes(found.data)
	}
	return finish(row, prev)
}

func replayCandidates(ctx context.Context, get Getter, prev *Row) (Row, string) {
	if prev == nil {
		return Row{}, ResultAbsent
	}
	if prev.SourceURL == "" && (prev.SourceKind == KindFeedIcon || prev.SourceKind == KindFeedLogo) && len(prev.Content) > 0 {
		row := *prev
		return finish(row, prev)
	}
	row := *prev
	var found *foundPic
	for _, c := range prev.Candidates {
		if ctx.Err() != nil {
			break
		}
		if c.Embedded {
			continue
		}
		pic, ok := take(ctx, get, Candidate{Kind: c.Kind, URL: c.URL})
		if !ok {
			continue
		}
		found = &pic
		break
	}
	if found != nil {
		row.Content = found.data
		row.MediaType = found.media
		row.SourceKind = found.kind
		row.SourceURL = found.url
		row.Hash = hashBytes(found.data)
	}
	return finish(row, prev)
}

func finish(row Row, prev *Row) (Row, string) {
	if len(row.Content) == 0 {
		if prev != nil && len(prev.Content) > 0 {
			row.Content = prev.Content
			row.MediaType = prev.MediaType
			row.SourceKind = prev.SourceKind
			row.SourceURL = prev.SourceURL
			row.Hash = prev.Hash
			return row, ResultKept
		}
		return row, ResultAbsent
	}
	if prev != nil && prev.Hash == row.Hash && prev.Hash != "" {
		return row, ResultKept
	}
	return row, ResultStored
}

type foundPic struct {
	data  []byte
	media string
	kind  string
	url   string
}

func favicon(ctx context.Context, get Getter, page, kind string) (Candidate, foundPic, bool) {
	pageURL := page
	if Origin(page) == page {
		pageURL = page + "/"
	}
	body, err := get.Get(ctx, pageURL)
	if err != nil {
		ico := RootFavicon(page)
		c := Candidate{Kind: kind, URL: ico}
		if pic, ok := take(ctx, get, c); ok {
			return c, pic, true
		}
		return c, foundPic{}, false
	}
	chosen := FaviconURL(body, pageURL)
	if chosen == "" {
		chosen = RootFavicon(pageURL)
	}
	c := Candidate{Kind: kind, URL: chosen}
	if pic, ok := take(ctx, get, c); ok {
		return c, pic, true
	}
	return c, foundPic{}, false
}

func take(ctx context.Context, get Getter, c Candidate) (foundPic, bool) {
	var body []byte
	if c.Embedded {
		body = c.Data
	} else {
		if !httpURL(c.URL) {
			return foundPic{}, false
		}
		var err error
		body, err = get.Get(ctx, c.URL)
		if err != nil || len(body) == 0 {
			return foundPic{}, false
		}
	}
	media, err := Validate(body)
	if err != nil {
		return foundPic{}, false
	}
	url := ""
	if !c.Embedded {
		url = c.URL
	}
	return foundPic{data: body, media: media, kind: c.Kind, url: url}, true
}

func httpURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

func storeCand(c Candidate) StoredCandidate {
	if c.Embedded {
		return StoredCandidate{Kind: c.Kind, Embedded: true}
	}
	return StoredCandidate{Kind: c.Kind, URL: c.URL}
}

func hashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
