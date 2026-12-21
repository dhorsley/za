package main

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// Timeout profile names. Values are always milliseconds; 0 disables the
// corresponding timeout where the underlying mechanism supports disabling.
const (
	timeoutWebServerReadHeader     = "web_server_read_header"
	timeoutWebServerRead           = "web_server_read"
	timeoutWebServerWrite          = "web_server_write"
	timeoutWebServerIdle           = "web_server_idle"
	timeoutWebClient               = "web_client"
	timeoutWebClientDial           = "web_client_dial"
	timeoutWebClientTLSHandshake   = "web_client_tls_handshake"
	timeoutWebClientResponseHeader = "web_client_response_header"
	timeoutWebClientIdle           = "web_client_idle"
	timeoutDbQuery                 = "db_query"
	timeoutTask                    = "task"
	timeoutCommand                 = "command"
)

var timeoutDefaultOrder = []string{
	timeoutWebServerReadHeader,
	timeoutWebServerRead,
	timeoutWebServerWrite,
	timeoutWebServerIdle,
	timeoutWebClient,
	timeoutWebClientDial,
	timeoutWebClientTLSHandshake,
	timeoutWebClientResponseHeader,
	timeoutWebClientIdle,
	timeoutDbQuery,
	timeoutTask,
	timeoutCommand,
}

var timeoutDefaults = map[string]int64{
	timeoutWebServerReadHeader:     10000,
	timeoutWebServerRead:           120000,
	timeoutWebServerWrite:          120000,
	timeoutWebServerIdle:           120000,
	timeoutWebClient:               30000,
	timeoutWebClientDial:           10000,
	timeoutWebClientTLSHandshake:   10000,
	timeoutWebClientResponseHeader: 15000,
	timeoutWebClientIdle:           90000,
	timeoutDbQuery:                 30000,
	timeoutTask:                    0,
	timeoutCommand:                 120000,
}

// Short option-map aliases accepted by timeout() and web server options.
var timeoutAliases = map[string]string{
	"server_read_header":     timeoutWebServerReadHeader,
	"server_read":            timeoutWebServerRead,
	"server_write":           timeoutWebServerWrite,
	"server_idle":            timeoutWebServerIdle,
	"read_header":            timeoutWebServerReadHeader,
	"read":                   timeoutWebServerRead,
	"write":                  timeoutWebServerWrite,
	"idle":                   timeoutWebServerIdle,
	"client":                 timeoutWebClient,
	"client_dial":            timeoutWebClientDial,
	"client_tls_handshake":   timeoutWebClientTLSHandshake,
	"client_response_header": timeoutWebClientResponseHeader,
	"client_idle":            timeoutWebClientIdle,
}

const maxTimeoutMs int64 = (1<<63 - 1) / 1_000_000

var timeoutMu sync.RWMutex
var timeoutVersion uint64

type timeoutSnapshot struct {
	version                 uint64
	webServerReadHeader     int64
	webServerRead           int64
	webServerWrite          int64
	webServerIdle           int64
	webClient               int64
	webClientDial           int64
	webClientTLSHandshake   int64
	webClientResponseHeader int64
	webClientIdle           int64
	dbQuery                 int64
	task                    int64
	command                 int64
}

func isTimeoutProfile(name string) bool {
	switch name {
	case timeoutWebServerReadHeader,
		timeoutWebServerRead,
		timeoutWebServerWrite,
		timeoutWebServerIdle,
		timeoutWebClient,
		timeoutWebClientDial,
		timeoutWebClientTLSHandshake,
		timeoutWebClientResponseHeader,
		timeoutWebClientIdle,
		timeoutDbQuery,
		timeoutTask,
		timeoutCommand:
		return true
	}
	return false
}

func canonicalTimeoutName(name string) (string, bool) {
	n := strings.ToLower(strings.TrimSpace(name))
	if alias, ok := timeoutAliases[n]; ok {
		n = alias
	}
	if !isTimeoutProfile(n) {
		return "", false
	}
	return n, true
}

func getTimeoutSnapshot() timeoutSnapshot {
	timeoutMu.RLock()
	defer timeoutMu.RUnlock()
	return timeoutSnapshot{
		version:                 timeoutVersion,
		webServerReadHeader:     timeoutDefaults[timeoutWebServerReadHeader],
		webServerRead:           timeoutDefaults[timeoutWebServerRead],
		webServerWrite:          timeoutDefaults[timeoutWebServerWrite],
		webServerIdle:           timeoutDefaults[timeoutWebServerIdle],
		webClient:               timeoutDefaults[timeoutWebClient],
		webClientDial:           timeoutDefaults[timeoutWebClientDial],
		webClientTLSHandshake:   timeoutDefaults[timeoutWebClientTLSHandshake],
		webClientResponseHeader: timeoutDefaults[timeoutWebClientResponseHeader],
		webClientIdle:           timeoutDefaults[timeoutWebClientIdle],
		dbQuery:                 timeoutDefaults[timeoutDbQuery],
		task:                    timeoutDefaults[timeoutTask],
		command:                 timeoutDefaults[timeoutCommand],
	}
}

func getTimeoutMs(name string) (int64, bool) {
	canonical, ok := canonicalTimeoutName(name)
	if !ok {
		return 0, false
	}
	timeoutMu.RLock()
	v := timeoutDefaults[canonical]
	timeoutMu.RUnlock()
	return v, true
}

func setTimeoutMs(name string, ms int64) (int64, error) {
	canonical, ok := canonicalTimeoutName(name)
	if !ok {
		return 0, fmt.Errorf("unknown timeout profile '%s' (valid: %s)", name, strings.Join(timeoutDefaultOrder, ", "))
	}
	if ms < 0 || ms > maxTimeoutMs {
		return 0, fmt.Errorf("timeout must be between 0 and %d milliseconds", maxTimeoutMs)
	}
	timeoutMu.Lock()
	prev := timeoutDefaults[canonical]
	timeoutDefaults[canonical] = ms
	timeoutVersion++
	timeoutMu.Unlock()
	return prev, nil
}

func timeoutDurationMs(ms int64) time.Duration {
	if ms <= 0 {
		return 0
	}
	return time.Duration(ms) * time.Millisecond
}

func parseTimeoutMilliseconds(v any) (int64, error) {
	rangeErr := fmt.Errorf("timeout must be an integer between 0 and %d milliseconds", maxTimeoutMs)
	switch v.(type) {
	case float32, float64:
		f, invalid := GetAsFloat(v)
		if invalid || math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > float64(maxTimeoutMs) || math.Trunc(f) != f {
			return 0, rangeErr
		}
		return int64(f), nil
	}
	if !isPrimitiveNumber(v) {
		return 0, rangeErr
	}
	n, invalid := GetAsInt64(v)
	if invalid || n < 0 || n > maxTimeoutMs {
		return 0, rangeErr
	}
	return n, nil
}

func timeoutDefaultsMap() map[string]any {
	timeoutMu.RLock()
	defer timeoutMu.RUnlock()
	m := make(map[string]any, len(timeoutDefaultOrder))
	for _, name := range timeoutDefaultOrder {
		m[name] = int(timeoutDefaults[name])
	}
	return m
}

func parseWebServerTimeoutOptions(options map[string]any, base timeoutSnapshot) (readHeader, read, write, idle int64, err error) {
	readHeader = base.webServerReadHeader
	read = base.webServerRead
	write = base.webServerWrite
	idle = base.webServerIdle
	if options == nil {
		return
	}
	for key, value := range options {
		canonical, ok := canonicalTimeoutName(key)
		if !ok {
			return 0, 0, 0, 0, fmt.Errorf("unknown web server timeout option '%s'", key)
		}
		ms, err := parseTimeoutMilliseconds(value)
		if err != nil {
			return 0, 0, 0, 0, fmt.Errorf("invalid timeout for '%s': %w", key, err)
		}
		switch canonical {
		case timeoutWebServerReadHeader:
			readHeader = ms
		case timeoutWebServerRead:
			read = ms
		case timeoutWebServerWrite:
			write = ms
		case timeoutWebServerIdle:
			idle = ms
		default:
			return 0, 0, 0, 0, fmt.Errorf("timeout profile '%s' is not a web server timeout", key)
		}
	}
	return
}
