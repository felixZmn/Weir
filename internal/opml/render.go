package opml

import (
	"bytes"
	"encoding/xml"
	"net/url"
	"sort"
	"strings"
)

// Entry is one subscription to write into an OPML file.
type Entry struct {
	URL     string
	Title   string
	Website string
	Folder  string
}

// FeedLabel matches the reader label in web/src/lib/feed-label.ts.
// library is the stored feed addresses, including this one.
func FeedLabel(title, rawURL string, library []string) string {
	if strings.TrimSpace(title) != "" {
		return strings.TrimSpace(title)
	}
	host, path, ok := hostAndFirstSegment(rawURL)
	if !ok {
		return rawURL
	}
	shares := 0
	for _, item := range library {
		other, _, otherOK := hostAndFirstSegment(item)
		if otherOK && other == host {
			shares++
		}
	}
	if shares > 1 && path != "" {
		return host + "/" + path
	}
	return host
}

func hostAndFirstSegment(raw string) (host, path string, ok bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", "", false
	}
	host = strings.ToLower(u.Hostname())
	if host == "" {
		return "", "", false
	}
	port := u.Port()
	scheme := strings.ToLower(u.Scheme)
	if port != "" && !((scheme == "http" && port == "80") || (scheme == "https" && port == "443")) {
		host = host + ":" + port
	}
	for _, part := range strings.Split(u.EscapedPath(), "/") {
		if part != "" {
			path = part
			break
		}
	}
	return host, path, true
}

type outline struct {
	Text     string    `xml:"text,attr"`
	Title    string    `xml:"title,attr"`
	Type     string    `xml:"type,attr,omitempty"`
	XMLURL   string    `xml:"xmlUrl,attr,omitempty"`
	HTMLURL  string    `xml:"htmlUrl,attr,omitempty"`
	Children []outline `xml:"outline,omitempty"`
}

type document struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Head    struct {
		Title string `xml:"title"`
	} `xml:"head"`
	Body struct {
		Outlines []outline `xml:"outline,omitempty"`
	} `xml:"body"`
}

// Render writes an OPML 2.0 subscription list. It does not include articles.
func Render(folders []string, feeds []Entry) ([]byte, error) {
	library := make([]string, len(feeds))
	for i, feed := range feeds {
		library[i] = feed.URL
	}
	byFolder := map[string][]outline{}
	for _, feed := range feeds {
		label := FeedLabel(feed.Title, feed.URL, library)
		item := outline{
			Text:   label,
			Title:  label,
			Type:   "rss",
			XMLURL: feed.URL,
		}
		if strings.TrimSpace(feed.Website) != "" {
			item.HTMLURL = strings.TrimSpace(feed.Website)
		}
		byFolder[feed.Folder] = append(byFolder[feed.Folder], item)
	}
	names := append([]string{}, folders...)
	seen := map[string]bool{}
	for _, name := range names {
		seen[name] = true
	}
	for name := range byFolder {
		if name != "" && !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
	}
	sort.Strings(names)
	var body []outline
	for _, name := range names {
		children := byFolder[name]
		sort.Slice(children, func(i, j int) bool { return children[i].Text < children[j].Text })
		body = append(body, outline{Text: name, Title: name, Children: children})
	}
	unfiled := byFolder[""]
	sort.Slice(unfiled, func(i, j int) bool { return unfiled[i].Text < unfiled[j].Text })
	body = append(body, unfiled...)
	doc := document{Version: "2.0"}
	doc.Head.Title = "Weir subscriptions"
	doc.Body.Outlines = body
	var buf bytes.Buffer
	enc := xml.NewEncoder(&buf)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
