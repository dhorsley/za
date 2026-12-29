package main

import (
	"database/sql"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func init() {
	buildStandardLib()
}

func TestDbInitUnknownEngine(t *testing.T) {
	t.Setenv("ZA_DB_ENGINE", "oracle")
	t.Setenv("ZA_DB_HOST", "localhost")
	t.Setenv("ZA_DB_PORT", "1521")
	t.Setenv("ZA_DB_USER", "u")
	t.Setenv("ZA_DB_PASS", "p")

	got, err := stdlib["db_init"]("", 0, nil, "schema")
	if err == nil {
		t.Fatalf("db_init with unknown engine returned nil error (got %v)", got)
	}
	if !strings.Contains(err.Error(), "unsupported DB engine") {
		t.Errorf("db_init error = %q, want mention of unsupported engine", err.Error())
	}
}

func TestDbInitMissingEngine(t *testing.T) {
	prev, had := os.LookupEnv("ZA_DB_ENGINE")
	os.Unsetenv("ZA_DB_ENGINE")
	defer func() {
		if had {
			os.Setenv("ZA_DB_ENGINE", prev)
		}
	}()

	got, err := stdlib["db_init"]("", 0, nil, "schema")
	if err == nil {
		t.Fatalf("db_init with no engine set returned nil error (got %v)", got)
	}
	if !strings.Contains(err.Error(), "No DB engine specified") {
		t.Errorf("db_init error = %q, want mention of missing engine", err.Error())
	}
}

func TestDbInitSqlite3(t *testing.T) {
	t.Setenv("ZA_DB_ENGINE", "sqlite3")

	got, err := stdlib["db_init"]("", 0, nil, ":memory:")
	if err != nil {
		t.Fatalf("db_init with sqlite3 failed: %v", err)
	}
	if got == nil {
		t.Fatal("db_init with sqlite3 returned nil handle")
	}

	if _, err := stdlib["db_close"]("", 0, nil, got); err != nil {
		t.Errorf("db_close failed: %v", err)
	}
}

func TestDbOpenMySQLOptionsValidation(t *testing.T) {
	if stdlib["db_open"] == nil {
		buildStandardLib()
	}
	if _, err := stdlib["db_open"]("", 0, nil, "mariadb", "", map[string]any{}); err == nil || !strings.Contains(err.Error(), "host is required") {
		t.Fatalf("mariadb missing host error = %v", err)
	}
	if _, err := stdlib["db_open"]("", 0, nil, "mysql", "", map[string]any{"host": "127.0.0.1", "port": 0, "user": "u", "database": "d"}); err == nil || !strings.Contains(err.Error(), "port") {
		t.Fatalf("mysql invalid port error = %v", err)
	}
	if _, err := stdlib["db_open"]("", 0, nil, "mysql", "", map[string]any{"host": "127.0.0.1", "user": "", "database": "d"}); err == nil || !strings.Contains(err.Error(), "user is required") {
		t.Fatalf("mysql missing user error = %v", err)
	}
	if _, err := stdlib["db_open"]("", 0, nil, "mysql", "", map[string]any{"host": "127.0.0.1", "user": "u", "database": ""}); err == nil || !strings.Contains(err.Error(), "database is required") {
		t.Fatalf("mysql missing database error = %v", err)
	}
	if _, err := stdlib["db_open"]("", 0, nil, "mysql", "u:p@tcp(127.0.0.1:3306)/d", map[string]any{"read_only": true}); err == nil || !strings.Contains(err.Error(), "read_only is not supported") {
		t.Fatalf("mysql read_only error = %v", err)
	}
}

func TestMySQLConfigTLS(t *testing.T) {
	base := map[string]any{"host": "db.example.com", "port": "3307", "user": "u", "password": "p", "database": "d"}
	cfg, err := dbMySQLConfig(base)
	if err != nil {
		t.Fatalf("default mysql config: %v", err)
	}
	if cfg.TLS != nil || cfg.Addr != "db.example.com:3307" {
		t.Fatalf("default mysql config = TLS:%#v addr:%q", cfg.TLS, cfg.Addr)
	}
	opts := map[string]any{"host": "db.example.com", "user": "u", "database": "d", "tls": "preferred"}
	cfg, err = dbMySQLConfig(opts)
	if err != nil || cfg.TLS == nil || !cfg.TLS.InsecureSkipVerify || !cfg.AllowFallbackToPlaintext || cfg.TLS.MinVersion != 0x0303 {
		t.Fatalf("preferred TLS config = %#v, %v", cfg, err)
	}
	opts["tls"] = "true"
	cfg, err = dbMySQLConfig(opts)
	if err != nil || cfg.TLS == nil || cfg.TLS.InsecureSkipVerify || cfg.TLS.MinVersion != 0x0303 {
		t.Fatalf("verified TLS config = %#v, %v", cfg, err)
	}
	opts["tls_ca"] = filepath.Join(t.TempDir(), "missing-ca.pem")
	if _, err := dbMySQLConfig(opts); err == nil || !strings.Contains(err.Error(), "could not read tls_ca") {
		t.Fatalf("missing tls_ca error = %v", err)
	}
	badCA := filepath.Join(t.TempDir(), "bad-ca.pem")
	if err := os.WriteFile(badCA, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	opts["tls_ca"] = badCA
	if _, err := dbMySQLConfig(opts); err == nil || !strings.Contains(err.Error(), "no valid PEM") {
		t.Fatalf("invalid tls_ca error = %v", err)
	}
	opts = map[string]any{"host": "db.example.com", "user": "u", "database": "d", "tls": "skip-verify", "tls_server_name": "override.example"}
	cfg, err = dbMySQLConfig(opts)
	if err != nil || cfg.TLS == nil || !cfg.TLS.InsecureSkipVerify || cfg.TLS.ServerName != "override.example" {
		t.Fatalf("skip-verify TLS config = %#v, %v", cfg, err)
	}
	opts["tls"] = "bogus"
	if _, err := dbMySQLConfig(opts); err == nil || !strings.Contains(err.Error(), "tls must be one of") {
		t.Fatalf("invalid tls mode error = %v", err)
	}
	opts = map[string]any{"host": "db.example.com", "user": "u", "database": "d", "tls": "false", "tls_ca": "/tmp/ca.pem"}
	if _, err := dbMySQLConfig(opts); err == nil || !strings.Contains(err.Error(), "tls_ca requires tls=true") {
		t.Fatalf("tls_ca with false error = %v", err)
	}
	opts = map[string]any{"socket": "/tmp/mysql.sock", "user": "u", "database": "d", "tls": "preferred"}
	cfg, err = dbMySQLConfig(opts)
	if err != nil || cfg.Net != "unix" || cfg.Addr != "/tmp/mysql.sock" || cfg.TLS != nil {
		t.Fatalf("mysql unix socket config = %#v, %v", cfg, err)
	}
	opts["tls"] = "true"
	if _, err := dbMySQLConfig(opts); err == nil || !strings.Contains(err.Error(), "requires TCP") {
		t.Fatalf("unix socket tls=true error = %v", err)
	}
}

func TestDbOpenExecGridAndReadOnly(t *testing.T) {
	if stdlib["db_open"] == nil || stdlib["db_exec"] == nil {
		buildStandardLib()
	}
	dbpath := filepath.Join(t.TempDir(), "grid.db")
	handle, err := stdlib["db_open"]("", 0, nil, "sqlite", dbpath)
	if err != nil {
		t.Fatalf("db_open sqlite: %v", err)
	}
	dbh, ok := handle.(*sql.DB)
	if !ok {
		t.Fatalf("db_open handle = %T, want *sql.DB", handle)
	}
	defer dbh.Close()
	if _, err := stdlib["db_exec"]("", 0, nil, dbh, "create table items(id integer primary key, name text, qty int, note text)"); err != nil {
		t.Fatalf("db_exec create table: %v", err)
	}
	ins, err := stdlib["db_exec"]("", 0, nil, dbh, "insert into items(name,qty,note) values(?,?,?)", map[string]any{"params": []any{"apple", 3, nil}})
	if err != nil {
		t.Fatalf("db_exec parameterized insert: %v", err)
	}
	insMap, ok := ins.(map[string]any)
	if !ok || insMap["rows_affected"] != int64(1) || insMap["last_insert_id"] != int64(1) {
		t.Fatalf("insert result = %#v", ins)
	}
	if _, err := stdlib["db_exec"]("", 0, nil, dbh, "insert into items(name,qty,note) values(?,?,?)", map[string]any{"params": []any{"banana", 5, ""}}); err != nil {
		t.Fatalf("db_exec second insert: %v", err)
	}

	gridVal, err := stdlib["db_query"]("", 0, nil, dbh, "select id,name,qty,note from items order by id", map[string]any{"format": "grid", "limit": 1})
	if err != nil {
		t.Fatalf("db_query grid: %v", err)
	}
	grid, ok := gridVal.(map[string]any)
	if !ok {
		t.Fatalf("grid result = %T, want map", gridVal)
	}
	cols, _ := grid["columns"].([]string)
	if len(cols) != 4 || cols[0] != "id" || cols[3] != "note" {
		t.Fatalf("grid columns = %#v", grid["columns"])
	}
	if grid["row_count"] != 1 || grid["truncated"] != true {
		t.Fatalf("grid count/truncated = %#v/%#v", grid["row_count"], grid["truncated"])
	}
	rows, _ := grid["rows"].([]any)
	if len(rows) != 1 {
		t.Fatalf("grid rows len = %d", len(rows))
	}
	row, _ := rows[0].([]any)
	if len(row) != 4 || row[0] != int64(1) || row[1] != "apple" || row[2] != int64(3) || row[3] != nil {
		t.Fatalf("grid row = %#v", row)
	}

	emptyVal, err := stdlib["db_query"]("", 0, nil, dbh, "select id,name,note from items where 0", map[string]any{"format": "grid"})
	if err != nil {
		t.Fatalf("db_query empty grid: %v", err)
	}
	empty := emptyVal.(map[string]any)
	emptyCols, _ := empty["columns"].([]string)
	if len(emptyCols) != 3 || emptyCols[1] != "name" || empty["row_count"] != 0 || empty["truncated"] != false {
		t.Fatalf("empty grid = %#v", empty)
	}

	txVal, err := stdlib["db_begin"]("", 0, nil, dbh)
	if err != nil {
		t.Fatalf("db_begin: %v", err)
	}
	tx := txVal.(*sql.Tx)
	if _, err := stdlib["db_exec"]("", 0, nil, tx, "insert into items(name,qty,note) values(?,?,?)", map[string]any{"params": []any{"temp", 1, nil}}); err != nil {
		t.Fatalf("db_exec on tx: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollback: %v", err)
	}

	roVal, err := stdlib["db_open"]("", 0, nil, "sqlite", dbpath, map[string]any{"read_only": true})
	if err != nil {
		t.Fatalf("db_open read-only: %v", err)
	}
	ro := roVal.(*sql.DB)
	defer ro.Close()
	roGrid, err := stdlib["db_query"]("", 0, nil, ro, "select count(*) as n from items", map[string]any{"format": "grid"})
	if err != nil {
		t.Fatalf("read-only query: %v", err)
	}
	roRows := roGrid.(map[string]any)["rows"].([]any)
	if roRows[0].([]any)[0] != int64(2) {
		t.Fatalf("read-only count = %#v", roRows)
	}
	if _, err := stdlib["db_exec"]("", 0, nil, ro, "insert into items(name,qty) values('blocked',1)"); err == nil {
		t.Fatal("read-only db_exec insert unexpectedly succeeded")
	}
	if _, err := stdlib["db_exec"]("", 0, nil, ro, "PRAGMA query_only = OFF"); err != nil {
		t.Fatalf("read-only disable query_only pragma: %v", err)
	}
	if _, err := stdlib["db_exec"]("", 0, nil, ro, "insert into items(name,qty) values('blocked2',1)"); err == nil {
		t.Fatal("read-only db_exec insert succeeded after disabling query_only")
	}
	missing := filepath.Join(t.TempDir(), "missing-readonly.db")
	if _, err := stdlib["db_open"]("", 0, nil, "sqlite", missing, map[string]any{"read_only": true}); err == nil {
		t.Fatal("read-only db_open unexpectedly opened missing database")
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("read-only db_open created missing file: stat err=%v", err)
	}
	spacePath := filepath.Join(t.TempDir(), "read only space.db")
	spaceDB, err := stdlib["db_open"]("", 0, nil, "sqlite", spacePath)
	if err != nil {
		t.Fatalf("create space-path db: %v", err)
	}
	spaceHandle := spaceDB.(*sql.DB)
	if _, err := stdlib["db_exec"]("", 0, nil, spaceHandle, "create table t(x int)"); err != nil {
		t.Fatalf("create space-path table: %v", err)
	}
	spaceHandle.Close()
	spaceRO, err := stdlib["db_open"]("", 0, nil, "sqlite", spacePath, map[string]any{"read_only": true})
	if err != nil {
		t.Fatalf("read-only space-path db: %v", err)
	}
	defer spaceRO.(*sql.DB).Close()
	if _, err := stdlib["db_query"]("", 0, nil, spaceRO, "select count(*) from t", map[string]any{"format": "grid"}); err != nil {
		t.Fatalf("query read-only space-path db: %v", err)
	}
}

func TestDbExportStreamingFormats(t *testing.T) {
	if stdlib["db_export"] == nil {
		buildStandardLib()
	}
	dir := t.TempDir()
	dbpath := filepath.Join(dir, "export.db")
	handle, err := stdlib["db_open"]("", 0, nil, "sqlite", dbpath)
	if err != nil {
		t.Fatalf("db_open: %v", err)
	}
	dbh := handle.(*sql.DB)
	defer dbh.Close()
	if _, err := stdlib["db_exec"]("", 0, nil, dbh, "create table t(id integer, name text, note text)"); err != nil {
		t.Fatal(err)
	}
	if _, err := stdlib["db_exec"]("", 0, nil, dbh, "insert into t values(1,'Ada','line1\nline2, \"quoted\"')"); err != nil {
		t.Fatal(err)
	}
	if _, err := stdlib["db_exec"]("", 0, nil, dbh, "insert into t values(2,'Grace',NULL)"); err != nil {
		t.Fatal(err)
	}
	csvPath := filepath.Join(dir, "out.csv")
	res, err := stdlib["db_export"]("", 0, nil, dbh, "select id,name,note from t order by id", csvPath, map[string]any{"format": "csv"})
	if err != nil {
		t.Fatalf("db_export csv: %v", err)
	}
	m := res.(map[string]any)
	if m["ok"] != true || m["rows"] != int64(2) || m["truncated"] != false {
		t.Fatalf("csv result = %#v", m)
	}
	raw, err := os.ReadFile(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "\"line1\nline2, \"\"quoted\"\"\"") || !strings.Contains(string(raw), ",NULL") {
		t.Fatalf("csv content = %q", string(raw))
	}
	info, err := os.Stat(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("export file mode = %o, want 600", info.Mode().Perm())
	}
	jsonPath := filepath.Join(dir, "out.json")
	res, err = stdlib["db_export"]("", 0, nil, dbh, "select id,name from t order by id", jsonPath, map[string]any{"format": "json"})
	if err != nil {
		t.Fatalf("db_export json: %v", err)
	}
	if res.(map[string]any)["rows"] != int64(2) {
		t.Fatalf("json result = %#v", res)
	}
	jraw, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	jtext := string(jraw)
	if !strings.Contains(jtext, `"columns":["id","name"]`) || !strings.Contains(jtext, `{"id":1,"name":"Ada"}`) {
		t.Fatalf("json content = %q", jtext)
	}
	jsonlPath := filepath.Join(dir, "out.jsonl")
	res, err = stdlib["db_export"]("", 0, nil, dbh, "select id,name from t order by id", jsonlPath, map[string]any{"format": "jsonl", "max_rows": 1})
	if err != nil {
		t.Fatalf("db_export jsonl: %v", err)
	}
	if res.(map[string]any)["rows"] != int64(1) || res.(map[string]any)["truncated"] != true {
		t.Fatalf("jsonl result = %#v", res)
	}
	if entries, _ := filepath.Glob(filepath.Join(dir, ".*.tmp-*")); len(entries) != 0 {
		t.Fatalf("db_export left temp files: %v", entries)
	}
	if _, err := stdlib["db_export"]("", 0, nil, dbh, "select 1", jsonPath, map[string]any{"format": "xml"}); err == nil {
		t.Fatal("db_export accepted invalid format")
	}
}

func TestDbQueryPageServerSidePaging(t *testing.T) {
	if stdlib["db_query_page"] == nil {
		buildStandardLib()
	}
	dir := t.TempDir()
	dbpath := filepath.Join(dir, "page.db")
	handle, err := stdlib["db_open"]("", 0, nil, "sqlite", dbpath)
	if err != nil {
		t.Fatalf("db_open: %v", err)
	}
	dbh := handle.(*sql.DB)
	defer dbh.Close()
	if _, err := stdlib["db_exec"]("", 0, nil, dbh, "create table items(id integer primary key, name text, qty int)"); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 7; i++ {
		if _, err := stdlib["db_exec"]("", 0, nil, dbh, "insert into items(id,name,qty) values(?,?,?)", map[string]any{"params": []any{i, "item-" + strconv.Itoa(i), i}}); err != nil {
			t.Fatal(err)
		}
	}
	page := func(q string, limit, offset int, opts map[string]any) map[string]any {
		args := []any{dbh, q, limit, offset}
		if opts != nil {
			args = append(args, opts)
		}
		res, err := stdlib["db_query_page"]("", 0, nil, args...)
		if err != nil {
			t.Fatalf("db_query_page(limit=%d offset=%d): %v", limit, offset, err)
		}
		return res.(map[string]any)
	}
	asNum := func(v any) int {
		n, _ := strconv.Atoi(fmt.Sprint(v))
		return n
	}
	p1 := page("select id,name from items order by id;", 3, 0, nil)
	if asNum(p1["row_count"]) != 3 || p1["truncated"] != true || p1["has_more"] != true || asNum(p1["offset"]) != 0 {
		t.Fatalf("page 1 = %#v", p1)
	}
	rows1 := p1["rows"].([]any)
	if asNum(rows1[0].([]any)[0]) != 1 || asNum(rows1[2].([]any)[0]) != 3 {
		t.Fatalf("page 1 rows = %#v", rows1)
	}
	p2 := page("select id,name from items order by id", 3, 3, nil)
	if asNum(p2["row_count"]) != 3 || p2["truncated"] != true || p2["has_more"] != true {
		t.Fatalf("page 2 = %#v", p2)
	}
	if got := asNum(p2["rows"].([]any)[0].([]any)[0]); got != 4 {
		t.Fatalf("page 2 first id = %#v, want 4", got)
	}
	p3 := page("select id,name from items order by id", 3, 6, nil)
	if asNum(p3["row_count"]) != 1 || p3["truncated"] != false || p3["has_more"] != false {
		t.Fatalf("page 3 = %#v", p3)
	}
	p4 := page("select id,name from items order by id", 3, 20, nil)
	if asNum(p4["row_count"]) != 0 || p4["truncated"] != false || p4["has_more"] != false {
		t.Fatalf("empty page = %#v", p4)
	}
	pf := page("select id,name from items where qty >= ? order by id", 2, 1, map[string]any{"params": []any{2}})
	if asNum(pf["row_count"]) != 2 || pf["truncated"] != true {
		t.Fatalf("filtered page = %#v", pf)
	}
	first := asNum(pf["rows"].([]any)[0].([]any)[0])
	if first != 3 {
		t.Fatalf("filtered page first id = %#v, want 3", first)
	}
	tx, err := dbh.Begin()
	if err != nil {
		t.Fatal(err)
	}
	res, err := stdlib["db_query_page"]("", 0, nil, tx, "select id from items order by id", 2, 1)
	if err != nil {
		t.Fatalf("db_query_page tx: %v", err)
	}
	txm := res.(map[string]any)
	if asNum(txm["row_count"]) != 2 || asNum(txm["rows"].([]any)[0].([]any)[0]) != 2 {
		t.Fatalf("tx page = %#v", txm)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := stdlib["db_query_page"]("", 0, nil, dbh, "select 1", 0, 0); err == nil {
		t.Fatal("db_query_page accepted zero limit")
	}
	if _, err := stdlib["db_query_page"]("", 0, nil, dbh, "select 1", 1, -1); err == nil {
		t.Fatal("db_query_page accepted negative offset")
	}
	if _, err := stdlib["db_query_page"]("", 0, nil, dbh, "   ;  ", 1, 0); err == nil {
		t.Fatal("db_query_page accepted empty query")
	}
	// Stable ordered paging and rejection of ambiguous bounded/multi-statement queries.
	ordered := page("select id,name from items order by id desc", 3, 0, nil)
	if got := ordered["rows"].([]any)[0].([]any)[0]; got != 7 && fmt.Sprint(got) != "7" {
		t.Fatalf("ordered first page first id = %#v, want 7", got)
	}
	if _, err := stdlib["db_query_page"]("", 0, nil, dbh, "select id from items limit 5", 2, 0); err == nil || !strings.Contains(err.Error(), "LIMIT") {
		t.Fatalf("db_query_page existing LIMIT error = %v", err)
	}
	if _, err := stdlib["db_query_page"]("", 0, nil, dbh, "select 'limit' as x from items", 1, 0); err != nil {
		t.Fatalf("db_query_page rejected string literal containing limit: %v", err)
	}
	if _, err := stdlib["db_query_page"]("", 0, nil, dbh, "select 1; select 2", 1, 0); err == nil {
		t.Fatal("db_query_page accepted multiple statements")
	}
	commentPage := page("select id from items order by id -- trailing comment", 2, 0, nil)
	if asNum(commentPage["row_count"]) != 2 || asNum(commentPage["rows"].([]any)[0].([]any)[0]) != 1 {
		t.Fatalf("paged query with trailing comment = %#v", commentPage)
	}
}

func TestDbExportTSVAndSQLFormats(t *testing.T) {
	if stdlib["db_export"] == nil {
		buildStandardLib()
	}
	dir := t.TempDir()
	dbpath := filepath.Join(dir, "export2.db")
	handle, err := stdlib["db_open"]("", 0, nil, "sqlite", dbpath)
	if err != nil {
		t.Fatal(err)
	}
	dbh := handle.(*sql.DB)
	defer dbh.Close()
	if _, err := stdlib["db_exec"]("", 0, nil, dbh, "create table items(id integer, name text, note text)"); err != nil {
		t.Fatal(err)
	}
	if _, err := stdlib["db_exec"]("", 0, nil, dbh, "insert into items values(1,'Ada','O''Brien'),(2,'Grace',NULL)"); err != nil {
		t.Fatal(err)
	}
	tsvPath := filepath.Join(dir, "out.tsv")
	res, err := stdlib["db_export"]("", 0, nil, dbh, "select id,name,note from items order by id", tsvPath, map[string]any{"format": "tsv"})
	if err != nil {
		t.Fatalf("db_export tsv: %v", err)
	}
	if res.(map[string]any)["format"] != "tsv" || res.(map[string]any)["rows"] != int64(2) {
		t.Fatalf("tsv result = %#v", res)
	}
	raw, err := os.ReadFile(tsvPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "id\tname\tnote\n") || !strings.Contains(text, "1\tAda\tO'Brien\n") || !strings.Contains(text, "2\tGrace\tNULL\n") {
		t.Fatalf("tsv content = %q", text)
	}
	sqlPath := filepath.Join(dir, "out.sql")
	res, err = stdlib["db_export"]("", 0, nil, dbh, "select id,name,note from items order by id", sqlPath, map[string]any{"format": "sql", "table": "items", "quote": "`"})
	if err != nil {
		t.Fatalf("db_export sql: %v", err)
	}
	if res.(map[string]any)["format"] != "sql" || res.(map[string]any)["rows"] != int64(2) {
		t.Fatalf("sql result = %#v", res)
	}
	raw, err = os.ReadFile(sqlPath)
	if err != nil {
		t.Fatal(err)
	}
	text = string(raw)
	if !strings.Contains(text, "INSERT INTO `items` (`id`, `name`, `note`) VALUES (1, 'Ada', 'O''Brien');") ||
		!strings.Contains(text, "INSERT INTO `items` (`id`, `name`, `note`) VALUES (2, 'Grace', NULL);") {
		t.Fatalf("sql content = %q", text)
	}
	if _, err := stdlib["db_export"]("", 0, nil, dbh, "select 1", sqlPath, map[string]any{"format": "sql", "quote": "'"}); err == nil {
		t.Fatal("db_export accepted invalid quote")
	}
	if _, err := stdlib["db_export"]("", 0, nil, dbh, "select 1", sqlPath, map[string]any{"format": "sql", "table": " "}); err == nil {
		t.Fatal("db_export accepted empty table")
	}
}

func TestDbExportSQLDialectLiteralsAndRoundTrip(t *testing.T) {
	if stdlib["db_export"] == nil {
		buildStandardLib()
	}
	dir := t.TempDir()
	dbpath := filepath.Join(dir, "lit.db")
	handle, err := stdlib["db_open"]("", 0, nil, "sqlite", dbpath)
	if err != nil {
		t.Fatal(err)
	}
	dbh := handle.(*sql.DB)
	defer dbh.Close()
	if _, err := stdlib["db_exec"]("", 0, nil, dbh, "create table vals(id integer primary key, txt text, bin blob)"); err != nil {
		t.Fatal(err)
	}
	txt := "O'Brien \\ path\nline\x00end café"
	bin := []byte{0x00, 0x27, 0xFF, 0x5C, 0x0A}
	if _, err := stdlib["db_exec"]("", 0, nil, dbh, "insert into vals(id,txt,bin) values(?,?,?)", map[string]any{"params": []any{1, txt, bin}}); err != nil {
		t.Fatal(err)
	}
	sqlPath := filepath.Join(dir, "out.sql")
	if _, err := stdlib["db_export"]("", 0, nil, dbh, "select id,txt,bin from vals order by id", sqlPath, map[string]any{"format": "sql", "table": "vals", "quote": "\"", "dialect": "sqlite"}); err != nil {
		t.Fatalf("export sqlite sql: %v", err)
	}
	script, err := os.ReadFile(sqlPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(script), "CAST(X'") || !strings.Contains(string(script), "X'0027FF5C0A'") {
		t.Fatalf("sqlite sql literals = %q", string(script))
	}
	// Re-import exported statements into a fresh database.
	freshPath := filepath.Join(dir, "fresh.db")
	freshHandle, err := stdlib["db_open"]("", 0, nil, "sqlite", freshPath)
	if err != nil {
		t.Fatal(err)
	}
	fresh := freshHandle.(*sql.DB)
	defer fresh.Close()
	if _, err := stdlib["db_exec"]("", 0, nil, fresh, "create table vals(id integer primary key, txt text, bin blob)"); err != nil {
		t.Fatal(err)
	}
	if _, err := stdlib["db_exec"]("", 0, nil, fresh, string(script)); err != nil {
		t.Fatalf("re-import sqlite sql: %v", err)
	}
	var origTxtHex, origBinHex, newTxtHex, newBinHex string
	if err := dbh.QueryRow("select hex(txt), hex(bin) from vals where id=1").Scan(&origTxtHex, &origBinHex); err != nil {
		t.Fatal(err)
	}
	if err := fresh.QueryRow("select hex(txt), hex(bin) from vals where id=1").Scan(&newTxtHex, &newBinHex); err != nil {
		t.Fatal(err)
	}
	if origTxtHex != newTxtHex || origBinHex != newBinHex {
		t.Fatalf("roundtrip mismatch: orig=(%s,%s) new=(%s,%s)", origTxtHex, origBinHex, newTxtHex, newBinHex)
	}
	// Dialect-specific literal encoder tests.
	if got := dbExportSQLLiteral("a\\b'c\nd\x00e", "mysql"); got != "CONVERT(X'615C6227630A640065' USING utf8mb4)" {
		t.Fatalf("mysql backslash/control string literal = %q", got)
	}
	if got := dbExportSQLLiteral("O'Brien", "mysql"); got != "'O''Brien'" {
		t.Fatalf("mysql quote literal = %q", got)
	}
	if got := dbExportSQLLiteral("bad\x01ctl", "mysql"); got != "CONVERT(X'6261640163746C' USING utf8mb4)" {
		t.Fatalf("mysql control literal = %q", got)
	}
	if got := dbExportSQLLiteral([]byte{0x00, 0xAB}, "mysql"); got != "X'00AB'" {
		t.Fatalf("mysql binary literal = %q", got)
	}
	if got := dbExportSQLLiteral("a\x00b", "sqlite"); !strings.HasPrefix(got, "CAST(X'") {
		t.Fatalf("sqlite nul literal = %q", got)
	}
	if _, err := stdlib["db_export"]("", 0, nil, dbh, "select 1", sqlPath, map[string]any{"format": "sql", "dialect": "oracle"}); err == nil {
		t.Fatal("db_export accepted invalid dialect")
	}
	if _, err := stdlib["db_export"]("", 0, nil, dbh, "select 1", sqlPath, map[string]any{"format": "sql", "on_nonfinite": "invalid"}); err == nil || !strings.Contains(err.Error(), "on_nonfinite") {
		t.Fatalf("db_export invalid on_nonfinite error = %v", err)
	}
	// Non-finite floats are documented as NULL by default and can be rejected.
	if got, err := dbExportSQLLiteralWithPolicy(math.NaN(), "sqlite", "null"); err != nil || got != "NULL" {
		t.Fatalf("non-finite null policy = %q, %v", got, err)
	}
	if _, err := dbExportSQLLiteralWithPolicy(math.Inf(1), "sqlite", "error"); err == nil {
		t.Fatal("non-finite error policy accepted Inf")
	}
}

func TestDbSnapshotConsistencyTwoConnections(t *testing.T) {
	dir := t.TempDir()
	dbpath := filepath.Join(dir, "snapshot.db")
	h1, err := stdlib["db_open"]("", 0, nil, "sqlite", dbpath)
	if err != nil {
		t.Fatal(err)
	}
	db1 := h1.(*sql.DB)
	defer db1.Close()
	h2, err := stdlib["db_open"]("", 0, nil, "sqlite", dbpath)
	if err != nil {
		t.Fatal(err)
	}
	db2 := h2.(*sql.DB)
	defer db2.Close()
	db1.SetMaxOpenConns(1)
	db2.SetMaxOpenConns(1)
	if _, err := db1.Exec("PRAGMA journal_mode=WAL"); err != nil {
		t.Fatal(err)
	}
	if _, err := db1.Exec("PRAGMA busy_timeout=5000"); err != nil {
		t.Fatal(err)
	}
	if _, err := db1.Exec("create table items(id integer primary key, name text)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db1.Exec("insert into items(id,name) values(1,'one'),(2,'two')"); err != nil {
		t.Fatal(err)
	}
	txVal, err := stdlib["db_begin"]("", 0, nil, db1, map[string]any{"isolation": "repeatable_read"})
	if err != nil {
		t.Fatalf("snapshot db_begin: %v", err)
	}
	tx := txVal.(*sql.Tx)
	countOn := func(handle any) int64 {
		t.Helper()
		v, err := stdlib["db_query"]("", 0, nil, handle, "select count(*) from items", map[string]any{"format": "grid"})
		if err != nil {
			t.Fatalf("snapshot count: %v", err)
		}
		rows, _ := v.(map[string]any)["rows"].([]any)
		if len(rows) != 1 {
			t.Fatalf("snapshot count rows = %#v", rows)
		}
		row, _ := rows[0].([]any)
		n, _ := row[0].(int64)
		return n
	}
	if got := countOn(tx); got != 2 {
		t.Fatalf("initial snapshot count = %d, want 2", got)
	}
	if _, err := db2.Exec("insert into items(id,name) values(3,'three')"); err != nil {
		t.Fatalf("concurrent insert: %v", err)
	}
	if got := countOn(tx); got != 2 {
		t.Fatalf("snapshot observed concurrent insert: count = %d, want 2", got)
	}
	if got := countOn(db2); got != 3 {
		t.Fatalf("second connection count = %d, want 3", got)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("snapshot commit: %v", err)
	}
	if got := countOn(db1); got != 3 {
		t.Fatalf("post-commit count = %d, want 3", got)
	}
}

func TestDbBeginIsolationOptions(t *testing.T) {
	cases := map[string]sql.IsolationLevel{
		"":                 sql.LevelDefault,
		"default":          sql.LevelDefault,
		"read_uncommitted": sql.LevelReadUncommitted,
		"read_committed":   sql.LevelReadCommitted,
		"repeatable_read":  sql.LevelRepeatableRead,
		"serializable":     sql.LevelSerializable,
	}
	for name, want := range cases {
		got, err := dbIsolationLevel(name)
		if err != nil || got != want {
			t.Fatalf("dbIsolationLevel(%q) = %v, %v; want %v", name, got, err, want)
		}
	}
	if _, err := dbIsolationLevel("bogus"); err == nil {
		t.Fatal("dbIsolationLevel accepted bogus level")
	}
	dir := t.TempDir()
	h, err := stdlib["db_open"]("", 0, nil, "sqlite", filepath.Join(dir, "iso.db"))
	if err != nil {
		t.Fatal(err)
	}
	dbh := h.(*sql.DB)
	defer dbh.Close()
	txVal, err := stdlib["db_begin"]("", 0, nil, dbh, map[string]any{"isolation": "repeatable_read"})
	if err != nil {
		t.Fatalf("db_begin repeatable_read: %v", err)
	}
	if err := txVal.(*sql.Tx).Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := stdlib["db_begin"]("", 0, nil, dbh, map[string]any{"isolation": 123}); err == nil {
		t.Fatal("db_begin accepted non-string isolation")
	}
	if _, err := stdlib["db_begin"]("", 0, nil, dbh, map[string]any{"isolation": "bogus"}); err == nil {
		t.Fatal("db_begin accepted bogus isolation")
	}
}
