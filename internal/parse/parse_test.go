package parse

import "testing"

func TestItemKeyPrefersGUID(t *testing.T) {
	body := []byte(`<?xml version="1.0"?>
<rss version="2.0"><channel><title>t</title>
<item><guid>g-1</guid><link>https://x/a</link><title>A</title></item>
</channel></rss>`)
	items, _, err := ParseDocument(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Key != "g-1" {
		t.Fatalf("%+v", items)
	}
}

func TestItemKeyFallsBackToLink(t *testing.T) {
	body := []byte(`<?xml version="1.0"?>
<rss version="2.0"><channel><title>t</title>
<item><link>https://x/b</link><title>B</title></item>
</channel></rss>`)
	items, _, err := ParseDocument(body)
	if err != nil {
		t.Fatal(err)
	}
	if items[0].Key != "https://x/b" {
		t.Fatalf("key=%s", items[0].Key)
	}
}
