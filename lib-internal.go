//go:build !test

package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io/ioutil"
	"math"
	"math/big"
	"net/http" // for key()
	"os"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
	str "strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/VictoriaMetrics/metrics"
)

var execMode bool // used by report() for errors
var execFs uint32 // used by report() for errors

var (
	evalCallCount  int64
	evalErrorCount int64
	execCallCount  int64
	execErrorCount int64
)

const (
	_AT_NULL             = 0
	_AT_CLKTCK           = 17
	_SYSTEM_CLK_TCK      = 100
	uintSize        uint = 32 << (^uint(0) >> 63)
)

func ulen(args any) (int, error) {
	switch args := args.(type) { // i'm getting fed up of typing these case statements!!
	case nil:
		return 0, nil
	case string:
		return len(args), nil
		// return utf8.RuneCountInString(args), nil
	case []string:
		return len(args), nil
	case []int:
		return len(args), nil
	case []int8:
		return len(args), nil
	case []int16:
		return len(args), nil
	case []int32:
		return len(args), nil
	case []int64:
		return len(args), nil
	case []*big.Int:
		return len(args), nil
	case []*big.Float:
		return len(args), nil
	case []uint8:
		return len(args), nil
	case []uint16:
		return len(args), nil
	case []uint32:
		return len(args), nil
	case []uint64:
		return len(args), nil
	case []float64:
		return len(args), nil
	case []float32:
		return len(args), nil
	case []bool:
		return len(args), nil
	case []dirent:
		return len(args), nil
	case map[string]float64:
		return len(args), nil
	case map[string]string:
		return len(args), nil
	case map[string][]string:
		return len(args), nil
	case map[string]int:
		return len(args), nil
	case map[string]bool:
		return len(args), nil
	case map[string]int64:
		return len(args), nil
	case map[string]uint8:
		return len(args), nil
	case []map[string]any:
		return len(args), nil
	case map[string]any:
		return len(args), nil
	case [][]int:
		return len(args), nil
	case []any:
		return len(args), nil
	case []SlabInfo:
		return len(args), nil
	case []ProcessInfo:
		return len(args), nil
	case []SystemResources:
		return len(args), nil
	case []MemoryInfo:
		return len(args), nil
	case []CPUInfo:
		return len(args), nil
	case []NetworkIOStats:
		return len(args), nil
	case []DiskIOStats:
		return len(args), nil
	case []ProcessTree:
		return len(args), nil
	case []ProcessMap:
		return len(args), nil
	case []ResourceUsage:
		return len(args), nil
	case []ResourceSnapshot:
		return len(args), nil
	case map[string]SlabInfo:
		return len(args), nil
	case map[string]ProcessInfo:
		return len(args), nil
	case map[string]SystemResources:
		return len(args), nil
	case map[string]MemoryInfo:
		return len(args), nil
	case map[string]CPUInfo:
		return len(args), nil
	case map[string]NetworkIOStats:
		return len(args), nil
	case map[string]DiskIOStats:
		return len(args), nil
	case map[string]ProcessTree:
		return len(args), nil
	case map[string]ProcessMap:
		return len(args), nil
	case map[string]ResourceUsage:
		return len(args), nil
	case map[string]ResourceSnapshot:
		return len(args), nil
	case ProcessMap:
		return len(args.Relations), nil
	}

	// Reflection-based fallback for dynamically constructed types
	v := reflect.ValueOf(args)
	if v.IsValid() {
		switch v.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map, reflect.Chan, reflect.String:
			return v.Len(), nil
		}
	}

	return -1, errors.New(sf("Cannot determine length of unknown type '%T' in len()", args))
}

func getMemUsage() (uint64, uint64) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.Alloc, m.Sys
}

func enum_names(ns string, e string) []string {
	globlock.RLock()
	defer globlock.RUnlock()
	l := []string{}
	if !str.Contains(e, "::") {
		if found := uc_match_enum(e); found != "" {
			e = found + "::" + e
		} else {
			e = ns + "::" + e
		}
	}
	if _, found := enum[e]; !found {
		return l
	}
	if len(enum[e].members) == 0 {
		return l
	}
	for _, m := range enum[e].ordered {
		l = append(l, m)
	}
	return l
}

func enum_all(ns string, e string) []any {
	globlock.RLock()
	defer globlock.RUnlock()
	l := []any{}
	if !str.Contains(e, "::") {
		if found := uc_match_enum(e); found != "" {
			e = found + "::" + e
		} else {
			e = ns + "::" + e
		}
	}
	if _, found := enum[e]; !found {
		return l
	}
	if len(enum[e].members) == 0 {
		return l
	}
	for _, m := range enum[e].ordered {
		l = append(l, enum[e].members[m])
	}
	return l
}

// Native standard-library symbols in the reserved std:: namespace.
// The constant map and enum-key set are rebuilt only during startup by
// initializeStdNativeSymbols() and treated as immutable afterwards.
var stdNativeConstants = map[string]any{}
var stdNativeEnumKeys = map[string]struct{}{}
var stdNativeStructTypes map[string]reflect.Type
var stdNativeStructFields map[string][]any
var stdNativeStructNamesByType map[reflect.Type]string
var stdNativeStructFieldIndexes map[reflect.Type]map[string]int
var (
	stdNativeStructUserInfoType   = reflect.TypeOf(UserInfo{})
	stdNativeStructGroupInfoType  = reflect.TypeOf(GroupInfo{})
	stdNativeStructS3SumReplyType = reflect.TypeOf(s3sum_reply{})
)
var stdNativeStructTypeList = []reflect.Type{stdNativeStructUserInfoType, stdNativeStructGroupInfoType, stdNativeStructS3SumReplyType}

type stdCategoryInfo struct {
	functions map[string]ExpressionFunction
	constants map[string]any
	enums     map[string]string
	structs   map[string]string
	aliases   map[string]string
}

type stdCategoryAliasSpec struct {
	category string
	alias    string
	target   string
}

var stdCategoryAliasSpecs = []stdCategoryAliasSpec{
	{category: "db", alias: "connect", target: "db_init"},
	{category: "db", alias: "open", target: "db_open"},
	{category: "db", alias: "query", target: "db_query"},
	{category: "db", alias: "query_page", target: "db_query_page"},
	{category: "db", alias: "execute", target: "db_exec"},
	{category: "db", alias: "export", target: "db_export"},
	{category: "db", alias: "close", target: "db_close"},
	{category: "db", alias: "begin", target: "db_begin"},
	{category: "db", alias: "commit", target: "db_commit"},
	{category: "db", alias: "rollback", target: "db_rollback"},
	{category: "cron", alias: "parse", target: "cron_parse"},
	{category: "cron", alias: "from_quartz", target: "quartz_to_cron"},
	{category: "cron", alias: "next", target: "cron_next"},
	{category: "cron", alias: "validate", target: "cron_validate"},
	{category: "date", alias: "epoch", target: "epoch_time"},
	{category: "date", alias: "epoch_nano", target: "epoch_nano_time"},
	{category: "date", alias: "human", target: "date_human"},
	{category: "date", alias: "hour", target: "time_hours"},
	{category: "date", alias: "minute", target: "time_minutes"},
	{category: "date", alias: "second", target: "time_seconds"},
	{category: "date", alias: "nano", target: "time_nanos"},
	{category: "date", alias: "weekday", target: "time_dow"},
	{category: "date", alias: "day", target: "time_dom"},
	{category: "date", alias: "month", target: "time_month"},
	{category: "date", alias: "year", target: "time_year"},
	{category: "date", alias: "zone", target: "time_zone"},
	{category: "date", alias: "zone_offset", target: "time_zone_offset"},
	{category: "error", alias: "message", target: "error_message"},
	{category: "error", alias: "source_location", target: "error_source_location"},
	{category: "error", alias: "source_context", target: "error_source_context"},
	{category: "error", alias: "source_line_numbers", target: "error_source_line_numbers"},
	{category: "error", alias: "call_chain", target: "error_call_chain"},
	{category: "error", alias: "call_stack", target: "error_call_stack"},
	{category: "error", alias: "local_variables", target: "error_local_variables"},
	{category: "error", alias: "global_variables", target: "error_global_variables"},
	{category: "error", alias: "default_handler", target: "error_default_handler"},
	{category: "error", alias: "extend", target: "error_extend"},
	{category: "error", alias: "emergency_exit", target: "error_emergency_exit"},
	{category: "error", alias: "filename", target: "error_filename"},
	{category: "error", alias: "style", target: "error_style"},
	{category: "file", alias: "mode", target: "file_mode"},
	{category: "file", alias: "size", target: "file_size"},
	{category: "file", alias: "read", target: "read_file"},
	{category: "file", alias: "write", target: "write_file"},
	{category: "gzip", alias: "compress", target: "gzip_compress"},
	{category: "gzip", alias: "decompress", target: "gzip_decompress"},
	{category: "gzip", alias: "compress_bytes", target: "gzip_compress_bytes"},
	{category: "gzip", alias: "decompress_bytes", target: "gzip_decompress_bytes"},
	{category: "html", alias: "page", target: "wpage"},
	{category: "html", alias: "body", target: "wbody"},
	{category: "html", alias: "div", target: "wdiv"},
	{category: "html", alias: "a", target: "wa"},
	{category: "html", alias: "img", target: "wimg"},
	{category: "html", alias: "head", target: "whead"},
	{category: "html", alias: "link", target: "wlink"},
	{category: "html", alias: "p", target: "wp"},
	{category: "html", alias: "table", target: "wtable"},
	{category: "html", alias: "thead", target: "wthead"},
	{category: "html", alias: "tbody", target: "wtbody"},
	{category: "html", alias: "tr", target: "wtr"},
	{category: "html", alias: "th", target: "wth"},
	{category: "html", alias: "td", target: "wtd"},
	{category: "html", alias: "h1", target: "wh1"},
	{category: "html", alias: "h2", target: "wh2"},
	{category: "html", alias: "h3", target: "wh3"},
	{category: "html", alias: "h4", target: "wh4"},
	{category: "html", alias: "h5", target: "wh5"},
	{category: "html", alias: "ol", target: "wol"},
	{category: "html", alias: "ul", target: "wul"},
	{category: "html", alias: "li", target: "wli"},
	{category: "html", alias: "escape", target: "html_escape"},
	{category: "html", alias: "unescape", target: "html_unescape"},
	{category: "image", alias: "start", target: "svg_start"},
	{category: "image", alias: "end", target: "svg_end"},
	{category: "image", alias: "title", target: "svg_title"},
	{category: "image", alias: "desc", target: "svg_desc"},
	{category: "image", alias: "plot", target: "svg_plot"},
	{category: "image", alias: "circle", target: "svg_circle"},
	{category: "image", alias: "ellipse", target: "svg_ellipse"},
	{category: "image", alias: "rect", target: "svg_rect"},
	{category: "image", alias: "roundrect", target: "svg_roundrect"},
	{category: "image", alias: "square", target: "svg_square"},
	{category: "image", alias: "line", target: "svg_line"},
	{category: "image", alias: "polyline", target: "svg_polyline"},
	{category: "image", alias: "polygon", target: "svg_polygon"},
	{category: "image", alias: "text", target: "svg_text"},
	{category: "image", alias: "grid", target: "svg_grid"},
	{category: "image", alias: "def", target: "svg_def"},
	{category: "image", alias: "def_end", target: "svg_def_end"},
	{category: "image", alias: "group", target: "svg_group"},
	{category: "image", alias: "group_end", target: "svg_group_end"},
	{category: "image", alias: "link", target: "svg_link"},
	{category: "image", alias: "link_end", target: "svg_link_end"},
	{category: "ini", alias: "read", target: "ini_read"},
	{category: "ini", alias: "write", target: "ini_write"},
	{category: "ini", alias: "meta_update", target: "ini_meta_update"},
	{category: "ini", alias: "get_global", target: "ini_get_global"},
	{category: "ini", alias: "set_global", target: "ini_set_global"},
	{category: "ini", alias: "new_section", target: "ini_new_section"},
	{category: "ini", alias: "insert_section", target: "ini_insert_section"},
	{category: "ini", alias: "delete_section", target: "ini_delete_section"},
	{category: "ini", alias: "add_key", target: "ini_add_key"},
	{category: "ini", alias: "set_key", target: "ini_set_key"},
	{category: "ini", alias: "delete_key", target: "ini_delete_key"},
	{category: "ini", alias: "get_key", target: "ini_get_key"},
	{category: "ini", alias: "has_key", target: "ini_has_key"},
	{category: "ini", alias: "list_keys", target: "ini_list_keys"},
	{category: "ini", alias: "get_section", target: "ini_get_section"},
	{category: "ini", alias: "set_section", target: "ini_set_section"},
	{category: "ini", alias: "add_key_with_comment", target: "ini_add_key_with_comment"},
	{category: "metrics", alias: "enabled", target: "metric_enabled"},
	{category: "metrics", alias: "register", target: "metric_register"},
	{category: "metrics", alias: "deregister", target: "metric_deregister"},
	{category: "metrics", alias: "inc", target: "metric_inc"},
	{category: "metrics", alias: "add", target: "metric_add"},
	{category: "metrics", alias: "set", target: "metric_set"},
	{category: "metrics", alias: "observe", target: "metric_observe"},
	{category: "network", alias: "stats", target: "network_stats"},
	{category: "network", alias: "interfaces", target: "net_interfaces"},
	{category: "network", alias: "interfaces_detailed", target: "net_interfaces_detailed"},
	{category: "pcre", alias: "match", target: "reg_match"},
	{category: "pcre", alias: "filter", target: "reg_filter"},
	{category: "pcre", alias: "replace", target: "reg_replace"},
	{category: "smtp", alias: "send", target: "smtp_send"},
	{category: "smtp", alias: "send_with_auth", target: "smtp_send_with_auth"},
	{category: "smtp", alias: "send_with_attachments", target: "smtp_send_with_attachments"},
	{category: "sum", alias: "md5", target: "md5sum"},
	{category: "sum", alias: "sha1", target: "sha1sum"},
	{category: "sum", alias: "sha224", target: "sha224sum"},
	{category: "sum", alias: "sha256", target: "sha256sum"},
	{category: "sum", alias: "s3", target: "s3sum"},
	{category: "tui", alias: "new", target: "tui_new"},
	{category: "tui", alias: "style", target: "tui_new_style"},
	{category: "tui", alias: "box", target: "tui_box"},
	{category: "tui", alias: "screen", target: "tui_screen"},
	{category: "tui", alias: "text", target: "tui_text"},
	{category: "tui", alias: "pager", target: "tui_pager"},
	{category: "tui", alias: "menu", target: "tui_menu"},
	{category: "tui", alias: "progress", target: "tui_progress"},
	{category: "tui", alias: "progress_reset", target: "tui_progress_reset"},
	{category: "tui", alias: "clear", target: "tui_clear"},
	{category: "tui", alias: "template", target: "tui_template"},
	{category: "tui", alias: "table", target: "tui_table"},
	{category: "tui", alias: "table_select", target: "tui_table_select"},
	{category: "tui", alias: "radio", target: "tui_radio"},
	{category: "uuid", alias: "generate", target: "uuid_generate"},
	{category: "uuid", alias: "parse", target: "uuid_parse"},
	{category: "uuid", alias: "validate", target: "uuid_validate"},
	{category: "web", alias: "head", target: "web_head"},
	{category: "web", alias: "get", target: "web_get"},
	{category: "web", alias: "custom", target: "web_custom"},
	{category: "web", alias: "post", target: "web_post"},
	{category: "web", alias: "raw_send", target: "web_raw_send"},
	{category: "web", alias: "serve_start", target: "web_serve_start"},
	{category: "web", alias: "serve_start_tls", target: "web_serve_start_tls"},
	{category: "web", alias: "serve_stop", target: "web_serve_stop"},
	{category: "web", alias: "serve_up", target: "web_serve_up"},
	{category: "web", alias: "serve_path", target: "web_serve_path"},
	{category: "web", alias: "serve_log_throttle", target: "web_serve_log_throttle"},
	{category: "web", alias: "display", target: "web_display"},
	{category: "web", alias: "serve_decode", target: "web_serve_decode"},
	{category: "web", alias: "reply", target: "web_reply"},
	{category: "web", alias: "reply_file", target: "web_reply_file"},
	{category: "web", alias: "serve_log", target: "web_serve_log"},
	{category: "web", alias: "max_clients", target: "web_max_clients"},
	{category: "web", alias: "cache_enable", target: "web_cache_enable"},
	{category: "web", alias: "cache_max_size", target: "web_cache_max_size"},
	{category: "web", alias: "cache_max_age", target: "web_cache_max_age"},
	{category: "web", alias: "cache_cleanup_interval", target: "web_cache_cleanup_interval"},
	{category: "web", alias: "cache_max_memory", target: "web_cache_max_memory"},
	{category: "web", alias: "cache_purge", target: "web_cache_purge"},
	{category: "web", alias: "cache_stats", target: "web_cache_stats"},
	{category: "web", alias: "gzip_enable", target: "web_gzip_enable"},
	{category: "yaml", alias: "parse", target: "yaml_parse"},
	{category: "yaml", alias: "marshal", target: "yaml_marshal"},
	{category: "yaml", alias: "get", target: "yaml_get"},
	{category: "yaml", alias: "set", target: "yaml_set"},
	{category: "yaml", alias: "delete", target: "yaml_delete"},
	{category: "zip", alias: "create", target: "zip_create"},
	{category: "zip", alias: "create_from_dir", target: "zip_create_from_dir"},
	{category: "zip", alias: "extract", target: "zip_extract"},
	{category: "zip", alias: "extract_file", target: "zip_extract_file"},
	{category: "zip", alias: "entries", target: "zip_list"},
	{category: "zip", alias: "add", target: "zip_add"},
	{category: "zip", alias: "remove", target: "zip_remove"},
}

// approvedFlatStdCategoryAliases lists category-local aliases that are
// explicitly permitted to share spelling with an unqualified stdlib function.
// Qualified lookup remains separate from unqualified and std:: lookup.
var approvedFlatStdCategoryAliases = map[string]string{
	"html::head":    "whead",
	"html::table":   "wtable",
	"html::tr":      "wtr",
	"pcre::match":   "reg_match",
	"pcre::filter":  "reg_filter",
	"pcre::replace": "reg_replace",
	"tui::table":    "tui_table",
	"web::head":     "web_head",
	"yaml::delete":  "yaml_delete",
	"zip::remove":   "zip_remove",
}

func isReservedStdCategoryAlias(name string) bool {
	if name == "" || name == "std" || name == "main" || name == "global" || name == "anon" ||
		name == "int" || name == "uint" || name == "float" || name == "string" ||
		name == "map" || name == "array" || name == "any" || name == "pointer" ||
		name == "bool" || name == "number" || name == "nil" || name == "bigi" || name == "bigf" {
		return true
	}
	for _, kw := range completions {
		if str.EqualFold(kw, name) {
			return true
		}
	}
	return false
}

func registerStdCategoryAlias(registry map[string]*stdCategoryInfo, spec stdCategoryAliasSpec) error {
	info := registry[spec.category]
	if info == nil {
		return fmt.Errorf("unknown standard-library category %q for alias %q", spec.category, spec.alias)
	}
	if !validStdNativeIdentifier(spec.alias) || isReservedStdCategoryAlias(spec.alias) {
		return fmt.Errorf("invalid standard-library alias name %q in category %q", spec.alias, spec.category)
	}
	if _, exists := registry[spec.alias]; exists {
		return fmt.Errorf("standard-library alias %q conflicts with a category namespace", spec.alias)
	}
	if info.functions == nil || info.functions[spec.target] == nil {
		return fmt.Errorf("standard-library alias %q target %q not found in category %q", spec.alias, spec.target, spec.category)
	}
	if info.aliases != nil {
		if _, exists := info.aliases[spec.target]; exists {
			return fmt.Errorf("standard-library alias %q cannot target another alias %q", spec.alias, spec.target)
		}
		if _, exists := info.aliases[spec.alias]; exists {
			return fmt.Errorf("duplicate standard-library alias %q in category %q", spec.alias, spec.category)
		}
	}
	if _, exists := info.functions[spec.alias]; exists {
		return fmt.Errorf("standard-library alias %q conflicts with function in category %q", spec.alias, spec.category)
	}
	if info.constants != nil {
		if _, exists := info.constants[spec.alias]; exists {
			return fmt.Errorf("standard-library alias %q conflicts with constant in category %q", spec.alias, spec.category)
		}
	}
	if info.enums != nil {
		if _, exists := info.enums[spec.alias]; exists {
			return fmt.Errorf("standard-library alias %q conflicts with enum in category %q", spec.alias, spec.category)
		}
	}
	if info.structs != nil {
		if _, exists := info.structs[spec.alias]; exists {
			return fmt.Errorf("standard-library alias %q conflicts with struct in category %q", spec.alias, spec.category)
		}
	}
	if _, exists := stdlib[spec.alias]; exists {
		if approvedTarget, approved := approvedFlatStdCategoryAliases[spec.category+"::"+spec.alias]; !approved || approvedTarget != spec.target {
			return fmt.Errorf("standard-library alias %q conflicts with a global standard-library name", spec.alias)
		}
	}
	if info.aliases == nil {
		info.aliases = make(map[string]string)
	}
	info.functions[spec.alias] = info.functions[spec.target]
	info.aliases[spec.alias] = spec.target
	return nil
}

var stdCategories map[string]*stdCategoryInfo
var stdCategoryAliasTargets map[string]stdCategoryAliasSpec

// stdCategoryLocalFunctions holds functions that live directly in a category
// namespace without occupying a flat/global stdlib name or category alias.
var stdCategoryLocalFunctions = make(map[string]map[string]ExpressionFunction)
var stdCategoryLocalHelp = make(map[string]map[string]LibHelp)

func resetStdCategoryLocalFunctions() {
	stdCategoryLocalFunctions = make(map[string]map[string]ExpressionFunction)
	stdCategoryLocalHelp = make(map[string]map[string]LibHelp)
}

type stdNamespaceFunctionInfo struct {
	Category  string
	Name      string
	Qualified string
	Help      LibHelp
}

func sortedStdNamespaceFunctions() []stdNamespaceFunctionInfo {
	out := make([]stdNamespaceFunctionInfo, 0)
	cats := make([]string, 0, len(stdCategoryLocalFunctions))
	for cat := range stdCategoryLocalFunctions {
		cats = append(cats, cat)
	}
	sort.Strings(cats)
	for _, cat := range cats {
		names := make([]string, 0, len(stdCategoryLocalFunctions[cat]))
		for name := range stdCategoryLocalFunctions[cat] {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			var help LibHelp
			if h, ok := stdCategoryLocalHelp[cat]; ok {
				help = h[name]
			}
			out = append(out, stdNamespaceFunctionInfo{Category: cat, Name: name, Qualified: cat + "::" + name, Help: help})
		}
	}
	return out
}

// mergedFuncCategories returns a snapshot of flat categories plus
// namespace-local categories using bare local function names. The global flat
// categories map and flat metadata maps remain untouched.
func mergedFuncCategories() map[string][]string {
	out := make(map[string][]string, len(categories)+len(stdCategoryLocalFunctions))
	for cat, funcs := range categories {
		cp := make([]string, len(funcs))
		copy(cp, funcs)
		out[cat] = cp
	}
	cats := make([]string, 0, len(stdCategoryLocalFunctions))
	for cat := range stdCategoryLocalFunctions {
		cats = append(cats, cat)
	}
	sort.Strings(cats)
	for _, cat := range cats {
		names := make([]string, 0, len(stdCategoryLocalFunctions[cat]))
		for name := range stdCategoryLocalFunctions[cat] {
			names = append(names, name)
		}
		sort.Strings(names)
		if existing, ok := out[cat]; ok {
			seen := make(map[string]struct{}, len(existing)+len(names))
			for _, name := range existing {
				seen[name] = struct{}{}
			}
			for _, name := range names {
				if _, dup := seen[name]; !dup {
					existing = append(existing, name)
					seen[name] = struct{}{}
				}
			}
			out[cat] = existing
		} else {
			out[cat] = names
		}
	}
	return out
}

func parseQualifiedStdFunction(name string) (category, local string, ok bool) {
	parts := strings.Split(name, "::")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func lookupNamespaceFunctionHelp(name string) (stdNamespaceFunctionInfo, bool) {
	cat, local, ok := parseQualifiedStdFunction(name)
	if !ok {
		return stdNamespaceFunctionInfo{}, false
	}
	funcs := stdCategoryLocalFunctions[cat]
	if funcs == nil {
		return stdNamespaceFunctionInfo{}, false
	}
	if _, exists := funcs[local]; !exists {
		return stdNamespaceFunctionInfo{}, false
	}
	var help LibHelp
	if h, ok := stdCategoryLocalHelp[cat]; ok {
		help = h[local]
	}
	return stdNamespaceFunctionInfo{Category: cat, Name: local, Qualified: cat + "::" + local, Help: help}, true
}

func lookupFunctionHelpAny(name string) (LibHelp, bool) {
	if h, ok := slhelp[name]; ok {
		return h, true
	}
	if info, ok := lookupNamespaceFunctionHelp(name); ok {
		return info.Help, true
	}
	return LibHelp{}, false
}

func registerStdCategoryLocalFunction(category, name string, fn ExpressionFunction) error {
	if category == "" || name == "" || fn == nil {
		return fmt.Errorf("invalid namespace-local standard-library function %q::%q", category, name)
	}
	funcs := stdCategoryLocalFunctions[category]
	if funcs == nil {
		funcs = make(map[string]ExpressionFunction)
		stdCategoryLocalFunctions[category] = funcs
	}
	if existing, exists := funcs[name]; exists {
		if reflect.ValueOf(existing).Pointer() != reflect.ValueOf(fn).Pointer() {
			return fmt.Errorf("duplicate namespace-local standard-library function %q in category %q", name, category)
		}
		return nil
	}
	funcs[name] = fn
	return nil
}

func registerStdCategoryLocalFunctionWithHelp(category, name string, help LibHelp, fn ExpressionFunction) error {
	if err := registerStdCategoryLocalFunction(category, name, fn); err != nil {
		return err
	}
	helps := stdCategoryLocalHelp[category]
	if helps == nil {
		helps = make(map[string]LibHelp)
		stdCategoryLocalHelp[category] = helps
	}
	helps[name] = help
	return nil
}

var stdNativeConstantCategories = map[string]string{
	"PI":                 "math",
	"E":                  "math",
	"TAU":                "math",
	"PHI":                "math",
	"LN2":                "math",
	"LN10":               "math",
	"SQRT2":              "math",
	"MS_PER_SECOND":      "date",
	"MS_PER_MINUTE":      "date",
	"MS_PER_HOUR":        "date",
	"MS_PER_DAY":         "date",
	"NS_PER_MILLISECOND": "date",
	"NS_PER_SECOND":      "date",
}

var stdNativeEnumCategories = map[string]string{
	"FileMode":   "file",
	"FileLock":   "file",
	"HttpMethod": "web",
	"S3SumError": "sum",
}

var stdNativeStructCategories = map[string]string{
	"UserInfo":    "os",
	"GroupInfo":   "os",
	"S3SumResult": "sum",
}

type stdNativeConstantSpec struct {
	name  string
	value any
}

type stdNativeEnumMemberSpec struct {
	name  string
	value any
}

type stdNativeEnumSpec struct {
	name    string
	members []stdNativeEnumMemberSpec
}

var stdNativeConstantSpecs = []stdNativeConstantSpec{
	{"PI", math.Pi},
	{"E", math.E},
	{"TAU", 2 * math.Pi},
	{"PHI", (1 + math.Sqrt(5)) / 2},
	{"LN2", math.Ln2},
	{"LN10", math.Ln10},
	{"SQRT2", math.Sqrt2},
	{"MS_PER_SECOND", int(1000)},
	{"MS_PER_MINUTE", int(60000)},
	{"MS_PER_HOUR", int(3600000)},
	{"MS_PER_DAY", int(86400000)},
	{"NS_PER_MILLISECOND", int(1000000)},
	{"NS_PER_SECOND", int(1000000000)},
}

var stdNativeEnumSpecs = []stdNativeEnumSpec{
	{
		name: "FileMode",
		members: []stdNativeEnumMemberSpec{
			{"read", "r"},
			{"write", "w"},
			{"append", "wa"},
		},
	},
	{
		name: "FileLock",
		members: []stdNativeEnumMemberSpec{
			{"read", "read"},
			{"write", "write"},
			{"unlock", "unlock"},
		},
	},
	{
		name: "HttpMethod",
		members: []stdNativeEnumMemberSpec{
			{"get", "GET"},
			{"post", "POST"},
			{"put", "PUT"},
			{"patch", "PATCH"},
			{"delete", "DELETE"},
			{"head", "HEAD"},
			{"options", "OPTIONS"},
		},
	},
	{
		name: "S3SumError",
		members: []stdNativeEnumMemberSpec{
			{"ok", 0},
			{"single_part_warning", 1},
			{"file_error", 2},
			{"checksum_error", 3},
		},
	},
}

type stdNativeStructSpec struct {
	name string
	typ  reflect.Type
}

func validStdNativeIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' {
			continue
		}
		if i > 0 && c >= '0' && c <= '9' {
			continue
		}
		return false
	}
	return true
}

func isScalarStdNativeValue(value any) bool {
	switch value.(type) {
	case bool, string,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return true
	}
	return false
}

func buildStdNativeConstants(specs []stdNativeConstantSpec) (map[string]any, error) {
	constants := make(map[string]any, len(specs))
	for _, spec := range specs {
		if !validStdNativeIdentifier(spec.name) {
			return nil, fmt.Errorf("invalid native std constant name %q", spec.name)
		}
		if !isScalarStdNativeValue(spec.value) {
			return nil, fmt.Errorf("native std constant %q must have a scalar value, got %T", spec.name, spec.value)
		}
		if _, exists := constants[spec.name]; exists {
			return nil, fmt.Errorf("duplicate native std constant %q", spec.name)
		}
		if _, exists := stdlib[spec.name]; exists {
			return nil, fmt.Errorf("native std constant %q conflicts with a standard-library function", spec.name)
		}
		constants[spec.name] = spec.value
	}
	return constants, nil
}

func buildStdNativeEnums(specs []stdNativeEnumSpec, constants map[string]any) (map[string]*enum_s, map[string]struct{}, error) {
	enums := make(map[string]*enum_s, len(specs))
	keys := make(map[string]struct{}, len(specs))
	for _, spec := range specs {
		if !validStdNativeIdentifier(spec.name) {
			return nil, nil, fmt.Errorf("invalid native std enum name %q", spec.name)
		}
		if _, exists := constants[spec.name]; exists {
			return nil, nil, fmt.Errorf("native std enum %q conflicts with a native std constant", spec.name)
		}
		if _, exists := stdlib[spec.name]; exists {
			return nil, nil, fmt.Errorf("native std enum %q conflicts with a standard-library function", spec.name)
		}
		fullName := "std::" + spec.name
		if _, exists := keys[fullName]; exists {
			return nil, nil, fmt.Errorf("duplicate native std enum %q", fullName)
		}
		e := &enum_s{
			members:   make(map[string]any, len(spec.members)),
			ordered:   make([]string, 0, len(spec.members)),
			namespace: "std",
		}
		for _, member := range spec.members {
			if !validStdNativeIdentifier(member.name) {
				return nil, nil, fmt.Errorf("invalid member name %q in native std enum %q", member.name, fullName)
			}
			if !isScalarStdNativeValue(member.value) {
				return nil, nil, fmt.Errorf("native std enum %q member %q must have a scalar value, got %T", fullName, member.name, member.value)
			}
			if _, exists := e.members[member.name]; exists {
				return nil, nil, fmt.Errorf("duplicate member %q in native std enum %q", member.name, fullName)
			}
			e.members[member.name] = member.value
			e.ordered = append(e.ordered, member.name)
		}
		enums[fullName] = e
		keys[fullName] = struct{}{}
	}
	return enums, keys, nil
}

func stdNativeStructFieldZaType(field reflect.StructField) (string, error) {
	if !validStdNativeIdentifier(field.Name) {
		return "", fmt.Errorf("invalid field name %q", field.Name)
	}
	typeName := field.Type.String()
	if mapped, exists := Typemap[typeName]; exists && mapped == field.Type {
		return typeName, nil
	}
	if field.Type == reflect.TypeOf(map[string]string{}) {
		return "map[string]string", nil
	}
	return "", fmt.Errorf("unsupported field type %v for field %q", field.Type, field.Name)
}

func buildStdNativeStructs(specs []stdNativeStructSpec, constants map[string]any, enumKeys map[string]struct{}) (map[string]reflect.Type, map[string][]any, error) {
	structTypes := make(map[string]reflect.Type, len(specs))
	structFields := make(map[string][]any, len(specs))
	for _, spec := range specs {
		if !validStdNativeIdentifier(spec.name) {
			return nil, nil, fmt.Errorf("invalid native std struct name %q", spec.name)
		}
		if _, exists := constants[spec.name]; exists {
			return nil, nil, fmt.Errorf("native std struct %q conflicts with a native std constant", spec.name)
		}
		if _, exists := stdlib[spec.name]; exists {
			return nil, nil, fmt.Errorf("native std struct %q conflicts with a standard-library function", spec.name)
		}
		fullName := "std::" + spec.name
		if _, exists := enumKeys[fullName]; exists {
			return nil, nil, fmt.Errorf("native std struct %q conflicts with a native std enum", spec.name)
		}
		if _, exists := structTypes[fullName]; exists {
			return nil, nil, fmt.Errorf("duplicate native std struct %q", fullName)
		}
		if spec.typ == nil || spec.typ.Kind() != reflect.Struct {
			return nil, nil, fmt.Errorf("native std struct %q must be a Go struct type", spec.name)
		}
		if spec.typ.NumField() == 0 {
			return nil, nil, fmt.Errorf("native std struct %q must have at least one field", spec.name)
		}
		fields := make([]any, 0, spec.typ.NumField()*4)
		for i := 0; i < spec.typ.NumField(); i++ {
			field := spec.typ.Field(i)
			if field.Anonymous {
				return nil, nil, fmt.Errorf("native std struct %q does not support embedded field %q", spec.name, field.Name)
			}
			zaType, err := stdNativeStructFieldZaType(field)
			if err != nil {
				return nil, nil, fmt.Errorf("native std struct %q: %w", spec.name, err)
			}
			fields = append(fields, renameSF(field.Name), zaType, false, nil)
		}
		structTypes[fullName] = spec.typ
		structFields[fullName] = fields
	}
	return structTypes, structFields, nil
}

// nativeStructFieldIndexesForType returns the normalized Za field name to Go
// field index map for a registered native std struct. Za field visibility is
// governed by the native struct registration, not by Go field export.
func nativeStructFieldIndexesForType(typ reflect.Type) (map[string]int, bool) {
	indexes, ok := stdNativeStructFieldIndexes[typ]
	return indexes, ok
}

func isNativeStdStructType(typ reflect.Type) bool {
	return typ == stdNativeStructUserInfoType || typ == stdNativeStructGroupInfoType || typ == stdNativeStructS3SumReplyType
}

func nativeStructFieldByName(v reflect.Value, fieldName string) reflect.Value {
	typ := v.Type()
	if isNativeStdStructType(typ) {
		if indexes, ok := nativeStructFieldIndexesForType(typ); ok {
			idx, exists := indexes[fieldName]
			if !exists {
				return reflect.Value{}
			}
			f := v.Field(idx)
			if f.CanAddr() && (!f.CanInterface() || !f.CanSet()) {
				f = reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem()
			}
			return f
		}
	}
	return v.FieldByName(fieldName)
}

func nativeStructFieldType(typ reflect.Type, fieldName string) (reflect.Type, bool) {
	if indexes, ok := nativeStructFieldIndexesForType(typ); ok {
		idx, exists := indexes[fieldName]
		if !exists {
			return nil, false
		}
		return typ.Field(idx).Type, true
	}
	f, ok := typ.FieldByName(fieldName)
	if !ok {
		return nil, false
	}
	return f.Type, true
}

func initializeStdNativeSymbols() error {
	constants, err := buildStdNativeConstants(stdNativeConstantSpecs)
	if err != nil {
		return err
	}
	enums, keys, err := buildStdNativeEnums(stdNativeEnumSpecs, constants)
	if err != nil {
		return err
	}
	structSpecs := []stdNativeStructSpec{
		{"UserInfo", reflect.TypeOf(UserInfo{})},
		{"GroupInfo", reflect.TypeOf(GroupInfo{})},
		{"S3SumResult", reflect.TypeOf(s3sum_reply{})},
	}
	structTypes, structFields, err := buildStdNativeStructs(structSpecs, constants, keys)
	if err != nil {
		return err
	}

	for bareName, category := range stdNativeEnumCategories {
		fullName := "std::" + bareName
		if def, exists := enums[fullName]; exists {
			alias := category + "::" + bareName
			enums[alias] = def
		}
	}

	stdNativeConstants = constants
	globlock.Lock()
	for fullName, def := range enums {
		enum[fullName] = def
	}
	globlock.Unlock()
	stdNativeEnumKeys = keys
	stdNativeStructTypes = structTypes
	stdNativeStructFields = structFields
	nativeNames := make(map[reflect.Type]string, len(structTypes))
	fieldIndexes := make(map[reflect.Type]map[string]int, len(structTypes))
	for fullName, typ := range structTypes {
		nativeNames[typ] = fullName
		indexes := make(map[string]int, typ.NumField())
		for i := 0; i < typ.NumField(); i++ {
			indexes[renameSF(typ.Field(i).Name)] = i
		}
		fieldIndexes[typ] = indexes
	}
	stdNativeStructNamesByType = nativeNames
	stdNativeStructFieldIndexes = fieldIndexes
	structmapslock.Lock()
	if structmaps == nil {
		structmaps = make(map[string][]any)
	}
	for fullName, fields := range structFields {
		structmaps[fullName] = fields
	}
	structmapslock.Unlock()
	if err := initializeStdCategories(); err != nil {
		return err
	}
	bumpSymbolGeneration()
	return nil
}

func lookupStdNativeConstant(name string) (any, bool) {
	value, ok := stdNativeConstants[name]
	return value, ok
}

func isNativeStdEnumKey(fullName string) bool {
	if _, ok := stdNativeEnumKeys[fullName]; ok {
		return true
	}
	// Category-native enum aliases are derived from immutable category metadata
	// and the immutable canonical std:: key set instead of being inserted into
	// a shared mutable map during namespace reassignment.
	if idx := str.Index(fullName, "::"); idx > 0 && idx+2 < len(fullName) {
		ns := fullName[:idx]
		symbol := fullName[idx+2:]
		cat := activeStdCategory(ns)
		if cat == nil || cat.enums == nil {
			return false
		}
		if canonical, exists := cat.enums[symbol]; exists {
			_, ok := stdNativeEnumKeys[canonical]
			return ok
		}
	}
	return false
}

func lookupStdNativeStructType(fullName string) (reflect.Type, bool) {
	typ, ok := stdNativeStructTypes[fullName]
	return typ, ok
}

func isNativeStdStructKey(fullName string) bool {
	_, ok := stdNativeStructTypes[fullName]
	return ok
}

func stdEnsureCategory(registry map[string]*stdCategoryInfo, category string) *stdCategoryInfo {
	info := registry[category]
	if info == nil {
		info = &stdCategoryInfo{}
		registry[category] = info
	}
	return info
}

func registerStdCategoryFunction(registry map[string]*stdCategoryInfo, category, name string, fn ExpressionFunction) error {
	if category == "" || name == "" || fn == nil {
		return fmt.Errorf("invalid standard-library category registration %q::%q", category, name)
	}
	info := stdEnsureCategory(registry, category)
	if info.functions == nil {
		info.functions = make(map[string]ExpressionFunction)
	}
	if existing, exists := info.functions[name]; exists {
		if reflect.ValueOf(existing).Pointer() != reflect.ValueOf(fn).Pointer() {
			return fmt.Errorf("duplicate standard-library function %q in category %q", name, category)
		}
		return nil
	}
	info.functions[name] = fn
	return nil
}

func initializeStdCategories() error {
	registry := make(map[string]*stdCategoryInfo, len(categories)+3)

	for category, names := range categories {
		for _, name := range names {
			fn, exists := stdlib[name]
			if !exists {
				continue
			}
			if err := registerStdCategoryFunction(registry, category, name, fn); err != nil {
				return err
			}
		}
	}

	for category, funcs := range stdCategoryLocalFunctions {
		names := make([]string, 0, len(funcs))
		for name := range funcs {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if err := registerStdCategoryFunction(registry, category, name, funcs[name]); err != nil {
				return err
			}
		}
	}

	for name, value := range stdNativeConstants {
		category := stdNativeConstantCategories[name]
		if category == "" {
			category = "internal"
		}
		info := stdEnsureCategory(registry, category)
		if info.constants == nil {
			info.constants = make(map[string]any)
		}
		if _, exists := info.constants[name]; exists {
			return fmt.Errorf("duplicate standard-library constant %q in category %q", name, category)
		}
		info.constants[name] = value
	}

	for bareName, category := range stdNativeEnumCategories {
		fullName := "std::" + bareName
		if !isNativeStdEnumKey(fullName) {
			continue
		}
		info := stdEnsureCategory(registry, category)
		if info.enums == nil {
			info.enums = make(map[string]string)
		}
		if existing, exists := info.enums[bareName]; exists && existing != fullName {
			return fmt.Errorf("duplicate standard-library enum %q in category %q", bareName, category)
		}
		info.enums[bareName] = fullName
	}

	for fullName := range stdNativeStructTypes {
		if len(fullName) <= 5 || fullName[:5] != "std::" {
			continue
		}
		bareName := fullName[5:]
		category := stdNativeStructCategories[bareName]
		if category == "" {
			category = "internal"
		}
		info := stdEnsureCategory(registry, category)
		if info.structs == nil {
			info.structs = make(map[string]string)
		}
		info.structs[bareName] = fullName
	}

	targets := make(map[string]stdCategoryAliasSpec, len(stdCategoryAliasSpecs))
	for _, spec := range stdCategoryAliasSpecs {
		// Optional categories (currently pcre in netgo/windows/no-regex
		// builds) are absent when their backing implementation is not compiled.
		if registry[spec.category] == nil {
			continue
		}
		if err := registerStdCategoryAlias(registry, spec); err != nil {
			return err
		}
		if existing, exists := targets[spec.target]; exists && (existing.category != spec.category || existing.alias != spec.alias) {
			return fmt.Errorf("duplicate standard-library alias target %q", spec.target)
		}
		targets[spec.target] = spec
	}
	stdCategoryAliasTargets = targets

	stdCategories = registry
	initializeCategoryNamespaceAliases(registry)
	return nil
}

func activeStdCategory(name string) *stdCategoryInfo {
	if name == "" || name == "std" {
		return nil
	}
	snap := currentUseSnapshot()
	if len(snap.moduleAliases) > 0 {
		if _, shadowed := snap.moduleAliases[name]; shadowed {
			return nil
		}
	}
	if len(modlist) > 0 && modlist[name] {
		return nil
	}
	if cat, ok := snap.categoryInfos[name]; ok {
		return cat
	}
	if _, managed := snap.categoryCanonicalAliases[name]; managed {
		return nil
	}
	return stdCategories[name]
}

func isManagedNamespaceCanonical(name string) bool {
	snap := currentUseSnapshot()
	if _, ok := snap.moduleCanonicalAliases[name]; ok {
		return true
	}
	if _, ok := snap.categoryCanonicalAliases[name]; ok {
		return true
	}
	return false
}

func canonicalNamespaceForSourceFrom(name, activeNamespace string) (string, bool) {
	if canonical, ok := canonicalNamespaceForSource(name); ok {
		return canonical, true
	}
	if activeNamespace == name && isManagedNamespaceCanonical(name) {
		return name, true
	}
	return "", false
}

func canonicalNamespaceForSource(name string) (string, bool) {
	if canonical, ok := moduleAliasCanonical(name); ok {
		return canonical, true
	}
	if isReleasedModuleCanonical(name) {
		return "", false
	}
	if canonical, ok := categoryAliasCanonical(name); ok {
		return canonical, true
	}
	snap := currentUseSnapshot()
	if _, managed := snap.categoryCanonicalAliases[name]; managed {
		return "", false
	}
	return name, true
}

func canonicalStdCategoryStructName(name string) (string, bool) {
	idx := str.Index(name, "::")
	if idx <= 0 || idx+2 >= len(name) {
		return "", false
	}
	ns := name[:idx]
	symbol := name[idx+2:]
	if canonical, ok := moduleAliasCanonical(ns); ok {
		if canonical == ns {
			return name, true
		}
		return canonical + "::" + symbol, true
	}
	if isReleasedModuleCanonical(ns) {
		return "", false
	}
	category := activeStdCategory(ns)
	if category == nil || category.structs == nil {
		return "", false
	}
	fullName, exists := category.structs[symbol]
	return fullName, exists
}

func lookupActiveStdCategoryFunction(name string) (ExpressionFunction, bool) {
	idx := str.Index(name, "::")
	if idx <= 0 || idx+2 >= len(name) || str.Index(name[idx+2:], "::") >= 0 {
		return nil, false
	}
	category := activeStdCategory(name[:idx])
	if category == nil || category.functions == nil {
		return nil, false
	}
	fn, exists := category.functions[name[idx+2:]]
	return fn, exists
}

func lookupStdNativeStructFields(fullName string) ([]any, bool) {
	fields, ok := stdNativeStructFields[fullName]
	return fields, ok
}

func stdNativeStructNameForType(typ reflect.Type) (string, bool) {
	name, ok := stdNativeStructNamesByType[typ]
	return name, ok
}

func nativeStdStructRedefineBlocked(parser *leparser, sourceLine int16, structName string) bool {
	if !isNativeStdStructKey(structName) {
		return false
	}
	parser.report(sourceLine, sf("Cannot redefine native standard-library struct '%s'.", structName))
	finish(false, ERR_SYNTAX)
	return true
}

func nativeStdConstantWriteError(alias, name string) error {
	if alias == "std" {
		if _, exists := stdNativeConstants[name]; exists {
			return fmt.Errorf("cannot assign to const binding 'std::%s'", name)
		}
		return nil
	}
	cat := activeStdCategory(alias)
	if cat != nil && cat.constants != nil {
		if _, exists := cat.constants[name]; exists {
			return fmt.Errorf("cannot assign to const binding '%s::%s'", alias, name)
		}
	}
	return nil
}

func nativeStdEnumCanonicalName(alias, enumName string) (string, bool) {
	if alias == "std" {
		fullName := "std::" + enumName
		return fullName, isNativeStdEnumKey(fullName)
	}
	cat := activeStdCategory(alias)
	if cat == nil || cat.enums == nil {
		return "", false
	}
	fullName, exists := cat.enums[enumName]
	if !exists || !isNativeStdEnumKey(fullName) {
		return "", false
	}
	return fullName, true
}

func nativeStdEnumWriteError(alias, name string) error {
	if fullName, exists := nativeStdEnumCanonicalName(alias, name); exists {
		return fmt.Errorf("cannot modify native standard-library enum '%s'", fullName)
	}
	return nil
}

func nativeStdEnumMemberWriteError(alias, enumName, memberName string) error {
	if fullName, exists := nativeStdEnumCanonicalName(alias, enumName); exists {
		return fmt.Errorf("cannot modify native standard-library enum member '%s.%s'", fullName, memberName)
	}
	return nil
}

// fillNativeStruct initializes a registered native Go struct while preserving
// its named Go type identity.
func fillNativeStruct(t *Variable, structvalues []any, nativeType reflect.Type, fieldNames []string) error {
	if len(structvalues) == 0 {
		return nil
	}
	val := reflect.New(nativeType).Elem()
	nextNamePos := 0
	for svpos := 0; svpos < len(structvalues); svpos += 4 {
		nv := structvalues[svpos].(string)
		if len(fieldNames) > 0 {
			if nextNamePos >= len(fieldNames) {
				return fmt.Errorf("too many field names for native struct %s", nativeType)
			}
			nv = fieldNames[nextNamePos]
			nextNamePos++
		}
		tf := nativeStructFieldByName(val, nv)
		if !tf.IsValid() {
			return fmt.Errorf("field %s not found in native struct %s", nv, nativeType)
		}
		nhd := structvalues[svpos+2].(bool)
		ndv := structvalues[svpos+3]
		switch tf.Type().String() {
		case "*big.Int":
			ndv = GetAsBigInt(ndv)
			nhd = true
		case "*big.Float":
			ndv = GetAsBigFloat(ndv)
			nhd = true
		}
		if nhd {
			converted, err := convertAssignmentValue(tf.Type(), ndv)
			if err != nil {
				return fmt.Errorf("cannot set field %s of native struct %s: %w", nv, nativeType, err)
			}
			if converted == nil {
				tf.Set(reflect.Zero(tf.Type()))
			} else {
				rv := reflect.ValueOf(converted)
				if !rv.Type().AssignableTo(tf.Type()) {
					return fmt.Errorf("cannot set field default (%T) for %v (%v)", converted, nv, tf.Type())
				}
				tf.Set(rv)
			}
		}
	}
	(*t).IValue = val.Interface()
	return nil
}

func validateNativeStructNamedField(nativeType reflect.Type, structName, fieldName, fieldType string, value any) error {
	ft, ok := nativeStructFieldType(nativeType, fieldName)
	if !ok {
		return fmt.Errorf("provided argument name '%s' not found in struct '%s'", fieldName, structName)
	}
	if _, convErr := convertAssignmentValue(ft, value); convErr != nil {
		return fmt.Errorf("type mismatch in named field '%s', should be %v", fieldName, fieldType)
	}
	return nil
}

func fillStructForName(t *Variable, structvalues []any, name string, hasAry bool, fieldNames []string) error {
	if !hasAry && len(name) >= 5 && name[0] == 's' && name[1] == 't' && name[2] == 'd' && name[3] == ':' && name[4] == ':' {
		if nativeType, ok := lookupStdNativeStructType(name); ok {
			return fillNativeStruct(t, structvalues, nativeType, fieldNames)
		}
	}
	return fillStruct(t, structvalues, Typemap, hasAry, fieldNames)
}

// eregister - internal function for registering exceptions in the ex enum
// Used by both system initialization and the exreg() stdlib function
func eregister(name string, severity string) bool {
	globlock.Lock()
	defer globlock.Unlock()

	enumName := "main::ex"

	// Check if enum exists, create if not
	if enum[enumName] == nil {
		enum[enumName] = &enum_s{
			members:   make(map[string]any),
			ordered:   []string{},
			namespace: "main",
		}
	}

	// Check if member already exists
	if _, exists := enum[enumName].members[name]; exists {
		return false // Silent failure - member already exists
	}

	// Add new exception with severity
	enum[enumName].members[name] = severity
	enum[enumName].ordered = append(enum[enumName].ordered, name)
	bumpSymbolGeneration()

	return true
}

// initializeExceptionEnum - sets up the ex enum at startup
func initializeExceptionEnum() {
	// Create the ex enum first
	globlock.Lock()
	enumName := "main::ex"
	enum[enumName] = &enum_s{
		members:   make(map[string]any),
		ordered:   []string{},
		namespace: "main",
	}
	globlock.Unlock()

	// Add all categories[] keys with default severity
	for categoryKey := range categories {
		eregister(categoryKey, "error") // Default severity for categories
	}

	// Add common runtime exceptions with appropriate severities
	eregister("divide_by_zero", "error")
	eregister("null_pointer", "error")
	eregister("index_out_of_bounds", "error")
	eregister("stack_overflow", "error")
	eregister("memory_exhausted", "error")
	eregister("invalid_operation", "error")
	eregister("not_implemented", "warn")
	eregister("timeout", "warn")
	eregister("cancelled", "info")
	eregister("access_denied", "error")
	eregister("configuration_error", "error")
	eregister("validation_failed", "warn")
	eregister("unknown", "error") // Default severity for unknown exceptions
}

// initializeKeycodesEnum - sets up the global keycodes enum at startup
func initializeKeycodesEnum() {
	globlock.Lock()
	defer globlock.Unlock()

	enumName := "main::keycodes"
	enum[enumName] = &enum_s{
		members:   make(map[string]any),
		ordered:   []string{},
		namespace: "main",
	}

	kc := map[string]int{
		"CTRL_B":      2,
		"CTRL_C":      3,
		"CTRL_D":      4,
		"SHIFT_TAB":   6,
		"TAB":         7,
		"LEFT":        8,
		"RIGHT":       9,
		"DOWN":        10,
		"UP":          11,
		"CTRL_L":      12,
		"ENTER":       13,
		"PGDN":        14,
		"PGUP":        15,
		"HOME":        16,
		"END":         17,
		"ESC":         27,
		"BACKSPACE":   127,
		"SHIFT_LEFT":  208,
		"SHIFT_RIGHT": 209,
		"SHIFT_DOWN":  210,
		"SHIFT_UP":    211,
	}

	for name, val := range kc {
		enum[enumName].members[name] = val
		enum[enumName].ordered = append(enum[enumName].ordered, name)
	}
}

// GetAst(): returns a representation of the tokenised
// phrases in a function. this is not an ast, but serves
// the same purpose for us.
func GetAst(fn string) (ast string) {
	var ifn uint32
	var present bool
	if ifn, present = fnlookup.lmget(fn); !present {
		return
	}

	if ifn < uint32(len(functionspaces)) {

		var falist []string
		for _, fav := range functionArgs[ifn].args {
			falist = append(falist, fav)
		}

		first := true

		indent := 0
		istring := ""

		for q := range functionspaces[ifn] {
			if first == true {
				first = false
			}

			switch functionspaces[ifn][q].Tokens[0].tokType {
			case C_Endfor, C_Endwhile, C_Endif, C_Endcase:
				indent--
			}

			istring = str.Repeat("....", indent)

			ast += sf("%sLine (bytes:%d)  :\n", istring, Of(functionspaces[ifn][q]))

			for tk, tv := range functionspaces[ifn][q].Tokens {
				ast += sf("%s%6d : ", istring, 1+tk)
				subast1 := sf("(%s", tokNames[tv.tokType])
				if tv.subtype != 0 {
					subast1 += sf(",subtype:%s", subtypeNames[tv.subtype])
				}
				subast1 += sf(")")
				ast += sf("%29s", subast1)
				show := str.TrimSpace(tr(str.Replace(tv.tokText, "\n", " ", -1), SQUEEZE, " ", ""))
				ast += sparkle(sf(" [#1]%+v[#-]", show))
				switch tv.tokVal.(type) {
				default:
					if tv.tokVal != nil {
						ast += sf(" Value : %+v (%T)", tv.tokVal, tv.tokVal)
					}
				}
				ast += "\n"

			}
			ast += "\n"

			switch functionspaces[ifn][q].Tokens[0].tokType {
			case C_For, C_Foreach, C_While, C_If, C_Case:
				indent++
			}

		}

	}

	return ast
}

/* for future use:
func sttyFlag(flags string,state bool) (okay bool) {
    termios, err := unix.IoctlGetTermios(0, ioctlReadTermios)
    newState := *termios
    if err!=nil {
        return false
    }
    for fp:=0;fp<len(flags); fp++ {
        f:=flags[fp]
        if state {
            switch f {
            case 'n':
                newState.Iflag |= unix.ICRNL
            case 'i':
                newState.Iflag |= unix.INLCR
                newState.Iflag |= unix.IGNCR
            case 'u':
                newState.Iflag |= unix.IUCLC
            case 's':
                newState.Lflag |= unix.ISIG
            case 'c':
                newState.Lflag |= unix.ICANON
            case 'e':
                newState.Lflag |= unix.ECHO
            }
        } else {
            switch f {
            case 'n':
                newState.Iflag &^= unix.ICRNL
            case 'i':
                newState.Iflag &^= unix.INLCR
                newState.Iflag &^= unix.IGNCR
            case 'u':
                newState.Iflag &^= unix.IUCLC
            case 's':
                newState.Lflag &^= unix.ISIG
            case 'c':
                newState.Lflag &^= unix.ICANON
            case 'e':
                newState.Lflag &^= unix.ECHO
            }
        }
        unix.IoctlSetTermios(0, ioctlWriteTermios, &newState)
    }
    return true
}
*/

// zaMutex pairs a mutex with explicit held-state so double unlock and
// unlock-of-unknown report false instead of panicking (sync.Mutex alone
// cannot be queried and panics on unlock of an unlocked mutex).
type zaMutex struct {
	mu    sync.Mutex
	guard sync.Mutex
	held  bool
	// acquiredAtUnixNano records the last successful acquisition for the
	// za_lock_hold_ms summary. Written while holding mu (acquire paths)
	// or guard (release path reads it); read out before emitting.
	acquiredAt int64
}

var zalockRegistry = make(map[string]*zaMutex)
var zalockRegLock sync.Mutex

func zalockGet(name string) *zaMutex {
	zalockRegLock.Lock()
	defer zalockRegLock.Unlock()
	if m, ok := zalockRegistry[name]; ok {
		return m
	}
	m := &zaMutex{}
	zalockRegistry[name] = m
	return m
}

// tryAcquire attempts the mutex once. Reports whether this call now holds it.
func (m *zaMutex) tryAcquire() bool {
	if !m.mu.TryLock() {
		return false
	}
	m.guard.Lock()
	m.held = true
	m.acquiredAt = time.Now().UnixNano()
	m.guard.Unlock()
	return true
}

// release drops the mutex. Reports false (no panic) when unknown or unheld.
// Callers must only invoke this for state this call observed as held.
func (m *zaMutex) release() bool {
	var heldNs int64
	m.guard.Lock()
	if !m.held {
		m.guard.Unlock()
		return false
	}
	m.held = false
	heldNs = m.acquiredAt
	m.guard.Unlock()
	m.mu.Unlock()
	if enableMetrics && heldNs > 0 {
		ms := float64(time.Now().UnixNano()-heldNs) / 1000000.0
		metrics.GetOrCreateSummary(`za_lock_hold_ms`).Update(ms)
	}
	return true
}

func buildInternalLib() {

	features["internal"] = Feature{version: 1, category: "debug"}
	categories["internal"] = []string{"last", "last_err", "zsh_version", "bash_version", "bash_versinfo", "user", "os", "home", "lang",
		"release_name", "release_version", "release_id", "winterm", "hostname", "argc", "argv",
		"funcs", "keypress", "tokens", "key", "clear_line", "pid", "ppid", "system",
		"func_inputs", "func_outputs", "func_descriptions", "func_categories", "func_namespace_metadata",
		"local", "clktck", "funcref", "thisfunc", "thisref", "cursoron", "cursoroff", "cursorx",
		"eval", "exec", "term_w", "term_h", "pane_h", "pane_w", "pane_r", "pane_c", "utf8supported", "execpath", "trap", "coproc",
		"capture_shell", "ansi", "interpol", "shell_pid", "has_shell", "has_term", "term", "has_colour",
		"len", "rlen", "echo", "get_row", "get_col", "unmap", "await", "async_wait_startup", "lock", "unlock", "trylock", "timeout", "cancel", "resume", "drain", "get_mem", "zainfo", "get_cores", "permit",
		"enum_names", "enum_all", "dump", "mdump", "sysvar", "expect",
		"ast", "varbind", "sizeof", "dup", "defined", "log_queue_status",
		"set_depth",
		"logging_stats", "exreg", "format_stack_trace", "panic", "array_format", "array_colours",
		"import_errors", "import_has_errors",
		// "suppress_prompt", "conread","conwrite","conset","conclear", : for future use.
	}

	slhelp["expect"] = LibHelp{in: "[]arguments,variant_count,[]variants", out: "bool", action: "returns true if the arguments satisfy the type list.\na variant is an argument count followed by a list of type_strings."}
	stdlib["expect"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("expect", args, 1, "3", "[]interface {}", "int", "[]string"); !ok {
			return nil, err
		}
		// find caller's name and remove trailing func space instance id:
		myName, _ := numlookup.lmget(evalfs)
		replAny, _ := stdlib["replace"](ns, evalfs, ident, myName, "@.*$", "")
		myName = replAny.(string)
		// some type name conversion for "float"==float64 and "interface {}"==any
		variants := args[2].([]string)
		for k, v := range variants {
			switch v {
			case "float":
				variants[k] = "float64"
			case "any":
				variants[k] = "interface {}"
			}
		}
		// make check:
		ok, err := expect_args(myName, args[0].([]any), args[1].(int), variants...)
		if err != nil {
			return false, nil
		}
		return ok, nil
	}

	slhelp["gdump"] = LibHelp{in: "function_name", out: "", action: "Displays system variable list."}
	stdlib["gdump"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("gdump", args, 1, "0"); !ok {
			return nil, err
		}
		for e := 0; e < len(gident); e++ {
			if gident[e].declared {
				pf("%s = %v\n", gident[e].IName, gident[e].IValue)
			}
		}
		return nil, nil
	}
	slhelp["mdump"] = LibHelp{in: "function_name", out: "", action: "Displays global variable list."}
	stdlib["mdump"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("mdump", args, 1, "0"); !ok {
			return nil, err
		}
		for e := 0; e < len(mident); e++ {
			if mident[e].declared {
				pf("%s = %v\n", mident[e].IName, mident[e].IValue)
			}
		}
		return nil, nil
	}

	slhelp["dump"] = LibHelp{in: "function_name", out: "", action: "Displays in-scope variable list."}
	stdlib["dump"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("dump", args, 1, "0"); !ok {
			return nil, err
		}
		for e := 0; e < len(*ident); e++ {
			if (*ident)[e].declared {
				pf("%s = %v\n", (*ident)[e].IName, (*ident)[e].IValue)
			}
		}
		return nil, nil
	}

	slhelp["format_stack_trace"] = LibHelp{in: "[]stackFrame", out: "string", action: "formats a stack trace array into a readable string with numbered frames."}
	stdlib["format_stack_trace"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("format_stack_trace", args, 1, "1", "[]stackFrame"); !ok {
			return nil, err
		}
		stackTrace := args[0].([]stackFrame)
		return formatStackTrace(stackTrace), nil
	}

	slhelp["dup"] = LibHelp{in: "map/array", out: "copy", action: "returns a duplicate copy of [#i1]argument 1[#i0]."}
	stdlib["dup"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("dup", args, 17,
			"1", "map[string]string",
			"1", "map[string]bool",
			"1", "map[string]int",
			"1", "map[string]uint",
			"1", "map[string]float64",
			"1", "map[string]*big.Int",
			"1", "map[string]*big.Float",
			"1", "map[string]interface {}",
			"1", "string",
			"1", "[]string",
			"1", "[]bool",
			"1", "[]int",
			"1", "[]uint",
			"1", "[]float64",
			"1", "[]*big.Int",
			"1", "[]*big.Float",
			"1", "[]interface {}"); !ok {
			return nil, err
		}

		switch m := args[0].(type) {
		case map[string]string:
			m2 := make(map[string]string)
			for id, v := range m {
				m2[id] = v
			}
			return m2, nil
		case map[string]bool:
			m2 := make(map[string]bool)
			for id, v := range m {
				m2[id] = v
			}
			return m2, nil
		case map[string]int:
			m2 := make(map[string]int)
			for id, v := range m {
				m2[id] = v
			}
			return m2, nil
		case map[string]uint:
			m2 := make(map[string]uint)
			for id, v := range m {
				m2[id] = v
			}
			return m2, nil
		case map[string]float64:
			m2 := make(map[string]float64)
			for id, v := range m {
				m2[id] = v
			}
			return m2, nil
		case map[string]*big.Int:
			m2 := make(map[string]*big.Int)
			for id, v := range m {
				m2[id] = v
			}
			return m2, nil
		case map[string]*big.Float:
			m2 := make(map[string]*big.Float)
			for id, v := range m {
				m2[id] = v
			}
			return m2, nil
		case map[string]interface{}:
			m2 := make(map[string]interface{})
			for id, v := range m {
				m2[id] = v
			}
			return m2, nil
		case []bool:
			a2 := make([]bool, len(m), cap(m))
			copy(a2, m)
			return a2, nil
		case []int:
			a2 := make([]int, len(m), cap(m))
			copy(a2, m)
			return a2, nil
		case []uint:
			a2 := make([]uint, len(m), cap(m))
			copy(a2, m)
			return a2, nil
		case []float64:
			a2 := make([]float64, len(m), cap(m))
			copy(a2, m)
			return a2, nil
		case string:
			return str.Clone(m), nil
		case []string:
			a2 := make([]string, len(m), cap(m))
			copy(a2, m)
			return a2, nil
		case []*big.Int:
			a2 := make([]*big.Int, len(m), cap(m))
			copy(a2, m)
			return a2, nil
		case []*big.Float:
			a2 := make([]*big.Float, len(m), cap(m))
			copy(a2, m)
			return a2, nil
		case []interface{}:
			a2 := make([]interface{}, len(m), cap(m))
			copy(a2, m)
			return a2, nil

		default:
			return nil, errors.New(sf("dup requires a map, not a %T", args[0]))
		}
	}

	slhelp["sizeof"] = LibHelp{in: "string", out: "uint", action: "returns the size of an object."}
	stdlib["sizeof"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("sizeof", args, 1, "1", "any"); !ok {
			return nil, err
		}
		return Of(args[0]), nil
	}

	slhelp["varbind"] = LibHelp{in: "string", out: "uint", action: "returns the name binding uint for a variable."}
	stdlib["varbind"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("varbind", args, 1, "1", "string"); !ok {
			return nil, err
		}
		return bind_int(evalfs, args[0].(string)), nil
	}

	slhelp["enum_names"] = LibHelp{in: "enum", out: "[]string", action: "returns the name labels associated with enumeration [#i1]enum[#i0]"}
	stdlib["enum_names"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("enum_names", args, 1, "1", "string"); !ok {
			return nil, err
		}
		return enum_names(ns, args[0].(string)), nil
	}

	slhelp["enum_all"] = LibHelp{in: "enum", out: "[]mixed", action: "returns the values associated with enumeration [#i1]enum[#i0]"}
	stdlib["enum_all"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("enum_all", args, 1, "1", "string"); !ok {
			return nil, err
		}
		return enum_all(ns, args[0].(string)), nil
	}

	/*
	   slhelp["conread"] = LibHelp{in: "", out: "termios_struct", action: "reads console state struct."}
	   stdlib["conread"] = func(ns string,evalfs uint32,ident *[]Variable,args ...any) (ret any, err error) {
	       if ok,err:=expect_args("conread",args,1,"0"); !ok { return nil,err }
	       termios, err := unix.IoctlGetTermios(0, ioctlReadTermios)
	       if err!=nil {
	           return nil,err
	       }
	       return termios,nil
	   }

	   slhelp["conwrite"] = LibHelp{in: "", out: "int", action: "writes console state struct."}
	   stdlib["conwrite"] = func(ns string,evalfs uint32,ident *[]Variable,args ...any) (ret any, err error) {
	       if ok,err:=expect_args("conwrite",args,1,"1","*unix.Termios"); !ok { return nil,err }
	       return nil,unix.IoctlSetTermios(0, ioctlWriteTermios, args[0].(*unix.Termios))
	   }

	   slhelp["conclear"] = LibHelp{in: "string", out: "bool", action: "resets console state bits. returns success flag.\nFlags are n:ICRNL i:IGNCR u:IUCLC s:ISIG c:ICANON e:ECHO\nSee man page termios (3) for further details."}
	   stdlib["conclear"] = func(ns string,evalfs uint32,ident *[]Variable,args ...any) (ret any, err error) {
	       if ok,err:=expect_args("conclear",args,1,"1","string"); !ok { return nil,err }
	       return sttyFlag(args[0].(string),false),nil
	   }

	   slhelp["conset"] = LibHelp{in: "string", out: "bool", action: "sets console state bits. returns success flag.\nFlags are n:ICRNL i:IGNCR u:IUCLC s:ISIG c:ICANON e:ECHO\nSee man page termios (3) for further details."}
	   stdlib["conset"] = func(ns string,evalfs uint32,ident *[]Variable,args ...any) (ret any, err error) {
	       if ok,err:=expect_args("conset",args,1,"1","string"); !ok { return nil,err }
	       return sttyFlag(args[0].(string),true),nil
	   }
	*/

	/*
	   slhelp["suppress_prompt"] = LibHelp{in: "bool", out: "", action: "Disable/Enable command/eval prompt."}
	   stdlib["suppress_prompt"] = func(ns string,evalfs uint32,ident *[]Variable,args ...any) (ret any, err error) {
	       if ok,err:=expect_args("suppress_prompt",args,1,"1","bool"); !ok { return nil,err }
	       prev:=squelch_prompt
	       squelch_prompt=args[0].(bool)
	       return prev,nil
	   }
	*/

	slhelp["set_depth"] = LibHelp{in: "int_max_depth", out: "", action: "Sets the maximum directory recurse depth in interactive help mode."}
	stdlib["set_depth"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("set_depth", args, 1, "1", "int"); !ok {
			return nil, err
		}
		gvset("context_dir_depth", args[0].(int))
		return nil, nil
	}

	// Set predicate functions
	slhelp["is_subset"] = LibHelp{
		in:     "map1, map2",
		out:    "bool",
		action: "Check if map1 is a subset of map2 (all keys in map1 exist in map2)",
	}
	stdlib["is_subset"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("is_subset", args, 1, "2", "map", "map"); !ok {
			return nil, err
		}
		map1 := args[0].(map[string]any)
		map2 := args[1].(map[string]any)
		intersection := intersectMaps(map1, map2)
		return len(intersection) == len(map1), nil
	}

	slhelp["is_superset"] = LibHelp{
		in:     "map1, map2",
		out:    "bool",
		action: "Check if map1 is a superset of map2 (all keys in map2 exist in map1)",
	}
	stdlib["is_superset"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("is_superset", args, 1, "2", "map", "map"); !ok {
			return nil, err
		}
		map1 := args[0].(map[string]any)
		map2 := args[1].(map[string]any)
		intersection := intersectMaps(map1, map2)
		return len(intersection) == len(map2), nil
	}

	slhelp["is_disjoint"] = LibHelp{
		in:     "map1, map2",
		out:    "bool",
		action: "Check if two maps are disjoint (no keys in common)",
	}
	stdlib["is_disjoint"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("is_disjoint", args, 1, "2", "map", "map"); !ok {
			return nil, err
		}
		map1 := args[0].(map[string]any)
		map2 := args[1].(map[string]any)
		intersection := intersectMaps(map1, map2)
		return len(intersection) == 0, nil
	}

	slhelp["log_queue_status"] = LibHelp{in: "", out: "struct", action: "Returns logging queue status: [#i1].used[#i0]: current queue usage, [#i1].total[#i0]: queue size, [#i1].running[#i0]: worker status, [#i1].percentage[#i0]: usage percentage"}
	stdlib["log_queue_status"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("log_queue_status", args, 0); !ok {
			return nil, err
		}
		used, total, running := getLogQueueUsage()
		percentage := float64(0)
		if total > 0 {
			percentage = (float64(used) / float64(total)) * 100.0
		}
		return map[string]any{
			"used":       used,
			"total":      total,
			"running":    running,
			"percentage": percentage,
		}, nil
	}

	slhelp["zainfo"] = LibHelp{in: "", out: "struct", action: "internal info: [#i1].version[#i0]: semantic version number, [#i1].name[#i0]: language name, [#i1].build[#i0]: build type"}
	stdlib["zainfo"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("zainfo", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@version")
		l, _ := gvget("@language")
		c, _ := gvget("@ct_info")
		return zainfo{Version: v.(string), Name: l.(string), Build: c.(string)}, nil
	}

	slhelp["sysvar"] = LibHelp{in: "system_variable_name", out: "struct", action: "Returns the value of a system variable."}
	stdlib["sysvar"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("sysvar", args, 1, "1", "string"); !ok {
			return nil, err
		}
		v, _ := gvget(args[0].(string))
		return v, nil
	}

	slhelp["dinfo"] = LibHelp{in: "var", out: "struct", action: "(debug) show var info."}
	stdlib["dinfo"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("dinfo", args, 0); !ok {
			return nil, err
		}
		bindlock.RLock()
		pf("EvalFS  : %d\n", evalfs)
		pf("Bindings:\n%#v\n", bindings[evalfs])
		pf("Ident   :\n")
		bindlock.RUnlock()
		for k, i := range *ident {
			pf("%3d : %+v\n", k, i)
		}
		pf("\n")
		return nil, nil
	}

	slhelp["utf8supported"] = LibHelp{in: "", out: "bool", action: "Is the current language utf-8 compliant? This only works if the environmental variable LANG is available."}
	stdlib["utf8supported"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("utf8supported", args, 0); !ok {
			return nil, err
		}
		return str.HasSuffix(str.ToLower(os.Getenv("LANG")), ".utf-8"), nil
	}

	slhelp["wininfo"] = LibHelp{in: "", out: "int", action: "(windows only) Returns the console geometry."}
	stdlib["wininfo"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("wininfo", args, 2,
			"1", "int",
			"0"); !ok {
			return nil, err
		}
		hnd := 1
		if len(args) == 1 {
			hnd = args[0].(int)
		}
		return GetWinInfo(hnd), nil
	}

	slhelp["get_mem"] = LibHelp{in: "", out: "struct",
		action: "Returns the current heap allocated memory and total system memory usage in MB.\n" +
			"[#SOL]Structure fields are [#i1].alloc[#i0] and [#i1].system[#i0] for allocated space and total system space respectively."}
	stdlib["get_mem"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("get_mem", args, 0); !ok {
			return nil, err
		}
		a, s := getMemUsage()
		return struct {
			Alloc  uint64
			System uint64
		}{a / 1024 / 1024, s / 1024 / 1024}, nil
	}

	slhelp["lock_os_thread"] = LibHelp{in: "", out: "", action: "Locks the current goroutine to the current OS thread."}
	stdlib["lock_os_thread"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("lock_os_thread", args, 0); !ok {
			return nil, err
		}
		lockOSThread()
		return nil, nil
	}

	slhelp["unlock_os_thread"] = LibHelp{in: "", out: "", action: "Unlocks the current goroutine from the OS thread."}
	stdlib["unlock_os_thread"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("unlock_os_thread", args, 0); !ok {
			return nil, err
		}
		unlockOSThread()
		return nil, nil
	}

	slhelp["get_cores"] = LibHelp{in: "", out: "int", action: "Returns the CPU core count."}
	stdlib["get_cores"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("get_cores", args, 0); !ok {
			return nil, err
		}
		return runtime.NumCPU(), nil
	}

	slhelp["defined"] = LibHelp{in: "string", out: "bool", action: "checks if a constant, variable, or map key is defined in the current scope or USE chain"}
	stdlib["defined"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("defined() requires exactly 1 argument (constant/variable name or map access)")
		}

		exprStr := GetAsString(args[0])

		// Check if this is a map key access expression (contains '[')
		if strings.Contains(exprStr, "[") {
			// Parse map access: varname["key"] or varname[index]
			bracketPos := strings.Index(exprStr, "[")
			if bracketPos > 0 {
				varName := strings.TrimSpace(exprStr[:bracketPos])

				// Get the variable
				bin := bind_int(evalfs, varName)
				if bin >= uint64(len(*ident)) || !(*ident)[bin].declared {
					return false, nil // Variable doesn't exist
				}

				varValue := (*ident)[bin].IValue

				// Check if it's a map
				if m, ok := varValue.(map[string]any); ok {
					// Extract the key from the brackets
					keyPart := exprStr[bracketPos+1:]
					if endBracket := strings.Index(keyPart, "]"); endBracket > 0 {
						keyExpr := strings.TrimSpace(keyPart[:endBracket])
						// Remove surrounding quotes if present
						keyExpr = strings.Trim(keyExpr, "\"")

						// Check if key exists in map
						_, exists := m[keyExpr]
						return exists, nil
					}
				}

				// Not a map, return false
				return false, nil
			}
		}

		// Original behavior: check constants and simple variables
		constantName := exprStr

		// Check module constants in USE chain
		moduleConstantsLock.RLock()
		defer moduleConstantsLock.RUnlock()

		chain := currentUseChain()
		for _, alias := range chain {
			if constMap, exists := moduleConstants[alias]; exists {
				if _, found := constMap[constantName]; found {
					return true, nil
				}
			}
		}

		// Check local variables directly in ident table
		bin := bind_int(evalfs, constantName)
		if bin < uint64(len(*ident)) && (*ident)[bin].declared {
			return true, nil
		}

		// Check module-scoped static variables/constants (qualified or current/USE chain)
		if idx := strings.Index(constantName, "::"); idx > 0 {
			if v, ok := lookupStaticInNamespace(constantName[:idx], constantName[idx+2:], nil); ok && v.declared {
				return true, nil
			}
		} else if v, ok := lookupStaticCurrentOrUse(ns, constantName, nil); ok && v.declared {
			return true, nil
		}

		return false, nil
	}

	slhelp["term_h"] = LibHelp{in: "", out: "int", action: "Returns the current terminal height."}
	stdlib["term_h"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("term_h", args, 0); !ok {
			return nil, err
		}
		return MH, nil
	}

	slhelp["term_w"] = LibHelp{in: "", out: "int", action: "Returns the current terminal width."}
	stdlib["term_w"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("term_w", args, 0); !ok {
			return nil, err
		}
		return MW, nil
	}

	slhelp["pane_h"] = LibHelp{in: "", out: "int", action: "Returns the current pane height."}
	stdlib["pane_h"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("pane_h", args, 0); !ok {
			return nil, err
		}
		return panes[currentpane].h, nil
	}

	slhelp["pane_w"] = LibHelp{in: "", out: "int", action: "Returns the current pane width."}
	stdlib["pane_w"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("pane_w", args, 0); !ok {
			return nil, err
		}
		return panes[currentpane].w, nil
	}

	slhelp["pane_r"] = LibHelp{in: "", out: "int", action: "Returns the current pane start row."}
	stdlib["pane_r"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("pane_r", args, 0); !ok {
			return nil, err
		}
		return panes[currentpane].row, nil
	}

	slhelp["pane_c"] = LibHelp{in: "", out: "int", action: "Returns the current pane start column."}
	stdlib["pane_c"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("pane_c", args, 0); !ok {
			return nil, err
		}
		return panes[currentpane].col, nil
	}

	slhelp["interpolate"] = LibHelp{in: "string", out: "int", action: "Returns [#i1]string[#i0] with interpolated content."}
	stdlib["interpolate"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("interpolate", args, 1, "1", "string"); !ok {
			return nil, err
		}
		return interpolate(ns, evalfs, ident, args[0].(string)), nil
	}

	slhelp["system"] = LibHelp{in: "string[,bool]", out: "string", action: "Executes command [#i1]string[#i0] and returns a command structure (bool==false) or displays (bool==true) the output."}
	stdlib["system"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("system", args, 2,
			"2", "string", "bool",
			"1", "string"); !ok {
			return nil, err
		}

		cmd := interpolate(ns, evalfs, ident, args[0].(string))
		if len(args) == 2 && args[1] == true {
			system(cmd, true)
			return nil, nil
		}

		return system(cmd, false), nil
	}

	slhelp["argv"] = LibHelp{in: "", out: "[]string", action: "CLI arguments as an array."}
	stdlib["argv"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("argv", args, 2,
			"1", "int",
			"0"); !ok {
			return nil, err
		}
		if len(args) == 1 {
			return cmdargs[args[0].(int)], nil
		}
		return cmdargs, nil
	}

	slhelp["argc"] = LibHelp{in: "", out: "int", action: "CLI argument count."}
	stdlib["argc"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("argc", args, 0); !ok {
			return nil, err
		}
		return len(cmdargs), nil
	}

	slhelp["eval"] = LibHelp{in: "string", out: "[mixed]", action: "evaluate expression in [#i1]string[#i0]."}
	stdlib["eval"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("eval", args, 1, "1", "string"); !ok {
			return nil, err
		}

		atomic.AddInt64(&evalCallCount, 1)
		if enableMetrics {
			metrics.GetOrCreateCounter(`za_eval_calls_total`).Inc()
		}

		defer func() {
			if err != nil {
				atomic.AddInt64(&evalErrorCount, 1)
				if enableMetrics {
					metrics.GetOrCreateCounter(`za_eval_errors_total`).Inc()
				}
			}
		}()

		if !permit_eval {
			panic(fmt.Errorf("eval() not permitted!"))
		}

		p := &leparser{}
		calllock.RLock()
		p.ident = ident
		p.fs = evalfs
		p.fsIndex = evalfs
		p.fsSlot = callSlot(evalfs)
		p.namespace = ns
		p.ctx = withProfilerContext(context.Background())
		calllock.RUnlock()

		// pf("-- [eval] ns %s fs %s q:|%s|\n",ns,evalfs,args[0].(string))
		ret, err = ev(p, evalfs, args[0].(string))
		return
	}

	slhelp["exec"] = LibHelp{in: "string", out: "return_values", action: "execute code in [#i1]string[#i0]."}
	stdlib["exec"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {

		atomic.AddInt64(&execCallCount, 1)
		if enableMetrics {
			metrics.GetOrCreateCounter(`za_exec_calls_total`).Inc()
		}

		defer func() {
			if err != nil {
				atomic.AddInt64(&execErrorCount, 1)
				if enableMetrics {
					metrics.GetOrCreateCounter(`za_exec_errors_total`).Inc()
				}
			}
		}()

		if !permit_eval {
			panic(fmt.Errorf("exec() not permitted!"))
		}

		execMode = true // racey: don't care, error reporting stuff
		execFs = evalfs

		var code string
		if len(args) > 0 {
			switch args[0].(type) {
			case string:
				code = args[0].(string) + "\n"
			default:
				return nil, errors.New("exec requires a string to lex.")
			}
		}

		ctx := withProfilerContext(context.Background())

		// allocate function space for source
		sloc, sfn := GetNextFnSpace(true, "exec_@", call_s{prepared: true, caller: evalfs})

		// parse
		badword, _ := phraseParse(ctx, sfn, code, 0, 0)
		if badword {
			return nil, errors.New("exec could not lex input.")
		}

		// allocate function space for execution
		basemodmap[sloc] = "main"
		eloc, efn := GetNextFnSpace(true, sfn+"@", call_s{prepared: true})
		calllock.Lock()
		cs := *callSlot(eloc)
		cs.caller = evalfs
		cs.base = sloc
		cs.retvals = nil
		cs.fs = efn
		cs.active = true
		*callSlot(eloc) = cs
		calllock.Unlock()
		var instance_ident = make([]Variable, identInitialSize)

		// pf("[#5](debug-exec) : sloc -> %d eloc -> %d[#-]\n", sloc, eloc)
		// pf("[#5](debug-exec) : executing -> [%+v][#-]\n", code)

		// execute code
		atomic.AddInt32(&concurrent_funcs, 1)

		var rcount uint8
		// Set the callLine field in the calltable entry before calling the function
		// For eval calls, we don't have parser context, so use 0
		atomic.StoreInt32(&callSlot(eloc).callLine, 0) // Eval calls don't have parser context

		if len(args) > 1 {
			rcount, _, _, _, err = Call(ctx, MODE_NEW, &instance_ident, eloc, ciEval, false, nil, "", []string{}, nil, args[1:]...)
		} else {
			rcount, _, _, _, err = Call(ctx, MODE_NEW, &instance_ident, eloc, ciEval, false, nil, "", []string{}, nil)
		}

		if err != nil {
			return nil, err
		}

		execMode = false
		atomic.AddInt32(&concurrent_funcs, -1)

		// get return values
		calllock.Lock()
		res := callSlot(eloc).retvals
		callSlot(eloc).gcShyness = 50
		callSlot(eloc).gc = true
		callSlot(eloc).disposable = true
		callSlot(eloc).active = false
		calllock.Unlock()

		// throw away the tokenised source
		fnlookup.lmdelete(sfn)
		numlookup.lmdelete(sloc)
		calllock.Lock()
		callSlot(sloc).active = false
		calllock.Unlock()

		// throw away the code instance block
		fnlookup.lmdelete(efn)
		numlookup.lmdelete(eloc)

		// parse return'ed values
		switch rcount {
		case 0:
			return nil, nil
		case 1:
			return res.([]any)[0], nil
		default:
			return res, nil
		}
		// @unreachable:
		// return res,nil

	}

	slhelp["get_row"] = LibHelp{in: "", out: "int", action: "reads the row position of console text cursor."}
	stdlib["get_row"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("get_row", args, 0); !ok {
			return nil, err
		}
		r, _ := GetCursorPos()
		if runtime.GOOS == "windows" {
			r++
		}
		return r, nil
	}

	slhelp["get_col"] = LibHelp{in: "", out: "int", action: "reads the column position of console text cursor."}
	stdlib["get_col"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("get_col", args, 0); !ok {
			return nil, err
		}
		_, c := GetCursorPos()
		if runtime.GOOS == "windows" {
			c++
		}
		return c, nil
	}

	slhelp["echo"] = LibHelp{in: "[bool[,mask]]", out: "bool",
		action: "Enable or disable local echo. Optionally, set the mask character to be used during input.\n[#SOL]" +
			"Current visibility state is returned when no arguments are provided."}
	stdlib["echo"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("echo", args, 2,
			"2", "bool", "string",
			"1", "bool"); !ok {
			return nil, err
		}

		se := true
		if args[0].(bool) {
			gvset("@echo", true)
		} else {
			se = false
			gvset("@echo", false)
		}

		mask, _ := gvget("@echomask")
		if len(args) > 1 {
			mask = args[1].(string)
		}

		setEcho(se)
		gvset("@echomask", mask)
		v, _ := gvget("@echo")

		return v, nil
	}

	slhelp["permit"] = LibHelp{in: "behaviour_string,various_types", out: "", action: "Set a run-time behaviour... [#2]uninit[#-]: should stop for uninitialised variables / [#2]dupmod[#-]: ignore duplicate imports\n" +
		"[#SOL][#2]exitquiet[#-]: shorter error message / [#2]shell[#-]: permit shell commands / [#2]eval[#-]: permit eval() calls\n" +
		"[#SOL][#2]interpol[#-]: permit string interpolation / [#2]cmdfallback[#-]: shell call on eval failure (interactive)\n" +
		"[#SOL][#2]permit[#-]: enable/disable permit() / [#2]exception_strictness[#-]: enable/disable exception_strictness call\n" +
		"[#SOL][#2]macro[#-]: enable/disable macro statement / [#2]sanitisation[#-]: enable/disable the sanitisation_enable() call\n",
	}
	stdlib["permit"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("permit", args, 4,
			"2", "string", "bool",
			"2", "string", "int",
			"2", "string", "float64",
			"2", "string", "string"); !ok {
			return nil, err
		}

		if !permit_permit {
			panic(fmt.Errorf("permit() not permitted!"))
		}

		lastlock.Lock()
		defer lastlock.Unlock()

		switch str.ToLower(args[0].(string)) {
		case "uninit":
			switch args[1].(type) {
			case bool:
				permit_uninit = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(uninit) accepts a boolean value only.")
			}
		case "dupmod":
			switch args[1].(type) {
			case bool:
				permit_dupmod = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(dupmod) accepts a boolean value only.")
			}
		case "exitquiet":
			switch args[1].(type) {
			case bool:
				permit_exitquiet = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(exitquiet) accepts a boolean value only.")
			}
		case "shell":
			switch args[1].(type) {
			case bool:
				permit_shell = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(shell) accepts a boolean value only.")
			}

		case "cmdfallback":
			switch args[1].(type) {
			case bool:
				permit_cmd_fallback = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(cmdfallback) accepts a boolean value only.")
			}

		case "eval":
			switch args[1].(type) {
			case bool:
				permit_eval = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(eval) accepts a boolean value only.")
			}
		case "interpol":
			switch args[1].(type) {
			case bool:
				interpolation = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(interpol) accepts a boolean value only.")
			}
		case "permit":
			switch args[1].(type) {
			case bool:
				permit_permit = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(permit) accepts a boolean value only.")
			}
		case "error_exit":
			switch args[1].(type) {
			case bool:
				permit_error_exit = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(error_exit) accepts a boolean value only.")
			}
		case "exception_strictness":
			switch args[1].(type) {
			case bool:
				permit_exception_strictness = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(exception_strictness) accepts a boolean value only.")
			}
		case "macro":
			switch args[1].(type) {
			case bool:
				permit_macro = args[1].(bool)
				return nil, nil
			default:
				return nil, errors.New("permit(macro) accepts a boolean value only.")
			}
		case "sanitisation":
			switch args[1].(type) {
			case bool:
				sanitisationMutex.Lock()
				permit_sanitisation = args[1].(bool)
				sanitisationMutex.Unlock()
				return nil, nil
			default:
				return nil, errors.New("permit(sanitisation) accepts a boolean value only.")
			}
		}

		return nil, errors.New("unrecognised behaviour provided in permit() argument 1. Available behaviours: permit, error_exit, exception_strictness, macro, sanitisization.")
	}

	slhelp["ansi"] = LibHelp{in: "bool", out: "previous_bool", action: "Enable (default) or disable ANSI colour support at runtime. Returns the previous state."}
	stdlib["ansi"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("ansi", args, 1, "1", "bool"); !ok {
			return nil, err
		}
		lastam := ansiMode
		lastlock.Lock()
		ansiMode = args[0].(bool)
		lastlock.Unlock()
		setupAnsiPalette()
		return lastam, nil
	}

	slhelp["feed"] = LibHelp{in: "bool", out: "bool", action: "(debug) Toggle for enforced interactive mode line feed."}
	stdlib["feed"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("feed", args, 1, "1", "bool"); !ok {
			return nil, err
		}
		lastlock.Lock()
		interactiveFeed = args[0].(bool)
		lastlock.Unlock()
		return nil, nil
	}

	slhelp["interpol"] = LibHelp{in: "bool", out: "bool",
		action: "Enable (default) or disable string interpolation at runtime.\n" +
			"[#SOL]This is useful for ensuring that braced phrases remain unmolested. Returns the previous state."}
	stdlib["interpol"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("interpol", args, 1, "1", "bool"); !ok {
			return nil, err
		}
		lastlock.Lock()
		prev := interpolation
		interpolation = args[0].(bool)
		lastlock.Unlock()
		return prev, nil
	}

	slhelp["coproc"] = LibHelp{in: "bool", out: "", action: "Select if | and =| commands should execute in the coprocess (true) or the current Za process (false)."}
	stdlib["coproc"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("bool", args, 1, "1", "bool"); !ok {
			return nil, err
		}
		gvset("@runInParent", !args[0].(bool))
		return nil, nil
	}

	slhelp["trap"] = LibHelp{in: "trap_type_string,function_call_string", out: "", action: "set a responding function for a given trap type.\nCurrently supported trap types: int, error"}
	stdlib["trap"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("trap", args, 1, "2", "string", "string"); !ok {
			return nil, err
		}
		switch str.ToLower(args[0].(string)) {
		case "int":
			gvset("@trapInt", args[1].(string))
		case "error":
			gvset("@trapError", args[1].(string))
		}
		return nil, nil
	}

	slhelp["capture_shell"] = LibHelp{in: "bool", out: "", action: "Select if | and =| commands should capture output."}
	stdlib["capture_shell"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("capture_shell", args, 1, "1", "bool"); !ok {
			return nil, err
		}
		gvset("@commandCapture", args[0].(bool))
		return nil, nil
	}

	slhelp["funcref"] = LibHelp{in: "name", out: "func_ref_num", action: "Find a function handle."}
	stdlib["funcref"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("funcref", args, 1, "1", "string"); !ok {
			return nil, err
		}
		lmv, _ := fnlookup.lmget(args[0].(string))
		return lmv, nil
	}

	slhelp["thisfunc"] = LibHelp{in: "", out: "string", action: "Find this function's name."}
	stdlib["thisfunc"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("thisfunc", args, 0); !ok {
			return nil, err
		}
		nv, _ := numlookup.lmget(evalfs)
		return nv, nil
	}

	slhelp["thisref"] = LibHelp{in: "", out: "func_ref_num", action: "Find this function's handle."}
	stdlib["thisref"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("thisref", args, 0); !ok {
			return nil, err
		}
		i, _ := GetAsInt(evalfs)
		return i, nil
	}

	slhelp["local"] = LibHelp{in: "string", out: "value", action: "Return this local variable's value."}
	stdlib["local"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("local", args, 1, "1", "string"); !ok {
			return nil, err
		}
		name := args[0].(string)
		v, found := vget(nil, evalfs, ident, name)
		if found {
			return v, nil
		}
		return nil, errors.New(sf("'%v' does not exist!", name))
	}

	slhelp["len"] = LibHelp{in: "various_types", out: "integer", action: "Returns length of string or list."}
	stdlib["len"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if len(args) == 1 {
			return ulen(args[0])
		}
		return nil, errors.New("Bad argument in len()")
	}

	slhelp["rlen"] = LibHelp{in: "string", out: "integer", action: "Returns length of string in runes."}
	stdlib["rlen"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("rlen", args, 1, "1", "string"); !ok {
			return nil, err
		}
		return rlen(args[0].(string)), nil
	}

	slhelp["await"] = LibHelp{in: "handle_map[,all_flag]", out: "[]result", action: "Checks for async completion."}
	stdlib["await"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("await", args, 2,
			"2", "string", "bool",
			"1", "string"); !ok {
			return nil, err
		}

		waitForAll := false
		if len(args) > 1 {
			waitForAll = args[1].(bool)
		}

		bin := bind_int(evalfs, args[0].(string))

		switch args[0].(type) {
		case string:
			if !(*ident)[bin].declared {
				return nil, errors.New("await requires the name of a local handle map")
			}
		}

		var results = make(map[string]any)

		keepWaiting := true

		for keepWaiting {

			// Have to lock this as the results may be updated
			// concurrently while this loop is running.

			vlock.Lock()
			for k, v := range (*ident)[bin].IValue.(map[string]any) {

				var ch chan any
				switch hv := v.(type) {
				case asyncHandle:
					ch = hv.Result
				case chan any:
					ch = hv
				default:
					continue
				}

				select {
				case retval := <-ch:

					if retval == nil { // shouldn't happen
						fmt.Printf("[await] received result for key: %s → %#v\n", k, retval.(struct {
							l uint32
							r any
						}).r)
						pf("(k %v) is nil. still waiting for it.\n", k)
						os.Exit(1) // but you never know!
					}

					results[k] = retval.(struct {
						l uint32
						r any
					}).r

					// close the channel, yes i know, not at the client end, etc
					close(ch)

					// remove async/await pair from handle list
					delete((*ident)[bin].IValue.(map[string]any), k)

				default:
				}

			}
			vlock.Unlock()

			keepWaiting = false

			if waitForAll {
				if len((*ident)[bin].IValue.(map[string]any)) != 0 {
					keepWaiting = true
				}
			}
		}
		return results, nil
	}

	slhelp["resume"] = LibHelp{in: "handles_map,key", out: "map", action: "Advances task key to its next yield point (blocking): returns map(.status yielded|finished, .value). Resume pairs only with parks; emit-only flows need drain instead. Missing key errors."}
	stdlib["resume"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("resume", args, 1, "2", "string", "string"); !ok {
			return nil, err
		}
		bin := bind_int(evalfs, args[0].(string))
		if !(*ident)[bin].declared {
			return nil, errors.New("resume requires the name of a local handle map")
		}
		m, ok := (*ident)[bin].IValue.(map[string]any)
		if !ok {
			return nil, errors.New("resume requires a handle map")
		}
		vlock.RLock()
		hv, found := m[args[1].(string)]
		vlock.RUnlock()
		if !found {
			return nil, errors.New(sf("resume: no such handle '%s'", args[1].(string)))
		}
		h, ok := hv.(asyncHandle)
		if !ok {
			return nil, errors.New(sf("resume: handle '%s' is not a task", args[1].(string)))
		}
		// Lockstep: the task always sends exactly one stream item per park
		// (bare yield sends a nil heartbeat), so a receive here pairs with a
		// pending item, a future item, or close-on-completion — never wedges
		// except when the task itself never yields nor finishes (user error,
		// same as blocking await on a hung task).
		it, ok := <-h.Stream
		if !ok {
			return map[string]any{"status": "finished", "value": nil}, nil
		}
		item, ok := it.(streamItem)
		if !ok {
			return nil, errors.New("resume: corrupt stream item (internal)")
		}
		if item.parked {
			// Task is parked (or micro-adjacent to it): unpark. Guaranteed
			// to pair — nothing runs between its send and its park receive.
			h.Resume <- struct{}{}
			if enableMetrics {
				metrics.GetOrCreateCounter(`za_task_resume_total`).Inc()
			}
			return map[string]any{"status": "yielded", "value": item.v}, nil
		}
		if enableMetrics {
			metrics.GetOrCreateCounter(`za_task_resume_total`).Inc()
		}
		return map[string]any{"status": "emitted", "value": item.v}, nil
	}

	slhelp["drain"] = LibHelp{in: "handles_map[,key]", out: "map|list", action: "Non-blocking harvest of streamed values: map key->values, or values for one key. Auto-resumes parks it consumes. Never closes/deletes; completion stays with await."}
	stdlib["drain"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("drain", args, 2,
			"2", "string", "string",
			"1", "string"); !ok {
			return nil, err
		}
		bin := bind_int(evalfs, args[0].(string))
		if !(*ident)[bin].declared {
			return nil, errors.New("drain requires the name of a local handle map")
		}
		m, ok := (*ident)[bin].IValue.(map[string]any)
		if !ok {
			return nil, errors.New("drain requires a handle map")
		}
		drainOne := func(hv any) ([]any, error) {
			h, ok := hv.(asyncHandle)
			if !ok {
				return nil, errors.New("drain: handle is not a task")
			}
			out := []any{}
			for {
				select {
				case it, ok := <-h.Stream:
					if !ok {
						return out, nil
					}
					item, ok := it.(streamItem)
					if !ok {
						return nil, errors.New("drain: corrupt stream item (internal)")
					}
					out = append(out, item.v)
					if item.parked {
						h.Resume <- struct{}{}
					}
				default:
					if enableMetrics {
						metrics.GetOrCreateCounter(`za_task_drain_total`).Inc()
						if len(out) > 0 {
							metrics.GetOrCreateCounter(`za_task_drain_values_total`).Add(len(out))
						}
					}
					return out, nil
				}
			}
		}
		if len(args) == 2 {
			vlock.RLock()
			hv, found := m[args[1].(string)]
			vlock.RUnlock()
			if !found {
				return nil, errors.New(sf("drain: no such handle '%s'", args[1].(string)))
			}
			return drainOne(hv)
		}
		out := make(map[string]any)
		vlock.RLock()
		keys := make([]string, 0, len(m))
		vals := make([]any, 0, len(m))
		for k, v := range m {
			keys = append(keys, k)
			vals = append(vals, v)
		}
		vlock.RUnlock()
		for i, k := range keys {
			if _, ok := vals[i].(asyncHandle); !ok {
				continue
			}
			got, err := drainOne(vals[i])
			if err != nil {
				return nil, err
			}
			out[k] = got
		}
		return out, nil
	}

	slhelp["async_wait_startup"] = LibHelp{in: "handle_map", out: "integer microseconds", action: "Blocks until every async task in the handle map has begun executing. Returns the total time blocked in microseconds, or nil if the map is empty. Errors if the handle map is undeclared."}
	stdlib["async_wait_startup"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("async_wait_startup", args, 1, "1", "string"); !ok {
			return nil, err
		}

		bin := bind_int(evalfs, args[0].(string))

		if !(*ident)[bin].declared {
			return nil, errors.New("async_wait_startup requires the name of a declared local handle map")
		}

		var handles []asyncHandle
		var empty bool

		vlock.RLock()
		m, ok := (*ident)[bin].IValue.(map[string]any)
		if !ok || len(m) == 0 {
			empty = true
		} else {
			for _, v := range m {
				switch hv := v.(type) {
				case asyncHandle:
					handles = append(handles, hv)
				}
			}
		}
		vlock.RUnlock()

		if empty {
			return nil, nil
		}

		start := time.Now()
		for _, h := range handles {
			<-h.Started
		}
		elapsed := time.Since(start)

		return int64(elapsed / time.Microsecond), nil
	}

	// ---- Named mutexes for coordinating async tasks ----
	// Cross-thread shared state has no other correct primitive in za: plain
	// globals are racy by construction. Locks are explicitly NON-reentrant;
	// use timeouts (never a bare blocking lock across an await) so
	// would-be deadlocks surface as false returns instead of hangs.
	// zaMutex pairs a mutex with explicit held-state so double unlock and
	// unlock-of-unknown report false instead of panicking (sync.Mutex alone
	// cannot be queried and panics on unlock of an unlocked mutex).
	// All state transitions run under guard; the held flag is only ever
	// written while holding mu (acquire path) or guard (release path).
	slhelp["timeout"] = LibHelp{in: "[name][,milliseconds]", out: "map|int", action: "Inspect or change runtime default timeouts (all values in milliseconds; 0 disables). timeout() returns a map of all defaults; timeout(name) returns one value; timeout(name, ms) sets a default and returns the previous value. Profiles: web_server_read_header, web_server_read, web_server_write, web_server_idle, web_client, web_client_dial, web_client_tls_handshake, web_client_response_header, web_client_idle, db_query, task, command."}
	stdlib["timeout"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if len(args) == 0 {
			return timeoutDefaultsMap(), nil
		}
		if len(args) > 2 {
			return nil, errors.New("timeout expects 0, 1, or 2 arguments")
		}
		name, ok := args[0].(string)
		if !ok {
			return nil, errors.New("timeout profile name must be a string")
		}
		if len(args) == 1 {
			value, ok := getTimeoutMs(name)
			if !ok {
				return nil, fmt.Errorf("unknown timeout profile '%s' (valid: %s)", name, strings.Join(timeoutDefaultOrder, ", "))
			}
			return int(value), nil
		}
		ms, err := parseTimeoutMilliseconds(args[1])
		if err != nil {
			return nil, err
		}
		prev, err := setTimeoutMs(name, ms)
		if err != nil {
			return nil, err
		}
		return int(prev), nil
	}

	slhelp["cancel"] = LibHelp{in: "[handles_map][,key]", out: "bool|map", action: "Cooperatively request cancellation of async task(s). cancel(handles,key) returns true if newly cancelled; cancel(handles) returns a map of key->bool; cancel() inside an async task requests self-cancellation. Cancellation is a one-time request per task; catching cancelled allows cleanup or continued execution, but the same task cannot subsequently be cancelled again."}
	stdlib["cancel"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if len(args) == 0 {
			state := currentTaskCancelState()
			if state == nil {
				return false, nil
			}
			return state.Request(), nil
		}
		if len(args) > 2 {
			return nil, errors.New("cancel expects 0, 1, or 2 arguments")
		}
		handlesName, ok := args[0].(string)
		if !ok {
			return nil, errors.New("cancel handle map name must be a string")
		}
		bin := bind_int(evalfs, handlesName)
		if bin >= uint64(len(*ident)) || !(*ident)[bin].declared {
			return nil, errors.New("cancel requires the name of a local handle map")
		}
		m, ok := (*ident)[bin].IValue.(map[string]any)
		if !ok {
			return nil, errors.New("cancel requires a handle map")
		}
		if len(args) == 1 {
			out := make(map[string]any)
			vlock.Lock()
			for key, hv := range m {
				if h, ok := hv.(asyncHandle); ok && h.CancelState != nil {
					out[key] = h.CancelState.Request()
				}
			}
			vlock.Unlock()
			return out, nil
		}
		key, ok := args[1].(string)
		if !ok {
			return nil, errors.New("cancel handle key must be a string")
		}
		vlock.RLock()
		hv, found := m[key]
		vlock.RUnlock()
		if !found {
			return nil, errors.New(sf("cancel: no such handle '%s'", key))
		}
		h, ok := hv.(asyncHandle)
		if !ok {
			return nil, errors.New(sf("cancel: handle '%s' is not a task", key))
		}
		if h.CancelState == nil {
			return false, nil
		}
		return h.CancelState.Request(), nil
	}

	slhelp["lock"] = LibHelp{in: "name[,timeout_ms]", out: "bool", action: "Acquires the named mutex (creating it), blocking up to timeout_ms (default: forever). Returns true if acquired, false on timeout. Non-reentrant: prefer explicit timeouts."}
	stdlib["lock"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("lock", args, 2,
			"2", "string", "number",
			"1", "string"); !ok {
			return nil, err
		}
		if len(args) == 1 {
			m := zalockGet(args[0].(string))
			m.mu.Lock()
			m.guard.Lock()
			m.held = true
			m.acquiredAt = time.Now().UnixNano()
			m.guard.Unlock()
			if enableMetrics {
				metrics.GetOrCreateCounter(`za_lock_acquire_total`).Inc()
			}
			return true, nil
		}
		var ms int64
		switch t := args[1].(type) {
		case int:
			ms = int64(t)
		case int64:
			ms = t
		case uint:
			ms = int64(t)
		case float64:
			ms = int64(t)
		default:
			return nil, errors.New("lock timeout must be a number")
		}
		if ms < 0 {
			return nil, errors.New("lock timeout must be non-negative")
		}
		m := zalockGet(args[0].(string))
		deadline := time.Now().Add(time.Duration(ms) * time.Millisecond)
		for {
			if m.tryAcquire() {
				if enableMetrics {
					metrics.GetOrCreateCounter(`za_lock_acquire_total`).Inc()
				}
				return true, nil
			}
			if time.Until(deadline) <= 0 {
				if enableMetrics {
					metrics.GetOrCreateCounter(`za_lock_timeout_total`).Inc()
				}
				return false, nil
			}
			time.Sleep(time.Millisecond)
		}
	}

	slhelp["trylock"] = LibHelp{in: "name", out: "bool", action: "Attempts the named mutex once without blocking. Returns true if acquired."}
	stdlib["trylock"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("trylock", args, 1, "1", "string"); !ok {
			return nil, err
		}
		m := zalockGet(args[0].(string))
		got := m.tryAcquire()
		if got && enableMetrics {
			metrics.GetOrCreateCounter(`za_lock_acquire_total`).Inc()
		}
		return got, nil
	}

	slhelp["unlock"] = LibHelp{in: "name", out: "bool", action: "Releases the named mutex. Returns false if unknown or not held."}
	stdlib["unlock"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("unlock", args, 1, "1", "string"); !ok {
			return nil, err
		}
		zalockRegLock.Lock()
		m, ok := zalockRegistry[args[0].(string)]
		zalockRegLock.Unlock()
		if !ok {
			if enableMetrics {
				metrics.GetOrCreateCounter(`za_lock_errors_total`).Inc()
			}
			return false, nil
		}
		ok = m.release()
		if !ok && enableMetrics {
			metrics.GetOrCreateCounter(`za_lock_errors_total`).Inc()
		}
		return ok, nil
	}

	slhelp["unmap"] = LibHelp{in: "ary_name,key_name", out: "bool", action: "Remove a map key. Returns true on successful removal."}
	stdlib["unmap"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("unmap", args, 1, "2", "string", "string"); !ok {
			return nil, err
		}

		var v any
		var found bool

		if v, found = vget(nil, evalfs, ident, args[0].(string)); !found {
			return false, nil
		}

		switch v.(type) {
		case map[string]any, map[string]int, map[string]float64, map[string]int64:
		case map[string]bool, map[string]uint:
		default:
			return false, errors.New("unmap requires a map")
		}

		if _, found = v.(map[string]any)[args[1].(string)].(any); found {
			vdelete(evalfs, ident, args[0].(string), args[1].(string))
			return true, nil
		}
		return false, nil
	}

	slhelp["key"] = LibHelp{in: "ary_name,key_name", out: "bool", action: "Does key [#i1]key_name[#i0] exist in associative array [#i1]ary_name[#i0]? May also be called with a map value as the first argument."}
	stdlib["key"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("key", args, 2, "2", "string", "string", "2", "map", "string"); !ok {
			return nil, err
		}

		var v any
		var found bool

		arg0t := reflect.TypeOf(args[0])
		if arg0t != nil && arg0t.Kind() == reflect.Map && arg0t.Key().Kind() == reflect.String {
			v = args[0]
		} else {
			if v, found = vget(nil, evalfs, ident, args[0].(string)); !found {
				var mloc uint32
				if interactive {
					mloc = 1
				} else {
					mloc = 2
				}
				if v, found = vget(nil, mloc, &mident, args[0].(string)); !found {
					return false, nil
				}
			}
		}

		key := interpolate(ns, evalfs, ident, args[1].(string))

		switch v := v.(type) {
		case http.Header:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string]float64:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string]uint8:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string]uint:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string]uint64:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string]int64:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string]int:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string]bool:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string]string:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string][]string:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string]any:
			if _, found = v[key]; found {
				return true, nil
			}
		case map[string][]any:
			if _, found = v[key]; found {
				return true, nil
			}
		default:
			rv := reflect.ValueOf(v)
			if rv.Kind() == reflect.Map && rv.Type().Key().Kind() == reflect.String {
				if rv.MapIndex(reflect.ValueOf(key)).IsValid() {
					return true, nil
				}
				return false, nil
			}
			return false, errors.New("key() requires a map")
		}
		return false, nil
	}

	slhelp["last"] = LibHelp{in: "", out: "int", action: "Returns the last received error code from a co-process command."}
	stdlib["last"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("last", args, 0); !ok {
			return nil, err
		}
		v, found := gvget("@last")
		if found {
			i := v.(int)
			return i, nil
		}
		return -1, errors.New("no co-process command has been executed yet.")
	}

	slhelp["execpath"] = LibHelp{in: "", out: "string", action: "Returns the initial working directory."}
	stdlib["execpath"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("execpath", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@execpath")
		return string(v.(string)), err
	}

	slhelp["last_err"] = LibHelp{in: "", out: "string", action: "Returns the last received error text from the co-process."}
	stdlib["last_err"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("last_err", args, 0); !ok {
			return nil, err
		}
		v, found := gvget("@last_err")
		if found {
			return v.(string), err
		}
		return "", errors.New("No co-process error has been detected yet.")
	}

	slhelp["zsh_version"] = LibHelp{in: "", out: "string", action: "Returns the zsh version string if present."}
	stdlib["zsh_version"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("zsh_version", args, 0); !ok {
			return nil, err
		}
		v, found := gvget("@zsh_version")
		if !found {
			v = ""
		}
		return v.(string), err
	}

	slhelp["bash_version"] = LibHelp{in: "", out: "string", action: "Returns the full release string of the Bash co-process."}
	stdlib["bash_version"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("bash_version", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@bash_version")
		return v.(string), err
	}

	slhelp["bash_versinfo"] = LibHelp{in: "", out: "string", action: "Returns the major version number of the Bash co-process."}
	stdlib["bash_versinfo"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("bash_versinfo", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@bash_versinfo")
		return v.(string), err
	}

	slhelp["powershell_version"] = LibHelp{in: "", out: "string", action: "Returns the PowerShell version (Windows only)."}
	stdlib["powershell_version"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("powershell_version", args, 0); !ok {
			return nil, err
		}
		v, found := gvget("@powershell_version")
		if !found {
			return "", nil
		}
		return v.(string), err
	}

	slhelp["cmd_version"] = LibHelp{in: "", out: "string", action: "Returns the CMD version (Windows only)."}
	stdlib["cmd_version"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("cmd_version", args, 0); !ok {
			return nil, err
		}
		v, found := gvget("@cmd_version")
		if !found {
			return "", nil
		}
		return v.(string), err
	}

	slhelp["keypress"] = LibHelp{in: "[timeout_ms]", out: "int", action: "Returns an integer corresponding with a keypress.\n" +
		"[#SOL]Internally, the minimum timeout value is currently 1 decisecond.\n" +
		"[#SOL]See the termios(3) man page for reasoning about VMIN/VTIME."}
	stdlib["keypress"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("keypress", args, 3,
			"2", "int", "bool",
			"1", "int",
			"0"); !ok {
			return nil, err
		}
		timeo := int64(0)
		if len(args) > 0 {
			switch args[0].(type) {
			case string, int:
				ttmp, terr := GetAsInt(args[0])
				timeo = int64(ttmp)
				if terr {
					return "", errors.New("Invalid timeout value.")
				}
			}
		}

		disp := false
		if len(args) > 1 {
			disp = args[1].(bool)
		}

		k := wrappedGetCh(int(timeo), disp)

		if k == 3 { // ctrl-c
			lastlock.RLock()
			sig_int = true
			lastlock.RUnlock()
		}

		return k, nil
	}

	slhelp["cursoroff"] = LibHelp{in: "", out: "", action: "Disables cursor display."}
	stdlib["cursoroff"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("cursoroff", args, 0); !ok {
			return nil, err
		}
		hideCursor()
		return nil, nil
	}

	slhelp["cursorx"] = LibHelp{in: "n", out: "", action: "Moves cursor to horizontal position [#i1]n[#i0]."}
	stdlib["cursorx"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("cursorx", args, 1, "1", "int"); !ok {
			return nil, err
		}
		cursorX(args[0].(int))
		return nil, nil
	}

	slhelp["cursoron"] = LibHelp{in: "", out: "", action: "Enables cursor display."}
	stdlib["cursoron"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("cursoron", args, 0); !ok {
			return nil, err
		}
		showCursor()
		return nil, nil
	}

	slhelp["ppid"] = LibHelp{in: "", out: "int", action: "Return the pid of parent process."}
	stdlib["ppid"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("ppid", args, 0); !ok {
			return nil, err
		}
		return os.Getppid(), nil
	}

	slhelp["pid"] = LibHelp{in: "", out: "int", action: "Return the pid of the current process."}
	stdlib["pid"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("pid", args, 0); !ok {
			return nil, err
		}
		return os.Getpid(), nil
	}

	slhelp["clear_line"] = LibHelp{in: "row,col", out: "", action: "Clear to the end of the line, starting at row,col in the current pane."}
	stdlib["clear_line"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("clear_line", args, 1, "2", "int", "int"); !ok {
			return nil, err
		}
		atlock.Lock()
		row, rerr := GetAsInt(args[0])
		col, cerr := GetAsInt(args[1])
		atlock.Unlock()
		if !(cerr || rerr) {
			clearToEOPane(row, col)
		}
		return nil, nil
	}

	slhelp["user"] = LibHelp{in: "", out: "string", action: "Returns the parent user of the Bash co-process."}
	stdlib["user"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("user", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@user")
		return v.(string), err
	}

	slhelp["os"] = LibHelp{in: "", out: "string", action: "Returns the kernel version name as reported by the coprocess."}
	stdlib["os"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("os", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@os")
		return v.(string), err
	}

	slhelp["home"] = LibHelp{in: "", out: "string", action: "Returns the home directory of the user that launched Za as reported by the coprocess."}
	stdlib["home"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("home", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@home")
		return v.(string), err
	}

	slhelp["lang"] = LibHelp{in: "", out: "string", action: "Returns the locale name used within the coprocess."}
	stdlib["lang"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("lang", args, 0); !ok {
			return nil, err
		}
		if v, found := gvget("@lang"); found {
			return v.(string), nil
		}
		return "", nil
	}

	slhelp["release_name"] = LibHelp{in: "", out: "string", action: "Returns the OS release name as reported by the coprocess."}
	stdlib["release_name"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("release_name", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@release_name")
		return v.(string), err
	}

	slhelp["hostname"] = LibHelp{in: "", out: "string", action: "Returns the current hostname."}
	stdlib["hostname"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("hostname", args, 0); !ok {
			return nil, err
		}
		z, _ := os.Hostname()
		gvset("@hostname", z)
		return z, err
	}

	slhelp["tokens"] = LibHelp{in: "string", out: "struct", action: "Returns a structure containing a list of tokens ([#i1].tokens[#i0]) in a string and a list ([#i1].types[#i0]) of token types."}
	stdlib["tokens"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("tokens", args, 1, "1", "string"); !ok {
			return nil, err
		}
		var toks []string
		var toktypes []string
		var cl int16
		for p := 0; p < len(args[0].(string)); {
			t := nextToken(args[0].(string), evalfs, &cl, p)
			if t.tokPos != -1 {
				p = t.tokPos
			}
			toks = append(toks, t.carton.tokText)
			toktypes = append(toktypes, tokNames[t.carton.tokType])
			if t.eof || t.eol {
				break
			}
		}
		return token_result{Tokens: toks, Types: toktypes}, err
	}

	slhelp["release_version"] = LibHelp{in: "", out: "string", action: "Returns the OS version number."}
	stdlib["release_version"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("release_version", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@release_version")
		return v.(string), err
	}

	slhelp["release_id"] = LibHelp{in: "", out: "string", action: "Returns the /etc derived release name."}
	stdlib["release_id"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("release_id", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@release_id")
		return v.(string), err
	}

	slhelp["winterm"] = LibHelp{in: "", out: "bool", action: "Is this a WSL terminal?"}
	stdlib["winterm"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("winterm", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@winterm")
		return v.(bool), err
	}

	slhelp["func_namespace_metadata"] = LibHelp{in: "", out: "[]map", action: "Returns metadata for namespace-local standard library functions."}
	stdlib["func_namespace_metadata"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("func_namespace_metadata", args, 0); !ok {
			return nil, err
		}
		funcs := sortedStdNamespaceFunctions()
		out := make([]any, 0, len(funcs))
		for _, f := range funcs {
			out = append(out, map[string]any{
				"category":  f.Category,
				"name":      f.Name,
				"qualified": f.Qualified,
				"in":        f.Help.in,
				"out":       f.Help.out,
				"action":    f.Help.action,
			})
		}
		return out, nil
	}

	slhelp["func_inputs"] = LibHelp{in: "", out: "[]string", action: "Returns a list of standard library function inputs."}
	stdlib["func_inputs"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("func_inputs", args, 0); !ok {
			return nil, err
		}
		var fm = make(map[string]string)
		for k, i := range slhelp {
			fm[k] = i.in
		}
		return fm, nil
	}

	slhelp["func_outputs"] = LibHelp{in: "", out: "[]string", action: "Returns a list of standard library function outputs."}
	stdlib["func_outputs"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("func_outputs", args, 0); !ok {
			return nil, err
		}
		var fm = make(map[string]string)
		for k, i := range slhelp {
			fm[k] = i.out
		}
		return fm, nil
	}

	slhelp["func_descriptions"] = LibHelp{in: "", out: "[]string", action: "Returns a list of standard library function descriptions."}
	stdlib["func_descriptions"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("func_descriptions", args, 0); !ok {
			return nil, err
		}
		var fm = make(map[string]string)
		for k, i := range slhelp {
			fm[k] = i.action
		}
		return fm, nil
	}

	slhelp["func_categories"] = LibHelp{in: "", out: "[]string", action: "Returns a list of standard library functions."}
	stdlib["func_categories"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("func_categories", args, 0); !ok {
			return nil, err
		}
		return mergedFuncCategories(), nil
	}

	slhelp["funcs"] = LibHelp{in: "[partial_match[,bool_return]]", out: "string", action: "Returns a list of standard library functions."}
	stdlib["funcs"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("funcs", args, 3,
			"2", "string", "bool",
			"1", "string",
			"0"); !ok {
			return nil, err
		}

		if len(args) == 0 {
			args = append(args, "")
		}

		retstring := false
		if len(args) == 2 {
			retstring = args[1].(bool)
		}

		regex := ""
		funclist := ""
		if args[0].(string) != "" {
			regex = args[0].(string)
		}

		if !regexWillCompile(regex) {
			return nil, fmt.Errorf("invalid match rule in funcs() : %s", regex)
		}

		// Collect all category names from flat and namespace-local metadata.
		catSet := make(map[string]struct{})
		for k := range categories {
			catSet[k] = struct{}{}
		}
		for k := range stdCategoryLocalFunctions {
			catSet[k] = struct{}{}
		}
		keys := make([]string, 0, len(catSet))
		for k := range catSet {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		namespaceFuncs := sortedStdNamespaceFunctions()
		namespaceByCat := make(map[string][]stdNamespaceFunctionInfo)
		for _, f := range namespaceFuncs {
			namespaceByCat[f.Category] = append(namespaceByCat[f.Category], f)
		}

		formatFunc := func(name string, h LibHelp, foundHelp bool) string {
			if !foundHelp {
				return ""
			}
			lhs := h.out
			colour := "2"
			if h.out != "" {
				lhs += " = "
				colour = "3"
			}
			params := h.in
			s_inset, _ := stdlib["inset"](ns, evalfs, ident, sparkle(h.action), 8)
			out := sf(sparkle("\n  [#6]Function : [#"+colour+"]%s%s(%s)[#-]\n"), lhs, name, params)
			out += sf(sparkle("[#7]%s[#-]\n"), s_inset)
			return out
		}

		for _, k := range keys {
			c := k
			matchList := ""
			foundOne := false
			for _, q := range categories[k] {
				show := false
				if matched, _ := regexp.MatchString(regex, q); matched {
					show = true
				}
				if matched, _ := regexp.MatchString(regex, k); matched {
					show = true
				}
				if show {
					if h, ok := slhelp[q]; ok {
						matchList += formatFunc(q, h, true)
					}
					foundOne = true
				}
			}
			for _, f := range namespaceByCat[c] {
				show := false
				if matched, _ := regexp.MatchString(regex, f.Qualified); matched {
					show = true
				}
				if matched, _ := regexp.MatchString(regex, f.Name); matched {
					show = true
				}
				if matched, _ := regexp.MatchString(regex, f.Category); matched {
					show = true
				}
				if show {
					matchList += formatFunc(f.Qualified, f.Help, true)
					foundOne = true
				}
			}
			if foundOne {
				funclist += sf("Category: %s\n%s\n", c, matchList)
			}
		}
		if !retstring {
			pf(funclist)
			return nil, nil
		}
		return funclist, nil
	}

	slhelp["ast"] = LibHelp{in: "fn_name", out: "string", action: "Return tokenised phrase representation."}
	stdlib["ast"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("ast", args, 1, "1", "string"); !ok {
			return nil, err
		}
		fname := args[0].(string)
		if fname == "" {
			return "", nil
		}
		_, found := fnlookup.lmget(fname)
		if found {
			return GetAst(fname), nil
		} else {
			return "", nil
		}
	}

	slhelp["has_term"] = LibHelp{in: "", out: "bool", action: "Check if executing with a tty."}
	stdlib["has_term"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("has_term", args, 0); !ok {
			return false, err
		}
		return isatty(), nil
	}

	slhelp["term"] = LibHelp{in: "", out: "string", action: "Returns the OS reported terminal type."}
	stdlib["term"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("term", args, 0); !ok {
			return false, err
		}
		term := os.Getenv("TERM")
		return term, nil
	}

	slhelp["has_colour"] = LibHelp{in: "", out: "bool", action: "Check if tty supports at least 16 colours."}
	stdlib["has_colour"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("has_colour", args, 0); !ok {
			return false, err
		}
		term := os.Getenv("TERM")
		cterms := regexp.MustCompile("(?i)^xterm|^vt100|^vt220|^rxvt|^screen|colour|ansi|cygwin|linux")
		return ansiMode && cterms.MatchString(term), nil
	}

	slhelp["has_shell"] = LibHelp{in: "", out: "bool", action: "Check if a child co-process has been launched."}
	stdlib["has_shell"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("has_shell", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@noshell")
		return !v.(bool), nil
	}

	slhelp["shell_pid"] = LibHelp{in: "", out: "int", action: "Get process ID of the launched child co-process."}
	stdlib["shell_pid"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("shell_pid", args, 0); !ok {
			return nil, err
		}
		v, _ := gvget("@shell_pid")
		return v, nil
	}

	slhelp["clktck"] = LibHelp{in: "", out: "int", action: "Get clock ticks from aux file."}
	stdlib["clktck"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("clktck", args, 0); !ok {
			return nil, err
		}
		return getclktck(), nil
	}

	slhelp["logging_stats"] = LibHelp{in: "", out: "struct", action: "Returns comprehensive logging statistics: [#i1].queue_used[#i0]: current queue usage, [#i1].queue_total[#i0]: queue size, [#i1].queue_running[#i0]: worker status, [#i1].main_processed[#i0]: main log requests processed, [#i1].web_processed[#i0]: web access log requests processed"}
	stdlib["logging_stats"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("logging_stats", args, 0); !ok {
			return nil, err
		}
		used, total, running, webRequests, mainRequests := getLogQueueStats()
		return map[string]any{
			"queue_used":     used,
			"queue_total":    total,
			"queue_running":  running,
			"main_processed": mainRequests,
			"web_processed":  webRequests,
		}, nil
	}

	slhelp["exception_strictness"] = LibHelp{in: "mode_string", out: "", action: "Set exception handling strictness mode.\n" +
		"[#SOL]strict: fatal termination on unhandled exceptions (default)\n" +
		"[#SOL]permissive: converts unhandled exceptions to normal panics\n" +
		"[#SOL]warn: prints warning but continues execution\n" +
		"[#SOL]disabled: completely disable try..catch processing",
	}
	stdlib["exception_strictness"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("exception_strictness", args, 1, "1", "string"); !ok {
			return nil, err
		}

		// Security check - must be explicitly permitted
		if !permit_exception_strictness {
			return nil, fmt.Errorf("exception_strictness() not permitted!")
		}

		mode := args[0].(string)
		switch mode {
		case "strict", "permissive", "warn", "disabled":
			exceptionStrictness = mode
			if mode == "disabled" {
				fmt.Println("Warning: Exception handling disabled - try..catch blocks will be ignored")
			}
			return nil, nil
		default:
			return nil, fmt.Errorf("Invalid exception strictness mode: %s (use: strict, permissive, warn, disabled)", mode)
		}
	}

	slhelp["exreg"] = LibHelp{in: "name_string,severity_string", out: "bool", action: "Register a new exception type in the ex enum with severity level. Returns true if successful, false if exception already exists. Severity levels: emerg, alert, crit, err, warn, notice, info, debug. Used to override default LOG level during exception handling."}
	stdlib["exreg"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("exreg", args, 1, "2", "string", "string"); !ok {
			return nil, err
		}

		name := args[0].(string)
		severity := args[1].(string)

		// Validate exception name
		if name == "" {
			return nil, fmt.Errorf("Exception name cannot be empty")
		}

		// Validate severity level
		validSeverities := []string{"emerg", "emergency", "alert", "crit", "critical", "err", "error", "warn", "warning", "notice", "info", "debug"}
		isValid := false
		for _, valid := range validSeverities {
			if strings.ToLower(severity) == valid {
				isValid = true
				break
			}
		}
		if !isValid {
			return nil, fmt.Errorf("Invalid severity level: %s (use: emerg, alert, crit, err, warn, notice, info, debug)", severity)
		}

		// Register the exception using internal function
		success := eregister(name, severity)
		return success, nil
	}

	slhelp["panic"] = LibHelp{in: "message_string", out: "", action: "Calls Go's built-in panic() with the specified message. This tests the panic-to-exception conversion system when error_style() is set to 'exception' or 'mixed'."}
	stdlib["panic"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("panic", args, 1, "1", "string"); !ok {
			return nil, err
		}

		message := args[0].(string)

		// Call Go's built-in panic() with an error type for proper conversion
		panic(fmt.Errorf("%s", message))
	}

	slhelp["array_format"] = LibHelp{in: "bool", out: "", action: "Enable/disable pretty array formatting. Default: false, enabled in interactive mode."}
	stdlib["array_format"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("array_format", args, 1, "1", "any"); !ok {
			return nil, err
		}
		if enabled, ok := args[0].(bool); ok {
			prettyArrays = enabled
			return true, nil
		}
		return nil, errors.New("array_format: expected boolean argument")
	}

	slhelp["array_colours"] = LibHelp{in: "[]string", out: "[]string", action: "Set colour scheme for array depth formatting and return previous colours."}
	stdlib["array_colours"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("array_colours", args, 1, "1", "any"); !ok {
			return nil, err
		}

		// Save current colours to return
		previous := make([]string, len(depthColours))
		copy(previous, depthColours)

		// Handle []string or []any (cast to strings)
		var colours []string
		switch args[0].(type) {
		case []string:
			colours = args[0].([]string)
		case []any:
			anySlice := args[0].([]any)
			colours = make([]string, len(anySlice))
			for i, item := range anySlice {
				if str, ok := item.(string); ok {
					colours[i] = str
				} else {
					return nil, errors.New("array_colours: all elements must be strings")
				}
			}
		default:
			return nil, errors.New("array_colours: expected []string or []any")
		}

		// Basic validation - check if colours look like Za colour codes
		for _, colour := range colours {
			if !str.HasPrefix(colour, "[#") || !str.HasSuffix(colour, "]") {
				return nil, errors.New("array_colours: invalid colour format, expected [#colour_name]")
			}
		}

		depthColours = colours
		return previous, nil
	}

	slhelp["autocomplete"] = LibHelp{in: "bool|null", out: "bool|null", action: "Enable/disable history+completion auto-suggestion in the REPL. Returns the previous state; Default: disabled."}
	stdlib["autocomplete"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		prev := autocompleteEnabled
		if len(args) == 0 {
			return prev, nil
		}
		if ok, err := expect_args("autocomplete", args, 1, "1", "bool"); !ok {
			return nil, err
		}
		autocompleteEnabled = args[0].(bool)
		return prev, nil
	}

	slhelp["autocomplete_colours"] = LibHelp{in: "string|[]string|null", out: "string|[]string", action: "Set the Za colour code(s) used for the autosuggestion tail, e.g. \"[#dim][#7]\" for grey. Returns the previous colours."}
	stdlib["autocomplete_colours"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		previous := append([]string{}, autocompleteColours...)
		switch len(args) {
		case 0:
			return previous, nil
		case 1:
			var colours []string
			switch v := args[0].(type) {
			case string:
				colours = []string{v}
			case []string:
				colours = v
			case []any:
				colours = make([]string, len(v))
				for i, item := range v {
					if str, ok := item.(string); ok {
						colours[i] = str
					} else {
						return nil, errors.New("autocomplete_colours: all elements must be strings")
					}
				}
			default:
				return nil, errors.New("autocomplete_colours: expected string, []string or []any")
			}
			if len(colours) == 0 {
				return nil, errors.New("autocomplete_colours: at least one colour required")
			}
			for _, colour := range colours {
				if !str.HasPrefix(colour, "[#") || !str.HasSuffix(colour, "]") {
					return nil, errors.New("autocomplete_colours: invalid colour format, expected [#colour_name]")
				}
			}
			autocompleteColours = colours
			return previous, nil
		default:
			return nil, errors.New("autocomplete_colours: expected at most 1 argument")
		}
	}

	slhelp["tabpager"] = LibHelp{in: "bool|null", out: "bool|null", action: "Enable/disable the grid TAB-pager in the REPL (columns, paging, live description pane). Off by default: TAB shows the classic single-line list. Returns the previous state."}
	stdlib["tabpager"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		prev := tabpagerEnabled
		if len(args) == 0 {
			return prev, nil
		}
		if ok, err := expect_args("tabpager", args, 1, "1", "bool"); !ok {
			return nil, err
		}
		tabpagerEnabled = args[0].(bool)
		return prev, nil
	}

	slhelp["syntax_colours"] = LibHelp{in: "map|null", out: "map|null", action: "Get or set the live REPL syntax-highlighting colours. Call with a map of colour-class name to [#colour] markup — classes: keyword, function, string, number, comment, variable, shellcommand, error, operator — to override any subset (an empty string disables a class); returns the previous colours. No argument: returns the current colours. \"reset\": restores the defaults."}
	stdlib["syntax_colours"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		switch len(args) {
		case 0:
			return currentSyntaxColourMap(), nil
		case 1:
			switch v := args[0].(type) {
			case string:
				if v != "reset" {
					return nil, errors.New("syntax_colours: expected a map of colour classes, or \"reset\"")
				}
				return resetSyntaxColours(), nil
			case map[string]any:
				return setSyntaxColours(v)
			default:
				return nil, errors.New("syntax_colours: expected a map of colour classes")
			}
		default:
			return nil, errors.New("syntax_colours: expected at most 1 argument")
		}
	}

	slhelp["import_errors"] = LibHelp{in: "module_alias_string", out: "[]string", action: "Returns a list of import errors for an AUTO module. Each error message describes a struct/union that was skipped due to unresolvable fields. Returns empty list if no errors."}
	stdlib["import_errors"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("import_errors", args, 1, "1", "string"); !ok {
			return nil, err
		}

		aliasVal := args[0].(string)

		autoImportErrorsLock.RLock()
		errors, hasErrors := autoImportErrors[aliasVal]
		autoImportErrorsLock.RUnlock()

		if !hasErrors {
			return []any{}, nil // Return empty list if no errors
		}

		// Convert []string to []any for Za list
		result := make([]any, len(errors))
		for i, e := range errors {
			result[i] = e
		}
		return result, nil
	}

	slhelp["import_has_errors"] = LibHelp{in: "module_alias_string", out: "bool", action: "Returns true if an AUTO module import had any errors (structs skipped). Useful for quick checks before using optional structs."}
	stdlib["import_has_errors"] = func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
		if ok, err := expect_args("import_has_errors", args, 1, "1", "string"); !ok {
			return nil, err
		}

		aliasVal := args[0].(string)

		autoImportErrorsLock.RLock()
		_, hasErrors := autoImportErrors[aliasVal]
		autoImportErrorsLock.RUnlock()

		return hasErrors, nil
	}

}

func getclktck() int {

	if runtime.GOOS == "windows" {
		return -1
	}

	buf, err := ioutil.ReadFile("/proc/self/auxv")
	if err == nil {
		pb := int(uintSize / 8)
		for i := 0; i < len(buf)-pb*2; i += pb * 2 {
			var tag, val uint
			switch uintSize {
			case 32:
				tag = uint(binary.LittleEndian.Uint32(buf[i:]))
				val = uint(binary.LittleEndian.Uint32(buf[i+pb:]))
			case 64:
				tag = uint(binary.LittleEndian.Uint64(buf[i:]))
				val = uint(binary.LittleEndian.Uint64(buf[i+pb:]))
			}

			switch tag {
			case _AT_CLKTCK:
				if val != 0 {
					return int(val)
				}
			}
		}
	}
	return int(_SYSTEM_CLK_TCK)
}

func lockOSThread() {
	runtime.LockOSThread()
}

func unlockOSThread() {
	runtime.UnlockOSThread()
}
