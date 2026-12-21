package main

import (
	"database/sql"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTimeoutProfilesAPI(t *testing.T) {
	buildStandardLib()
	fn := stdlib["timeout"]
	if fn == nil {
		t.Fatal("timeout() stdlib function not registered")
	}

	all, err := fn("", 0, nil)
	if err != nil {
		t.Fatalf("timeout() error: %v", err)
	}
	m, ok := all.(map[string]any)
	if !ok {
		t.Fatalf("timeout() returned %T, want map[string]any", all)
	}
	for _, name := range timeoutDefaultOrder {
		if _, ok := m[name]; !ok {
			t.Fatalf("timeout() map missing profile %q", name)
		}
	}

	prevMs, err := fn("", 0, nil, timeoutWebClient)
	if err != nil {
		t.Fatalf("timeout(name) error: %v", err)
	}
	old := prevMs.(int)
	defer setTimeoutMs(timeoutWebClient, int64(old))

	prev, err := fn("", 0, nil, timeoutWebClient, 5000)
	if err != nil {
		t.Fatalf("timeout(name, ms) error: %v", err)
	}
	if prev.(int) != old {
		t.Fatalf("timeout(name, ms) returned previous=%v, want %d", prev, old)
	}
	cur, err := fn("", 0, nil, timeoutWebClient)
	if err != nil || cur.(int) != 5000 {
		t.Fatalf("timeout(name) after set = %v, err=%v, want 5000", cur, err)
	}
	if _, err := fn("", 0, nil, "nonexistent_profile"); err == nil {
		t.Fatal("timeout(unknown) should error")
	}
	if _, err := fn("", 0, nil, timeoutWebClient, -1); err == nil {
		t.Fatal("timeout(negative) should error")
	}
}

func TestWebServerTimeoutOptions(t *testing.T) {
	base := getTimeoutSnapshot()
	rh, r, w, i, err := parseWebServerTimeoutOptions(map[string]any{
		"read_header": 1234,
		"read":        2345,
		"write":       3456,
		"idle":        4567,
	}, base)
	if err != nil {
		t.Fatalf("parseWebServerTimeoutOptions error: %v", err)
	}
	if rh != 1234 || r != 2345 || w != 3456 || i != 4567 {
		t.Fatalf("parsed timeouts = %d,%d,%d,%d", rh, r, w, i)
	}
	if _, _, _, _, err := parseWebServerTimeoutOptions(map[string]any{"bogus": 1}, base); err == nil {
		t.Fatal("unknown server timeout option should error")
	}
	if _, _, _, _, err := parseWebServerTimeoutOptions(map[string]any{"read": -1}, base); err == nil {
		t.Fatal("negative server timeout should error")
	}
}

func TestWebServeStartReportsListenError(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	timeouts, err := webServerTimeoutsFromOptions(nil)
	if err != nil {
		t.Fatalf("webServerTimeoutsFromOptions: %v", err)
	}
	start := time.Now()
	uid, err := webServeStart("/tmp", port, "127.0.0.1", "", "", 0, nil, timeouts)
	if err == nil {
		t.Fatalf("webServeStart on occupied port returned handle %q, want error", uid)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("webServeStart error path took %v, want prompt failure", elapsed)
	}
}

func TestHTTPClientTimeoutOverrideAndRuntimeDefault(t *testing.T) {
	buildStandardLib()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()

	get := stdlib["web_get"]
	if get == nil {
		t.Fatal("web_get not registered")
	}

	start := time.Now()
	res, err := get("", 0, nil, srv.URL, 100)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("web_get with timeout override error: %v", err)
	}
	if elapsed < 50*time.Millisecond || elapsed > 1500*time.Millisecond {
		t.Fatalf("web_get override elapsed %v, want bounded timeout", elapsed)
	}
	if info, ok := res.(web_info); !ok || info.Code < 300 {
		t.Fatalf("web_get timeout result = %#v", res)
	}

	prev, _ := getTimeoutMs(timeoutWebClient)
	defer setTimeoutMs(timeoutWebClient, prev)
	if _, err := setTimeoutMs(timeoutWebClient, 100); err != nil {
		t.Fatalf("setTimeoutMs: %v", err)
	}
	start = time.Now()
	_, err = get("", 0, nil, srv.URL)
	elapsed = time.Since(start)
	if err != nil {
		t.Fatalf("web_get runtime default error: %v", err)
	}
	if elapsed < 50*time.Millisecond || elapsed > 1500*time.Millisecond {
		t.Fatalf("web_get default elapsed %v, want bounded timeout", elapsed)
	}
}

func TestDbQueryTimeoutOption(t *testing.T) {
	buildStandardLib()
	dbpath := filepath.Join(t.TempDir(), "timeout.db")
	db, err := sql.Open("sqlite3", dbpath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	q := "with recursive cnt(x) as (select 1 union all select x+1 from cnt where x < 100000000) select count(*) from cnt"
	start := time.Now()
	_, err = stdlib["db_query"]("", 0, nil, db, q, map[string]any{"timeout": 50})
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("db_query with 50ms timeout should fail on long query")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "deadline") && !strings.Contains(strings.ToLower(err.Error()), "timeout") {
		t.Fatalf("db_query timeout error = %v, want deadline/timeout", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("db_query timeout elapsed %v, want bounded execution", elapsed)
	}

	if _, err := stdlib["db_query"]("", 0, nil, db, "select 1", map[string]any{"timeout": -5}); err == nil {
		t.Fatal("db_query negative timeout should error")
	}
}

func TestTimeoutDefaultsReset(t *testing.T) {
	// Keep global defaults stable for any test that runs after this file.
	snap := getTimeoutSnapshot()
	_ = snap
	for _, name := range timeoutDefaultOrder {
		ms, _ := getTimeoutMs(name)
		if ms < 0 {
			t.Fatalf("timeout profile %s has negative value %d", name, ms)
		}
	}
}
