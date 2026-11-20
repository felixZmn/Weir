package opml

import (
	"strings"
	"testing"
)

func TestParseNestedFolders(t *testing.T) {
	doc := mustParse(t, `
<opml version="2.0"><body>
  <outline text="News">
    <outline text="World">
      <outline text="World" xmlUrl="https://example.com/w.xml"/>
    </outline>
    <outline text="Direct" xmlUrl="https://example.com/d.xml"/>
  </outline>
</body></opml>`)
	if folderOf(doc, "https://example.com/w.xml") != "News / World" {
		t.Fatalf("nested folder=%q", folderOf(doc, "https://example.com/w.xml"))
	}
	if folderOf(doc, "https://example.com/d.xml") != "News" {
		t.Fatalf("direct folder=%q", folderOf(doc, "https://example.com/d.xml"))
	}
	if len(doc.Folders) != 2 {
		t.Fatalf("folders=%v", doc.Folders)
	}
}

func TestParseEmptyFolders(t *testing.T) {
	doc := mustParse(t, `<opml><body><outline text="Empty" title="Empty"/></body></opml>`)
	if len(doc.Feeds) != 0 || len(doc.Folders) != 1 || doc.Folders[0] != "Empty" {
		t.Fatalf("doc=%+v", doc)
	}
	if _, err := Parse([]byte(`<opml><body></body></opml>`)); err == nil || err.Error() != "file contains no feeds and no folders" {
		t.Fatalf("empty err=%v", err)
	}
}

func TestParseBlankSegment(t *testing.T) {
	doc := mustParse(t, `
<opml><body>
  <outline text="News">
    <outline text="  ">
      <outline text="Child" xmlUrl="https://example.com/c.xml"/>
    </outline>
  </outline>
</body></opml>`)
	if folderOf(doc, "https://example.com/c.xml") != "News" {
		t.Fatalf("folder=%q", folderOf(doc, "https://example.com/c.xml"))
	}
}

func TestParseDisplayNameAndWebsite(t *testing.T) {
	doc := mustParse(t, `
<opml><body>
  <outline title="  T  " text="X" xmlUrl="https://example.com/a.xml" htmlUrl="https://example.com/"/>
  <outline text="  X  " xmlUrl="https://example.com/b.xml"/>
  <outline xmlUrl="https://example.com/c.xml"/>
</body></opml>`)
	if got := feed(doc, "https://example.com/a.xml"); got.Title != "T" || got.Website != "https://example.com/" {
		t.Fatalf("titled=%+v", got)
	}
	if got := feed(doc, "https://example.com/b.xml"); got.Title != "X" {
		t.Fatalf("text=%+v", got)
	}
	if got := feed(doc, "https://example.com/c.xml"); got.Title != "" {
		t.Fatalf("untitled=%+v", got)
	}
}

func TestParseSkips(t *testing.T) {
	long := strings.Repeat("é", 201)
	doc := mustParse(t, `
<opml><body>
  <outline text="Keep" xmlUrl="https://example.com/keep.xml"/>
  <outline text="Bad" xmlUrl="ftp://example.com/a.xml"/>
  <outline text="Site" xmlUrl="https://example.com/site.xml" htmlUrl="ftp://example.com/"/>
  <outline text="`+long+`" xmlUrl="https://example.com/long.xml"/>
  <outline text="First" xmlUrl="https://example.com/dup.xml"/>
  <outline text="Second" xmlUrl="https://example.com/dup.xml/"/>
</body></opml>`)
	if feed(doc, "https://example.com/keep.xml").URL == "" {
		t.Fatal("missing keep")
	}
	if feed(doc, "ftp://example.com/a.xml").URL != "" {
		t.Fatal("kept non-http")
	}
	got := feed(doc, "https://example.com/site.xml")
	if got.URL == "" || got.Website != "" {
		t.Fatalf("bad htmlUrl=%+v", got)
	}
	if feed(doc, "https://example.com/long.xml").URL != "" {
		t.Fatal("kept long name")
	}
	if n := countURL(doc, "https://example.com/dup.xml") + countURL(doc, "https://example.com/dup.xml/"); n != 1 {
		t.Fatalf("dup count=%d", n)
	}
	if doc.Skipped < 3 {
		t.Fatalf("skipped=%d", doc.Skipped)
	}
}

func TestParseFeedChildrenAreNotFolders(t *testing.T) {
	doc := mustParse(t, `
<opml><body>
  <outline text="Parent" xmlUrl="https://example.com/parent.xml">
    <outline text="Nope">
      <outline text="Inner" xmlUrl="https://example.com/inner.xml"/>
    </outline>
  </outline>
</body></opml>`)
	if len(doc.Feeds) != 1 || doc.Feeds[0].URL != "https://example.com/parent.xml" {
		t.Fatalf("feeds=%+v", doc.Feeds)
	}
	if len(doc.Folders) != 0 {
		t.Fatalf("folders=%v", doc.Folders)
	}
	if doc.Skipped < 2 {
		t.Fatalf("skipped=%d", doc.Skipped)
	}
}

func TestParseChildCountsTowardCap(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<opml><body><outline text="Parent" xmlUrl="https://example.com/parent.xml">`)
	for i := 0; i < 2000; i++ {
		b.WriteString(`<outline text="C" xmlUrl="https://example.com/c` + itoa(i) + `.xml"/>`)
	}
	b.WriteString(`</outline></body></opml>`)
	if _, err := Parse([]byte(b.String())); err == nil || err.Error() != "file has more than 2000 feeds" {
		t.Fatalf("child cap err=%v", err)
	}
}

func TestParseCategory(t *testing.T) {
	doc := mustParse(t, `
<opml><body>
  <outline text="Top" xmlUrl="https://example.com/top.xml" category="News, World"/>
  <outline text="News">
    <outline text="Inside" xmlUrl="https://example.com/in.xml" category="Ignored"/>
  </outline>
</body></opml>`)
	if folderOf(doc, "https://example.com/top.xml") != "News, World" {
		t.Fatalf("category=%q", folderOf(doc, "https://example.com/top.xml"))
	}
	if folderOf(doc, "https://example.com/in.xml") != "News" {
		t.Fatalf("inside=%q", folderOf(doc, "https://example.com/in.xml"))
	}
}

func TestParseVersionsAndRoot(t *testing.T) {
	for _, body := range []string{
		`<opml version="1.0"><body><outline text="E"/></body></opml>`,
		`<opml version="2.0"><body><outline text="E"/></body></opml>`,
		`<opml><body><outline text="E"/></body></opml>`,
	} {
		if _, err := Parse([]byte(body)); err != nil {
			t.Fatalf("%s: %v", body, err)
		}
	}
	if _, err := Parse([]byte(`<rss></rss>`)); err == nil || err.Error() != "file is not an OPML subscription list" {
		t.Fatalf("root err=%v", err)
	}
}

func TestParseFeedCap(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<opml><body>`)
	for i := 0; i < 2001; i++ {
		b.WriteString(`<outline text="F" xmlUrl="https://example.com/f`)
		b.WriteString(strings.Repeat("x", 0))
		b.WriteString(itoa(i))
		b.WriteString(`.xml"/>`)
	}
	b.WriteString(`</body></opml>`)
	if _, err := Parse([]byte(b.String())); err == nil || err.Error() != "file has more than 2000 feeds" {
		t.Fatalf("cap err=%v", err)
	}
}

func TestParseDepth(t *testing.T) {
	var deep strings.Builder
	for i := 0; i < 32; i++ {
		deep.WriteString(`<outline text="L">`)
	}
	deep.WriteString(`<outline text="Deep" xmlUrl="https://example.com/deep.xml"/>`)
	for i := 0; i < 32; i++ {
		deep.WriteString(`</outline>`)
	}
	doc := mustParse(t, `<opml><body><outline text="Keep" xmlUrl="https://example.com/keep.xml"/>`+deep.String()+`</body></opml>`)
	if feed(doc, "https://example.com/deep.xml").URL != "" {
		t.Fatal("kept deep feed")
	}
	if feed(doc, "https://example.com/keep.xml").URL == "" {
		t.Fatal("missing keep")
	}
	if doc.Skipped == 0 {
		t.Fatal("expected a skip")
	}

	var cap strings.Builder
	cap.WriteString(`<opml><body>`)
	for i := 0; i < 32; i++ {
		cap.WriteString(`<outline text="L">`)
	}
	for i := 0; i < 2001; i++ {
		cap.WriteString(`<outline text="D" xmlUrl="https://example.com/d` + itoa(i) + `.xml"/>`)
	}
	for i := 0; i < 32; i++ {
		cap.WriteString(`</outline>`)
	}
	cap.WriteString(`</body></opml>`)
	if _, err := Parse([]byte(cap.String())); err == nil || err.Error() != "file has more than 2000 feeds" {
		t.Fatalf("deep cap err=%v", err)
	}
}

func TestParseAmpersand(t *testing.T) {
	doc := mustParse(t, `<opml><body><outline text="A &amp; B"/></body></opml>`)
	if len(doc.Folders) != 1 || doc.Folders[0] != "A & B" {
		t.Fatalf("folders=%v", doc.Folders)
	}
}

func mustParse(t *testing.T, raw string) *Document {
	t.Helper()
	doc, err := Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func feed(doc *Document, url string) Candidate {
	for _, item := range doc.Feeds {
		if item.URL == url {
			return item
		}
	}
	return Candidate{}
}

func folderOf(doc *Document, url string) string {
	return feed(doc, url).Folder
}

func countURL(doc *Document, url string) int {
	n := 0
	for _, item := range doc.Feeds {
		if item.URL == url {
			n++
		}
	}
	return n
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
