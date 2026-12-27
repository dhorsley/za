//go:build !test

package main

import (
	"fmt"
	"os"
)

func buildRtuiLib() {
	features["rt"] = Feature{version: 1, category: "io"}
	fns := map[string]ExpressionFunction{

		"open": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("open", args, 0); !ok {
				return nil, err
			}
			if err := rtuiOpen(); err != nil {
				return nil, err
			}
			return true, nil
		},

		"close": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("close", args, 0); !ok {
				return nil, err
			}
			if err := rtuiCloseSession(); err != nil {
				return false, err
			}
			return true, nil
		},

		"size": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("size", args, 0); !ok {
				return nil, err
			}
			w, h, err := rtuiSessionSize()
			if err != nil {
				return nil, err
			}
			return []any{int(w), int(h)}, nil
		},

		"clear": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("clear", args, 0); !ok {
				return nil, err
			}
			if err := rtuiSessionClear(); err != nil {
				return nil, err
			}
			return true, nil
		},

		"put": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("put", args, 1, "3", "int", "int", "string"); !ok {
				return nil, err
			}
			placed, err := rtuiSessionPut(args[0].(int), args[1].(int), args[2].(string))
			if err != nil {
				return nil, err
			}
			return placed, nil
		},

		"render": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("render", args, 0); !ok {
				return nil, err
			}
			if err := rtuiSessionRender(); err != nil {
				return false, err
			}
			return true, nil
		},

		"invalidate": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("invalidate", args, 0); !ok {
				return nil, err
			}
			if err := rtuiSessionInvalidate(); err != nil {
				return nil, err
			}
			return true, nil
		},
		"color_rgb": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("color_rgb", args, 1, "3", "int", "int", "int"); !ok {
				return nil, err
			}
			r, g, b := args[0].(int), args[1].(int), args[2].(int)
			if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
				return nil, fmt.Errorf("color_rgb components must be in 0..255")
			}
			return int(rtuiColorRGB(uint8(r), uint8(g), uint8(b))), nil
		},

		"color_index": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("color_index", args, 1, "1", "int"); !ok {
				return nil, err
			}
			idx := args[0].(int)
			if idx < 0 || idx > 255 {
				return nil, fmt.Errorf("color_index must be in 0..255")
			}
			return int(rtuiColorIndexed(uint8(idx))), nil
		},

		"theme_default": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("theme_default", args, 0); !ok {
				return nil, err
			}
			if err := rtuiSessionThemeDefault(); err != nil {
				return nil, err
			}
			return true, nil
		},

		"theme_set": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("theme_set", args, 1, "1", "map"); !ok {
				return nil, err
			}
			m, err := rtuiParseThemeMapArg(args[0])
			if err != nil {
				return nil, err
			}
			if err := rtuiSessionThemeSet(m); err != nil {
				return nil, err
			}
			return true, nil
		},

		"theme_get": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("theme_get", args, 0); !ok {
				return nil, err
			}
			m, err := rtuiSessionThemeGet()
			if err != nil {
				return nil, err
			}
			return m, nil
		},

		"create": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("create", args, 1, "1", "string"); !ok {
				return nil, err
			}
			id, err := rtuiSessionCreateWidget(args[0].(string))
			if err != nil {
				return nil, err
			}
			return id, nil
		},

		"set": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("set", args, 1, "2", "int", "map"); !ok {
				return nil, err
			}
			m, ok := args[1].(map[string]any)
			if !ok {
				return nil, fmt.Errorf("set options must be a map")
			}
			if err := rtuiSessionSetWidget(args[0].(int), m); err != nil {
				return nil, err
			}
			return true, nil
		},

		"get": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("get", args, 1, "1", "int"); !ok {
				return nil, err
			}
			m, err := rtuiSessionGetWidget(args[0].(int))
			if err != nil {
				return nil, err
			}
			return m, nil
		},

		"add": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("add", args, 1, "2", "int", "int"); !ok {
				return nil, err
			}
			if err := rtuiSessionAddWidget(args[0].(int), args[1].(int)); err != nil {
				return nil, err
			}
			return true, nil
		},

		"remove": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("remove", args, 1, "1", "int"); !ok {
				return nil, err
			}
			if err := rtuiSessionRemoveWidget(args[0].(int)); err != nil {
				return nil, err
			}
			return true, nil
		},

		"poll": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("poll", args, 2, "0", "1", "int"); !ok {
				return nil, err
			}
			timeoutMs := 0
			if len(args) == 1 {
				timeoutMs = args[0].(int)
			}
			ev, err := rtuiSessionPoll(timeoutMs)
			if err != nil {
				return nil, err
			}
			if ev == nil {
				return nil, nil
			}
			return ev, nil
		},

		"focus": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("focus", args, 1, "1", "int"); !ok {
				return nil, err
			}
			focused, err := rtuiSessionFocus(args[0].(int))
			if err != nil {
				return nil, err
			}
			return focused, nil
		},

		"focused": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("focused", args, 0); !ok {
				return nil, err
			}
			id, err := rtuiSessionFocused()
			if err != nil {
				return nil, err
			}
			return id, nil
		},

		"post": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("post", args, 2, "1", "map", "2", "map", "int"); !ok {
				return nil, err
			}
			ev, ok := args[0].(map[string]any)
			if !ok || ev == nil {
				return nil, fmt.Errorf("post requires an event map")
			}
			timeoutMs := 0
			if len(args) == 2 {
				timeoutMs = args[1].(int)
			}
			if err := rtuiSessionPostEvent(ev, timeoutMs); err != nil {
				return nil, err
			}
			return true, nil
		},

		"submit": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("submit", args, 2, "2", "int", "map", "3", "int", "map", "int"); !ok {
				return nil, err
			}
			opts, ok := args[1].(map[string]any)
			if !ok || opts == nil {
				return nil, fmt.Errorf("submit requires an options map")
			}
			timeoutMs := 0
			if len(args) == 3 {
				timeoutMs = args[2].(int)
			}
			if err := rtuiSessionSubmit(args[0].(int), opts, timeoutMs); err != nil {
				return nil, err
			}
			return true, nil
		},

		"append": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("append", args, 1, "2", "int", "any"); !ok {
				return nil, err
			}
			if err := rtuiSessionAppend(args[0].(int), args[1]); err != nil {
				return nil, err
			}
			return true, nil
		},

		"clipboard_set": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("clipboard_set", args, 1, "1", "string"); !ok {
				return nil, err
			}
			if err := rtuiSessionClipboardSet(args[0].(string)); err != nil {
				return nil, err
			}
			return true, nil
		},

		"clipboard_get": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("clipboard_get", args, 0); !ok {
				return nil, err
			}
			return rtuiSessionClipboardGet()
		},

		"set_title": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("set_title", args, 1, "1", "string"); !ok {
				return nil, err
			}
			if err := rtuiSessionSetTitle(args[0].(string)); err != nil {
				return nil, err
			}
			return true, nil
		},

		"notify": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("notify", args, 1, "2", "string", "string"); !ok {
				return nil, err
			}
			if err := rtuiSessionNotify(args[0].(string), args[1].(string)); err != nil {
				return nil, err
			}
			return true, nil
		},

		"synchronized_output": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("synchronized_output", args, 1, "1", "bool"); !ok {
				return nil, err
			}
			if err := rtuiSessionSetSynchronizedOutput(args[0].(bool)); err != nil {
				return nil, err
			}
			return true, nil
		},

		"bind_key": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("bind_key", args, 1, "2", "string", "string"); !ok {
				return nil, err
			}
			if err := rtuiSessionBindKey(args[0].(string), args[1].(string)); err != nil {
				return nil, err
			}
			return true, nil
		},

		"unbind_key": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("unbind_key", args, 1, "1", "string"); !ok {
				return nil, err
			}
			if err := rtuiSessionUnbindKey(args[0].(string)); err != nil {
				return nil, err
			}
			return true, nil
		},

		"from_md": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("from_md", args, 1, "1", "string"); !ok {
				return nil, err
			}
			id, err := rtuiSessionCreateWidget("markdown")
			if err != nil {
				return nil, err
			}
			if err := rtuiSessionSetWidget(id, map[string]any{"text": args[0].(string)}); err != nil {
				_ = rtuiSessionRemoveWidget(id)
				return nil, err
			}
			return id, nil
		},

		"ansi_art": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("ansi_art", args, 2, "2", "string", "string", "1", "string"); !ok {
				return nil, err
			}
			encoding := "auto"
			if len(args) == 2 {
				encoding = args[1].(string)
			}
			return rtuiParseANSIArtWithEncoding(args[0].(string), encoding)
		},

		"ansi_art_file": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("ansi_art_file", args, 2, "2", "string", "string", "1", "string"); !ok {
				return nil, err
			}
			encoding := "auto"
			if len(args) == 2 {
				encoding = args[1].(string)
			}
			data, err := os.ReadFile(args[0].(string))
			if err != nil {
				return nil, fmt.Errorf("ansi_art_file: %w", err)
			}
			return rtuiParseANSIArtBytes(data, encoding)
		},

		"theme_from_tui": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("theme_from_tui", args, 2, "1", "map", "2", "map", "map"); !ok {
				return nil, err
			}
			styleMap, ok := args[0].(map[string]any)
			if !ok || styleMap == nil {
				return nil, fmt.Errorf("theme_from_tui requires a TUI style map")
			}
			var base map[string]any
			if len(args) == 2 {
				base, _ = args[1].(map[string]any)
			}
			return rtuiThemeMapFromTUI(styleMap, base)
		},

		"suspend": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("suspend", args, 0); !ok {
				return nil, err
			}
			ok, err := rtuiSessionSuspend()
			if err != nil {
				return nil, err
			}
			return ok, nil
		},

		"resume": func(ns string, evalfs uint32, ident *[]Variable, args ...any) (ret any, err error) {
			if ok, err := expect_args("resume", args, 0); !ok {
				return nil, err
			}
			ok, err := rtuiSessionResume()
			if err != nil {
				return nil, err
			}
			return ok, nil
		},
	}
	helps := map[string]LibHelp{
		"open": {
			in: "", out: "bool",
			action: "Open an RTUI session on the terminal. Only one active RTUI session is allowed at a time.",
		},
		"close": {
			in: "", out: "bool",
			action: "Close the active RTUI session and restore the terminal state. Idempotent.",
		},
		"size": {
			in: "", out: "[int, int]",
			action: "Refresh and return the terminal dimensions as [columns, rows].",
		},
		"clear": {
			in: "", out: "",
			action: "Clear the desired RTUI cell buffer.",
		},
		"put": {
			in: "row,col,text", out: "int",
			action: "Place sanitized text at the 1-based row and column in manual renderer mode.",
		},
		"render": {
			in: "", out: "bool",
			action: "Render composed widgets, or changed manual cells, to the terminal.",
		},
		"invalidate": {
			in: "", out: "bool",
			action: "Invalidate the renderer buffers so the next render performs a full redraw.",
		},
		"color_rgb": {
			in: "r,g,b", out: "color",
			action: "Pack an RGB color from 0..255 components for use in theme maps.",
		},
		"color_index": {
			in: "index", out: "color",
			action: "Pack an indexed palette color from 0..255 for use in theme maps.",
		},
		"theme_default": {
			in: "", out: "bool",
			action: "Restore the built-in default RTUI theme.",
		},
		"theme_set": {
			in: "theme_map", out: "bool",
			action: "Validate and apply a partial or complete RTUI theme map over the defaults.",
		},
		"theme_get": {
			in: "", out: "map",
			action: "Return the active normalized RTUI theme map.",
		},
		"create": {
			in: "type", out: "handle",
			action: "Create a widget of the named RTUI type and return its handle.",
		},
		"set": {
			in: "handle,options", out: "bool",
			action: "Validate and merge widget options for a widget handle or the root handle 0.",
		},
		"get": {
			in: "handle", out: "map",
			action: "Return normalized widget options plus computed allocation geometry.",
		},
		"add": {
			in: "parent,child", out: "bool",
			action: "Attach a child widget under root 0 or another widget; cycles are rejected.",
		},
		"remove": {
			in: "handle", out: "bool",
			action: "Detach and destroy a widget and its descendant subtree.",
		},
		"poll": {
			in: "[timeout_ms]", out: "map",
			action: "Process queued updates and render changes, then return the next event map or nil.",
		},
		"focus": {
			in: "handle", out: "bool",
			action: "Assign keyboard focus to an eligible widget (negative handle clears focus) and queue a focus event.",
		},
		"focused": {
			in: "", out: "int",
			action: "Return the focused widget handle, or -1 when no widget is focused.",
		},
		"post": {
			in: "event_map[,timeout_ms]", out: "bool",
			action: "Enqueue an application event map on the bounded event queue.",
		},
		"submit": {
			in: "handle,options[,timeout_ms]", out: "bool",
			action: "Enqueue a widget state update from foreground or background tasks with coalescing and bounded backpressure.",
		},
		"append": {
			in: "handle,value", out: "bool",
			action: "Append an item to a list-like widget, a row to a table, text to an input/text area, or a line to a log viewer.",
		},
		"clipboard_set": {
			in: "text", out: "bool",
			action: "Store text in the RTUI clipboard and emit an OSC 52 clipboard sequence when supported.",
		},
		"clipboard_get": {
			in: "", out: "string",
			action: "Return the current RTUI clipboard text.",
		},
		"set_title": {
			in: "title", out: "bool",
			action: "Set the terminal window/icon title using OSC 0.",
		},
		"notify": {
			in: "title,body", out: "bool",
			action: "Emit a terminal desktop notification using OSC 9.",
		},
		"synchronized_output": {
			in: "enabled", out: "bool",
			action: "Enable or disable DEC synchronized-output framing around rendered frames.",
		},
		"bind_key": {
			in: "key_spec,action", out: "bool",
			action: "Bind a key spec (for example ctrl_l, f5, or char:q) to emit an action event before widget handling.",
		},
		"unbind_key": {
			in: "key_spec", out: "bool",
			action: "Remove a previously registered key binding.",
		},
		"from_md": {
			in: "markdown", out: "handle",
			action: "Create a scrollable RTUI markdown widget from markdown text; attach it with rt::add and configure it with rt::set.",
		},
		"ansi_art": {
			in: "text[,encoding]", out: "[]",
			action: "Parse plain or ANSI SGR art into RTUI canvas cell rows suitable for canvas items or background_art. Optional encoding is auto (default), utf8, or cp437.",
		},
		"ansi_art_file": {
			in: "path[,encoding]", out: "[]",
			action: "Read a file and parse plain or ANSI SGR art into RTUI canvas cell rows. Optional encoding is auto (default), utf8, or cp437.",
		},
		"theme_from_tui": {
			in: "tui_style_map[,base_theme_map]", out: "map",
			action: "Convert a TUI style map into a validated RTUI theme map suitable for rt::theme_set.",
		},
		"suspend": {
			in: "", out: "bool",
			action: "Leave raw mode, alternate screen, mouse, and cursor state for an external interactive command.",
		},
		"resume": {
			in: "", out: "bool",
			action: "Re-enter RTUI terminal state after suspend, invalidate buffers, and redraw.",
		},
	}
	for name, fn := range fns {
		help, ok := helps[name]
		if !ok {
			panic("rtui: missing help metadata for " + name)
		}
		if err := registerStdCategoryLocalFunctionWithHelp("rt", name, help, fn); err != nil {
			panic(err)
		}
	}

}
