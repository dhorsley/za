//go:build !test

package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	mysql "github.com/go-sql-driver/mysql"
	"gopkg.in/yaml.v3"
)

func buildDbLib() {

	features["db"] = Feature{version: 1, category: "db"}
	categories["db"] = []string{"db_init", "db_open", "db_query", "db_query_page", "db_exec", "db_export", "db_close", "db_begin", "db_commit", "db_rollback"} // ,"db_prepared_query"}

	// open a db connection
	slhelp["db_init"] = LibHelp{in: "string", out: "handle",
		action: "Returns a database connection [#i1]handle[#i0], with a default schema of [#i1]string[#i0] based on\n[#SOL]" +
			"inbound environmental variables. (ZA_DB_HOST, ZA_DB_ENGINE, ZA_DB_PORT, ZA_DB_USER, ZA_DB_PASS.)\n[#SOL]" +
			"Supported engine types: 'mysql' and 'sqlite3'."}
	stdlib["db_init"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("db_init", args, 1, "1", "string"); !ok {
			return nil, err
		}

		schema := args[0].(string)

		dbhost, ex_host := os.LookupEnv("ZA_DB_HOST")
		dbeng, ex_eng := os.LookupEnv("ZA_DB_ENGINE")
		dbport, ex_port := os.LookupEnv("ZA_DB_PORT")
		dbuser, ex_user := os.LookupEnv("ZA_DB_USER")
		dbpass, ex_pass := os.LookupEnv("ZA_DB_PASS")

		if !ex_eng {
			return nil, errors.New("Error: No DB engine specified.")
		}

		// instantiate the db connection:
		var dbh *sql.DB

		switch dbeng {
		case "mysql":
			if !(ex_host || ex_port || ex_user || ex_pass) {
				return nil, errors.New("Error: Missing DB details at startup.")
			}
			dbh, err = sql.Open(dbeng, dbuser+":"+dbpass+"@tcp("+dbhost+":"+dbport+")/"+schema)
		case "sqlite3":
			dbh, err = sql.Open(dbeng, schema) // schema will be path or uri
		default:
			return nil, fmt.Errorf("unsupported DB engine '%s' (supported: mysql, sqlite3)", dbeng)
		}
		if err != nil {
			return nil, err
		}

		return dbh, err

	}

	slhelp["db_open"] = LibHelp{in: "engine,dsn[,options]", out: "*sql.DB", action: "Opens a database connection explicitly. Supported engines: 'sqlite'/'sqlite3', 'mysql', and 'mariadb' (MySQL-compatible). Optional options map supports .read_only true for SQLite (native mode=ro URI plus PRAGMA query_only); for MySQL/MariaDB an empty dsn may be used with .host, .port (default 3306), .socket (Unix socket), .user, .password, .database, .tls (false, preferred, true, skip-verify), .tls_ca, and .tls_server_name options."}
	stdlib["db_open"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("db_open", args, 2,
			"3", "string", "string", "map",
			"2", "string", "string"); !ok {
			return nil, err
		}
		engine := strings.ToLower(strings.TrimSpace(args[0].(string)))
		dsn := args[1].(string)
		readOnly := false
		var opts map[string]any
		if len(args) == 3 && args[2] != nil {
			var err error
			opts, err = dbOptionsMap(args[2])
			if err != nil {
				return nil, err
			}
			if raw, ok := opts["read_only"]; ok {
				b, ok := raw.(bool)
				if !ok {
					return nil, errors.New("db_open: read_only must be boolean")
				}
				readOnly = b
			}
		}
		if engine == "mariadb" {
			engine = "mysql"
		}
		var driver, target string
		var dbh *sql.DB
		switch engine {
		case "sqlite", "sqlite3":
			if dsn == "" {
				return nil, errors.New("db_open: dsn/path must not be empty")
			}
			driver, target = "sqlite3", dsn
			var err error
			if readOnly {
				target, err = sqliteReadOnlyDSN(dsn)
				if err != nil {
					return nil, err
				}
			}
			dbh, err = sql.Open(driver, target)
			if err != nil {
				return nil, err
			}
		case "mysql":
			if readOnly {
				return nil, errors.New("db_open: read_only is not supported for mysql/mariadb yet")
			}
			if dsn != "" {
				driver, target = "mysql", dsn
				var err error
				dbh, err = sql.Open(driver, target)
				if err != nil {
					return nil, err
				}
			} else {
				cfg, err := dbMySQLConfig(opts)
				if err != nil {
					return nil, err
				}
				connector, err := mysql.NewConnector(cfg)
				if err != nil {
					return nil, err
				}
				dbh = sql.OpenDB(connector)
				driver = "mysql"
			}
		default:
			return nil, fmt.Errorf("unsupported DB engine '%s' (supported: sqlite, sqlite3, mysql, mariadb)", engine)
		}
		if driver == "sqlite3" && readOnly {
			dbh.SetMaxOpenConns(1)
			dbh.SetMaxIdleConns(1)
		}
		ctx := currentTaskContext()
		if err := dbh.PingContext(ctx); err != nil {
			dbh.Close()
			return nil, fmt.Errorf("db_open: connection failed: %v", err)
		}
		if driver == "sqlite3" && readOnly {
			if _, err := dbh.ExecContext(ctx, "PRAGMA query_only = ON"); err != nil {
				dbh.Close()
				return nil, fmt.Errorf("db_open: could not enable read-only mode: %v", err)
			}
		}
		return dbh, nil
	}

	// close a db connection
	slhelp["db_close"] = LibHelp{in: "handle", out: "", action: "Closes the database connection."}
	stdlib["db_close"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("db_close", args, 1, "1", "*sql.DB"); !ok {
			return nil, err
		}
		args[0].(*sql.DB).Close()
		return nil, nil
	}

	slhelp["db_begin"] = LibHelp{in: "db_handle[,options]", out: "*sql.Tx", action: "Begins an explicit transaction on a *sql.DB handle. Optional options map supports .isolation: default, read_uncommitted, read_committed, repeatable_read, or serializable (passed through BeginTx; MySQL/MariaDB issue SET TRANSACTION ISOLATION LEVEL, SQLite uses its native read transaction semantics). Use the returned *sql.Tx with db_query, db_commit, or db_rollback."}
	stdlib["db_begin"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("db_begin", args, 2,
			"2", "*sql.DB", "map",
			"1", "*sql.DB"); !ok {
			return nil, err
		}
		level := sql.LevelDefault
		if len(args) == 2 {
			opts, err := dbOptionsMap(args[1])
			if err != nil {
				return nil, err
			}
			if raw, exists := opts["isolation"]; exists {
				s, ok := raw.(string)
				if !ok {
					return nil, errors.New("db_begin: isolation must be a string")
				}
				level, err = dbIsolationLevel(s)
				if err != nil {
					return nil, err
				}
			}
		}
		tx, err := args[0].(*sql.DB).BeginTx(context.Background(), &sql.TxOptions{Isolation: level})
		if err != nil {
			return nil, fmt.Errorf("failed to begin transaction: %v", err)
		}
		return tx, nil
	}

	slhelp["db_commit"] = LibHelp{in: "tx_handle", out: "bool", action: "Commits an explicit transaction created by db_begin()."}
	stdlib["db_commit"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("db_commit", args, 1, "1", "*sql.Tx"); !ok {
			return nil, err
		}
		if err := args[0].(*sql.Tx).Commit(); err != nil {
			return nil, fmt.Errorf("failed to commit transaction: %v", err)
		}
		return true, nil
	}

	slhelp["db_rollback"] = LibHelp{in: "tx_handle", out: "bool", action: "Rolls back an explicit transaction created by db_begin()."}
	stdlib["db_rollback"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("db_rollback", args, 1, "1", "*sql.Tx"); !ok {
			return nil, err
		}
		if err := args[0].(*sql.Tx).Rollback(); err != nil {
			return nil, fmt.Errorf("failed to rollback transaction: %v", err)
		}
		return true, nil
	}

	slhelp["db_query"] = LibHelp{in: "handle,query[,options]", out: "string|map", action: `Database query with optional map configuration. Options: map(.params [values], .separator "|", .timeout 30000, .limit 100, .format "string|json|csv|tsv|table|map|array|grid|yaml|xml|jsonl"). The optional .timeout value is in milliseconds and overrides the db_query default for this call. The "grid" format returns map(.columns, .types, .rows, .row_count, .truncated).`}
	stdlib["db_query"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("db_query", args, 6,
			"3", "*sql.DB", "string", "map",
			"3", "*sql.DB", "string", "string",
			"2", "*sql.DB", "string",
			"3", "*sql.Tx", "string", "map",
			"3", "*sql.Tx", "string", "string",
			"2", "*sql.Tx", "string"); !ok {
			return nil, err
		}

		var q string
		var dbh *sql.DB
		var txh *sql.Tx
		var options map[string]interface{}

		switch h := args[0].(type) {
		case *sql.DB:
			dbh = h
		case *sql.Tx:
			txh = h
		default:
			return nil, errors.New("db_query handle must be *sql.DB or *sql.Tx")
		}
		q = args[1].(string)

		// Parse options if provided
		if len(args) == 3 {
			switch v := args[2].(type) {
			case map[string]interface{}:
				options = v
			case map[any]any:
				options = make(map[string]interface{})
				for key, val := range v {
					if ks, ok := key.(string); ok {
						options[ks] = val
					}
				}
			case string:
				// Backward compatibility: treat string as separator
				options = map[string]interface{}{"separator": v}
			default:
				return nil, errors.New("db_query third argument must be map (options) or string (separator)")
			}
		}

		// Set defaults
		fsep := "|"
		limit := -1
		format := "string" // Default format
		queryTimeoutMs, _ := getTimeoutMs(timeoutDbQuery)
		var params []interface{}

		// Extract options
		if options != nil {
			if sep, exists := options["separator"]; exists {
				if sepStr, ok := sep.(string); ok {
					fsep = sepStr
				}
			}
			if l, exists := options["limit"]; exists {
				if lInt, ok := l.(int); ok {
					limit = lInt
				} else if lFloat, ok := l.(float64); ok {
					limit = int(lFloat)
				}
			}
			if f, exists := options["format"]; exists {
				if fStr, ok := f.(string); ok {
					// Validate format option
					validFormats := []string{"string", "json", "csv", "tsv", "table", "map", "array", "grid", "yaml", "xml", "jsonl"}
					valid := false
					for _, vf := range validFormats {
						if fStr == vf {
							valid = true
							break
						}
					}
					if !valid {
						return nil, fmt.Errorf("invalid format '%s'. Valid formats: %v", fStr, validFormats)
					}
					format = fStr
				}
			}
			if p, exists := options["params"]; exists {
				if pSlice, ok := p.([]interface{}); ok {
					params = pSlice
				} else if pArray, ok := p.([]any); ok {
					params = make([]interface{}, len(pArray))
					for i, v := range pArray {
						params[i] = v
					}
				}
			}
			if t, exists := options["timeout"]; exists {
				ms, err := parseTimeoutMilliseconds(t)
				if err != nil {
					return nil, fmt.Errorf("invalid db_query timeout: %w", err)
				}
				queryTimeoutMs = ms
			} else if t, exists := options["timeout_ms"]; exists {
				ms, err := parseTimeoutMilliseconds(t)
				if err != nil {
					return nil, fmt.Errorf("invalid db_query timeout_ms: %w", err)
				}
				queryTimeoutMs = ms
			}
		}

		ctx := currentTaskContext()
		var cancel context.CancelFunc
		if queryTimeoutMs > 0 {
			ctx, cancel = context.WithTimeout(ctx, timeoutDurationMs(queryTimeoutMs))
			defer cancel()
		}

		// Test connection (DB handles only; a transaction is already pinned to a connection)
		if txh == nil {
			if err := dbh.PingContext(ctx); err != nil {
				return nil, fmt.Errorf("database connection failed: %v", err)
			}
		}

		// Execute query with or without parameters
		var rows *sql.Rows
		if len(params) > 0 {
			// Use prepared statement
			var stmt *sql.Stmt
			var err error
			if txh != nil {
				stmt, err = txh.PrepareContext(ctx, q)
			} else {
				stmt, err = dbh.PrepareContext(ctx, q)
			}
			if err != nil {
				return nil, fmt.Errorf("failed to prepare statement: %v", err)
			}
			defer stmt.Close()

			rows, err = stmt.QueryContext(ctx, params...)
			if err != nil {
				return nil, fmt.Errorf("failed to execute prepared statement: %v", err)
			}
		} else {
			// Use direct query
			var err error
			if txh != nil {
				rows, err = txh.QueryContext(ctx, q)
			} else {
				rows, err = dbh.QueryContext(ctx, q)
			}
			if err != nil {
				return nil, fmt.Errorf("failed to execute query: %v", err)
			}
		}
		defer rows.Close()

		// Get column information
		_, err = rows.ColumnTypes()
		if err != nil {
			return nil, fmt.Errorf("failed to get column types: %v", err)
		}

		// Get column names
		columnNames, err := rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("failed to get column names: %v", err)
		}

		// Process results based on format
		switch format {
		case "json":
			return formatJSON(rows, columnNames, limit)
		case "csv":
			return formatCSV(rows, columnNames, limit)
		case "tsv":
			return formatTSV(rows, columnNames, limit)
		case "table":
			return formatTable(rows, columnNames, limit)
		case "map":
			return formatMap(rows, columnNames, limit)
		case "array":
			return formatArray(rows, columnNames, limit)
		case "grid":
			return formatGrid(rows, columnNames, limit)
		case "yaml":
			return formatYAML(rows, columnNames, limit)
		case "xml":
			return formatXML(rows, columnNames, limit)
		case "jsonl":
			return formatJSONL(rows, columnNames, limit)
		case "string":
			fallthrough
		default:
			return formatString(rows, fsep, limit)
		}
	}

	slhelp["db_query_page"] = LibHelp{in: "handle,query,limit,offset[,options]", out: "map", action: `Executes a single unbounded SELECT/WITH/VALUES read query with server-side LIMIT/OFFSET appended directly so top-level ORDER BY is preserved. Rejects multiple statements and queries already containing top-level LIMIT/OFFSET/FETCH. Fetches limit+1 rows internally to report .truncated/.has_more. Paging is stateless, not a snapshot: use an explicit transaction for consistent pages and ORDER BY for deterministic order. Options: map(.params [values], .timeout 30000). Returns grid map(.columns, .types, .rows, .row_count, .truncated, .has_more, .limit, .offset).`}
	stdlib["db_query_page"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("db_query_page", args, 4,
			"5", "*sql.DB", "string", "int", "int", "map",
			"4", "*sql.DB", "string", "int", "int",
			"5", "*sql.Tx", "string", "int", "int", "map",
			"4", "*sql.Tx", "string", "int", "int"); !ok {
			return nil, err
		}
		var dbh *sql.DB
		var txh *sql.Tx
		switch h := args[0].(type) {
		case *sql.DB:
			dbh = h
		case *sql.Tx:
			txh = h
		default:
			return nil, errors.New("db_query_page handle must be *sql.DB or *sql.Tx")
		}
		query := strings.TrimSpace(args[1].(string))
		for strings.HasSuffix(query, ";") {
			query = strings.TrimSpace(strings.TrimSuffix(query, ";"))
		}
		if query == "" {
			return nil, errors.New("db_query_page: query must not be empty")
		}
		limit, ok := dbOptionInt(args[2])
		if !ok || limit < 1 || limit > 100000 {
			return nil, errors.New("db_query_page: limit must be an integer between 1 and 100000")
		}
		offset, ok := dbOptionInt(args[3])
		if !ok || offset < 0 {
			return nil, errors.New("db_query_page: offset must be a non-negative integer")
		}
		var params []any
		timeoutMs, _ := getTimeoutMs(timeoutDbQuery)
		if len(args) == 5 && args[4] != nil {
			opts, err := dbOptionsMap(args[4])
			if err != nil {
				return nil, err
			}
			if p, exists := opts["params"]; exists {
				pv, ok := p.([]any)
				if !ok {
					return nil, errors.New("db_query_page: params must be an array")
				}
				params = pv
			}
			if t, exists := opts["timeout"]; exists {
				ms, err := parseTimeoutMilliseconds(t)
				if err != nil {
					return nil, fmt.Errorf("invalid db_query_page timeout: %w", err)
				}
				timeoutMs = ms
			} else if t, exists := opts["timeout_ms"]; exists {
				ms, err := parseTimeoutMilliseconds(t)
				if err != nil {
					return nil, fmt.Errorf("invalid db_query_page timeout: %w", err)
				}
				timeoutMs = ms
			}
		}
		ctx := currentTaskContext()
		if timeoutMs > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeoutDurationMs(timeoutMs))
			defer cancel()
		}
		if txh == nil {
			if err := dbh.PingContext(ctx); err != nil {
				return nil, fmt.Errorf("database connection failed: %v", err)
			}
		}
		if err := dbValidatePagedQuery(query); err != nil {
			return nil, err
		}
		pagedQuery := query + "\nLIMIT ? OFFSET ?"
		queryArgs := make([]any, 0, len(params)+2)
		queryArgs = append(queryArgs, params...)
		queryArgs = append(queryArgs, limit+1, offset)
		var rows *sql.Rows
		if txh != nil {
			rows, err = txh.QueryContext(ctx, pagedQuery, queryArgs...)
		} else {
			rows, err = dbh.QueryContext(ctx, pagedQuery, queryArgs...)
		}
		if err != nil {
			return nil, fmt.Errorf("db_query_page: failed to execute paged query: %v", err)
		}
		defer rows.Close()
		cols, err := rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("db_query_page: failed to get column names: %v", err)
		}
		res, err := formatGrid(rows, cols, limit)
		if err != nil {
			return nil, fmt.Errorf("db_query_page: %v", err)
		}
		m, ok := res.(map[string]any)
		if !ok {
			return nil, errors.New("db_query_page: unexpected grid result")
		}
		hasMore, _ := m["truncated"].(bool)
		m["has_more"] = hasMore
		m["limit"] = int64(limit)
		m["offset"] = int64(offset)
		return m, nil
	}

	slhelp["db_exec"] = LibHelp{in: "handle,query[,options]", out: "map", action: `Executes a statement against a *sql.DB or *sql.Tx without returning rows. Options: map(.params [values], .timeout 30000). Returns map(.rows_affected, .last_insert_id).`}
	stdlib["db_exec"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("db_exec", args, 4,
			"3", "*sql.DB", "string", "map",
			"2", "*sql.DB", "string",
			"3", "*sql.Tx", "string", "map",
			"2", "*sql.Tx", "string"); !ok {
			return nil, err
		}
		var dbh *sql.DB
		var txh *sql.Tx
		switch h := args[0].(type) {
		case *sql.DB:
			dbh = h
		case *sql.Tx:
			txh = h
		default:
			return nil, errors.New("db_exec handle must be *sql.DB or *sql.Tx")
		}
		query := args[1].(string)
		var params []any
		timeoutMs, _ := getTimeoutMs(timeoutDbQuery)
		if len(args) == 3 && args[2] != nil {
			opts, err := dbOptionsMap(args[2])
			if err != nil {
				return nil, err
			}
			if p, exists := opts["params"]; exists {
				pv, ok := p.([]any)
				if !ok {
					return nil, errors.New("db_exec: params must be an array")
				}
				params = pv
			}
			if t, exists := opts["timeout"]; exists {
				ms, err := parseTimeoutMilliseconds(t)
				if err != nil {
					return nil, fmt.Errorf("invalid db_exec timeout: %w", err)
				}
				timeoutMs = ms
			} else if t, exists := opts["timeout_ms"]; exists {
				ms, err := parseTimeoutMilliseconds(t)
				if err != nil {
					return nil, fmt.Errorf("invalid db_exec timeout: %w", err)
				}
				timeoutMs = ms
			}
		}
		ctx := currentTaskContext()
		var cancel context.CancelFunc
		if timeoutMs > 0 {
			ctx, cancel = context.WithTimeout(ctx, timeoutDurationMs(timeoutMs))
			defer cancel()
		}
		var result sql.Result
		var execErr error
		if txh != nil {
			if len(params) > 0 {
				result, execErr = txh.ExecContext(ctx, query, params...)
			} else {
				result, execErr = txh.ExecContext(ctx, query)
			}
		} else {
			if len(params) > 0 {
				result, execErr = dbh.ExecContext(ctx, query, params...)
			} else {
				result, execErr = dbh.ExecContext(ctx, query)
			}
		}
		if execErr != nil {
			return nil, fmt.Errorf("failed to execute statement: %v", execErr)
		}
		out := map[string]any{"rows_affected": int64(0), "last_insert_id": int64(0)}
		if n, err := result.RowsAffected(); err == nil {
			out["rows_affected"] = n
		}
		if id, err := result.LastInsertId(); err == nil {
			out["last_insert_id"] = id
		}
		return out, nil
	}
	slhelp["db_export"] = LibHelp{in: "handle,sql,path[,options]", out: "map", action: `Streams a query result directly to a file inside an async-safe context. Options: map(.format "csv|tsv|json|jsonl|sql", .params [values], .max_rows 1000000, .table "table_name", .quote (double-quote or backtick), .dialect "sqlite|mysql|mariadb", .on_nonfinite "null|error" (SQL export: default null converts NaN/Inf to NULL; error aborts), .timeout 30000). Writes a temporary file and atomically replaces path. Returns map(.ok, .path, .format, .rows, .bytes, .truncated).`}
	stdlib["db_export"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("db_export", args, 4,
			"4", "*sql.DB", "string", "string", "map",
			"3", "*sql.DB", "string", "string",
			"4", "*sql.Tx", "string", "string", "map",
			"3", "*sql.Tx", "string", "string"); !ok {
			return nil, err
		}
		var dbh *sql.DB
		var txh *sql.Tx
		switch h := args[0].(type) {
		case *sql.DB:
			dbh = h
		case *sql.Tx:
			txh = h
		default:
			return nil, errors.New("db_export handle must be *sql.DB or *sql.Tx")
		}
		query := args[1].(string)
		path := args[2].(string)
		if strings.TrimSpace(path) == "" {
			return nil, errors.New("db_export: path must not be empty")
		}
		format := "csv"
		maxRows := 1000000
		outTable := "table_name"
		identQuote := "\""
		dialect := "sqlite"
		onNonfinite := "null"
		timeoutMs, _ := getTimeoutMs(timeoutDbQuery)
		var params []any
		if len(args) == 4 && args[3] != nil {
			opts, err := dbOptionsMap(args[3])
			if err != nil {
				return nil, err
			}
			if f, _ := dbOptionString(opts, "format"); strings.TrimSpace(f) != "" {
				format = strings.ToLower(strings.TrimSpace(f))
			}
			if format != "csv" && format != "json" && format != "jsonl" && format != "tsv" && format != "sql" {
				return nil, errors.New("db_export: format must be csv, tsv, json, jsonl, or sql")
			}
			if raw, exists := opts["table"]; exists {
				s, ok := raw.(string)
				if !ok || strings.TrimSpace(s) == "" {
					return nil, errors.New("db_export: table must be a non-empty string")
				}
				outTable = strings.TrimSpace(s)
			}
			if raw, exists := opts["quote"]; exists {
				s, ok := raw.(string)
				if !ok || (s != "\"" && s != "`") {
					return nil, errors.New("db_export: quote must be \" or `")
				}
				identQuote = s
			}
			if raw, exists := opts["on_nonfinite"]; exists {
				s, ok := raw.(string)
				if !ok {
					return nil, errors.New("db_export: on_nonfinite must be \"null\" or \"error\"")
				}
				s = strings.ToLower(strings.TrimSpace(s))
				if s != "null" && s != "error" {
					return nil, errors.New("db_export: on_nonfinite must be \"null\" or \"error\"")
				}
				onNonfinite = s
			}
			if raw, exists := opts["dialect"]; exists {
				s, ok := raw.(string)
				if !ok {
					return nil, errors.New("db_export: dialect must be a string")
				}
				s = strings.ToLower(strings.TrimSpace(s))
				switch s {
				case "sqlite", "sqlite3":
					dialect = "sqlite"
				case "mysql", "mariadb":
					dialect = "mysql"
				case "":
					// keep default
				default:
					return nil, errors.New("db_export: dialect must be sqlite, mysql, or mariadb")
				}
			}
			if p, exists := opts["params"]; exists {
				pv, ok := p.([]any)
				if !ok {
					return nil, errors.New("db_export: params must be an array")
				}
				params = pv
			}
			if raw, exists := opts["max_rows"]; exists && raw != nil {
				n, ok := dbOptionInt(raw)
				if !ok || n < 0 {
					return nil, errors.New("db_export: max_rows must be a non-negative integer")
				}
				maxRows = n
			}
			if t, exists := opts["timeout"]; exists {
				ms, err := parseTimeoutMilliseconds(t)
				if err != nil {
					return nil, fmt.Errorf("invalid db_export timeout: %w", err)
				}
				timeoutMs = ms
			} else if t, exists := opts["timeout_ms"]; exists {
				ms, err := parseTimeoutMilliseconds(t)
				if err != nil {
					return nil, fmt.Errorf("invalid db_export timeout: %w", err)
				}
				timeoutMs = ms
			}
		}
		ctx := currentTaskContext()
		if timeoutMs > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeoutDurationMs(timeoutMs))
			defer cancel()
		}
		if txh == nil {
			if err := dbh.PingContext(ctx); err != nil {
				return nil, fmt.Errorf("database connection failed: %v", err)
			}
		}
		var rows *sql.Rows
		if len(params) > 0 {
			var stmt *sql.Stmt
			if txh != nil {
				stmt, err = txh.PrepareContext(ctx, query)
			} else {
				stmt, err = dbh.PrepareContext(ctx, query)
			}
			if err != nil {
				return nil, fmt.Errorf("failed to prepare statement: %v", err)
			}
			defer stmt.Close()
			rows, err = stmt.QueryContext(ctx, params...)
		} else if txh != nil {
			rows, err = txh.QueryContext(ctx, query)
		} else {
			rows, err = dbh.QueryContext(ctx, query)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to execute query: %v", err)
		}
		defer rows.Close()
		columns, err := rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("failed to get column names: %v", err)
		}
		dir := filepath.Dir(path)
		base := filepath.Base(path)
		tmp, err := os.CreateTemp(dir, "."+base+".tmp-*")
		if err != nil {
			return nil, fmt.Errorf("db_export: could not create temporary file: %v", err)
		}
		tmpName := tmp.Name()
		cleanup := true
		defer func() {
			if cleanup {
				tmp.Close()
				os.Remove(tmpName)
			}
		}()
		if err := os.Chmod(tmpName, 0o600); err != nil {
			return nil, fmt.Errorf("db_export: could not set temporary file mode: %v", err)
		}
		bw := bufio.NewWriterSize(tmp, 64*1024)
		var csvw *csv.Writer
		if format == "csv" || format == "tsv" {
			csvw = csv.NewWriter(bw)
			if format == "tsv" {
				csvw.Comma = '\t'
			}
			if err := csvw.Write(columns); err != nil {
				return nil, fmt.Errorf("db_export: %v", err)
			}
		} else if format == "json" {
			if _, err := bw.WriteString("{\"columns\":"); err != nil {
				return nil, err
			}
			enc, _ := json.Marshal(columns)
			if _, err := bw.Write(enc); err != nil {
				return nil, err
			}
			if _, err := bw.WriteString(",\"rows\":["); err != nil {
				return nil, err
			}
		}
		vals := make([]any, len(columns))
		for i := range vals {
			vals[i] = new(any)
		}
		count := 0
		truncated := false
		for rows.Next() {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, fmt.Errorf("db_export: %v", ctxErr)
			}
			if maxRows > 0 && count >= maxRows {
				truncated = true
				break
			}
			if err := rows.Scan(vals...); err != nil {
				return nil, fmt.Errorf("db_export: failed to scan row: %v", err)
			}
			rowVals := make([]any, len(columns))
			for i := range vals {
				asserted := *(vals[i].(*any))
				if format == "sql" {
					rowVals[i] = asserted
					continue
				}
				switch x := asserted.(type) {
				case []byte:
					rowVals[i] = string(x)
				case time.Time:
					rowVals[i] = x.Format(time.RFC3339Nano)
				default:
					rowVals[i] = asserted
				}
			}
			if format == "csv" || format == "tsv" {
				record := make([]string, len(columns))
				for i, v := range rowVals {
					switch x := v.(type) {
					case nil:
						record[i] = "NULL"
					case bool:
						if x {
							record[i] = "true"
						} else {
							record[i] = "false"
						}
					default:
						record[i] = fmt.Sprint(x)
					}
				}
				if err := csvw.Write(record); err != nil {
					return nil, fmt.Errorf("db_export: %v", err)
				}
			} else if format == "sql" {
				if _, err := bw.WriteString("INSERT INTO " + dbExportQuoteIdent(outTable, identQuote) + " ("); err != nil {
					return nil, err
				}
				for i, col := range columns {
					if i > 0 {
						if _, err := bw.WriteString(", "); err != nil {
							return nil, err
						}
					}
					if _, err := bw.WriteString(dbExportQuoteIdent(col, identQuote)); err != nil {
						return nil, err
					}
				}
				if _, err := bw.WriteString(") VALUES ("); err != nil {
					return nil, err
				}
				for i, v := range rowVals {
					if i > 0 {
						if _, err := bw.WriteString(", "); err != nil {
							return nil, err
						}
					}
					lit, litErr := dbExportSQLLiteralWithPolicy(v, dialect, onNonfinite)
					if litErr != nil {
						return nil, fmt.Errorf("db_export: %v", litErr)
					}
					if _, err := bw.WriteString(lit); err != nil {
						return nil, err
					}
				}
				if _, err := bw.WriteString(");\n"); err != nil {
					return nil, err
				}
			} else {
				if format == "json" && count > 0 {
					if _, err := bw.WriteString(","); err != nil {
						return nil, err
					}
				}
				if _, err := bw.WriteString("{"); err != nil {
					return nil, err
				}
				for i, col := range columns {
					if i > 0 {
						if _, err := bw.WriteString(","); err != nil {
							return nil, err
						}
					}
					keyJSON, _ := json.Marshal(col)
					valJSON, err := json.Marshal(rowVals[i])
					if err != nil {
						return nil, fmt.Errorf("db_export: %v", err)
					}
					if _, err := bw.Write(keyJSON); err != nil {
						return nil, err
					}
					if _, err := bw.WriteString(":"); err != nil {
						return nil, err
					}
					if _, err := bw.Write(valJSON); err != nil {
						return nil, err
					}
				}
				if _, err := bw.WriteString("}"); err != nil {
					return nil, err
				}
				if format == "jsonl" {
					if err := bw.WriteByte('\n'); err != nil {
						return nil, err
					}
				}
			}
			count++
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("db_export: error iterating rows: %v", err)
		}
		if csvw != nil {
			csvw.Flush()
			if err := csvw.Error(); err != nil {
				return nil, fmt.Errorf("db_export: %v", err)
			}
		}
		if format == "json" {
			if _, err := bw.WriteString("]}\n"); err != nil {
				return nil, err
			}
		}
		if err := bw.Flush(); err != nil {
			return nil, fmt.Errorf("db_export: %v", err)
		}
		if err := tmp.Sync(); err != nil {
			return nil, fmt.Errorf("db_export: %v", err)
		}
		info, _ := tmp.Stat()
		if err := tmp.Close(); err != nil {
			return nil, fmt.Errorf("db_export: %v", err)
		}
		if err := os.Rename(tmpName, path); err != nil {
			backup := path + ".bak"
			_ = os.Remove(backup)
			if _, statErr := os.Stat(path); statErr == nil {
				if backupErr := os.Rename(path, backup); backupErr != nil {
					return nil, fmt.Errorf("db_export: could not replace output file: %v", err)
				}
				if err2 := os.Rename(tmpName, path); err2 != nil {
					_ = os.Rename(backup, path)
					return nil, fmt.Errorf("db_export: could not replace output file: %v", err2)
				}
				_ = os.Remove(backup)
			} else {
				return nil, fmt.Errorf("db_export: could not replace output file: %v", err)
			}
		}
		cleanup = false
		bytesWritten := int64(0)
		if info != nil {
			bytesWritten = info.Size()
		}
		return map[string]any{
			"ok": true, "path": path, "format": format,
			"rows": int64(count), "bytes": bytesWritten, "truncated": truncated,
		}, nil
	}

}

func dbValidatePagedQuery(query string) error {
	// Reject multiple statements and queries with top-level LIMIT/OFFSET/FETCH
	// or locking clauses, where appending pagination would be ambiguous or unstable.
	upperWord := func(s string) string { return strings.ToUpper(s) }
	i := 0
	n := len(query)
	depth := 0
	for i < n {
		ch := query[i]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			i++
			continue
		}
		if ch == '-' && i+1 < n && query[i+1] == '-' {
			i += 2
			for i < n && query[i] != '\n' {
				i++
			}
			continue
		}
		if ch == '#' {
			i++
			for i < n && query[i] != '\n' {
				i++
			}
			continue
		}
		if ch == '/' && i+1 < n && query[i+1] == '*' {
			i += 2
			for i+1 < n && !(query[i] == '*' && query[i+1] == '/') {
				i++
			}
			if i+1 < n {
				i += 2
			}
			continue
		}
		if ch == '\'' || ch == '"' || ch == '`' {
			quote := ch
			i++
			for i < n {
				if query[i] == quote {
					if i+1 < n && query[i+1] == quote {
						i += 2
						continue
					}
					i++
					break
				}
				i++
			}
			continue
		}
		if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == '_' {
			start := i
			i++
			for i < n {
				c := query[i]
				if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '$' {
					i++
				} else {
					break
				}
			}
			word := upperWord(query[start:i])
			if depth == 0 {
				switch word {
				case "LIMIT", "OFFSET", "FETCH", "FOR":
					return fmt.Errorf("db_query_page: query already contains top-level %s; paging requires an unbounded query without top-level LIMIT/OFFSET/FETCH/locking clauses", word)
				}
			}
			continue
		}
		if ch == '(' {
			depth++
			i++
			continue
		}
		if ch == ')' {
			if depth > 0 {
				depth--
			}
			i++
			continue
		}
		if ch == ';' && depth == 0 {
			rest := strings.TrimSpace(query[i+1:])
			if rest != "" {
				return errors.New("db_query_page: multiple statements are not supported")
			}
			i++
			continue
		}
		i++
	}
	return nil
}

func dbExportQuoteIdent(name, quote string) string {
	if quote != "`" {
		quote = "\""
	}
	return quote + strings.ReplaceAll(name, quote, quote+quote) + quote
}

func dbExportHexBytes(b []byte) string {
	const digits = "0123456789ABCDEF"
	var sb strings.Builder
	sb.Grow(len(b) * 2)
	for _, c := range b {
		sb.WriteByte(digits[c>>4])
		sb.WriteByte(digits[c&0x0f])
	}
	return sb.String()
}

func dbExportQuoteSQLiteString(s string) string {
	if strings.IndexByte(s, 0) >= 0 {
		return "CAST(X'" + dbExportHexBytes([]byte(s)) + "' AS TEXT)"
	}
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func dbExportQuoteMySQLString(s string) string {
	useHex := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' || c < 0x20 || c == 0x7f {
			useHex = true
			break
		}
	}
	if useHex {
		return "CONVERT(X'" + dbExportHexBytes([]byte(s)) + "' USING utf8mb4)"
	}
	var sb strings.Builder
	sb.Grow(len(s) + 2)
	sb.WriteByte('\'')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case 0:
			sb.WriteString(`\0`)
		case '\b':
			sb.WriteString(`\b`)
		case '\t':
			sb.WriteString(`\t`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case 0x1a:
			sb.WriteString(`\Z`)
		case '\\':
			sb.WriteString(`\\`)
		case '\'':
			sb.WriteString(`''`)
		default:
			sb.WriteByte(c)
		}
	}
	sb.WriteByte('\'')
	return sb.String()
}

func dbExportSQLLiteralWithPolicy(v any, dialect string, onNonfinite string) (string, error) {
	switch x := v.(type) {
	case nil:
		return "NULL", nil
	case bool:
		if x {
			return "TRUE", nil
		}
		return "FALSE", nil
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprint(x), nil
	case float32, float64:
		f, _ := strconv.ParseFloat(fmt.Sprint(x), 64)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			if onNonfinite == "error" {
				return "", fmt.Errorf("non-finite float value (%v) cannot be exported losslessly to SQL; use .on_nonfinite \"null\" or a non-SQL format", x)
			}
			return "NULL", nil
		}
		return fmt.Sprint(x), nil
	case []byte:
		return "X'" + dbExportHexBytes(x) + "'", nil
	case time.Time:
		return dbExportSQLLiteralWithPolicy(x.Format(time.RFC3339Nano), dialect, onNonfinite)
	case string:
		if dialect == "mysql" {
			return dbExportQuoteMySQLString(x), nil
		}
		return dbExportQuoteSQLiteString(x), nil
	default:
		return dbExportSQLLiteralWithPolicy(fmt.Sprint(x), dialect, onNonfinite)
	}
}

func dbExportSQLLiteral(v any, dialect string) string {
	lit, _ := dbExportSQLLiteralWithPolicy(v, dialect, "null")
	return lit
}

func dbMySQLConfig(opts map[string]any) (*mysql.Config, error) {
	host, _ := dbOptionString(opts, "host")
	socket, _ := dbOptionString(opts, "socket")
	socket = strings.TrimSpace(socket)
	port := 3306
	if raw, ok := opts["port"]; ok && raw != nil {
		p, ok := dbOptionInt(raw)
		if !ok || p < 1 || p > 65535 {
			return nil, errors.New("db_open: mysql port must be between 1 and 65535")
		}
		port = p
	}
	user, _ := dbOptionString(opts, "user")
	pass, _ := dbOptionString(opts, "password")
	database, _ := dbOptionString(opts, "database")
	if socket == "" && host == "" {
		return nil, errors.New("db_open: mysql host is required when dsn is empty")
	}
	if user == "" {
		return nil, errors.New("db_open: mysql user is required when dsn is empty")
	}
	if database == "" {
		return nil, errors.New("db_open: mysql database is required when dsn is empty")
	}
	tlsMode, _ := dbOptionString(opts, "tls")
	tlsMode = strings.ToLower(strings.TrimSpace(tlsMode))
	if tlsMode == "" {
		tlsMode = "false"
	}
	caPath, _ := dbOptionString(opts, "tls_ca")
	caPath = strings.TrimSpace(caPath)
	serverName, _ := dbOptionString(opts, "tls_server_name")
	serverName = strings.TrimSpace(serverName)
	if socket != "" {
		if tlsMode == "true" || tlsMode == "skip-verify" {
			return nil, errors.New("db_open: tls=true/skip-verify requires TCP; use tls=false or preferred with unix socket")
		}
		if caPath != "" {
			return nil, errors.New("db_open: tls_ca requires TCP with tls=true")
		}
		tlsMode = "false"
	}
	cfg := mysql.NewConfig()
	if socket != "" {
		cfg.Net = "unix"
		cfg.Addr = socket
	} else {
		cfg.Net = "tcp"
		cfg.Addr = net.JoinHostPort(host, strconv.Itoa(port))
	}
	cfg.User = user
	cfg.Passwd = pass
	cfg.DBName = database
	cfg.ParseTime = true
	switch tlsMode {
	case "false":
		if caPath != "" {
			return nil, errors.New("db_open: tls_ca requires tls=true")
		}
		if serverName != "" {
			return nil, errors.New("db_open: tls_server_name requires TLS")
		}
	case "preferred", "true", "skip-verify":
		if caPath != "" && tlsMode != "true" {
			return nil, errors.New("db_open: tls_ca requires tls=true")
		}
		tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if serverName != "" {
			tlsCfg.ServerName = serverName
		}
		if tlsMode == "preferred" {
			tlsCfg.InsecureSkipVerify = true
			cfg.AllowFallbackToPlaintext = true
		} else if tlsMode == "skip-verify" {
			tlsCfg.InsecureSkipVerify = true
		} else if caPath != "" {
			pemData, err := os.ReadFile(caPath)
			if err != nil {
				return nil, fmt.Errorf("db_open: could not read tls_ca: %v", err)
			}
			pool := x509.NewCertPool()
			if !pool.AppendCertsFromPEM(pemData) {
				return nil, errors.New("db_open: tls_ca contains no valid PEM certificates")
			}
			tlsCfg.RootCAs = pool
		}
		cfg.TLS = tlsCfg
	default:
		return nil, errors.New("db_open: tls must be one of false, preferred, true, skip-verify")
	}
	return cfg, nil
}

func sqliteReadOnlyDSN(dsn string) (string, error) {
	if strings.HasPrefix(strings.ToLower(dsn), "file:") {
		u, err := url.Parse(dsn)
		if err != nil {
			return "", fmt.Errorf("db_open: invalid SQLite URI: %v", err)
		}
		q := u.Query()
		q.Set("mode", "ro")
		u.RawQuery = q.Encode()
		return u.String(), nil
	}
	abs, err := filepath.Abs(dsn)
	if err != nil {
		return "", fmt.Errorf("db_open: invalid SQLite path: %v", err)
	}
	path := filepath.ToSlash(abs)
	if runtime.GOOS == "windows" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u := &url.URL{Scheme: "file", Path: path}
	q := u.Query()
	q.Set("mode", "ro")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func dbIsolationLevel(name string) (sql.IsolationLevel, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "default":
		return sql.LevelDefault, nil
	case "read_uncommitted":
		return sql.LevelReadUncommitted, nil
	case "read_committed":
		return sql.LevelReadCommitted, nil
	case "repeatable_read", "snapshot":
		return sql.LevelRepeatableRead, nil
	case "serializable":
		return sql.LevelSerializable, nil
	default:
		return sql.LevelDefault, fmt.Errorf("db_begin: unsupported isolation %q (use default, read_uncommitted, read_committed, repeatable_read, or serializable)", name)
	}
}

func dbOptionString(opts map[string]any, key string) (string, bool) {
	if opts == nil {
		return "", false
	}
	raw, ok := opts[key]
	if !ok || raw == nil {
		return "", false
	}
	if s, ok := raw.(string); ok {
		return s, true
	}
	return fmt.Sprint(raw), true
}

func dbOptionInt(raw any) (int, bool) {
	switch v := raw.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		if v != float64(int(v)) {
			return 0, false
		}
		return int(v), true
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, false
		}
		return n, true
	default:
		return 0, false
	}
}

func dbOptionsMap(v any) (map[string]any, error) {
	switch m := v.(type) {
	case map[string]any:
		return m, nil
	case map[any]any:
		out := make(map[string]any, len(m))
		for k, val := range m {
			ks, ok := k.(string)
			if !ok {
				return nil, errors.New("options map keys must be strings")
			}
			out[ks] = val
		}
		return out, nil
	default:
		return nil, errors.New("options must be a map")
	}
}

func formatGrid(rows *sql.Rows, columnNames []string, limit int) (any, error) {
	columns := make([]string, len(columnNames))
	copy(columns, columnNames)
	types := make([]string, len(columnNames))
	if cts, err := rows.ColumnTypes(); err == nil {
		for i, ct := range cts {
			if i < len(types) {
				types[i] = ct.DatabaseTypeName()
			}
		}
	}
	vals := make([]any, len(columnNames))
	for i := range vals {
		vals[i] = new(any)
	}
	outRows := make([]any, 0)
	truncated := false
	for rows.Next() {
		if limit > 0 && len(outRows) >= limit {
			truncated = true
			break
		}
		if err := rows.Scan(vals...); err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}
		row := make([]any, len(columnNames))
		for i := range vals {
			v := *(vals[i].(*any))
			switch x := v.(type) {
			case nil:
				row[i] = nil
			case []byte:
				row[i] = string(x)
			case time.Time:
				row[i] = x.Format(time.RFC3339Nano)
			default:
				row[i] = x
			}
		}
		outRows = append(outRows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}
	return map[string]any{
		"columns":   columns,
		"types":     types,
		"rows":      outRows,
		"row_count": len(outRows),
		"truncated": truncated,
	}, nil
}

// Helper functions for different output formats

func formatJSON(rows *sql.Rows, columnNames []string, limit int) (any, error) {
	var result []map[string]interface{}
	rc := 0

	vals := make([]any, len(columnNames))
	for i := range columnNames {
		vals[i] = new(sql.RawBytes)
	}

	for rows.Next() {
		err := rows.Scan(vals...)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		row := make(map[string]interface{})
		for i, val := range vals {
			// Convert sql.RawBytes to string
			if rawBytes, ok := val.(*sql.RawBytes); ok {
				row[columnNames[i]] = string(*rawBytes)
			} else {
				row[columnNames[i]] = val
			}
		}
		result = append(result, row)
		rc++

		if limit > 0 && rc >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	// Convert to JSON string
	jsonBytes, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %v", err)
	}

	return string(jsonBytes), nil
}

func formatCSV(rows *sql.Rows, columnNames []string, limit int) (any, error) {
	var result strings.Builder
	rc := 0

	// Add header row
	for i, col := range columnNames {
		if i > 0 {
			result.WriteString(",")
		}
		result.WriteString(fmt.Sprintf("%q", col))
	}
	result.WriteString("\n")

	vals := make([]any, len(columnNames))
	for i := range columnNames {
		vals[i] = new(sql.RawBytes)
	}

	for rows.Next() {
		err := rows.Scan(vals...)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		for i, val := range vals {
			if i > 0 {
				result.WriteString(",")
			}
			// Convert sql.RawBytes to string and escape for CSV
			if rawBytes, ok := val.(*sql.RawBytes); ok {
				cellValue := string(*rawBytes)
				// Escape quotes and wrap in quotes if needed
				if strings.Contains(cellValue, `"`) || strings.Contains(cellValue, ",") || strings.Contains(cellValue, "\n") {
					cellValue = strings.ReplaceAll(cellValue, `"`, `""`)
					cellValue = fmt.Sprintf("%q", cellValue)
				}
				result.WriteString(cellValue)
			} else {
				result.WriteString(fmt.Sprintf("%v", val))
			}
		}
		result.WriteString("\n")
		rc++

		if limit > 0 && rc >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	return result.String(), nil
}

func formatTable(rows *sql.Rows, columnNames []string, limit int) (any, error) {
	var result []string
	rc := 0

	// Calculate column widths
	colWidths := make([]int, len(columnNames))
	for i, col := range columnNames {
		colWidths[i] = len(col)
	}

	// First pass: determine column widths
	vals := make([]any, len(columnNames))
	for i := range columnNames {
		vals[i] = new(sql.RawBytes)
	}

	// Store all rows to calculate widths
	var allRows [][]string
	for rows.Next() {
		err := rows.Scan(vals...)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		row := make([]string, len(columnNames))
		for i, val := range vals {
			if rawBytes, ok := val.(*sql.RawBytes); ok {
				row[i] = string(*rawBytes)
			} else {
				row[i] = fmt.Sprintf("%v", val)
			}
			if len(row[i]) > colWidths[i] {
				colWidths[i] = len(row[i])
			}
		}
		allRows = append(allRows, row)
		rc++

		if limit > 0 && rc >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	// Build table
	// Header
	header := "|"
	for i, col := range columnNames {
		header += fmt.Sprintf(" %-*s |", colWidths[i], col)
	}
	result = append(result, header)

	// Separator
	separator := "|"
	for _, width := range colWidths {
		separator += strings.Repeat("-", width+2) + "|"
	}
	result = append(result, separator)

	// Data rows
	for _, row := range allRows {
		rowStr := "|"
		for i, cell := range row {
			rowStr += fmt.Sprintf(" %-*s |", colWidths[i], cell)
		}
		result = append(result, rowStr)
	}

	return result, nil
}

func formatMap(rows *sql.Rows, columnNames []string, limit int) (any, error) {
	var result []map[string]interface{}
	rc := 0

	vals := make([]any, len(columnNames))
	for i := range columnNames {
		vals[i] = new(sql.RawBytes)
	}

	for rows.Next() {
		err := rows.Scan(vals...)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		row := make(map[string]interface{})
		for i, val := range vals {
			// Convert sql.RawBytes to appropriate type
			if rawBytes, ok := val.(*sql.RawBytes); ok {
				// Try to convert to number if possible
				strVal := string(*rawBytes)
				if intVal, err := strconv.Atoi(strVal); err == nil {
					row[columnNames[i]] = intVal
				} else if floatVal, err := strconv.ParseFloat(strVal, 64); err == nil {
					row[columnNames[i]] = floatVal
				} else if strVal == "true" || strVal == "false" {
					row[columnNames[i]] = strVal == "true"
				} else {
					row[columnNames[i]] = strVal
				}
			} else {
				row[columnNames[i]] = val
			}
		}
		result = append(result, row)
		rc++

		if limit > 0 && rc >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	return result, nil
}

func formatArray(rows *sql.Rows, columnNames []string, limit int) (any, error) {
	var result [][]interface{}
	rc := 0

	vals := make([]any, len(columnNames))
	for i := range columnNames {
		vals[i] = new(sql.RawBytes)
	}

	for rows.Next() {
		err := rows.Scan(vals...)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		row := make([]interface{}, len(columnNames))
		for i, val := range vals {
			// Convert sql.RawBytes to appropriate type
			if rawBytes, ok := val.(*sql.RawBytes); ok {
				strVal := string(*rawBytes)
				if intVal, err := strconv.Atoi(strVal); err == nil {
					row[i] = intVal
				} else if floatVal, err := strconv.ParseFloat(strVal, 64); err == nil {
					row[i] = floatVal
				} else if strVal == "true" || strVal == "false" {
					row[i] = strVal == "true"
				} else {
					row[i] = strVal
				}
			} else {
				row[i] = val
			}
		}
		result = append(result, row)
		rc++

		if limit > 0 && rc >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	return result, nil
}

func formatTSV(rows *sql.Rows, columnNames []string, limit int) (any, error) {
	var result strings.Builder
	rc := 0

	// Add header row
	for i, col := range columnNames {
		if i > 0 {
			result.WriteString("\t")
		}
		result.WriteString(col)
	}
	result.WriteString("\n")

	vals := make([]any, len(columnNames))
	for i := range columnNames {
		vals[i] = new(sql.RawBytes)
	}

	for rows.Next() {
		err := rows.Scan(vals...)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		for i, val := range vals {
			if i > 0 {
				result.WriteString("\t")
			}
			if rawBytes, ok := val.(*sql.RawBytes); ok {
				result.WriteString(string(*rawBytes))
			} else {
				result.WriteString(fmt.Sprintf("%v", val))
			}
		}
		result.WriteString("\n")
		rc++

		if limit > 0 && rc >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	return result.String(), nil
}

func formatYAML(rows *sql.Rows, columnNames []string, limit int) (any, error) {
	var result []map[string]interface{}
	rc := 0

	vals := make([]any, len(columnNames))
	for i := range columnNames {
		vals[i] = new(sql.RawBytes)
	}

	for rows.Next() {
		err := rows.Scan(vals...)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		row := make(map[string]interface{})
		for i, val := range vals {
			if rawBytes, ok := val.(*sql.RawBytes); ok {
				strVal := string(*rawBytes)
				// Try type conversion for YAML
				if intVal, err := strconv.Atoi(strVal); err == nil {
					row[columnNames[i]] = intVal
				} else if floatVal, err := strconv.ParseFloat(strVal, 64); err == nil {
					row[columnNames[i]] = floatVal
				} else if strVal == "true" || strVal == "false" {
					row[columnNames[i]] = strVal == "true"
				} else {
					row[columnNames[i]] = strVal
				}
			} else {
				row[columnNames[i]] = val
			}
		}
		result = append(result, row)
		rc++

		if limit > 0 && rc >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	// Convert to YAML string
	yamlBytes, err := yaml.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal YAML: %v", err)
	}

	return string(yamlBytes), nil
}

func formatXML(rows *sql.Rows, columnNames []string, limit int) (any, error) {
	var result []string
	rc := 0

	// Start XML
	result = append(result, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>")
	result = append(result, "<results>")

	vals := make([]any, len(columnNames))
	for i := range columnNames {
		vals[i] = new(sql.RawBytes)
	}

	for rows.Next() {
		err := rows.Scan(vals...)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		row := "  <row>"
		for i, val := range vals {
			if rawBytes, ok := val.(*sql.RawBytes); ok {
				cellValue := string(*rawBytes)
				// Escape XML characters
				cellValue = strings.ReplaceAll(cellValue, "&", "&amp;")
				cellValue = strings.ReplaceAll(cellValue, "<", "&lt;")
				cellValue = strings.ReplaceAll(cellValue, ">", "&gt;")
				cellValue = strings.ReplaceAll(cellValue, "\"", "&quot;")
				cellValue = strings.ReplaceAll(cellValue, "'", "&apos;")
				row += fmt.Sprintf("    <%s>%s</%s>", columnNames[i], cellValue, columnNames[i])
			} else {
				row += fmt.Sprintf("    <%s>%v</%s>", columnNames[i], val, columnNames[i])
			}
		}
		row += "  </row>"
		result = append(result, row)
		rc++

		if limit > 0 && rc >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	result = append(result, "</results>")
	return result, nil
}

func formatJSONL(rows *sql.Rows, columnNames []string, limit int) (any, error) {
	var result []string
	rc := 0

	vals := make([]any, len(columnNames))
	for i := range columnNames {
		vals[i] = new(sql.RawBytes)
	}

	for rows.Next() {
		err := rows.Scan(vals...)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		row := make(map[string]interface{})
		for i, val := range vals {
			if rawBytes, ok := val.(*sql.RawBytes); ok {
				row[columnNames[i]] = string(*rawBytes)
			} else {
				row[columnNames[i]] = val
			}
		}

		// Convert to JSON string (one line per row)
		jsonBytes, err := json.Marshal(row)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal JSON: %v", err)
		}
		result = append(result, string(jsonBytes))
		rc++

		if limit > 0 && rc >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	return result, nil
}

func formatString(rows *sql.Rows, separator string, limit int) (any, error) {
	l := make([]string, 0, 50)
	rc := 0

	// Use columnNames length instead of rows.ColumnTypes()
	columnNames, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get column names: %v", err)
	}
	vals := make([]any, len(columnNames))
	for i := range vals {
		vals[i] = new(sql.RawBytes)
	}

	for rows.Next() {
		err := rows.Scan(vals...)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		// Build row string
		rowStr := ""
		for v := range vals {
			rowStr += sf("%s"+separator, vals[v])[1:]
		}
		if len(rowStr) > 0 {
			rowStr = rowStr[0 : len(rowStr)-1]
		}

		l = append(l, rowStr)
		rc++

		// Check limit
		if limit > 0 && rc >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	return l[:rc], nil
}
