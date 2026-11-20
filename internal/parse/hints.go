package parse

import (
	"encoding/xml"
	"strconv"
	"strings"
	"time"
)

// Hints are publisher signals read from the feed document.
// DocumentInterval is zero when the document has no valid signal.
// HasSkip is true when the document carried a skip list, even if that list
// was ignored because it left less than one hour per week.
type Hints struct {
	DocumentInterval time.Duration
	HasSkip          bool
	SkipHours        int32
	SkipDays         int32
}

func scanHints(body []byte) Hints {
	dec := xml.NewDecoder(strings.NewReader(string(body)))
	var hints Hints
	var inHours, inDays bool
	var sawHours, sawDays bool
	var ttlMin int
	var sawTTL bool
	var period string
	freq := 1
	var sawPeriod, sawFreq bool
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "skipHours":
				inHours = true
				sawHours = true
			case "skipDays":
				inDays = true
				sawDays = true
			case "hour":
				if inHours {
					if h, ok := readInt(dec); ok && h >= 0 && h <= 23 {
						hints.SkipHours |= 1 << uint(h)
					}
				}
			case "day":
				if inDays {
					if s, ok := readText(dec); ok {
						if bit, known := dayBit(s); known {
							hints.SkipDays |= 1 << uint(bit)
						}
					}
				}
			case "ttl":
				if n, ok := readInt(dec); ok {
					sawTTL = true
					ttlMin = n
				} else {
					sawTTL = true
					ttlMin = 0
				}
			case "updatePeriod":
				if s, ok := readText(dec); ok {
					sawPeriod = true
					period = strings.ToLower(strings.TrimSpace(s))
				}
			case "updateFrequency":
				if n, ok := readInt(dec); ok {
					sawFreq = true
					freq = n
				}
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "skipHours":
				inHours = false
			case "skipDays":
				inDays = false
			}
		}
	}
	var doc time.Duration
	have := false
	if sawTTL && ttlMin >= 1 && ttlMin <= 43200 {
		doc = time.Duration(ttlMin) * time.Minute
		have = true
	}
	if sawPeriod {
		if !sawFreq || freq < 1 {
			if !sawFreq {
				freq = 1
			}
		}
		if d, ok := syndicationInterval(period, freq); ok && (!have || d > doc) {
			doc = d
			have = true
		}
	}
	if have {
		hints.DocumentInterval = doc
	}
	if sawHours || sawDays {
		hints.HasSkip = true
		if allowedSkipHours(hints.SkipHours, hints.SkipDays) < 1 {
			hints.SkipHours = 0
			hints.SkipDays = 0
		}
	}
	return hints
}

func readText(dec *xml.Decoder) (string, bool) {
	var b strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", false
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
		case xml.EndElement:
			return strings.TrimSpace(b.String()), true
		case xml.StartElement:
			_ = dec.Skip()
		}
	}
}

func readInt(dec *xml.Decoder) (int, bool) {
	s, ok := readText(dec)
	if !ok || s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return n, true
}

func dayBit(s string) (int, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "monday":
		return 0, true
	case "tuesday":
		return 1, true
	case "wednesday":
		return 2, true
	case "thursday":
		return 3, true
	case "friday":
		return 4, true
	case "saturday":
		return 5, true
	case "sunday":
		return 6, true
	default:
		return 0, false
	}
}

func syndicationInterval(period string, freq int) (time.Duration, bool) {
	if freq < 1 {
		return 0, false
	}
	var base time.Duration
	switch period {
	case "hourly":
		base = time.Hour
	case "daily":
		base = 24 * time.Hour
	case "weekly":
		base = 7 * 24 * time.Hour
	case "monthly":
		base = 30 * 24 * time.Hour
	case "yearly":
		base = 365 * 24 * time.Hour
	default:
		return 0, false
	}
	d := base / time.Duration(freq)
	if d < time.Minute || d > 30*24*time.Hour {
		return 0, false
	}
	return d, true
}

func allowedSkipHours(hours, days int32) int {
	n := 0
	for d := 0; d < 7; d++ {
		if days&(1<<uint(d)) != 0 {
			continue
		}
		for h := 0; h < 24; h++ {
			if hours&(1<<uint(h)) == 0 {
				n++
			}
		}
	}
	return n
}
