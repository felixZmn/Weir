package api_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

var (
	reNumericFeed = regexp.MustCompile(`^feed/[1-9][0-9]*$`)
	reItemTag     = regexp.MustCompile(`^tag:google\.com,2005:reader/item/[0-9a-f]{16}$`)
	reAuthLine    = regexp.MustCompile(`^(SID|Auth)=[A-Za-z0-9_]+/[0-9a-f]+$`)
)

type wireFixture struct {
	Client    string `json:"client"`
	Operation string `json:"operation"`
	Request   struct {
		Method   string            `json:"method"`
		Path     string            `json:"path"`
		Query    map[string]string `json:"query"`
		Headers  map[string]string `json:"headers"`
		BodyForm map[string]string `json:"bodyForm"`
	} `json:"request"`
	Response struct {
		Status   int               `json:"status"`
		Headers  map[string]string `json:"headers"`
		BodyText string            `json:"bodyText"`
		BodyJSON json.RawMessage   `json:"bodyJSON"`
	} `json:"response"`
}

func greaderFixtureRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("no caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "testdata", "greader"))
}

func TestGreaderFixturesPresent(t *testing.T) {
	root := greaderFixtureRoot(t)
	for _, client := range []string{"netnewswire", "reeder"} {
		dir := filepath.Join(root, client)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		jsonCount := 0
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
				jsonCount++
			}
		}
		if jsonCount == 0 {
			t.Fatalf("empty %s (no *.json fixtures)", dir)
		}
	}
}

func TestGreaderFixturesShapes(t *testing.T) {
	root := greaderFixtureRoot(t)
	requiredOps := map[string]bool{
		"clientlogin":       false,
		"token":             false,
		"subscription-list": false,
		"unread-count":      false,
		"edit-tag":          false,
		"unsubscribe":       false,
	}
	// stream covered by either stream-contents or stream-items-ids
	streamSeen := map[string]bool{"netnewswire": false, "reeder": false}

	for _, client := range []string{"netnewswire", "reeder"} {
		dir := filepath.Join(root, client)
		seen := map[string]bool{}
		for k := range requiredOps {
			seen[k] = false
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			path := filepath.Join(dir, e.Name())
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			var fx wireFixture
			if err := json.Unmarshal(raw, &fx); err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			if fx.Client != client {
				t.Errorf("%s: client=%q want %q", path, fx.Client, client)
			}
			if fx.Request.Method == "" || fx.Request.Path == "" {
				t.Errorf("%s: missing request method/path", path)
			}
			if fx.Response.Status != 200 {
				t.Errorf("%s: response.status=%d want 200", path, fx.Response.Status)
			}
			switch fx.Operation {
			case "clientlogin":
				seen["clientlogin"] = true
				assertClientLogin(t, path, fx)
			case "token":
				seen["token"] = true
				assertToken(t, path, fx)
			case "subscription-list":
				seen["subscription-list"] = true
				assertSubscriptionList(t, path, fx)
			case "unread-count":
				seen["unread-count"] = true
				assertUnreadCount(t, path, fx)
			case "stream-contents":
				streamSeen[client] = true
				assertStreamContents(t, path, fx)
			case "stream-items-ids":
				streamSeen[client] = true
				assertStreamItemIDs(t, path, fx)
			case "edit-tag":
				seen["edit-tag"] = true
				assertEditTag(t, path, fx)
			case "unsubscribe":
				seen["unsubscribe"] = true
				assertUnsubscribe(t, path, fx)
			default:
				t.Errorf("%s: unknown operation %q", path, fx.Operation)
			}
			assertAuthHeaderWhenNeeded(t, path, fx)
		}
		for op, ok := range seen {
			if !ok {
				t.Errorf("%s: missing required operation fixture %q", client, op)
			}
		}
		if !streamSeen[client] {
			t.Errorf("%s: missing stream-contents or stream-items-ids fixture", client)
		}
	}
}

func assertClientLogin(t *testing.T, path string, fx wireFixture) {
	t.Helper()
	body := fx.Response.BodyText
	if body == "" {
		t.Errorf("%s: clientlogin expects bodyText", path)
		return
	}
	if strings.Contains(body, "LSID=") || strings.Contains(body, "expires_in") {
		t.Errorf("%s: ClientLogin must not include LSID or expires_in", path)
	}
	var sid, auth bool
	for _, line := range strings.Split(strings.TrimSpace(body), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !reAuthLine.MatchString(line) {
			t.Errorf("%s: bad ClientLogin line %q (want SID|Auth=id/hex)", path, line)
		}
		if strings.HasPrefix(line, "SID=") {
			sid = true
		}
		if strings.HasPrefix(line, "Auth=") {
			auth = true
		}
	}
	if !sid || !auth {
		t.Errorf("%s: ClientLogin needs both SID and Auth lines", path)
	}
}

func assertToken(t *testing.T, path string, fx wireFixture) {
	t.Helper()
	tok := strings.TrimSpace(fx.Response.BodyText)
	if len(tok) != 57 {
		t.Errorf("%s: edit token length=%d want 57", path, len(tok))
	}
}

func assertSubscriptionList(t *testing.T, path string, fx wireFixture) {
	t.Helper()
	var body struct {
		Subscriptions []struct {
			ID      string `json:"id"`
			Title   string `json:"title"`
			URL     string `json:"url"`
			HTMLURL string `json:"htmlUrl"`
		} `json:"subscriptions"`
	}
	if err := json.Unmarshal(fx.Response.BodyJSON, &body); err != nil {
		t.Errorf("%s: subscription-list bodyJSON: %v", path, err)
		return
	}
	if len(body.Subscriptions) == 0 {
		t.Errorf("%s: expected at least one subscription", path)
		return
	}
	for i, s := range body.Subscriptions {
		if !reNumericFeed.MatchString(s.ID) {
			t.Errorf("%s: subscriptions[%d].id=%q want feed/<numeric>", path, i, s.ID)
		}
		if s.URL == "" {
			t.Errorf("%s: subscriptions[%d] missing url", path, i)
		}
	}
}

func assertUnreadCount(t *testing.T, path string, fx wireFixture) {
	t.Helper()
	var body struct {
		Max          int64 `json:"max"`
		Unreadcounts []struct {
			ID    string `json:"id"`
			Count int64  `json:"count"`
		} `json:"unreadcounts"`
	}
	if err := json.Unmarshal(fx.Response.BodyJSON, &body); err != nil {
		t.Errorf("%s: unread-count bodyJSON: %v", path, err)
		return
	}
	var hasFeed, hasRL bool
	for _, u := range body.Unreadcounts {
		switch {
		case reNumericFeed.MatchString(u.ID):
			hasFeed = true
		case u.ID == "user/-/state/com.google/reading-list":
			hasRL = true
		}
	}
	if !hasFeed || !hasRL {
		t.Errorf("%s: unreadcounts need feed/<numeric> and reading-list entries", path)
	}
}

func assertStreamContents(t *testing.T, path string, fx wireFixture) {
	t.Helper()
	var body struct {
		ID    string `json:"id"`
		Items []struct {
			ID     string `json:"id"`
			Origin struct {
				StreamID string `json:"streamId"`
			} `json:"origin"`
		} `json:"items"`
	}
	if err := json.Unmarshal(fx.Response.BodyJSON, &body); err != nil {
		t.Errorf("%s: stream-contents bodyJSON: %v", path, err)
		return
	}
	if len(body.Items) == 0 {
		t.Errorf("%s: expected at least one item", path)
		return
	}
	for i, it := range body.Items {
		if !reItemTag.MatchString(it.ID) {
			t.Errorf("%s: items[%d].id=%q want tag:…/item/<16hex>", path, i, it.ID)
		}
		if !reNumericFeed.MatchString(it.Origin.StreamID) {
			t.Errorf("%s: items[%d].origin.streamId=%q want feed/<numeric>", path, i, it.Origin.StreamID)
		}
	}
}

func assertStreamItemIDs(t *testing.T, path string, fx wireFixture) {
	t.Helper()
	var body struct {
		ItemRefs []struct {
			ID string `json:"id"`
		} `json:"itemRefs"`
	}
	if err := json.Unmarshal(fx.Response.BodyJSON, &body); err != nil {
		t.Errorf("%s: stream-items-ids bodyJSON: %v", path, err)
		return
	}
	if len(body.ItemRefs) == 0 {
		t.Errorf("%s: expected at least one itemRef", path)
		return
	}
	for i, ref := range body.ItemRefs {
		if _, err := strconv.ParseInt(ref.ID, 10, 64); err != nil {
			t.Errorf("%s: itemRefs[%d].id=%q want decimal string", path, i, ref.ID)
		}
	}
}

func assertEditTag(t *testing.T, path string, fx wireFixture) {
	t.Helper()
	if fx.Request.BodyForm["T"] == "" {
		t.Errorf("%s: edit-tag requires bodyForm.T", path)
	}
	if len(fx.Request.BodyForm["T"]) != 57 {
		t.Errorf("%s: T length=%d want 57", path, len(fx.Request.BodyForm["T"]))
	}
	if fx.Request.BodyForm["i"] == "" {
		t.Errorf("%s: edit-tag requires bodyForm.i", path)
	}
	a := fx.Request.BodyForm["a"]
	r := fx.Request.BodyForm["r"]
	if a == "" && r == "" {
		t.Errorf("%s: edit-tag requires a or r tag", path)
	}
	if strings.TrimSpace(fx.Response.BodyText) != "OK" {
		t.Errorf("%s: edit-tag response bodyText want OK got %q", path, fx.Response.BodyText)
	}
}

func assertUnsubscribe(t *testing.T, path string, fx wireFixture) {
	t.Helper()
	if fx.Request.BodyForm["T"] == "" {
		t.Errorf("%s: unsubscribe requires bodyForm.T", path)
	}
	if fx.Request.BodyForm["ac"] != "unsubscribe" {
		t.Errorf("%s: ac=%q want unsubscribe", path, fx.Request.BodyForm["ac"])
	}
	s := fx.Request.BodyForm["s"]
	if !reNumericFeed.MatchString(s) && !strings.HasPrefix(s, "feed/") {
		t.Errorf("%s: s=%q want feed/…", path, s)
	}
	if strings.TrimSpace(fx.Response.BodyText) != "OK" {
		t.Errorf("%s: unsubscribe response bodyText want OK got %q", path, fx.Response.BodyText)
	}
}

func assertAuthHeaderWhenNeeded(t *testing.T, path string, fx wireFixture) {
	t.Helper()
	if fx.Operation == "clientlogin" {
		return
	}
	auth := fx.Request.Headers["Authorization"]
	if !strings.HasPrefix(auth, "GoogleLogin auth=") {
		t.Errorf("%s: Authorization=%q want GoogleLogin auth=…", path, auth)
	}
}
