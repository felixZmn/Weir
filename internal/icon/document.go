package icon

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/url"
	"strings"
)

const (
	KindFeedIcon    = "feed-icon"
	KindFeedLogo    = "feed-logo"
	KindSiteFavicon = "site-favicon"
	KindHostFavicon = "host-favicon"
)

// Candidate is one picture named by the feed document.
type Candidate struct {
	Kind     string
	URL      string
	Embedded bool
	Data     []byte
}

// StoredCandidate is the replay list kept with the feed. Embedded pictures
// are not fetched again.
type StoredCandidate struct {
	Kind     string `json:"kind"`
	URL      string `json:"url,omitempty"`
	Embedded bool   `json:"embedded,omitempty"`
}

// ScanDocument returns feed-icon then feed-logo, plus the website the
// document names. Item and entry icons are ignored. A data: image is embedded.
func ScanDocument(body []byte, feedURL string) (candidates []Candidate, website string) {
	body = bytes.TrimPrefix(bytes.TrimSpace(body), []byte("\ufeff"))
	if len(body) == 0 {
		return nil, ""
	}
	if body[0] == '{' {
		return scanJSON(body, feedURL)
	}
	return scanXML(body, feedURL)
}

func scanJSON(body []byte, feedURL string) ([]Candidate, string) {
	var doc struct {
		Favicon string `json:"favicon"`
		Icon    string `json:"icon"`
		Home    string `json:"home_page_url"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, ""
	}
	var small, large []Candidate
	if c, ok := one(KindFeedIcon, doc.Favicon, feedURL); ok {
		small = append(small, c)
	}
	if c, ok := one(KindFeedLogo, doc.Icon, feedURL); ok {
		large = append(large, c)
	}
	return append(small, large...), resolve(feedURL, doc.Home)
}

func scanXML(body []byte, feedURL string) ([]Candidate, string) {
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		if strings.EqualFold(charset, "utf-8") || charset == "" {
			return input, nil
		}
		return nil, io.ErrUnexpectedEOF
	}
	type frame struct {
		local string
		href  string
		rel   string
		typ   string
	}
	var stack []frame
	var text strings.Builder
	itemDepth := -1
	depth := 0
	var small, large []Candidate
	var website string
	take := func(kind, raw string, into *[]Candidate) {
		if len(*into) > 0 {
			return
		}
		if c, ok := one(kind, raw, feedURL); ok {
			*into = append(*into, c)
		}
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if itemDepth < 0 && (el.Name.Local == "item" || el.Name.Local == "entry") {
				itemDepth = depth
			}
			fr := frame{local: el.Name.Local}
			if el.Name.Local == "link" {
				fr.href = xmlAttr(el, "href")
				fr.rel = xmlAttr(el, "rel")
				fr.typ = xmlAttr(el, "type")
			}
			stack = append(stack, fr)
			text.Reset()
			depth++
		case xml.CharData:
			text.Write(el)
		case xml.EndElement:
			depth--
			raw := strings.TrimSpace(text.String())
			var fr frame
			if len(stack) > 0 {
				fr = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
			}
			parent := ""
			if len(stack) > 0 {
				parent = stack[len(stack)-1].local
			}
			if itemDepth < 0 {
				switch el.Name.Local {
				case "icon":
					take(KindFeedIcon, raw, &small)
				case "logo":
					take(KindFeedLogo, raw, &large)
				case "url":
					if parent == "image" {
						take(KindFeedLogo, raw, &large)
					}
				case "link":
					if website == "" {
						website = websiteFromLink(fr.href, fr.rel, fr.typ, raw, feedURL)
					}
				}
			}
			if itemDepth == depth {
				itemDepth = -1
			}
			text.Reset()
		}
	}
	return append(small, large...), website
}

func websiteFromLink(href, rel, typ, text, feedURL string) string {
	if href != "" {
		rel = strings.ToLower(rel)
		if strings.Contains(rel, "self") {
			return ""
		}
		typ = strings.ToLower(typ)
		if typ != "" && !strings.Contains(typ, "html") {
			return ""
		}
		if rel != "" && !strings.Contains(rel, "alternate") {
			return ""
		}
		return resolve(feedURL, href)
	}
	if text == "" || strings.Contains(text, " ") {
		return ""
	}
	return resolve(feedURL, text)
}

func xmlAttr(el xml.StartElement, name string) string {
	for _, a := range el.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

func one(kind, raw, feedURL string) (Candidate, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Candidate{}, false
	}
	if strings.HasPrefix(strings.ToLower(raw), "data:") {
		b, ok := decodeData(raw)
		if !ok {
			return Candidate{}, false
		}
		return Candidate{Kind: kind, Embedded: true, Data: b}, true
	}
	return Candidate{Kind: kind, URL: resolve(feedURL, raw)}, true
}

func resolve(base, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	if u.IsAbs() {
		if u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "data" {
			return ""
		}
		return u.String()
	}
	b, err := url.Parse(base)
	if err != nil || b.Scheme == "" || b.Host == "" {
		return ""
	}
	return b.ResolveReference(u).String()
}

func decodeData(raw string) ([]byte, bool) {
	comma := strings.Index(raw, ",")
	if comma < 0 {
		return nil, false
	}
	meta := raw[len("data:"):comma]
	payload := raw[comma+1:]
	if strings.Contains(strings.ToLower(meta), ";base64") {
		b, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			b, err = base64.RawStdEncoding.DecodeString(payload)
		}
		return b, err == nil && len(b) > 0
	}
	s, err := url.PathUnescape(payload)
	if err != nil {
		return nil, false
	}
	return []byte(s), len(s) > 0
}

// Origin is scheme://host for an absolute http(s) URL.
func Origin(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}
