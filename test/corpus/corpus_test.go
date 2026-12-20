package corpus_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/felix/weir/internal/parse"
)

func TestCorpusFormats(t *testing.T) {
	files := []string{"rss2.xml", "atom.xml", "jsonfeed.json"}
	for _, f := range files {
		t.Run(f, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join("testdata", f))
			if err != nil {
				t.Fatal(err)
			}
			items, _, err := parse.ParseDocument(b)
			if err != nil {
				t.Fatal(err)
			}
			if len(items) < 1 {
				t.Fatal("expected items")
			}
			if items[0].Key == "" {
				t.Fatal("empty key")
			}
		})
	}
}
