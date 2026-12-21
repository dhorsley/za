package main

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestDbTransactionsCommitRollbackAndQuery(t *testing.T) {
	if stdlib["db_begin"] == nil {
		buildStandardLib()
	}
	dbpath := filepath.Join(t.TempDir(), "tx.db")
	db, err := sql.Open("sqlite3", dbpath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec("create table t(x int)"); err != nil {
		t.Fatalf("create table: %v", err)
	}

	txVal, err := stdlib["db_begin"]("", 0, nil, db)
	if err != nil {
		t.Fatalf("db_begin: %v", err)
	}
	tx, ok := txVal.(*sql.Tx)
	if !ok {
		t.Fatalf("db_begin returned %T, want *sql.Tx", txVal)
	}
	kindVal, err := kind("", tx)
	if err != nil {
		t.Fatalf("kind(tx): %v", err)
	}
	if kindVal != "*sql.Tx" {
		t.Fatalf("kind(tx) = %v, want *sql.Tx", kindVal)
	}
	if _, err := stdlib["db_query"]("", 0, nil, tx, "insert into t values (1)"); err != nil {
		t.Fatalf("db_query(tx): %v", err)
	}
	if _, err := stdlib["db_commit"]("", 0, nil, tx); err != nil {
		t.Fatalf("db_commit: %v", err)
	}
	res, err := stdlib["db_query"]("", 0, nil, db, "select x from t", map[string]any{"format": "json"})
	if err != nil {
		t.Fatalf("query after commit: %v", err)
	}
	if !strings.Contains(res.(string), `"1"`) {
		t.Fatalf("query after commit = %s, want row 1", res)
	}
	if _, err := stdlib["db_query"]("", 0, nil, tx, "select 1"); err == nil {
		t.Fatal("query on committed tx should error")
	}

	txVal, err = stdlib["db_begin"]("", 0, nil, db)
	if err != nil {
		t.Fatalf("second db_begin: %v", err)
	}
	tx = txVal.(*sql.Tx)
	if _, err := stdlib["db_query"]("", 0, nil, tx, "insert into t values (2)"); err != nil {
		t.Fatalf("insert in rollback tx: %v", err)
	}
	if _, err := stdlib["db_rollback"]("", 0, nil, tx); err != nil {
		t.Fatalf("db_rollback: %v", err)
	}
	res, err = stdlib["db_query"]("", 0, nil, db, "select x from t", map[string]any{"format": "json"})
	if err != nil {
		t.Fatalf("query after rollback: %v", err)
	}
	if strings.Contains(res.(string), `"2"`) {
		t.Fatalf("query after rollback includes rolled-back row: %s", res)
	}
	if _, err := stdlib["db_rollback"]("", 0, nil, tx); err == nil {
		t.Fatal("second rollback should error")
	}
}
