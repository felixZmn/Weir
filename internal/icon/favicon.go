package icon

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
)

const faviconTarget = 32

// FaviconURL chooses the icon a website page names. An empty result means
// the page named none; the caller then uses /favicon.ico on that origin.
func FaviconURL(page []byte, pageURL string) string {
	if len(page) > maxIconBytes {
		page = page[:maxIconBytes]
	}
	z := html.NewTokenizer(bytes.NewReader(page))
	inHead := false
	var links []iconLink
	order := 0
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		tok := z.Token()
		switch strings.ToLower(tok.Data) {
		case "head":
			if tt == html.StartTagToken {
				inHead = true
			}
			if tt == html.EndTagToken {
				inHead = false
			}
		case "link":
			if !inHead || tt == html.EndTagToken {
				continue
			}
			if link, ok := readIconLink(tok, order); ok {
				links = append(links, link)
				order++
			}
		}
	}
	if href := pickIcon(links); href != "" {
		return resolve(pageURL, href)
	}
	return ""
}

// RootFavicon is the conventional icon at the origin root.
func RootFavicon(pageOrOrigin string) string {
	origin := Origin(pageOrOrigin)
	if origin == "" {
		return ""
	}
	return origin + "/favicon.ico"
}

type iconLink struct {
	href    string
	dist    int
	square  bool
	any     bool
	hasSize bool
	relIcon bool
	order   int
}

func readIconLink(tok html.Token, order int) (iconLink, bool) {
	rel := strings.ToLower(attr(tok, "rel"))
	href := strings.TrimSpace(attr(tok, "href"))
	if href == "" {
		return iconLink{}, false
	}
	rels := strings.Fields(rel)
	relIcon := false
	apple := false
	for _, r := range rels {
		if r == "icon" {
			relIcon = true
		}
		if r == "apple-touch-icon" || strings.HasPrefix(r, "apple-touch-icon-") {
			apple = true
		}
	}
	if !relIcon && !apple {
		return iconLink{}, false
	}
	link := iconLink{href: href, relIcon: relIcon, order: order, dist: 1 << 30}
	sizes := strings.ToLower(strings.TrimSpace(attr(tok, "sizes")))
	if sizes == "" {
		return link, true
	}
	link.hasSize = true
	if sizes == "any" {
		link.any = true
		link.square = true
		link.dist = 0
		return link, true
	}
	best := 1 << 30
	for _, part := range strings.Fields(sizes) {
		w, h, ok := parseSize(part)
		if !ok {
			continue
		}
		if w == h {
			link.square = true
			d := w - faviconTarget
			if d < 0 {
				d = -d
			}
			if d < best {
				best = d
			}
		}
	}
	if link.square {
		link.dist = best
	}
	return link, true
}

func parseSize(s string) (int, int, bool) {
	w, h, ok := strings.Cut(s, "x")
	if !ok {
		return 0, 0, false
	}
	wi, ok1 := atoi(w)
	hi, ok2 := atoi(h)
	if !ok1 || !ok2 || wi <= 0 || hi <= 0 {
		return 0, 0, false
	}
	return wi, hi, true
}

func atoi(s string) (int, bool) {
	n := 0
	if s == "" {
		return 0, false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}

func pickIcon(links []iconLink) string {
	best := -1
	for i, link := range links {
		if !link.any && !link.square {
			continue
		}
		if best < 0 || betterIcon(link, links[best]) {
			best = i
		}
	}
	if best >= 0 {
		return links[best].href
	}
	for _, link := range links {
		if link.relIcon && !link.hasSize {
			return link.href
		}
	}
	if len(links) > 0 {
		return links[0].href
	}
	return ""
}

func betterIcon(a, b iconLink) bool {
	if a.any != b.any {
		return a.any
	}
	if a.dist != b.dist {
		return a.dist < b.dist
	}
	return a.order < b.order
}

func attr(tok html.Token, name string) string {
	for _, a := range tok.Attr {
		if strings.EqualFold(a.Key, name) {
			return a.Val
		}
	}
	return ""
}
