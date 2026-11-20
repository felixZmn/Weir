package parse

import (
	"strings"
	"testing"
	"time"
)

func rss(extra string) string {
	return `<?xml version="1.0"?><rss version="2.0" xmlns:sy="http://purl.org/rss/1.0/modules/syndication/"><channel><title>t</title>` +
		extra + `<item><guid>g</guid><title>a</title></item></channel></rss>`
}

func TestHints(t *testing.T) {
	_, hints, err := ParseDocument([]byte(rss("<ttl>60</ttl>")))
	if err != nil {
		t.Fatal(err)
	}
	if hints.DocumentInterval != time.Hour {
		t.Fatalf("ttl %s", hints.DocumentInterval)
	}

	_, hints, err = ParseDocument([]byte(rss(`<sy:updatePeriod>hourly</sy:updatePeriod><sy:updateFrequency>2</sy:updateFrequency>`)))
	if err != nil {
		t.Fatal(err)
	}
	if hints.DocumentInterval != 30*time.Minute {
		t.Fatalf("syndication %s", hints.DocumentInterval)
	}

	_, hints, err = ParseDocument([]byte(rss(`<ttl>60</ttl><sy:updatePeriod>daily</sy:updatePeriod>`)))
	if err != nil {
		t.Fatal(err)
	}
	if hints.DocumentInterval != 24*time.Hour {
		t.Fatalf("longer signal %s", hints.DocumentInterval)
	}

	for _, extra := range []string{"<ttl>0</ttl>", "<ttl>soon</ttl>", "<ttl>-3</ttl>"} {
		_, hints, err = ParseDocument([]byte(rss(extra)))
		if err != nil {
			t.Fatal(err)
		}
		if hints.DocumentInterval != 0 {
			t.Fatalf("%s set %s", extra, hints.DocumentInterval)
		}
	}

	_, hints, err = ParseDocument([]byte(rss("<skipHours><hour>0</hour></skipHours>")))
	if err != nil {
		t.Fatal(err)
	}
	if hints.SkipHours&1 != 1 {
		t.Fatalf("hour bit %#b", hints.SkipHours)
	}

	_, hints, err = ParseDocument([]byte(rss("<skipDays><day>Saturday</day></skipDays>")))
	if err != nil {
		t.Fatal(err)
	}
	if hints.SkipDays&(1<<5) == 0 {
		t.Fatalf("saturday bit %#b", hints.SkipDays)
	}

	var hours, days strings.Builder
	hours.WriteString("<skipHours>")
	for h := 0; h < 24; h++ {
		hours.WriteString("<hour>" + itoa(h) + "</hour>")
	}
	hours.WriteString("</skipHours>")
	days.WriteString("<skipDays>")
	for _, name := range []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"} {
		days.WriteString("<day>" + name + "</day>")
	}
	days.WriteString("</skipDays>")
	_, hints, err = ParseDocument([]byte(rss(hours.String() + days.String())))
	if err != nil {
		t.Fatal(err)
	}
	if !hints.HasSkip || hints.SkipHours != 0 || hints.SkipDays != 0 {
		t.Fatalf("under one hour: %+v", hints)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [2]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
