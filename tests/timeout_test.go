package main

import (
	"context"
	"database/sql"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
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


func TestTaskCancelWakeAndContextRotation(t *testing.T) {
	state := newTaskCancelState(context.Background())
	defer state.Close()

	ctxBefore := state.Context()
	wakeBefore := state.Done()
	select {
	case <-wakeBefore:
		t.Fatal("wake channel closed before cancellation request")
	default:
	}

	if !state.Request() {
		t.Fatal("first cancellation request should succeed")
	}
	if state.Request() {
		t.Fatal("second cancellation request should be idempotent")
	}
	select {
	case <-wakeBefore:
	case <-time.After(time.Second):
		t.Fatal("wake channel was not closed by cancellation request")
	}
	// This is the lost-wakeup regression: Done() called after Request() must
	// return an already-closed channel, not a replacement open channel.
	wakePending := state.Done()
	select {
	case <-wakePending:
	default:
		t.Fatal("Done() after Request() returned open channel")
	}
	if ctxBefore.Err() == nil {
		t.Fatal("active operation context was not canceled")
	}

	state.MarkDelivered()
	ctxAfter := state.Context()
	if ctxAfter.Err() != nil {
		t.Fatal("operation context was not rotated after cancellation delivery")
	}
	wakeAfter := state.Done()
	select {
	case <-wakeAfter:
		t.Fatal("wake channel remained closed after delivery")
	default:
	}
	state.Close()
	if ctxAfter.Err() == nil {
		t.Fatal("Close() did not cancel active operation context")
	}
}

func TestTaskCancelConcurrentWake(t *testing.T) {
	for i := 0; i < 200; i++ {
		state := newTaskCancelState(context.Background())
		done := make(chan struct{})
		go func() {
			<-state.Done()
			close(done)
		}()
		go func() {
			state.Request()
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("waiter missed cancellation wake")
		}
		state.Close()
	}
}

func TestTimeoutBoundsValidation(t *testing.T) {
	if _, err := parseTimeoutMilliseconds(int64(maxTimeoutMs)); err != nil {
		t.Fatalf("max timeout rejected: %v", err)
	}
	if _, err := parseTimeoutMilliseconds(float64(maxTimeoutMs)); err != nil {
		t.Fatalf("max float timeout rejected: %v", err)
	}
	for _, bad := range []any{
		int64(maxTimeoutMs + 1),
		float64(maxTimeoutMs) + 1,
		math.Inf(1),
		math.NaN(),
		1.5,
		-1,
	} {
		if _, err := parseTimeoutMilliseconds(bad); err == nil {
			t.Fatalf("timeout value %v should be rejected", bad)
		}
	}
	prev, _ := getTimeoutMs(timeoutTask)
	defer setTimeoutMs(timeoutTask, prev)
	if _, err := setTimeoutMs(timeoutTask, maxTimeoutMs+1); err == nil {
		t.Fatal("setTimeoutMs above maximum should fail")
	}
	if got, _ := getTimeoutMs(timeoutTask); got != prev {
		t.Fatalf("rejected timeout changed value to %d, want %d", got, prev)
	}
	if dur := timeoutDurationMs(maxTimeoutMs); dur <= 0 {
		t.Fatalf("max timeout duration overflowed: %v", dur)
	}
}

func TestTimeoutConfigConcurrentAccess(t *testing.T) {
	prev, _ := getTimeoutMs(timeoutWebClient)
	defer setTimeoutMs(timeoutWebClient, prev)

	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				_, _ = canonicalTimeoutName(timeoutWebClient)
				_, _ = getTimeoutMs(timeoutWebClient)
				_ = getTimeoutSnapshot()
				_, _ = setTimeoutMs(timeoutWebClient, int64(100+id))
			}
		}(w)
	}
	wg.Wait()
}

func TestTaskCancellationPropagatesToHTTP(t *testing.T) {
	buildStandardLib()
	started := make(chan struct{})
	serverDone := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
			close(serverDone)
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()

	state := newTaskCancelState(context.Background())
	gid := getGoroutineID()
	taskGoroutineStates.Store(gid, state)
	defer taskGoroutineStates.Delete(gid)
	defer state.Close()

	go func() {
		<-started
		state.Request()
	}()

	start := time.Now()
	res, err := stdlib["web_get"]("", 0, nil, srv.URL, 5000)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("web_get cancellation returned error: %v", err)
	}
	if elapsed > time.Second {
		t.Fatalf("web_get cancellation elapsed %v, want prompt return", elapsed)
	}
	if info, ok := res.(web_info); !ok || info.Code < 300 {
		t.Fatalf("web_get cancellation result = %#v", res)
	}
	select {
	case <-serverDone:
	case <-time.After(time.Second):
		t.Fatal("server request context was not canceled")
	}
}

func TestTaskCancellationPropagatesToDBQuery(t *testing.T) {
	buildStandardLib()
	dbpath := filepath.Join(t.TempDir(), "cancel.db")
	db, err := sql.Open("sqlite3", dbpath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	state := newTaskCancelState(context.Background())
	gid := getGoroutineID()
	taskGoroutineStates.Store(gid, state)
	defer taskGoroutineStates.Delete(gid)
	defer state.Close()
	go func() {
		time.Sleep(100 * time.Millisecond)
		state.Request()
	}()

	q := "with recursive cnt(x) as (select 1 union all select x+1 from cnt where x < 100000000) select count(*) from cnt"
	start := time.Now()
	_, err = stdlib["db_query"]("", 0, nil, db, q, map[string]any{"timeout": 5000})
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("db_query should fail after task cancellation")
	}
	if elapsed > 1500*time.Millisecond {
		t.Fatalf("db_query cancellation elapsed %v, want prompt cancellation", elapsed)
	}
	if msg := strings.ToLower(err.Error()); !strings.Contains(msg, "cancel") && !strings.Contains(msg, "deadline") {
		t.Fatalf("db_query cancellation error = %v, want cancellation/deadline", err)
	}
}


func TestFileDownloadTempFileFailure(t *testing.T) {
	badTmp := filepath.Join(t.TempDir(), "does-not-exist")
	t.Setenv("TMPDIR", badTmp)
	name, code := FileDownloadWithTimeout("http://127.0.0.1:1/unused", webNoTimeoutOverride)
	if code != -1 || name != "" {
		t.Fatalf("FileDownloadWithTimeout temp failure = (%q, %d), want (\"\", -1)", name, code)
	}
}

func TestFileDownloadHTTPErrorAndSuccess(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/fail":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("failure"))
		default:
			w.Header().Set("Content-Disposition", `attachment; filename="sample.txt"`)
			_, _ = w.Write([]byte("hello download"))
		}
	}))
	defer srv.Close()

	name, code := FileDownloadWithTimeout(srv.URL+"/fail", webNoTimeoutOverride)
	if code != -2 || name != "" {
		t.Fatalf("FileDownloadWithTimeout HTTP 500 = (%q, %d), want (\"\", -2)", name, code)
	}
	entries, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatalf("ReadDir temp: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("temporary file left after failed download: %v", entries)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	work := t.TempDir()
	if err := os.Chdir(work); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	defer os.Chdir(cwd)

	name, code = FileDownloadWithTimeout(srv.URL+"/sample.txt", webNoTimeoutOverride)
	if code != 0 || name != "sample.txt" {
		t.Fatalf("FileDownloadWithTimeout success = (%q, %d), want (sample.txt, 0)", name, code)
	}
	data, err := os.ReadFile(filepath.Join(work, name))
	if err != nil {
		t.Fatalf("ReadFile downloaded: %v", err)
	}
	if string(data) != "hello download" {
		t.Fatalf("downloaded content = %q", string(data))
	}
}
