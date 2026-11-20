package opml

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/felix/weir/internal/urlhash"
)

const maxFeedOutlines = 2000
const maxDepth = 32

// Candidate is one feed the file can add.
type Candidate struct {
	URL     string
	Title   string
	Website string
	Folder  string
}

// Document is a parsed subscription list before the caller splits
// feeds they already follow.
type Document struct {
	Feeds   []Candidate
	Folders []string
	Skipped int
}

var (
	errNotOPML = errors.New("file is not an OPML subscription list")
	errTooMany = errors.New("file has more than 2000 feeds")
	errEmpty   = errors.New("file contains no feeds and no folders")
)

type frame struct {
	isFeed     bool
	insideFeed bool
	path       []string
	emptyName  string
	trackEmpty bool
	children   int
}

// Parse walks an OPML subscription list. It does not fetch addresses.
func Parse(data []byte) (*Document, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var started, sawOPML bool
	inBody := 0
	var stack []frame
	doc := &Document{}
	seen := map[string]bool{}
	xmlCount := 0

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errNotOPML
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if !started {
				started = true
				if el.Name.Local != "opml" {
					return nil, errNotOPML
				}
				sawOPML = true
				continue
			}
			switch el.Name.Local {
			case "body":
				inBody++
				continue
			case "outline":
				if inBody == 0 {
					continue
				}
			default:
				continue
			}
			if len(stack) > 0 {
				stack[len(stack)-1].children++
			}
			parentPath := []string{}
			insideFeed := false
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parentPath = parent.path
				insideFeed = parent.isFeed || parent.insideFeed
			}
			depth := len(stack) + 1
			xmlURL := strings.TrimSpace(attr(el, "xmlUrl"))
			if xmlURL != "" {
				xmlCount++
				if xmlCount > maxFeedOutlines {
					return nil, errTooMany
				}
			}
			skip := depth > maxDepth || insideFeed
			isFeed := xmlURL != ""
			path := append([]string{}, parentPath...)
			emptyName := ""
			trackEmpty := false
			if !skip && isFeed {
				title := displayName(attr(el, "title"), attr(el, "text"))
				folder := strings.Join(parentPath, " / ")
				if folder == "" {
					folder = strings.TrimSpace(attr(el, "category"))
				}
				norm, nerr := urlhash.Normalize(xmlURL)
				tooLong := utf8.RuneCountInString(title) > 200 || utf8.RuneCountInString(folder) > 200
				if nerr != nil || seen[norm] || tooLong {
					skip = true
					if nerr == nil {
						seen[norm] = true
					}
				} else {
					seen[norm] = true
					website := strings.TrimSpace(attr(el, "htmlUrl"))
					if website != "" {
						if _, werr := urlhash.Normalize(website); werr != nil {
							website = ""
						}
					}
					doc.Feeds = append(doc.Feeds, Candidate{
						URL:     xmlURL,
						Title:   title,
						Website: website,
						Folder:  folder,
					})
					addFolder(doc, folder)
				}
			}
			if !skip && !isFeed {
				seg := displayName(attr(el, "title"), attr(el, "text"))
				if seg != "" {
					path = append(path, seg)
					name := strings.Join(path, " / ")
					if utf8.RuneCountInString(name) > 200 {
						skip = true
					} else {
						trackEmpty = true
						emptyName = name
					}
				}
			}
			if skip {
				doc.Skipped++
			}
			stack = append(stack, frame{
				isFeed:     isFeed,
				insideFeed: insideFeed,
				path:       path,
				emptyName:  emptyName,
				trackEmpty: trackEmpty && !skip,
				children:   0,
			})
		case xml.EndElement:
			switch el.Name.Local {
			case "body":
				if inBody > 0 {
					inBody--
				}
			case "outline":
				if len(stack) == 0 {
					continue
				}
				done := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if done.trackEmpty && done.children == 0 {
					addFolder(doc, done.emptyName)
				}
			}
		}
	}
	if !sawOPML {
		return nil, errNotOPML
	}
	if len(doc.Feeds) == 0 && len(doc.Folders) == 0 {
		return nil, errEmpty
	}
	return doc, nil
}

func displayName(title, text string) string {
	if name := strings.TrimSpace(title); name != "" {
		return name
	}
	return strings.TrimSpace(text)
}

func attr(el xml.StartElement, name string) string {
	for _, a := range el.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

func addFolder(doc *Document, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	for _, existing := range doc.Folders {
		if existing == name {
			return
		}
	}
	doc.Folders = append(doc.Folders, name)
}
