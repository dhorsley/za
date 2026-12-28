package main

import (
	"database/sql"
	"os"
	"path/filepath"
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
}
