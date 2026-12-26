package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type rtuiRect struct {
	x, y, w, h int
}

type rtuiPadding struct {
	top, right, bottom, left int
}

type rtuiChartSeries struct {
	values         []float64
	gradient       bool
	styleOverrides map[string]any
}

type rtuiEditSnapshot struct {
	text        string
	cursor      int
	selectStart int
}

type rtuiWidget struct {
	id       int
	kind     string
	parent   *rtuiWidget
	children []*rtuiWidget

	// Requested/configured state.
	x, y               int
	width, height      int
	minWidth           int
	minHeight          int
	maxWidth           int
	maxHeight          int
	flex               float64
	widthPct           float64
	heightPct          float64
	tileBreak          bool
	tileRowHeight      int
	tileRowWeight      float64
	tileRowSpan        int
	scrollable         bool
	rowSpacing         int
	floating           bool
	floatX             int
	floatY             int
	floatWidth         int
	floatHeight        int
	floatZ             int
	dockModifier       string
	wrap               bool
	ellipsis           bool
	tabIndex           int
	masked             bool
	columnWidths       []int
	cachedColumnWidths []int
	hscroll            bool
	resizableColumns   bool
	multiSelect        bool
	selectedRows       map[int]bool
	splitRatios        []float64
	resizable          bool
	linked             bool
	reorderable        bool
	moveModifier       string
	movable            bool
	undoStack          []rtuiEditSnapshot
	redoStack          []rtuiEditSnapshot
	layout             string
	padding            rtuiPadding
	spacing            int
	align              string
	valign             string
	expand             bool
	expandSet          bool
	hidden             bool
	enabled            bool
	focusable          bool
	border             string
	title              string
	text               string
	value              float64
	min                float64
	max                float64
	minSet             bool
	maxSet             bool
	step               float64
	intervalMs         int
	accessibleRole     string
	accessibleLabel    string
	accessibleDesc     string
	textDirection      string
	orientation        string
	direction          string
	format             string
	checked            bool
	items              []any
	selected           int
	placeholder        string
	detail             string
	maxLength          int
	inputCursor        int
	inputSelect        int
	scroll             int
	scrollX            int
	scrollMax          int
	open               bool
	menuPath           []int
	follow             bool
	followSet          bool
	headers            []any
	rows               []any
	sortable           bool
	sortColumn         int
	sortDesc           bool
	tree               bool
	treeColumn         int
	treeRole           string
	ratio              float64
	columns            int
	dock               string
	path               string
	series             []float64
	chartSeries        []rtuiChartSeries
	chartMode          string
	chartResample      string
	graphBackground    bool
	gradient           bool
	gradientRoles      []string
	styleRole          string
	borderRole         string
	titleRole          string
	fillRole           string
	emptyRole          string
	labelRole          string
	fg, bg             uint32
	fgSet, bgSet       bool
	attr               uint16
	attrMask           uint16

	// Computed render geometry (0-based cells).
	rect rtuiRect
}

func newRTUIWidget(id int, kind string) *rtuiWidget {
	w := &rtuiWidget{
		id: id, kind: kind,
		x: 1, y: 1,
		layout:        "vertical",
		align:         "left",
		valign:        "top",
		enabled:       true,
		border:        "none",
		orientation:   "horizontal",
		format:        "percent",
		moveModifier:  "alt",
		dockModifier:  "ctrl",
		movable:       true,
		floatX:        1,
		floatY:        1,
		styleRole:     "base",
		borderRole:    "panel_border",
		titleRole:     "panel_title",
		fillRole:      "progress_fill",
		emptyRole:     "progress_empty",
		labelRole:     "progress_label",
		value:         0,
		min:           0,
		max:           100,
		step:          1,
		intervalMs:    100,
		inputSelect:   -1,
		ratio:         0.5,
		chartMode:     "bar",
		chartResample: "peak",
		sortColumn:    -1,
		treeColumn:    -1,
		treeRole:      "muted",
	}
	switch kind {
	case "root":
		w.layout = "absolute"
		w.expand = true
		w.expandSet = true
	case "panel":
		w.layout = "vertical"
		w.border = "default"
		w.expand = true
		w.expandSet = true
	case "container":
		w.layout = "vertical"
		w.expand = true
		w.expandSet = true
	case "spacer":
		w.expand = true
		w.expandSet = true
	case "label":
		w.layout = ""
		w.styleRole = "base"
	case "progress":
		w.layout = ""
		w.orientation = "horizontal"
		w.format = "percent"
	case "button":
		w.layout = ""
		w.styleRole = "button"
		w.focusable = true
	case "checkbox":
		w.layout = ""
		w.focusable = true
	case "radio_group", "select_list":
		w.layout = ""
		w.focusable = true
	case "input":
		w.layout = ""
		w.focusable = true
		w.styleRole = "input"
	case "status_bar":
		w.layout = ""
		w.styleRole = "status"
	case "text_area":
		w.layout = ""
		w.focusable = true
		w.styleRole = "input"
	case "table", "menu", "dropdown", "menubar", "tree":
		w.layout = ""
		w.focusable = true
		if kind == "table" {
			w.resizableColumns = true
			w.ellipsis = true
		}
	case "log_view":
		w.layout = ""
		w.focusable = true
		w.follow = true
		w.followSet = true
	case "scroll_view":
		w.layout = "vertical"
		w.expand = true
		w.expandSet = true
		w.focusable = true
	case "panel_area":
		w.layout = ""
		w.expand = true
		w.expandSet = true
		w.focusable = true
	case "tabs":
		w.layout = ""
		w.focusable = true
	case "split_pane":
		w.layout = ""
		w.expand = true
		w.expandSet = true
	case "modal":
		w.layout = "vertical"
		w.border = "default"
	case "grid":
		w.layout = "grid"
		w.columns = 2
		w.expand = true
		w.expandSet = true
	case "dock":
		w.layout = "dock"
		w.expand = true
		w.expandSet = true
	case "file_selector":
		w.layout = ""
		w.focusable = true
		w.path = "."
	case "fuzzy_selector", "command_palette":
		w.layout = ""
		w.focusable = true
	case "chart":
		w.layout = ""
		w.chartMode = "bar"
		w.fillRole = "progress_fill"
	case "markdown":
		w.layout = ""
		w.focusable = true
	case "slider":
		w.layout = ""
		w.focusable = true
		w.fillRole = "progress_fill"
		w.emptyRole = "progress_empty"
		w.labelRole = "progress_label"
	case "spinner":
		w.layout = ""
		w.items = []any{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
		w.intervalMs = 100
	case "splitter":
		w.layout = ""
		w.expand = true
		w.expandSet = true
		w.resizable = false
		w.linked = false
	}
	return w
}

func rtuiParsePadding(v any) (rtuiPadding, error) {
	if n, ok := rtuiIntFromAny(v); ok {
		if n < 0 {
			return rtuiPadding{}, errors.New("padding cannot be negative")
		}
		return rtuiPadding{top: n, right: n, bottom: n, left: n}, nil
	}
	m, ok := v.(map[string]any)
	if !ok {
		return rtuiPadding{}, errors.New("padding must be an integer or map")
	}
	var pad rtuiPadding
	for k, raw := range m {
		n, ok := rtuiIntFromAny(raw)
		if !ok || n < 0 {
			return rtuiPadding{}, fmt.Errorf("padding %s must be a non-negative integer", k)
		}
		switch k {
		case "top":
			pad.top = n
		case "right":
			pad.right = n
		case "bottom":
			pad.bottom = n
		case "left":
			pad.left = n
		default:
			return rtuiPadding{}, fmt.Errorf("unknown padding key %q", k)
		}
	}
	return pad, nil
}

func (t *rtuiTheme) hasStyleRole(role string) bool {
	_, ok := t.styles[role]
	return ok
}

func (t *rtuiTheme) hasBorderStyle(name string) bool {
	_, ok := t.borderStyles[name]
	return ok
}

func rtuiParseAnyArray(value any, name string) ([]any, error) {
	switch v := value.(type) {
	case []any:
		out := make([]any, len(v))
		copy(out, v)
		return out, nil
	case []string:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = item
		}
		return out, nil
	default:
		return nil, fmt.Errorf("option %q must be an array", name)
	}
}

func rtuiApplyWidgetOption(w *rtuiWidget, key string, value any, theme *rtuiTheme) error {
	needInt := func() (int, error) {
		n, ok := rtuiIntFromAny(value)
		if !ok {
			return 0, fmt.Errorf("option %q must be an integer", key)
		}
		return n, nil
	}
	needBool := func() (bool, error) {
		b, ok := rtuiBoolFromAny(value)
		if !ok {
			return false, fmt.Errorf("option %q must be boolean", key)
		}
		return b, nil
	}
	needString := func() (string, error) {
		s, ok := value.(string)
		if !ok {
			return "", fmt.Errorf("option %q must be a string", key)
		}
		return s, nil
	}
	switch key {
	case "x", "y":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < 1 {
			return fmt.Errorf("option %q must be >= 1", key)
		}
		if key == "x" {
			w.x = n
		} else {
			w.y = n
		}
	case "width", "height", "min_width", "min_height", "max_width", "max_height", "spacing", "row_spacing", "tile_row_height", "tile_row_span", "float_x", "float_y", "float_width", "float_height", "float_z", "tab_index":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < 0 && key != "tab_index" {
			return fmt.Errorf("option %q cannot be negative", key)
		}
		switch key {
		case "width":
			w.width = n
		case "height":
			w.height = n
		case "min_width":
			w.minWidth = n
		case "min_height":
			w.minHeight = n
		case "max_width":
			w.maxWidth = n
		case "max_height":
			w.maxHeight = n
		case "spacing":
			w.spacing = n
		case "row_spacing":
			w.rowSpacing = n
		case "tile_row_height":
			w.tileRowHeight = n
		case "tile_row_span":
			if n < 1 {
				return errors.New("option \"tile_row_span\" must be >= 1")
			}
			w.tileRowSpan = n
		case "float_x":
			w.floatX = n
		case "float_y":
			w.floatY = n
		case "float_width":
			w.floatWidth = n
		case "float_height":
			w.floatHeight = n
		case "float_z":
			w.floatZ = n
		case "tab_index":
			w.tabIndex = n
		}
	case "flex":
		f, ok := rtuiFloatFromAny(value)
		if !ok || f < 0 {
			return errors.New("option \"flex\" must be a non-negative number")
		}
		w.flex = f
	case "tile_row_weight":
		f, ok := rtuiFloatFromAny(value)
		if !ok || f <= 0 {
			return errors.New("option \"tile_row_weight\" must be a positive number")
		}
		w.tileRowWeight = f
	case "width_pct", "height_pct":
		f, ok := rtuiFloatFromAny(value)
		if !ok || f < 0 || f > 100 {
			return fmt.Errorf("option %q must be between 0 and 100", key)
		}
		if key == "width_pct" {
			w.widthPct = f
		} else {
			w.heightPct = f
		}
	case "layout":
		s, err := needString()
		if err != nil {
			return err
		}
		switch s {
		case "absolute", "vertical", "horizontal", "grid", "dock":
			w.layout = s
		default:
			return fmt.Errorf("unknown layout %q", s)
		}
	case "padding":
		pad, err := rtuiParsePadding(value)
		if err != nil {
			return err
		}
		w.padding = pad
	case "align":
		s, err := needString()
		if err != nil {
			return err
		}
		switch s {
		case "left", "center", "right":
			w.align = s
		case "start":
			w.align = "left"
		case "end":
			w.align = "right"
		default:
			return fmt.Errorf("unknown align %q", s)
		}
	case "valign":
		s, err := needString()
		if err != nil {
			return err
		}
		switch s {
		case "top", "middle", "bottom":
			w.valign = s
		case "center":
			w.valign = "middle"
		default:
			return fmt.Errorf("unknown valign %q", s)
		}
	case "expand":
		b, err := needBool()
		if err != nil {
			return err
		}
		w.expand = b
		w.expandSet = true
	case "hidden", "enabled", "focusable", "wrap", "ellipsis", "masked", "password", "hscroll", "resizable_columns", "multi_select", "resizable", "linked", "reorderable", "movable", "scrollable", "tile_break", "floating":
		b, err := needBool()
		if err != nil {
			return err
		}
		switch key {
		case "hidden":
			w.hidden = b
		case "enabled":
			w.enabled = b
		case "focusable":
			w.focusable = b
		case "wrap":
			w.wrap = b
		case "ellipsis":
			w.ellipsis = b
		case "masked", "password":
			w.masked = b
		case "hscroll":
			w.hscroll = b
		case "resizable_columns":
			w.resizableColumns = b
		case "multi_select":
			w.multiSelect = b
			if b {
				if w.selectedRows == nil {
					w.selectedRows = map[int]bool{}
				}
			} else {
				w.selectedRows = nil
			}
		case "resizable":
			w.resizable = b
		case "linked":
			w.linked = b
		case "reorderable":
			w.reorderable = b
		case "movable":
			w.movable = b
		case "scrollable":
			w.scrollable = b
		case "tile_break":
			w.tileBreak = b
		case "floating":
			w.floating = b
		}
	case "border":
		switch v := value.(type) {
		case bool:
			if v {
				w.border = "default"
			} else {
				w.border = "none"
			}
		case string:
			if v != "none" && v != "default" && !theme.hasBorderStyle(v) {
				return fmt.Errorf("unknown border style %q", v)
			}
			w.border = v
		default:
			return errors.New("option \"border\" must be boolean or a border style name")
		}
	case "title", "text":
		s, err := needString()
		if err != nil {
			return err
		}
		if key == "title" {
			w.title = s
		} else {
			w.text = s
			if w.kind == "input" || w.kind == "text_area" {
				w.inputCursor = utf8.RuneCountInString(s)
				w.inputSelect = -1
				w.scroll = 0
				w.scrollX = 0
			} else if w.kind == "fuzzy_selector" || w.kind == "command_palette" {
				w.selected = 0
				w.scroll = 0
			} else if w.kind == "markdown" {
				w.scroll = 0
			}
		}
	case "columns":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < 1 {
			return errors.New("option \"columns\" must be >= 1")
		}
		w.columns = n
	case "dock":
		s, err := needString()
		if err != nil {
			return err
		}
		switch s {
		case "top", "bottom", "left", "right", "fill":
			w.dock = s
		default:
			return fmt.Errorf("unknown dock edge %q", s)
		}
	case "move_modifier":
		s, err := needString()
		if err != nil {
			return err
		}
		s = strings.ToLower(strings.TrimSpace(s))
		if s != "alt" && s != "ctrl" && s != "shift" && s != "none" {
			return errors.New("option \"move_modifier\" must be alt, ctrl, shift, or none")
		}
		w.moveModifier = s
	case "dock_modifier":
		s, err := needString()
		if err != nil {
			return err
		}
		s = strings.ToLower(strings.TrimSpace(s))
		if s != "alt" && s != "ctrl" && s != "shift" && s != "none" {
			return errors.New("option \"dock_modifier\" must be alt, ctrl, shift, or none")
		}
		w.dockModifier = s
	case "path":
		s, err := needString()
		if err != nil {
			return err
		}
		w.path = s
	case "values":
		arr, err := rtuiParseAnyArray(value, "values")
		if err != nil {
			return err
		}
		series := make([]float64, 0, len(arr))
		for _, raw := range arr {
			f, ok := rtuiFloatFromAny(raw)
			if !ok {
				return errors.New("option \"values\" must contain numbers")
			}
			series = append(series, f)
		}
		w.series = series
		w.chartSeries = nil
	case "series":
		arr, err := rtuiParseAnyArray(value, "series")
		if err != nil {
			return err
		}
		chartSeries := make([]rtuiChartSeries, 0, len(arr))
		for i, raw := range arr {
			m, ok := raw.(map[string]any)
			if !ok {
				return fmt.Errorf("option \"series[%d]\" must be a map", i)
			}
			valuesRaw, ok := m["values"]
			if !ok {
				return fmt.Errorf("option \"series[%d].values\" is required", i)
			}
			valuesArr, err := rtuiParseAnyArray(valuesRaw, fmt.Sprintf("series[%d].values", i))
			if err != nil {
				return err
			}
			values := make([]float64, 0, len(valuesArr))
			for _, rawValue := range valuesArr {
				f, ok := rtuiFloatFromAny(rawValue)
				if !ok {
					return fmt.Errorf("option \"series[%d].values\" must contain numbers", i)
				}
				values = append(values, f)
			}
			gradient := false
			if rawGradient, exists := m["gradient"]; exists {
				b, ok := rtuiBoolFromAny(rawGradient)
				if !ok {
					return fmt.Errorf("option \"series[%d].gradient\" must be boolean", i)
				}
				gradient = b
			}
			overrides := make(map[string]any)
			for k, v := range m {
				if k == "values" || k == "gradient" {
					continue
				}
				overrides[k] = v
			}
			if _, err := rtuiStyleFromMap(overrides, rtuiStyle{}, theme); err != nil {
				return fmt.Errorf("option \"series[%d]\": %w", i, err)
			}
			chartSeries = append(chartSeries, rtuiChartSeries{values: values, gradient: gradient, styleOverrides: overrides})
		}
		w.series = nil
		w.chartSeries = chartSeries
	case "chart":
		s, err := needString()
		if err != nil {
			return err
		}
		switch s {
		case "bar", "sparkline", "line", "braille", "blocks":
		default:
			return fmt.Errorf("unknown chart type %q", s)
		}
		w.chartMode = s
	case "resample":
		s, err := needString()
		if err != nil {
			return err
		}
		switch s {
		case "peak":
			w.chartResample = "peak"
		case "window", "latest":
			w.chartResample = "window"
		default:
			return fmt.Errorf("unknown chart resample mode %q", s)
		}
	case "placeholder", "detail":
		s, err := needString()
		if err != nil {
			return err
		}
		if key == "placeholder" {
			w.placeholder = s
		} else {
			w.detail = s
		}
	case "max_length":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < 0 {
			return errors.New("option \"max_length\" cannot be negative")
		}
		w.maxLength = n
	case "cursor":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < 0 {
			return errors.New("option \"cursor\" cannot be negative")
		}
		runes := []rune(w.text)
		if n > len(runes) {
			n = len(runes)
		}
		w.inputCursor = n
		w.inputSelect = -1
	case "scroll", "scroll_x":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < 0 {
			return fmt.Errorf("option %q cannot be negative", key)
		}
		if key == "scroll_x" {
			w.scrollX = n
		} else {
			w.scroll = n
		}
	case "open":
		b, err := needBool()
		if err != nil {
			return err
		}
		w.open = b
	case "follow":
		b, err := needBool()
		if err != nil {
			return err
		}
		w.follow = b
		w.followSet = true
	case "headers":
		arr, err := rtuiParseAnyArray(value, "headers")
		if err != nil {
			return err
		}
		w.headers = arr
	case "sortable":
		b, err := needBool()
		if err != nil {
			return err
		}
		w.sortable = b
	case "sort_column":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < -1 {
			return errors.New("option \"sort_column\" must be >= -1")
		}
		w.sortColumn = n
	case "sort_desc":
		b, err := needBool()
		if err != nil {
			return err
		}
		w.sortDesc = b
	case "tree":
		b, err := needBool()
		if err != nil {
			return err
		}
		w.tree = b
		if b && w.treeColumn < 0 {
			w.treeColumn = 0
		}
	case "tree_column":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < -1 {
			return errors.New("option \"tree_column\" must be >= -1")
		}
		w.treeColumn = n
	case "graph_background":
		b, err := needBool()
		if err != nil {
			return err
		}
		w.graphBackground = b
	case "rows":
		arr, err := rtuiParseAnyArray(value, "rows")
		if err != nil {
			return err
		}
		rows := make([]any, 0, len(arr))
		for i, raw := range arr {
			row, err := rtuiNormalizeTableRow(raw, fmt.Sprintf("rows[%d]", i))
			if err != nil {
				return err
			}
			rows = append(rows, row)
		}
		w.rows = rows
		limit := len(rows)
		if w.tree {
			limit = len(rtuiTableFlattenRows(rows, true, true))
		}
		if limit == 0 {
			w.selected = 0
		} else if w.selected >= limit {
			w.selected = limit - 1
		}
	case "child_order":
		arr, err := rtuiParseAnyArray(value, "child_order")
		if err != nil {
			return err
		}
		if len(arr) != len(w.children) {
			return fmt.Errorf("option \"child_order\" needs %d child handles", len(w.children))
		}
		byID := make(map[int]*rtuiWidget, len(w.children))
		for _, child := range w.children {
			byID[child.id] = child
		}
		ordered := make([]*rtuiWidget, len(arr))
		used := make(map[int]bool, len(arr))
		for i, raw := range arr {
			id, ok := rtuiIntFromAny(raw)
			if !ok {
				return fmt.Errorf("option \"child_order[%d]\" must be an integer handle", i)
			}
			child := byID[id]
			if child == nil || used[id] {
				return fmt.Errorf("option \"child_order[%d]\" must list each child handle once", i)
			}
			used[id] = true
			ordered[i] = child
		}
		w.children = ordered
	case "ratios":
		arr, err := rtuiParseAnyArray(value, "ratios")
		if err != nil {
			return err
		}
		ratios := make([]float64, len(arr))
		for i, raw := range arr {
			f, ok := rtuiFloatFromAny(raw)
			if !ok || f <= 0 {
				return fmt.Errorf("option \"ratios[%d]\" must be a positive number", i)
			}
			ratios[i] = f
		}
		w.splitRatios = ratios
	case "column_widths":
		arr, err := rtuiParseAnyArray(value, "column_widths")
		if err != nil {
			return err
		}
		widths := make([]int, len(arr))
		for i, raw := range arr {
			n, ok := rtuiIntFromAny(raw)
			if !ok || n < 0 {
				return fmt.Errorf("option \"column_widths[%d]\" must be a non-negative integer", i)
			}
			widths[i] = n
		}
		w.columnWidths = widths
	case "ratio":
		f, ok := rtuiFloatFromAny(value)
		if !ok {
			return errors.New("option \"ratio\" must be numeric")
		}
		if f < 0 || f > 1 {
			return errors.New("option \"ratio\" must be between 0 and 1")
		}
		w.ratio = f
	case "checked":
		b, err := needBool()
		if err != nil {
			return err
		}
		w.checked = b
	case "items":
		var items []any
		switch v := value.(type) {
		case []any:
			items = append(items, v...)
		case []string:
			for _, item := range v {
				items = append(items, item)
			}
		default:
			return errors.New("option \"items\" must be an array")
		}
		w.items = items
		if len(items) == 0 {
			w.selected = 0
		} else if w.selected >= len(items) {
			w.selected = len(items) - 1
		}
	case "selected":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < 0 {
			return errors.New("option \"selected\" cannot be negative")
		}
		if w.kind == "table" && len(w.rows) > 0 {
			limit := len(w.rows)
			if w.tree {
				limit = len(rtuiTableFlattenRows(w.rows, true, true))
			}
			if n >= limit {
				return fmt.Errorf("option \"selected\" out of range for %d rows", limit)
			}
		}
		if w.kind != "table" && w.kind != "tree" && len(w.items) > 0 && n >= len(w.items) {
			return fmt.Errorf("option \"selected\" out of range for %d items", len(w.items))
		}
		w.selected = n
	case "value", "min", "max", "step":
		f, ok := rtuiFloatFromAny(value)
		if !ok {
			return fmt.Errorf("option %q must be numeric", key)
		}
		if key == "step" && f <= 0 {
			return errors.New("option \"step\" must be greater than 0")
		}
		switch key {
		case "value":
			w.value = f
		case "min":
			w.min = f
			w.minSet = true
		case "max":
			w.max = f
			w.maxSet = true
		case "step":
			w.step = f
		}
	case "interval_ms":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < 0 {
			return errors.New("option \"interval_ms\" cannot be negative")
		}
		w.intervalMs = n
	case "accessible_role", "accessible_label", "accessible_description", "dir":
		s, err := needString()
		if err != nil {
			return err
		}
		switch key {
		case "accessible_role":
			w.accessibleRole = s
		case "accessible_label":
			w.accessibleLabel = s
		case "accessible_description":
			w.accessibleDesc = s
		case "dir":
			if s != "ltr" && s != "rtl" && s != "auto" {
				return errors.New("option \"dir\" must be ltr, rtl, or auto")
			}
			w.textDirection = s
		}
	case "orientation":
		s, err := needString()
		if err != nil {
			return err
		}
		if s != "horizontal" && s != "vertical" {
			return fmt.Errorf("unknown orientation %q", s)
		}
		w.orientation = s
	case "direction":
		s, err := needString()
		if err != nil {
			return err
		}
		switch s {
		case "ltr", "rtl", "btt", "ttb":
			w.direction = s
		case "up":
			w.direction = "btt"
		case "down":
			w.direction = "ttb"
		default:
			return fmt.Errorf("unknown direction %q", s)
		}
	case "gradient":
		b, err := needBool()
		if err != nil {
			return err
		}
		w.gradient = b
	case "gradient_roles":
		arr, err := rtuiParseAnyArray(value, "gradient_roles")
		if err != nil {
			return err
		}
		roles := make([]string, 0, len(arr))
		for _, raw := range arr {
			s, ok := raw.(string)
			if !ok || s == "" || !theme.hasStyleRole(s) {
				return fmt.Errorf("option \"gradient_roles\" contains unknown theme style role %v", raw)
			}
			roles = append(roles, s)
		}
		w.gradientRoles = roles
	case "format":
		s, err := needString()
		if err != nil {
			return err
		}
		switch s {
		case "percent", "count", "both", "none":
		default:
			if err := rtuiValidateFormat(s); err != nil {
				return fmt.Errorf("invalid progress format: %w", err)
			}
		}
		w.format = s
	case "style_role", "border_role", "title_role", "fill_role", "empty_role", "label_role", "tree_role":
		s, err := needString()
		if err != nil {
			return err
		}
		if s == "" || !theme.hasStyleRole(s) {
			return fmt.Errorf("unknown theme style role %q", s)
		}
		switch key {
		case "style_role":
			w.styleRole = s
		case "border_role":
			w.borderRole = s
		case "title_role":
			w.titleRole = s
		case "fill_role":
			w.fillRole = s
		case "empty_role":
			w.emptyRole = s
		case "label_role":
			w.labelRole = s
		case "tree_role":
			w.treeRole = s
		}
	case "fg", "bg":
		c, err := rtuiColorFromAny(value)
		if err != nil {
			return fmt.Errorf("option %q: %w", key, err)
		}
		if key == "fg" {
			w.fg = c
			w.fgSet = true
		} else {
			w.bg = c
			w.bgSet = true
		}
	case "bold", "dim", "italic", "underline", "blink", "reverse", "hidden_attr", "crossed":
		b, err := needBool()
		if err != nil {
			return err
		}
		var bit uint16
		switch key {
		case "bold":
			bit = rtuiAttrBold
		case "dim":
			bit = rtuiAttrDim
		case "italic":
			bit = rtuiAttrItalic
		case "underline":
			bit = rtuiAttrUnderline
		case "blink":
			bit = rtuiAttrBlink
		case "reverse":
			bit = rtuiAttrReverse
		case "hidden_attr":
			bit = rtuiAttrHidden
		case "crossed":
			bit = rtuiAttrCrossed
		}
		w.attrMask |= bit
		if b {
			w.attr |= bit
		} else {
			w.attr &^= bit
		}
	default:
		return fmt.Errorf("unknown widget option %q", key)
	}
	return nil
}

func (w *rtuiWidget) applyOptions(opts map[string]any, theme *rtuiTheme) error {
	if opts == nil {
		return nil
	}
	copyW := *w
	// Apply tree-shape options first so rows and selected validation see the
	// final tree mode regardless of Go map iteration order.
	for _, key := range []string{"tree", "tree_column"} {
		if v, ok := opts[key]; ok {
			if err := rtuiApplyWidgetOption(&copyW, key, v, theme); err != nil {
				return err
			}
		}
	}
	for k, v := range opts {
		if k == "tree" || k == "tree_column" {
			continue
		}
		if err := rtuiApplyWidgetOption(&copyW, k, v, theme); err != nil {
			return err
		}
	}
	for _, key := range []string{"header", "headers", "rows", "sortable", "tree", "tree_column", "column_widths"} {
		if _, ok := opts[key]; ok {
			copyW.cachedColumnWidths = nil
			break
		}
	}
	*w = copyW
	return nil
}

func (t *rtuiTheme) widgetStyle(w *rtuiWidget, role string) rtuiStyle {
	base := t.styles["base"]
	st := base
	if role != "" && role != "base" {
		if value, ok := t.styles[role]; ok {
			if value.fg != 0 {
				st.fg = value.fg
			}
			if value.bg != 0 {
				st.bg = value.bg
			}
			st.attr = value.attr
		}
	}
	if w != nil {
		if w.fgSet {
			st.fg = w.fg
		}
		if w.bgSet {
			st.bg = w.bg
		}
		st.attr = (st.attr &^ w.attrMask) | (w.attr & w.attrMask)
	}
	return rtuiQuantizeStyle(st, t.colorMode)
}

func (t *rtuiTheme) widgetBorder(w *rtuiWidget) (rtuiBorderChars, bool) {
	if w == nil || w.kind == "label" || w.kind == "progress" || w.kind == "spacer" {
		return rtuiBorderChars{}, false
	}
	name := w.border
	if name == "" || name == "none" {
		return rtuiBorderChars{}, false
	}
	if name == "default" {
		if roleName, ok := t.borderRoles[w.kind]; ok {
			name = roleName
		} else if roleName, ok := t.borderRoles["default"]; ok {
			name = roleName
		} else {
			name = "single"
		}
	}
	b, ok := t.borderStyles[name]
	if !ok {
		return rtuiBorderChars{}, false
	}
	return b, true
}

func (w *rtuiWidget) contentRect(theme *rtuiTheme) rtuiRect {
	r := w.rect
	r.x += w.padding.left
	r.y += w.padding.top
	r.w -= w.padding.left + w.padding.right
	r.h -= w.padding.top + w.padding.bottom
	if _, hasBorder := theme.widgetBorder(w); hasBorder {
		if r.w >= 2 && r.h >= 2 {
			r.x++
			r.y++
			r.w -= 2
			r.h -= 2
		} else {
			r.w = 0
			r.h = 0
		}
	}
	if r.w < 0 {
		r.w = 0
	}
	if r.h < 0 {
		r.h = 0
	}
	return r
}

func rtuiPreferredWidth(w *rtuiWidget) int {
	switch w.kind {
	case "label":
		lines := rtuiSplitLines(w.text)
		max := 0
		for _, line := range lines {
			if line.width > max {
				max = line.width
			}
		}
		if max < w.minWidth {
			max = w.minWidth
		}
		return max
	case "progress":
		if w.orientation == "vertical" {
			return 1
		}
		return 20
	case "button":
		width := rtuiLineDisplayWidth(w.text) + 2
		if width < 2 {
			width = 2
		}
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "checkbox":
		width := rtuiLineDisplayWidth("[ ]") + 1 + rtuiLineDisplayWidth(w.text)
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "radio_group":
		max := 0
		for _, item := range w.items {
			if width := rtuiLineDisplayWidth(fmt.Sprint(item)); width > max {
				max = width
			}
		}
		width := max + 4
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "select_list":
		max := 0
		for _, item := range w.items {
			if width := rtuiLineDisplayWidth(fmt.Sprint(item)); width > max {
				max = width
			}
		}
		width := max + 2
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "input", "text_area":
		width := 20
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "status_bar":
		width := rtuiLineDisplayWidth(w.text) + rtuiLineDisplayWidth(w.detail)
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "menu", "dropdown":
		max := 0
		for _, item := range w.items {
			if width := rtuiLineDisplayWidth(fmt.Sprint(item)); width > max {
				max = width
			}
		}
		width := max + 2
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "table":
		width := rtuiTablePreferredWidth(w)
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "log_view":
		max := 0
		for _, item := range w.items {
			if width := rtuiLineDisplayWidth(fmt.Sprint(item)); width > max {
				max = width
			}
		}
		if max < w.minWidth {
			max = w.minWidth
		}
		return max
	case "tabs":
		max := 0
		for _, item := range w.items {
			if width := rtuiLineDisplayWidth(fmt.Sprint(item)) + 3; width > max {
				max = width
			}
		}
		if max < w.minWidth {
			max = w.minWidth
		}
		return max
	case "tree":
		max := 0
		for _, node := range rtuiTreeVisibleNodes(w.items) {
			width := node.depth*2 + rtuiLineDisplayWidth(node.text) + 2
			if width > max {
				max = width
			}
		}
		if max < w.minWidth {
			max = w.minWidth
		}
		return max
	case "file_selector", "fuzzy_selector", "command_palette":
		max := 0
		for _, item := range w.items {
			if width := rtuiLineDisplayWidth(fmt.Sprint(item)); width > max {
				max = width
			}
		}
		width := max + 4
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "chart":
		width := 20
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "markdown":
		width := 40
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "slider":
		width := 20
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "spinner":
		width := 1
		for _, item := range w.items {
			if lw := rtuiLineDisplayWidth(fmt.Sprint(item)); lw > width {
				width = lw
			}
		}
		if width < w.minWidth {
			width = w.minWidth
		}
		return width
	case "scroll_view", "split_pane", "modal", "grid", "dock", "panel_area":
		if w.minWidth > 0 {
			return w.minWidth
		}
		return 0
	}
	return 0
}

func rtuiPreferredHeight(w *rtuiWidget) int {
	switch w.kind {
	case "label":
		var lines int
		if w.wrap && w.width > 0 {
			lines = len(rtuiWrapLabelLines(w.text, w.width))
		} else {
			lines = len(rtuiSplitLines(w.text))
		}
		if lines < 1 {
			lines = 1
		}
		if lines < w.minHeight {
			lines = w.minHeight
		}
		return lines
	case "progress":
		if w.orientation == "vertical" {
			return 5
		}
		return 1
	case "button", "checkbox":
		height := 1
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "radio_group", "select_list":
		height := len(w.items)
		if height < 1 {
			height = 1
		}
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "input", "status_bar", "tabs":
		height := 1
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "text_area":
		height := 5
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "menu", "dropdown":
		height := len(w.items)
		if height < 1 {
			height = 1
		}
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "table":
		height := len(w.rows)
		if len(w.headers) > 0 {
			height++
		}
		if height < 1 {
			height = 1
		}
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "log_view", "tree":
		height := len(w.items)
		if height < 1 {
			height = 1
		}
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "file_selector":
		height := len(w.items)
		if height < 1 {
			height = 1
		}
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "fuzzy_selector", "command_palette":
		height := len(w.items) + 1
		if height < 2 {
			height = 2
		}
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "chart":
		height := 5
		if w.chartMode == "sparkline" {
			height = 1
		}
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "markdown":
		height := len(rtuiMarkdownLines(w.text, 40))
		if height < 1 {
			height = 1
		}
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "slider", "spinner":
		height := 1
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "scroll_view", "split_pane", "modal", "grid", "dock", "panel_area":
		if w.minHeight > 0 {
			return w.minHeight
		}
		return 0
	}
	return 0
}

func rtuiIntersectRect(a, b rtuiRect) rtuiRect {
	x1 := a.x
	if b.x > x1 {
		x1 = b.x
	}
	y1 := a.y
	if b.y > y1 {
		y1 = b.y
	}
	x2 := a.x + a.w
	if b.x+b.w < x2 {
		x2 = b.x + b.w
	}
	y2 := a.y + a.h
	if b.y+b.h < y2 {
		y2 = b.y + b.h
	}
	w := x2 - x1
	h := y2 - y1
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return rtuiRect{x: x1, y: y1, w: w, h: h}
}

func rtuiClampMainSize(child *rtuiWidget, main int, horizontal bool) int {
	if horizontal {
		if main < child.minWidth {
			main = child.minWidth
		}
		if child.maxWidth > 0 && main > child.maxWidth {
			main = child.maxWidth
		}
	} else {
		if main < child.minHeight {
			main = child.minHeight
		}
		if child.maxHeight > 0 && main > child.maxHeight {
			main = child.maxHeight
		}
	}
	if main < 0 {
		main = 0
	}
	return main
}

func rtuiLayoutWidget(w *rtuiWidget, theme *rtuiTheme) {
	visible := make([]*rtuiWidget, 0, len(w.children))
	for _, child := range w.children {
		if child.hidden {
			child.rect = rtuiRect{}
			continue
		}
		visible = append(visible, child)
	}
	if len(visible) == 0 {
		return
	}
	content := w.contentRect(theme)
	if content.w <= 0 || content.h <= 0 {
		for _, child := range visible {
			child.rect = rtuiRect{x: content.x, y: content.y}
			rtuiLayoutWidget(child, theme)
		}
		return
	}
	if rtuiLayoutAdvancedWidget(w, content, theme, visible) {
		return
	}
	switch w.layout {
	case "horizontal":
		gaps := w.spacing * (len(visible) - 1)
		if gaps < 0 {
			gaps = 0
		}
		mainSizes := make([]int, len(visible))
		fixed := 0
		expandCount := 0
		hasFlexWeight := false
		totalWeight := 0.0
		for i, child := range visible {
			weight := 0.0
			if child.flex > 0 {
				weight = child.flex
				hasFlexWeight = true
			} else if child.expand {
				weight = 1
				expandCount++
			}
			if weight > 0 {
				totalWeight += weight
				continue
			}
			main := child.width
			if main <= 0 && child.widthPct > 0 {
				main = int(float64(content.w)*child.widthPct/100.0 + 0.5)
			}
			if main <= 0 {
				main = rtuiPreferredWidth(child)
			}
			main = rtuiClampMainSize(child, main, true)
			if main > content.w {
				main = content.w
			}
			if main < 0 {
				main = 0
			}
			mainSizes[i] = main
			fixed += main
		}
		remaining := content.w - gaps - fixed
		if remaining < 0 {
			remaining = 0
		}
		if totalWeight > 0 {
			if hasFlexWeight {
				cum := 0.0
				prev := 0
				for i, child := range visible {
					weight := child.flex
					if weight <= 0 {
						if child.expand {
							weight = 1
						} else {
							continue
						}
					}
					cum += weight
					target := int(math.Floor(float64(remaining)*cum/totalWeight + 0.5))
					main := target - prev
					prev = target
					main = rtuiClampMainSize(child, main, true)
					if main > content.w {
						main = content.w
					}
					if main < 0 {
						main = 0
					}
					mainSizes[i] = main
				}
			} else {
				share := remaining / expandCount
				extra := remaining % expandCount
				for i, child := range visible {
					if !child.expand {
						continue
					}
					main := share
					if extra > 0 {
						main++
						extra--
					}
					main = rtuiClampMainSize(child, main, true)
					if main > content.w {
						main = content.w
					}
					mainSizes[i] = main
				}
			}
		}
		cx := content.x
		for i, child := range visible {
			main := mainSizes[i]
			cross := child.height
			autoCross := cross <= 0
			if autoCross && child.heightPct > 0 {
				cross = int(float64(content.h)*child.heightPct/100.0 + 0.5)
				autoCross = false
			}
			if autoCross {
				cross = content.h
			}
			if cross < child.minHeight && child.minHeight <= content.h {
				cross = child.minHeight
			}
			if child.maxHeight > 0 && cross > child.maxHeight {
				cross = child.maxHeight
			}
			if cross > content.h {
				cross = content.h
			}
			if cross < 0 {
				cross = 0
			}
			cy := content.y
			if !autoCross && cross < content.h {
				switch child.valign {
				case "middle":
					cy += (content.h - cross) / 2
				case "bottom":
					cy += content.h - cross
				}
			}
			child.rect = rtuiRect{x: cx, y: cy, w: main, h: cross}
			rtuiLayoutWidget(child, theme)
			cx += main + w.spacing
		}
	default: // vertical and absolute handled separately
		if w.layout == "absolute" {
			for _, child := range visible {
				offX := child.x - 1
				offY := child.y - 1
				if offX < 0 {
					offX = 0
				}
				if offY < 0 {
					offY = 0
				}
				x := content.x + offX
				y := content.y + offY
				cw := child.width
				if cw <= 0 && child.widthPct > 0 {
					cw = int(float64(content.w)*child.widthPct/100.0 + 0.5)
				}
				if cw <= 0 {
					cw = content.w - offX
				}
				if cw < child.minWidth {
					cw = child.minWidth
				}
				if child.maxWidth > 0 && cw > child.maxWidth {
					cw = child.maxWidth
				}
				if cw < 0 {
					cw = 0
				}
				ch := child.height
				if ch <= 0 && child.heightPct > 0 {
					ch = int(float64(content.h)*child.heightPct/100.0 + 0.5)
				}
				if ch <= 0 {
					ch = content.h - offY
				}
				if ch < child.minHeight {
					ch = child.minHeight
				}
				if child.maxHeight > 0 && ch > child.maxHeight {
					ch = child.maxHeight
				}
				if ch < 0 {
					ch = 0
				}
				child.rect = rtuiRect{x: x, y: y, w: cw, h: ch}
				rtuiLayoutWidget(child, theme)
			}
			return
		}
		gaps := w.spacing * (len(visible) - 1)
		if gaps < 0 {
			gaps = 0
		}
		mainSizes := make([]int, len(visible))
		fixed := 0
		expandCount := 0
		hasFlexWeight := false
		totalWeight := 0.0
		for i, child := range visible {
			weight := 0.0
			if child.flex > 0 {
				weight = child.flex
				hasFlexWeight = true
			} else if child.expand {
				weight = 1
				expandCount++
			}
			if weight > 0 {
				totalWeight += weight
				continue
			}
			main := child.height
			if main <= 0 && child.heightPct > 0 {
				main = int(float64(content.h)*child.heightPct/100.0 + 0.5)
			}
			if main <= 0 {
				main = rtuiPreferredHeight(child)
			}
			main = rtuiClampMainSize(child, main, false)
			if main > content.h {
				main = content.h
			}
			if main < 0 {
				main = 0
			}
			mainSizes[i] = main
			fixed += main
		}
		remaining := content.h - gaps - fixed
		if remaining < 0 {
			remaining = 0
		}
		if totalWeight > 0 {
			if hasFlexWeight {
				cum := 0.0
				prev := 0
				for i, child := range visible {
					weight := child.flex
					if weight <= 0 {
						if child.expand {
							weight = 1
						} else {
							continue
						}
					}
					cum += weight
					target := int(math.Floor(float64(remaining)*cum/totalWeight + 0.5))
					main := target - prev
					prev = target
					main = rtuiClampMainSize(child, main, false)
					if main > content.h {
						main = content.h
					}
					if main < 0 {
						main = 0
					}
					mainSizes[i] = main
				}
			} else {
				share := remaining / expandCount
				extra := remaining % expandCount
				for i, child := range visible {
					if !child.expand {
						continue
					}
					main := share
					if extra > 0 {
						main++
						extra--
					}
					main = rtuiClampMainSize(child, main, false)
					if main > content.h {
						main = content.h
					}
					mainSizes[i] = main
				}
			}
		}
		cy := content.y
		for i, child := range visible {
			main := mainSizes[i]
			cross := child.width
			autoCross := cross <= 0
			if autoCross && child.widthPct > 0 {
				cross = int(float64(content.w)*child.widthPct/100.0 + 0.5)
				autoCross = false
			}
			if autoCross {
				cross = content.w
			}
			if cross < child.minWidth && child.minWidth <= content.w {
				cross = child.minWidth
			}
			if child.maxWidth > 0 && cross > child.maxWidth {
				cross = child.maxWidth
			}
			if cross > content.w {
				cross = content.w
			}
			if cross < 0 {
				cross = 0
			}
			cx := content.x
			if !autoCross && cross < content.w {
				switch child.align {
				case "center":
					cx += (content.w - cross) / 2
				case "right":
					cx += content.w - cross
				}
			}
			child.rect = rtuiRect{x: cx, y: cy, w: cross, h: main}
			rtuiLayoutWidget(child, theme)
			cy += main + w.spacing
		}
	}
}

func (r *rtuiRenderer) widgetMoveRole(w *rtuiWidget) string {
	if r == nil || w == nil || r.moveChildID == 0 {
		return ""
	}
	for p := w; p != nil; p = p.parent {
		if p.id == r.moveChildID {
			return "dragging"
		}
	}
	return ""
}

func (r *rtuiRenderer) drawMoveDropFill(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	if r == nil || w == nil || r.desired == nil || r.moveTargetChildID == 0 || w.id != r.moveTargetChildID || r.moveDropEdge == rtuiDropEdgeNone {
		return
	}
	fill := w.rect
	if fill.w <= 0 || fill.h <= 0 {
		return
	}
	switch r.moveDropEdge {
	case rtuiDropEdgeLeft:
		fill.w = (fill.w + 1) / 2
	case rtuiDropEdgeRight:
		half := fill.w / 2
		if half < 1 {
			half = 1
		}
		fill.x += fill.w - half
		fill.w = half
	case rtuiDropEdgeTop:
		fill.h = (fill.h + 1) / 2
	case rtuiDropEdgeBottom:
		half := fill.h / 2
		if half < 1 {
			half = 1
		}
		fill.y += fill.h - half
		fill.h = half
	}
	fill = rtuiIntersectRect(fill, clip)
	if fill.w <= 0 || fill.h <= 0 {
		return
	}
	style := theme.widgetStyle(w, "drop_target")
	if style.bg == 0 {
		style.attr |= rtuiAttrReverse
	}
	for y := fill.y; y < fill.y+fill.h; y++ {
		for x := fill.x; x < fill.x+fill.w; x++ {
			if !r.desired.inBounds(x, y) {
				continue
			}
			cell := &r.desired.cells[y*r.desired.width+x]
			cell.fg = style.fg
			cell.bg = style.bg
			cell.attr = style.attr
		}
	}
}

func (r *rtuiRenderer) drawWidgetBorder(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	rect := rtuiIntersectRect(w.rect, clip)
	if rect.w <= 0 || rect.h <= 0 {
		return
	}
	chars, ok := theme.widgetBorder(w)
	if !ok {
		return
	}
	style := theme.widgetStyle(w, w.borderRole)
	moveRole := r.widgetMoveRole(w)
	if moveRole != "" {
		chars = theme.borderStyle(moveRole)
		style = theme.widgetStyle(w, moveRole)
	}
	x, y, width, height := w.rect.x, w.rect.y, w.rect.w, w.rect.h
	if width <= 0 || height <= 0 {
		return
	}
	if height >= 1 {
		if width == 1 {
			r.putStyledTextClip(y, x, chars.LM, style, rect.x, rect.y, rect.w, rect.h)
		} else {
			top := chars.TL + strings.Repeat(chars.TM, width-2) + chars.TR
			r.putStyledTextClip(y, x, top, style, rect.x, rect.y, rect.w, 1)
			if height > 1 {
				bottom := chars.BL + strings.Repeat(chars.BM, width-2) + chars.BR
				r.putStyledTextClip(y+height-1, x, bottom, style, rect.x, rect.y+height-1, rect.w, 1)
			}
		}
	}
	if height > 2 && width >= 2 {
		for row := y + 1; row < y+height-1; row++ {
			r.putStyledTextClip(row, x, chars.LM, style, rect.x, row, 1, 1)
			r.putStyledTextClip(row, x+width-1, chars.RM, style, rect.x+width-1, row, 1, 1)
		}
	}
	if (w.kind == "panel" || w.kind == "modal") && w.title != "" && width >= 4 {
		title := " " + w.title + " "
		titleStyle := theme.widgetStyle(w, w.titleRole)
		if moveRole != "" {
			titleStyle = style
		}
		r.putStyledTextClip(y, x+2, title, titleStyle, x+1, y, width-2, 1)
	}
}

func (r *rtuiRenderer) drawLabelWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 || w.text == "" {
		return
	}
	style := theme.widgetStyle(w, w.styleRole)
	lines := rtuiSplitLines(w.text)
	if w.wrap {
		lines = rtuiWrapLabelLines(w.text, content.w)
	}
	if len(lines) == 0 {
		return
	}
	truncatedHeight := false
	totalH := len(lines)
	if totalH > content.h {
		truncatedHeight = true
		totalH = content.h
	}
	startY := content.y
	switch w.valign {
	case "middle":
		if content.h > len(lines) {
			startY += (content.h - len(lines)) / 2
		}
	case "bottom":
		if content.h > len(lines) {
			startY += content.h - len(lines)
		}
	}
	for i := 0; i < totalH; i++ {
		line := lines[i]
		lineText := line.text
		lineWidth := line.width
		if w.ellipsis && (lineWidth > content.w || (truncatedHeight && i == totalH-1)) {
			lineText = rtuiEllipsisText(lineText, content.w)
			lineWidth = rtuiLineDisplayWidth(lineText)
		}
		x := content.x
		if lineWidth < content.w {
			switch w.align {
			case "center":
				x += (content.w - lineWidth) / 2
			case "right":
				x += content.w - lineWidth
			}
		}
		r.putStyledTextClip(startY+i, x, lineText, style, content.x, content.y, content.w, content.h)
	}
}

func rtuiProgressRatio(w *rtuiWidget) float64 {
	if w.max <= w.min {
		if w.value > w.min {
			return 1
		}
		return 0
	}
	ratio := (w.value - w.min) / (w.max - w.min)
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return ratio
}

func (w *rtuiWidget) progressFormatTemplate(theme *rtuiTheme) string {
	switch w.format {
	case "percent":
		return theme.format("progress_percent")
	case "count":
		return theme.format("progress_count")
	case "both":
		return theme.format("progress_both")
	case "none":
		return theme.format("progress_none")
	default:
		return w.format
	}
}

func rtuiLineDisplayWidth(s string) int {
	lines := rtuiSplitLines(s)
	max := 0
	for _, line := range lines {
		if line.width > max {
			max = line.width
		}
	}
	return max
}

func rtuiMaskedText(text string) string {
	var b strings.Builder
	for _, r := range text {
		if r == '\n' {
			b.WriteRune(r)
		} else {
			b.WriteRune('•')
		}
	}
	return b.String()
}

func rtuiEllipsisText(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if rtuiLineDisplayWidth(text) <= width {
		return text
	}
	if width == 1 {
		return "…"
	}
	limit := width - 1
	clusters := rtuiLineClusters(text)
	var b strings.Builder
	used := 0
	for _, c := range clusters {
		if used+c.width > limit {
			break
		}
		b.WriteString(c.text)
		used += c.width
	}
	b.WriteString("…")
	return b.String()
}

func rtuiWrapLabelLines(text string, width int) []rtuiTextLine {
	if width <= 0 {
		return rtuiSplitLines(text)
	}
	out := make([]rtuiTextLine, 0)
	for _, raw := range strings.Split(text, "\n") {
		if rtuiLineDisplayWidth(raw) <= width {
			out = append(out, rtuiTextLine{text: raw, width: rtuiLineDisplayWidth(raw)})
			continue
		}
		words := rtuiMarkdownWords([]mdSpan{{Text: raw}}, "", 0)
		wrapped := rtuiMarkdownWrapWords(words, "", "", "", width)
		for _, line := range wrapped {
			var b strings.Builder
			for _, sp := range line.Spans {
				b.WriteString(sp.Text)
			}
			out = append(out, rtuiTextLine{text: b.String(), width: line.Width})
		}
	}
	return out
}

func (r *rtuiRenderer) drawProgressWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	ratio := rtuiProgressRatio(w)
	fillStyle := theme.widgetStyle(w, w.fillRole)
	emptyStyle := theme.widgetStyle(w, w.emptyRole)
	labelStyle := theme.widgetStyle(w, w.labelRole)
	format := w.progressFormatTemplate(theme)
	if w.orientation == "vertical" {
		glyphs := theme.progressV
		cellCount := content.h
		label := rtuiExpandFormat(format, ratio, w.value, w.min, w.max, cellCount)
		// Vertical bar uses its first column; label uses the remaining width.
		barCol := content.x
		direction := w.direction
		if direction != "ttb" {
			direction = "btt"
		}
		filled := int(ratio * float64(cellCount))
		if filled > cellCount {
			filled = cellCount
		}
		frac := ratio*float64(cellCount) - float64(filled)
		row := content.y + content.h - 1
		for i := 0; i < cellCount; i++ {
			drawRow := row - i
			if direction == "ttb" {
				drawRow = content.y + i
			}
			glyph := glyphs.Empty
			style := emptyStyle
			if i < filled {
				glyph = glyphs.Filled
				style = fillStyle
				if glyphs.Head != "" && i == filled-1 {
					glyph = glyphs.Head
				}
			} else if i == filled && frac > 0 && glyphs.Partial != "" {
				glyph = glyphs.Partial
				style = fillStyle
			}
			if drawRow >= content.y && drawRow < content.y+content.h {
				r.putStyledTextClip(drawRow, barCol, glyph, style, content.x, content.y, 1, content.h)
			}
		}
		if label != "" && content.w > 1 {
			labelY := content.y + (content.h-1)/2
			r.putStyledTextClip(labelY, content.x+1, label, labelStyle, content.x+1, content.y, content.w-1, content.h)
		}
		return
	}

	glyphs := theme.progressH
	rowY := content.y
	switch w.valign {
	case "middle":
		rowY += (content.h - 1) / 2
	case "bottom":
		rowY += content.h - 1
	}
	label := rtuiExpandFormat(format, ratio, w.value, w.min, w.max, content.w)
	labelWidth := rtuiLineDisplayWidth(label)
	barWidth := content.w
	if labelWidth > 0 {
		if content.w > labelWidth {
			barWidth = content.w - labelWidth
		} else {
			barWidth = 0
		}
	}
	label = rtuiExpandFormat(format, ratio, w.value, w.min, w.max, barWidth)
	labelWidth = rtuiLineDisplayWidth(label)
	if labelWidth > 0 {
		if content.w > labelWidth {
			barWidth = content.w - labelWidth
		} else {
			barWidth = 0
		}
	}
	direction := w.direction
	if direction != "rtl" {
		direction = "ltr"
	}
	if w.gradient {
		stops := make([]uint32, 0, len(w.gradientRoles))
		for _, role := range w.gradientRoles {
			if st, ok := theme.styles[role]; ok {
				if c := rtuiQuantizeColor(st.fg, theme.colorMode); c != 0 {
					stops = append(stops, c)
				}
			}
		}
		if len(stops) == 0 {
			stops = append(stops, fillStyle.fg)
		}
		bg := fillStyle.bg
		if bg == 0 {
			bg = emptyStyle.bg
		}
		meterGlyph := theme.glyphs["meter"]
		if meterGlyph == "" {
			meterGlyph = "■"
		}
		emptyGlyph := meterGlyph
		if theme.colorMode == "mono" {
			emptyGlyph = "·"
		}
		colorAt := func(pos int) uint32 {
			t := 0.0
			if barWidth > 1 {
				t = float64(pos) / float64(barWidth-1)
			}
			if len(stops) == 1 {
				return rtuiChartGradientColor(stops[0], bg, 0.35+0.65*t, theme.colorMode)
			}
			seg := t * float64(len(stops)-1)
			idx := int(math.Floor(seg))
			if idx < 0 {
				idx = 0
			}
			if idx >= len(stops)-1 {
				idx = len(stops) - 2
			}
			part := seg - float64(idx)
			return rtuiChartGradientColor(stops[idx+1], stops[idx], part, theme.colorMode)
		}
		percent := ratio * 100.0
		for i := 0; i < barWidth; i++ {
			logical := i
			if direction == "rtl" {
				logical = barWidth - 1 - i
			}
			threshold := math.Round(float64(logical+1) * 100.0 / float64(barWidth))
			glyph := emptyGlyph
			style := emptyStyle
			if percent >= threshold {
				glyph = meterGlyph
				style = fillStyle
				style.fg = colorAt(logical)
			}
			r.putStyledTextClip(rowY, content.x+i, glyph, style, content.x, rowY, barWidth, 1)
		}
		if label != "" && barWidth < content.w {
			r.putStyledTextClip(rowY, content.x+barWidth, label, labelStyle, content.x+barWidth, rowY, content.w-barWidth, 1)
		}
		return
	}
	filled := int(ratio * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}
	frac := ratio*float64(barWidth) - float64(filled)
	for i := 0; i < barWidth; i++ {
		logical := i
		if direction == "rtl" {
			logical = barWidth - 1 - i
		}
		glyph := glyphs.Empty
		style := emptyStyle
		if logical < filled {
			glyph = glyphs.Filled
			style = fillStyle
			if glyphs.Head != "" && logical == filled-1 {
				glyph = glyphs.Head
			}
		} else if logical == filled && frac > 0 && glyphs.Partial != "" {
			glyph = glyphs.Partial
			style = fillStyle
		}
		r.putStyledTextClip(rowY, content.x+i, glyph, style, content.x, rowY, barWidth, 1)
	}
	if label != "" && barWidth < content.w {
		r.putStyledTextClip(rowY, content.x+barWidth, label, labelStyle, content.x+barWidth, rowY, content.w-barWidth, 1)
	}
}

type rtuiMarkdownSpan struct {
	Text string
	Role string
	Attr uint16
}

type rtuiMarkdownLine struct {
	Spans []rtuiMarkdownSpan
	Width int
}

type rtuiMarkdownWord struct {
	Text        string
	Role        string
	Attr        uint16
	SpaceBefore bool
}

func rtuiMarkdownSpanStyle(sp mdSpan, defaultRole string, forceAttr uint16) (string, uint16) {
	role := defaultRole
	attr := forceAttr
	if sp.Bold {
		attr |= rtuiAttrBold
	}
	if sp.Italic {
		attr |= rtuiAttrItalic
	}
	if sp.Strike {
		attr |= rtuiAttrCrossed
	}
	if sp.Underline {
		attr |= rtuiAttrUnderline
	}
	if sp.Dim {
		attr |= rtuiAttrDim
	}
	if sp.Code {
		role = "input"
	}
	if sp.Link != "" {
		if sp.Image {
			role = "muted"
			attr |= rtuiAttrItalic
		} else {
			role = "accent"
			attr |= rtuiAttrUnderline
		}
	}
	return role, attr
}

func rtuiMarkdownWords(spans []mdSpan, defaultRole string, forceAttr uint16) []rtuiMarkdownWord {
	words := make([]rtuiMarkdownWord, 0)
	pendingSpace := false
	hasWord := false
	for _, sp := range spans {
		role, attr := rtuiMarkdownSpanStyle(sp, defaultRole, forceAttr)
		text := sp.Text
		start := -1
		flushWord := func(end int) {
			if start < 0 || end <= start {
				start = -1
				return
			}
			words = append(words, rtuiMarkdownWord{Text: text[start:end], Role: role, Attr: attr, SpaceBefore: pendingSpace && hasWord})
			pendingSpace = false
			hasWord = true
			start = -1
		}
		for i, r := range text {
			if unicode.IsSpace(r) {
				flushWord(i)
				if hasWord {
					pendingSpace = true
				}
				continue
			}
			if start < 0 {
				start = i
			}
		}
		flushWord(len(text))
	}
	return words
}

func rtuiMarkdownAppendSpan(line *rtuiMarkdownLine, text, role string, attr uint16) {
	if text == "" {
		return
	}
	if n := len(line.Spans); n > 0 && line.Spans[n-1].Role == role && line.Spans[n-1].Attr == attr {
		line.Spans[n-1].Text += text
	} else {
		line.Spans = append(line.Spans, rtuiMarkdownSpan{Text: text, Role: role, Attr: attr})
	}
	line.Width += rtuiLineDisplayWidth(text)
}

func rtuiMarkdownNewLine(prefix, prefixRole string) rtuiMarkdownLine {
	line := rtuiMarkdownLine{}
	if prefix != "" {
		rtuiMarkdownAppendSpan(&line, prefix, prefixRole, 0)
	}
	return line
}

func rtuiMarkdownWrapWords(words []rtuiMarkdownWord, prefix, contPrefix, prefixRole string, width int) []rtuiMarkdownLine {
	if width < 1 {
		width = 1
	}
	lines := make([]rtuiMarkdownLine, 0)
	line := rtuiMarkdownNewLine(prefix, prefixRole)
	hasWord := false
	flush := func() {
		lines = append(lines, line)
		line = rtuiMarkdownNewLine(contPrefix, prefixRole)
		hasWord = false
	}
	appendWord := func(txt, role string, attr uint16) {
		rtuiMarkdownAppendSpan(&line, txt, role, attr)
		hasWord = true
	}
	for _, w := range words {
		if w.Text == "" {
			continue
		}
		wordW := rtuiLineDisplayWidth(w.Text)
		if hasWord {
			gap := 0
			if w.SpaceBefore {
				gap = 1
			}
			if line.Width+gap+wordW <= width {
				if gap == 1 {
					rtuiMarkdownAppendSpan(&line, " ", "", 0)
				}
				appendWord(w.Text, w.Role, w.Attr)
				continue
			}
			flush()
		}
		if line.Width+wordW <= width {
			appendWord(w.Text, w.Role, w.Attr)
			continue
		}
		// Word is longer than the remaining line: split at grapheme clusters.
		clusters := rtuiLineClusters(w.Text)
		var chunk strings.Builder
		chunkW := 0
		partW := 0
		for _, c := range clusters {
			if chunk.Len() > 0 && line.Width+chunkW+c.width > width {
				appendWord(chunk.String(), w.Role, w.Attr)
				chunk.Reset()
				chunkW = 0
				flush()
			}
			if line.Width+chunkW+c.width > width && chunk.Len() == 0 && line.Width > 0 {
				flush()
			}
			chunk.WriteString(c.text)
			chunkW += c.width
			partW += c.width
		}
		if chunk.Len() > 0 {
			appendWord(chunk.String(), w.Role, w.Attr)
			_ = partW
		}
	}
	if hasWord || len(lines) == 0 {
		lines = append(lines, line)
	}
	return lines
}

func rtuiMarkdownHeadingStyle(level int) (string, uint16) {
	switch level {
	case 1:
		return "panel_title", rtuiAttrBold
	case 2:
		return "accent", rtuiAttrBold
	case 3:
		return "warning", rtuiAttrBold
	default:
		return "muted", rtuiAttrBold
	}
}

func rtuiMarkdownListPrefix(item mdListItem) (string, string) {
	if item.Ordered {
		marker := strings.TrimSpace(item.Marker)
		if marker == "" {
			marker = "1."
		}
		prefix := marker + " "
		return prefix, strings.Repeat(" ", rtuiLineDisplayWidth(prefix))
	}
	return "• ", "  "
}

func rtuiMarkdownCellSpans(cell, defaultRole string, forceAttr uint16) ([]rtuiMarkdownSpan, int) {
	spans := parseMarkdownInline(strings.TrimSpace(cell))
	out := make([]rtuiMarkdownSpan, 0, len(spans))
	width := 0
	for _, sp := range spans {
		role, attr := rtuiMarkdownSpanStyle(sp, defaultRole, forceAttr)
		text := sp.Text
		if sp.Link != "" && sp.Image {
			text = "[" + text + "]"
		}
		if text == "" {
			continue
		}
		out = append(out, rtuiMarkdownSpan{Text: text, Role: role, Attr: attr})
		width += rtuiLineDisplayWidth(text)
	}
	return out, width
}

func rtuiMarkdownTableLines(block mdBlock, width int) []rtuiMarkdownLine {
	cols := len(block.TableHeader)
	for _, row := range block.TableRows {
		if len(row) > cols {
			cols = len(row)
		}
	}
	if cols == 0 {
		return nil
	}
	header := make([][]rtuiMarkdownSpan, cols)
	cellWidths := make([]int, cols)
	for i := 0; i < cols; i++ {
		cell := ""
		if i < len(block.TableHeader) {
			cell = block.TableHeader[i]
		}
		spans, w := rtuiMarkdownCellSpans(cell, "panel_title", rtuiAttrBold)
		header[i] = spans
		cellWidths[i] = w
	}
	rows := make([][][]rtuiMarkdownSpan, len(block.TableRows))
	for r, row := range block.TableRows {
		rows[r] = make([][]rtuiMarkdownSpan, cols)
		for i := 0; i < cols; i++ {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			spans, w := rtuiMarkdownCellSpans(cell, "", 0)
			rows[r][i] = spans
			if w > cellWidths[i] {
				cellWidths[i] = w
			}
		}
	}
	if width > 0 && cols > 0 {
		sepWidth := 3 * (cols - 1)
		avail := width - sepWidth
		if avail < cols {
			avail = cols
		}
		total := 0
		for _, w := range cellWidths {
			total += w
		}
		if total > avail {
			for i := range cellWidths {
				if cellWidths[i] < 3 {
					cellWidths[i] = 3
				}
			}
			total = 0
			for _, w := range cellWidths {
				total += w
			}
			if total > avail {
				for i := range cellWidths {
					cw := cellWidths[i] * avail / total
					if cw < 3 {
						cw = 3
					}
					cellWidths[i] = cw
				}
			}
		}
	}
	lines := make([]rtuiMarkdownLine, 0, len(rows)+2)
	makeLine := func(cells [][]rtuiMarkdownSpan) rtuiMarkdownLine {
		line := rtuiMarkdownLine{}
		for i := 0; i < cols; i++ {
			uses := 0
			if i < len(cells) {
				for _, sp := range cells[i] {
					text := sp.Text
					cw := cellWidths[i]
					if rtuiLineDisplayWidth(text) > cw {
						text = rtuiEllipsisText(text, cw)
					}
					if text != "" {
						rtuiMarkdownAppendSpan(&line, text, sp.Role, sp.Attr)
						uses += rtuiLineDisplayWidth(text)
					}
				}
			}
			if uses < cellWidths[i] {
				rtuiMarkdownAppendSpan(&line, strings.Repeat(" ", cellWidths[i]-uses), "", 0)
			}
			if i < cols-1 {
				rtuiMarkdownAppendSpan(&line, " │ ", "muted", 0)
			}
		}
		return line
	}
	lines = append(lines, makeLine(header))
	sep := rtuiMarkdownLine{}
	for i := 0; i < cols; i++ {
		rtuiMarkdownAppendSpan(&sep, strings.Repeat("─", cellWidths[i]), "muted", 0)
		if i < cols-1 {
			rtuiMarkdownAppendSpan(&sep, "─┼─", "muted", 0)
		}
	}
	lines = append(lines, sep)
	for _, row := range rows {
		lines = append(lines, makeLine(row))
	}
	return lines
}

func rtuiMarkdownLines(markdown string, width int) []rtuiMarkdownLine {
	blocks := parseMarkdownDocument(markdown)
	lines := make([]rtuiMarkdownLine, 0)
	for _, block := range blocks {
		switch block.Kind {
		case mdBlockBlank:
			lines = append(lines, rtuiMarkdownLine{})
		case mdBlockParagraph:
			words := rtuiMarkdownWords(block.Spans, "", 0)
			lines = append(lines, rtuiMarkdownWrapWords(words, "", "", "", width)...)
		case mdBlockHeading:
			role, attr := rtuiMarkdownHeadingStyle(block.Level)
			words := rtuiMarkdownWords(block.Spans, role, attr)
			lines = append(lines, rtuiMarkdownWrapWords(words, "", "", "", width)...)
		case mdBlockCode:
			if len(block.Lines) == 0 {
				lines = append(lines, rtuiMarkdownLine{})
				continue
			}
			for _, codeLine := range block.Lines {
				line := rtuiMarkdownLine{}
				if codeLine != "" {
					rtuiMarkdownAppendSpan(&line, "  "+codeLine, "input", 0)
				}
				lines = append(lines, line)
			}
		case mdBlockRule:
			hrWidth := width
			if hrWidth < 3 {
				hrWidth = 3
			}
			if hrWidth > 120 {
				hrWidth = 120
			}
			line := rtuiMarkdownLine{}
			rtuiMarkdownAppendSpan(&line, strings.Repeat("─", hrWidth), "muted", 0)
			lines = append(lines, line)
		case mdBlockList:
			for _, item := range block.Items {
				prefix, cont := rtuiMarkdownListPrefix(item)
				words := rtuiMarkdownWords(item.Spans, "", 0)
				lines = append(lines, rtuiMarkdownWrapWords(words, prefix, cont, "muted", width)...)
			}
		case mdBlockQuote:
			for _, spans := range block.QuoteLines {
				words := rtuiMarkdownWords(spans, "muted", 0)
				lines = append(lines, rtuiMarkdownWrapWords(words, "│ ", "  ", "muted", width)...)
			}
		case mdBlockTable:
			lines = append(lines, rtuiMarkdownTableLines(block, width)...)
		}
	}
	return lines
}

func (r *rtuiRenderer) drawMarkdownWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		w.scrollMax = 0
		return
	}
	lines := rtuiMarkdownLines(w.text, content.w)
	w.scrollMax = len(lines) - content.h
	if w.scrollMax < 0 {
		w.scrollMax = 0
	}
	if w.scroll < 0 {
		w.scroll = 0
	}
	if w.scroll > w.scrollMax {
		w.scroll = w.scrollMax
	}
	baseRole := w.styleRole
	if !w.enabled {
		baseRole = "disabled"
	}
	for row := 0; row < content.h && w.scroll+row < len(lines); row++ {
		line := lines[w.scroll+row]
		x := content.x
		for _, sp := range line.Spans {
			role := sp.Role
			if role == "" {
				role = baseRole
			}
			style := theme.widgetStyle(w, role)
			style.attr |= sp.Attr
			r.putStyledTextClip(content.y+row, x, sp.Text, style, content.x, content.y+row, content.w, 1)
			x += rtuiLineDisplayWidth(sp.Text)
			if x >= content.x+content.w {
				break
			}
		}
	}
}

func (r *rtuiRenderer) drawWidgetTree(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	if w == nil || w.hidden {
		return
	}
	nodeClip := rtuiIntersectRect(w.rect, clip)
	if nodeClip.w <= 0 || nodeClip.h <= 0 {
		return
	}
	switch w.kind {
	case "root", "container", "panel", "modal", "grid", "dock":
		baseStyle := theme.widgetStyle(w, w.styleRole)
		if w.kind == "modal" || baseStyle != (rtuiStyle{}) && (baseStyle.bg != 0 || baseStyle.fg != 0 || baseStyle.attr != 0) {
			// Modals overlay other widgets and must always clear their full
			// rectangle, even with the default (zero) style, so they render
			// opaquely instead of showing the panel underneath.
			r.fillRect(nodeClip.x, nodeClip.y, nodeClip.w, nodeClip.h, baseStyle)
		}
		r.drawWidgetBorder(w, theme, nodeClip)
		content := rtuiIntersectRect(w.contentRect(theme), nodeClip)
		for _, child := range w.children {
			r.drawWidgetTree(child, theme, content)
		}
	case "scroll_view", "panel_area", "tabs", "split_pane", "splitter":
		r.drawAdvancedContainerWidget(w, theme, nodeClip)
	case "label":
		r.drawLabelWidget(w, theme, nodeClip)
	case "progress":
		r.drawProgressWidget(w, theme, nodeClip)
	case "button":
		r.drawButtonWidget(w, theme, nodeClip)
	case "checkbox":
		r.drawCheckboxWidget(w, theme, nodeClip)
	case "radio_group", "select_list":
		r.drawListChoiceWidget(w, theme, nodeClip)
	case "input", "status_bar", "table", "menu", "dropdown", "log_view", "text_area", "tree", "markdown", "slider", "spinner":
		r.drawAdvancedLeafWidget(w, theme, nodeClip)
	case "file_selector", "fuzzy_selector", "command_palette", "chart":
		r.drawStage7LeafWidget(w, theme, nodeClip)
	case "menubar":
		r.drawMenubarWidget(w, theme, nodeClip)
	case "spacer":
	}
	r.drawMoveDropFill(w, theme, nodeClip)
}

func (w *rtuiWidget) optionsMap() map[string]any {
	out := map[string]any{
		"type": w.kind,
		"parent": func() int {
			if w.parent != nil {
				return w.parent.id
			}
			return -1
		}(),
		"children": func() []any {
			children := make([]any, len(w.children))
			for i, child := range w.children {
				children[i] = child.id
			}
			return children
		}(),
		"x":                w.x,
		"y":                w.y,
		"width":            w.width,
		"height":           w.height,
		"min_width":        w.minWidth,
		"min_height":       w.minHeight,
		"layout":           w.layout,
		"spacing":          w.spacing,
		"row_spacing":      w.rowSpacing,
		"tile_break":       w.tileBreak,
		"tile_row_height":  w.tileRowHeight,
		"tile_row_weight":  w.tileRowWeight,
		"tile_row_span":    w.tileRowSpan,
		"floating":         w.floating,
		"float_x":          w.floatX,
		"float_y":          w.floatY,
		"float_width":      w.floatWidth,
		"float_height":     w.floatHeight,
		"float_z":          w.floatZ,
		"dock_modifier":    w.dockModifier,
		"padding":          map[string]any{"top": w.padding.top, "right": w.padding.right, "bottom": w.padding.bottom, "left": w.padding.left},
		"align":            w.align,
		"valign":           w.valign,
		"expand":           w.expand,
		"hidden":           w.hidden,
		"enabled":          w.enabled,
		"focusable":        w.focusable,
		"border":           w.border,
		"title":            w.title,
		"text":             w.text,
		"value":            w.value,
		"min":              w.min,
		"max":              w.max,
		"orientation":      w.orientation,
		"direction":        w.direction,
		"format":           w.format,
		"checked":          w.checked,
		"selected":         w.selected,
		"placeholder":      w.placeholder,
		"detail":           w.detail,
		"max_length":       w.maxLength,
		"cursor":           w.inputCursor,
		"scroll":           w.scroll,
		"scroll_x":         w.scrollX,
		"open":             w.open,
		"follow":           w.follow,
		"ratio":            w.ratio,
		"columns":          w.columns,
		"dock":             w.dock,
		"path":             w.path,
		"chart":            w.chartMode,
		"resample":         w.chartResample,
		"graph_background": w.graphBackground,
		"gradient":         w.gradient,
		"gradient_roles": func() []any {
			out := make([]any, len(w.gradientRoles))
			for i, r := range w.gradientRoles {
				out[i] = r
			}
			return out
		}(),
		"style_role":  w.styleRole,
		"border_role": w.borderRole,
		"title_role":  w.titleRole,
		"fill_role":   w.fillRole,
		"empty_role":  w.emptyRole,
		"label_role":  w.labelRole,
		"fg":          int(w.fg),
		"bg":          int(w.bg),
		"bold":        w.attr&rtuiAttrBold != 0,
		"dim":         w.attr&rtuiAttrDim != 0,
		"italic":      w.attr&rtuiAttrItalic != 0,
		"underline":   w.attr&rtuiAttrUnderline != 0,
		"blink":       w.attr&rtuiAttrBlink != 0,
		"reverse":     w.attr&rtuiAttrReverse != 0,
		"hidden_attr": w.attr&rtuiAttrHidden != 0,
		"crossed":     w.attr&rtuiAttrCrossed != 0,
	}
	items := make([]any, len(w.items))
	copy(items, w.items)
	out["items"] = items
	if w.kind == "menubar" {
		menuPath := make([]any, len(w.menuPath))
		for i, idx := range w.menuPath {
			menuPath[i] = idx
		}
		out["menu_path"] = menuPath
	}
	headers := make([]any, len(w.headers))
	copy(headers, w.headers)
	out["headers"] = headers
	out["sortable"] = w.sortable
	out["sort_column"] = w.sortColumn
	out["sort_desc"] = w.sortDesc
	out["tree"] = w.tree
	out["tree_column"] = w.treeColumn
	out["tree_role"] = w.treeRole
	out["max_width"] = w.maxWidth
	out["max_height"] = w.maxHeight
	out["flex"] = w.flex
	out["width_pct"] = w.widthPct
	out["height_pct"] = w.heightPct
	out["wrap"] = w.wrap
	out["ellipsis"] = w.ellipsis
	out["tab_index"] = w.tabIndex
	out["masked"] = w.masked
	out["hscroll"] = w.hscroll
	out["resizable_columns"] = w.resizableColumns
	out["multi_select"] = w.multiSelect
	out["resizable"] = w.resizable
	out["linked"] = w.linked
	out["reorderable"] = w.reorderable
	out["move_modifier"] = w.moveModifier
	out["movable"] = w.movable
	ratios := make([]any, len(w.splitRatios))
	for i, ratio := range w.splitRatios {
		ratios[i] = ratio
	}
	out["ratios"] = ratios
	out["step"] = w.step
	out["interval_ms"] = w.intervalMs
	out["accessible_role"] = w.accessibleRole
	out["accessible_label"] = w.accessibleLabel
	out["accessible_description"] = w.accessibleDesc
	out["dir"] = w.textDirection
	rows := make([]any, len(w.rows))
	for i, row := range w.rows {
		if vals, ok := row.([]any); ok {
			cp := make([]any, len(vals))
			copy(cp, vals)
			rows[i] = cp
		} else {
			rows[i] = row
		}
	}
	out["rows"] = rows
	if len(w.selectedRows) > 0 {
		idxs := make([]int, 0, len(w.selectedRows))
		for idx, on := range w.selectedRows {
			if on {
				idxs = append(idxs, idx)
			}
		}
		sort.Ints(idxs)
		selected := make([]any, len(idxs))
		for i, idx := range idxs {
			selected[i] = idx
		}
		out["selected_rows"] = selected
	} else {
		out["selected_rows"] = []any{}
	}
	cw := make([]any, len(w.columnWidths))
	for i, c := range w.columnWidths {
		cw[i] = c
	}
	out["column_widths"] = cw
	resolved := rtuiTableColumnWidths(w)
	out["resolved_column_widths"] = func() []any {
		arr := make([]any, len(resolved))
		for i, width := range resolved {
			arr[i] = width
		}
		return arr
	}()
	values := make([]any, len(w.series))
	for i, f := range w.series {
		values[i] = f
	}
	out["values"] = values
	series := make([]any, 0, len(w.chartSeries))
	for _, s := range w.chartSeries {
		item := make(map[string]any, len(s.styleOverrides)+2)
		itemValues := make([]any, len(s.values))
		for i, v := range s.values {
			itemValues[i] = v
		}
		item["values"] = itemValues
		item["gradient"] = s.gradient
		for k, v := range s.styleOverrides {
			item[k] = v
		}
		series = append(series, item)
	}
	out["series"] = series
	out["allocated_x"] = w.rect.x + 1
	out["allocated_y"] = w.rect.y + 1
	out["allocated_width"] = w.rect.w
	out["allocated_height"] = w.rect.h
	return out
}

func rtuiNormalizeWidgetKind(kind string) (string, bool) {
	switch kind {
	case "label", "panel", "container", "spacer", "progress", "button", "checkbox", "radio_group", "select_list",
		"input", "status_bar", "text_area", "table", "menu", "dropdown", "menubar", "log_view", "scroll_view", "panel_area", "tabs", "split_pane", "modal", "tree",
		"grid", "dock", "file_selector", "fuzzy_selector", "command_palette", "chart", "markdown", "slider", "spinner", "splitter":
		return kind, true
	case "radio":
		return "radio_group", true
	case "select", "list":
		return "select_list", true
	case "text_input":
		return "input", true
	case "status":
		return "status_bar", true
	case "textarea", "multiline":
		return "text_area", true
	case "scroll":
		return "scroll_view", true
	case "tab":
		return "tabs", true
	case "split":
		return "split_pane", true
	case "dialog":
		return "modal", true
	case "log":
		return "log_view", true
	case "file_picker":
		return "file_selector", true
	case "fuzzy":
		return "fuzzy_selector", true
	case "palette":
		return "command_palette", true
	case "menu_bar":
		return "menubar", true
	}
	return "", false
}

func (s *rtuiSession) ensureRootLocked() {
	if s.root == nil {
		s.root = newRTUIWidget(0, "root")
		s.widgets = map[int]*rtuiWidget{0: s.root}
		s.nextWidgetID = 1
	}
}

func (s *rtuiSession) createWidgetLocked(kind string) (int, error) {
	kind, ok := rtuiNormalizeWidgetKind(kind)
	if !ok {
		return 0, fmt.Errorf("unknown rtui widget type %q", kind)
	}
	s.ensureRootLocked()
	id := s.nextWidgetID
	s.nextWidgetID++
	w := newRTUIWidget(id, kind)
	if kind == "file_selector" {
		rtuiFileSelectorRefresh(w)
	}
	s.widgets[id] = w
	s.widgetMode = true
	s.renderDirty = true
	s.renderer.invalidate()
	return id, nil
}

func (s *rtuiSession) findWidgetLocked(handle int) (*rtuiWidget, error) {
	if handle == 0 {
		s.ensureRootLocked()
		return s.root, nil
	}
	w, ok := s.widgets[handle]
	if !ok || w == nil {
		return nil, fmt.Errorf("unknown rtui widget handle %d", handle)
	}
	return w, nil
}

func (s *rtuiSession) removeWidgetLocked(handle int) error {
	if handle <= 0 {
		return errors.New("cannot remove root rtui widget")
	}
	beforeTop := s.activeModalLocked()
	w, err := s.findWidgetLocked(handle)
	if err != nil {
		return err
	}
	if w.parent != nil {
		parent := w.parent
		for i, child := range parent.children {
			if child == w {
				parent.children = append(parent.children[:i], parent.children[i+1:]...)
				break
			}
		}
	}
	var destroy func(*rtuiWidget)
	destroy = func(n *rtuiWidget) {
		for _, child := range n.children {
			destroy(child)
		}
		delete(s.widgets, n.id)
		n.parent = nil
		n.children = nil
	}
	destroy(w)
	if s.focusID >= 0 {
		if _, ok := s.widgets[s.focusID]; !ok {
			s.focusID = -1
		}
	}
	s.afterModalChangeLocked(beforeTop)
	s.widgetMode = true
	s.renderDirty = true
	s.renderer.invalidate()
	return nil
}

func (s *rtuiSession) addWidgetLocked(parentID, childID int) error {
	beforeTop := s.activeModalLocked()
	parent, err := s.findWidgetLocked(parentID)
	if err != nil {
		return err
	}
	if childID <= 0 {
		return errors.New("cannot add root widget as a child")
	}
	child, err := s.findWidgetLocked(childID)
	if err != nil {
		return err
	}
	if parent == child {
		return errors.New("cannot add rtui widget to itself")
	}
	for p := parent; p != nil; p = p.parent {
		if p == child {
			return errors.New("rtui widget hierarchy cycle")
		}
	}
	if child.parent != nil {
		old := child.parent
		for i, c := range old.children {
			if c == child {
				old.children = append(old.children[:i], old.children[i+1:]...)
				break
			}
		}
	}
	child.parent = parent
	parent.children = append(parent.children, child)
	s.afterModalChangeLocked(beforeTop)
	s.widgetMode = true
	s.renderDirty = true
	s.renderer.invalidate()
	return nil
}

func rtuiParseThemeMapArg(v any) (map[string]any, error) {
	if v == nil {
		return map[string]any{}, nil
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("theme argument must be a map")
	}
	return m, nil
}

type rtuiTreeNode struct {
	text     string
	depth    int
	branch   bool
	expanded bool
	node     map[string]any
}

func rtuiRowValues(row any) []any {
	switch r := row.(type) {
	case []any:
		return r
	case []string:
		out := make([]any, len(r))
		for i, v := range r {
			out[i] = v
		}
		return out
	default:
		return []any{row}
	}
}

type rtuiTableTreeRow struct {
	row       any
	cells     []any
	depth     int
	ancestors []bool
	hasMore   bool
	branch    bool
	expanded  bool
	prefix    string
}

func rtuiNormalizeTableRow(raw any, name string) (any, error) {
	m, ok := raw.(map[string]any)
	if !ok {
		return rtuiParseAnyArray(raw, name)
	}
	rawCells, ok := m["cells"]
	if !ok {
		return nil, fmt.Errorf("%s map row requires \"cells\"", name)
	}
	cells, err := rtuiParseAnyArray(rawCells, name+".cells")
	if err != nil {
		return nil, err
	}
	cp := make(map[string]any, len(m))
	for k, v := range m {
		cp[k] = v
	}
	cp["cells"] = cells
	if rawChildren, ok := m["children"]; ok {
		children, err := rtuiParseAnyArray(rawChildren, name+".children")
		if err != nil {
			return nil, err
		}
		kids := make([]any, 0, len(children))
		for i, child := range children {
			normalized, err := rtuiNormalizeTableRow(child, fmt.Sprintf("%s.children[%d]", name, i))
			if err != nil {
				return nil, err
			}
			kids = append(kids, normalized)
		}
		cp["children"] = kids
	}
	if rawStyles, ok := m["cell_styles"]; ok {
		styles, err := rtuiParseAnyArray(rawStyles, name+".cell_styles")
		if err != nil {
			return nil, err
		}
		cp["cell_styles"] = styles
	}
	return cp, nil
}

func rtuiTableRowCells(row any) []any {
	if m, ok := row.(map[string]any); ok {
		if raw, ok := m["cells"]; ok {
			if cells, ok := raw.([]any); ok {
				return cells
			}
			if cells, err := rtuiParseAnyArray(raw, ""); err == nil {
				return cells
			}
		}
		return nil
	}
	return rtuiRowValues(row)
}

func rtuiTableRowChildren(row any) []any {
	m, ok := row.(map[string]any)
	if !ok {
		return nil
	}
	raw, ok := m["children"]
	if !ok {
		return nil
	}
	return rtuiParseAnyArrayOrNil(raw)
}

func rtuiTableRowExpanded(row any) bool {
	if m, ok := row.(map[string]any); ok {
		if raw, ok := m["expanded"]; ok {
			if b, ok := raw.(bool); ok {
				return b
			}
		}
	}
	return true
}

func rtuiTableRowStyleRole(row any) string {
	if m, ok := row.(map[string]any); ok {
		if s, ok := m["style_role"].(string); ok {
			return s
		}
	}
	return ""
}

func rtuiTableRowCellStyles(row any) []any {
	if m, ok := row.(map[string]any); ok {
		if raw, ok := m["cell_styles"]; ok {
			return rtuiParseAnyArrayOrNil(raw)
		}
	}
	return nil
}

func rtuiTableRowID(row any) (any, bool) {
	if m, ok := row.(map[string]any); ok {
		if id, ok := m["id"]; ok {
			return id, true
		}
	}
	return nil, false
}

func rtuiTableTreePrefix(depth int, ancestors []bool, hasMore, branch, expanded bool) string {
	var b strings.Builder
	if depth == 0 {
		if branch {
			if expanded {
				b.WriteString("▾ ")
			} else {
				b.WriteString("▸ ")
			}
		} else {
			b.WriteString("• ")
		}
		return b.String()
	}
	for i := 1; i < depth && i < len(ancestors); i++ {
		if ancestors[i] {
			b.WriteString("│ ")
		} else {
			b.WriteString("  ")
		}
	}
	if hasMore {
		b.WriteString("├─")
	} else {
		b.WriteString("└─")
	}
	if branch {
		if expanded {
			b.WriteString("▾ ")
		} else {
			b.WriteString("▸ ")
		}
	} else {
		b.WriteString("  ")
	}
	return b.String()
}

func rtuiTableFlattenRows(rows []any, tree bool, visibleOnly bool) []rtuiTableTreeRow {
	var out []rtuiTableTreeRow
	var walk func(items []any, depth int, ancestors []bool)
	walk = func(items []any, depth int, ancestors []bool) {
		for i, row := range items {
			cells := rtuiTableRowCells(row)
			children := rtuiTableRowChildren(row)
			branch := tree && len(children) > 0
			expanded := true
			if tree && branch {
				expanded = rtuiTableRowExpanded(row)
			}
			hasMore := i < len(items)-1
			anc := make([]bool, len(ancestors))
			copy(anc, ancestors)
			prefix := ""
			if tree {
				prefix = rtuiTableTreePrefix(depth, anc, hasMore, branch, expanded)
			}
			out = append(out, rtuiTableTreeRow{
				row: row, cells: cells, depth: depth, ancestors: anc,
				hasMore: hasMore, branch: branch, expanded: expanded, prefix: prefix,
			})
			if branch && (!visibleOnly || expanded) {
				next := append(append([]bool(nil), anc...), hasMore)
				walk(children, depth+1, next)
			}
		}
	}
	walk(rows, 0, nil)
	return out
}

func rtuiTableVisibleRowCount(w *rtuiWidget) int {
	if !w.tree {
		return len(w.rows)
	}
	return len(rtuiTableFlattenRows(w.rows, true, true))
}

func rtuiTableVisibleRows(w *rtuiWidget) []rtuiTableTreeRow {
	if !w.tree {
		rows := make([]rtuiTableTreeRow, len(w.rows))
		for i, row := range w.rows {
			rows[i] = rtuiTableTreeRow{row: row, cells: rtuiTableRowCells(row)}
		}
		return rows
	}
	return rtuiTableFlattenRows(w.rows, true, true)
}

func rtuiTableToggleRow(row any) (bool, bool) {
	m, ok := row.(map[string]any)
	if !ok || len(rtuiTableRowChildren(row)) == 0 {
		return false, false
	}
	expanded := !rtuiTableRowExpanded(row)
	m["expanded"] = expanded
	return expanded, true
}

func rtuiTableColumnWidths(w *rtuiWidget) []int {
	if w.cachedColumnWidths != nil {
		return w.cachedColumnWidths
	}
	cols := 0
	if len(w.headers) > cols {
		cols = len(w.headers)
	}
	if w.tree {
		rows := rtuiTableFlattenRows(w.rows, true, false)
		for _, tr := range rows {
			if n := len(tr.cells); n > cols {
				cols = n
			}
		}
		widths := make([]int, cols)
		for i, cell := range w.headers {
			if lw := rtuiLineDisplayWidth(fmt.Sprint(cell)); lw > widths[i] {
				widths[i] = lw
			}
		}
		for _, tr := range rows {
			for i, cell := range tr.cells {
				text := fmt.Sprint(cell)
				if i == w.treeColumn {
					text = tr.prefix + text
				}
				if lw := rtuiLineDisplayWidth(text); lw > widths[i] {
					widths[i] = lw
				}
			}
		}
		if w.sortable {
			for i := range widths {
				widths[i]++
			}
		}
		for i := 0; i < len(widths) && i < len(w.columnWidths); i++ {
			if w.columnWidths[i] > 0 {
				widths[i] = w.columnWidths[i]
			}
		}
		w.cachedColumnWidths = widths
		return widths
	}
	for _, row := range w.rows {
		if n := len(rtuiTableRowCells(row)); n > cols {
			cols = n
		}
	}
	widths := make([]int, cols)
	for i, cell := range w.headers {
		if lw := rtuiLineDisplayWidth(fmt.Sprint(cell)); lw > widths[i] {
			widths[i] = lw
		}
	}
	for _, row := range w.rows {
		for i, cell := range rtuiTableRowCells(row) {
			if lw := rtuiLineDisplayWidth(fmt.Sprint(cell)); lw > widths[i] {
				widths[i] = lw
			}
		}
	}
	if w.sortable {
		for i := range widths {
			widths[i]++
		}
	}
	for i := 0; i < len(widths) && i < len(w.columnWidths); i++ {
		if w.columnWidths[i] > 0 {
			widths[i] = w.columnWidths[i]
		}
	}
	w.cachedColumnWidths = widths
	return widths
}

func rtuiTableResizeAvailableWidth(w *rtuiWidget, theme *rtuiTheme) int {
	if w == nil || theme == nil {
		return 0
	}
	content := w.contentRect(theme)
	lineW := content.w
	visibleCount := rtuiTableVisibleRowCount(w)
	_, _, available := rtuiTableVisible(w, content.h)
	if visibleCount > available && lineW > 1 {
		lineW--
	}
	if lineW < 0 {
		lineW = 0
	}
	return lineW
}

func rtuiTableLastColumnEnd(widths []int) int {
	total := 0
	for i, width := range widths {
		total += width
		if i < len(widths)-1 {
			total += 3
		}
	}
	return total
}

func rtuiTableResizeColumnAt(w *rtuiWidget, theme *rtuiTheme, x, y int) int {
	if w == nil || theme == nil || !w.resizableColumns || len(w.headers) == 0 {
		return -1
	}
	content := w.contentRect(theme)
	if content.w <= 0 || content.h <= 0 || y != content.y || x < content.x || x >= content.x+content.w {
		return -1
	}
	widths := rtuiTableColumnWidths(w)
	if len(widths) == 0 {
		return -1
	}
	lineW := rtuiTableResizeAvailableWidth(w, theme)
	if x >= content.x+lineW {
		return -1
	}
	tx := x - content.x
	if w.hscroll {
		tx += w.scrollX
	}
	pos := 0
	for col := 0; col < len(widths)-1; col++ {
		end := pos + widths[col]
		if tx >= end && tx <= end+2 {
			return col
		}
		pos = end + 3
	}
	lastEnd := rtuiTableLastColumnEnd(widths)
	if !w.hscroll {
		// The unused header width to the right of the last column is part of
		// the last column's trailing resize zone, so it can be grown directly
		// into free space.
		if tx >= lastEnd && tx < lineW {
			return len(widths) - 1
		}
	} else if tx >= lastEnd && tx <= lastEnd+2 {
		return len(widths) - 1
	}
	return -1
}

func rtuiTableResizeWidths(w *rtuiWidget, theme *rtuiTheme, col, dx int, base []int) []int {
	if w == nil || col < 0 || col >= len(base) || len(base) == 0 {
		return nil
	}
	out := append([]int(nil), base...)
	minW := 3
	if w.hscroll {
		nw := base[col] + dx
		if nw < minW {
			nw = minW
		}
		if nw > 512 {
			nw = 512
		}
		out[col] = nw
		return out
	}
	available := rtuiTableResizeAvailableWidth(w, theme)
	seps := 3 * (len(base) - 1)
	baseTotal := seps
	for _, width := range base {
		baseTotal += width
	}
	spare := available - baseTotal
	if spare < 0 {
		spare = 0
	}
	if col == len(base)-1 {
		nw := base[col] + dx
		if nw < minW {
			nw = minW
		}
		maxW := base[col] + spare
		if maxW < minW {
			maxW = minW
		}
		if nw > maxW {
			nw = maxW
		}
		out[col] = nw
		return out
	}
	if dx < 0 {
		pairTotal := base[col] + base[col+1]
		minPair := minW
		if pairTotal < minPair*2 {
			minPair = pairTotal / 2
			if minPair < 1 {
				minPair = 1
			}
		}
		left := base[col] + dx
		if left < minPair {
			left = minPair
		}
		if left > pairTotal-minPair {
			left = pairTotal - minPair
		}
		out[col] = left
		out[col+1] = pairTotal - left
		return out
	}
	desiredLeft := base[col] + dx
	if desiredLeft < minW {
		desiredLeft = minW
	}
	grow := desiredLeft - base[col]
	if grow <= spare {
		out[col] = desiredLeft
		return out
	}
	need := grow - spare
	// Use spare table width first, then compensate by shrinking columns to
	// the right of the dragged boundary.
	for i := col + 1; i < len(base) && need > 0; i++ {
		room := base[i] - minW
		if room < 0 {
			room = 0
		}
		take := need
		if take > room {
			take = room
		}
		out[i] = base[i] - take
		need -= take
	}
	out[col] = desiredLeft - need
	if out[col] < minW {
		out[col] = minW
	}
	return out
}

func rtuiTablePreferredWidth(w *rtuiWidget) int {
	widths := rtuiTableColumnWidths(w)
	if len(widths) == 0 {
		return 0
	}
	total := 0
	for _, width := range widths {
		total += width
	}
	if len(widths) > 1 {
		total += (len(widths) - 1) * 3
	}
	return total
}

func rtuiTableLine(values []any, widths []int) string {
	if len(widths) == 0 {
		return ""
	}
	parts := make([]string, len(widths))
	for i := range widths {
		var cell string
		if i < len(values) {
			cell = fmt.Sprint(values[i])
		}
		pad := widths[i] - rtuiLineDisplayWidth(cell)
		if pad < 0 {
			pad = 0
		}
		parts[i] = cell + strings.Repeat(" ", pad)
	}
	return strings.Join(parts, " │ ")
}

func rtuiTableHeaderRows(w *rtuiWidget) int {
	if len(w.headers) > 0 {
		return 1
	}
	return 0
}

func rtuiTableVisible(w *rtuiWidget, height int) (offset, visibleRows, visibleHeight int) {
	available := height - rtuiTableHeaderRows(w)
	if available < 1 {
		available = 1
	}
	n := rtuiTableVisibleRowCount(w)
	if n <= available {
		return 0, n, available
	}
	selected := w.selected
	if selected < 0 {
		selected = 0
	}
	if selected >= n {
		selected = n - 1
	}
	if selected >= available {
		offset = selected - available + 1
	}
	maxOffset := n - available
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}
	return offset, available, available
}

func rtuiTableRowAt(w *rtuiWidget, content rtuiRect, y int) int {
	row := y - content.y - rtuiTableHeaderRows(w)
	if row < 0 {
		return -1
	}
	offset, _, _ := rtuiTableVisible(w, content.h)
	idx := offset + row
	if idx < 0 || idx >= rtuiTableVisibleRowCount(w) {
		return -1
	}
	return idx
}

func rtuiTableColumnAt(w *rtuiWidget, content rtuiRect, x int) int {
	if x < content.x {
		return -1
	}
	widths := rtuiTableColumnWidths(w)
	colX := content.x
	for i, width := range widths {
		if x >= colX && x < colX+width {
			return i
		}
		colX += width + 3
	}
	return -1
}

func rtuiParseAnyArrayOrNil(value any) []any {
	if arr, err := rtuiParseAnyArray(value, ""); err == nil {
		return arr
	}
	return nil
}

func rtuiTreeChildren(node any) []any {
	m, ok := node.(map[string]any)
	if !ok {
		return nil
	}
	raw, ok := m["children"]
	if !ok {
		return nil
	}
	return rtuiParseAnyArrayOrNil(raw)
}

func rtuiTreeVisibleNodes(items []any) []rtuiTreeNode {
	var out []rtuiTreeNode
	var walk func(items []any, depth int)
	walk = func(items []any, depth int) {
		for _, item := range items {
			switch v := item.(type) {
			case map[string]any:
				text := fmt.Sprint(v["text"])
				children := rtuiTreeChildren(v)
				expanded := true
				if raw, ok := v["expanded"]; ok {
					if b, ok := raw.(bool); ok {
						expanded = b
					}
				}
				out = append(out, rtuiTreeNode{
					text: text, depth: depth, branch: len(children) > 0,
					expanded: expanded, node: v,
				})
				if len(children) > 0 && expanded {
					walk(children, depth+1)
				}
			default:
				out = append(out, rtuiTreeNode{text: fmt.Sprint(item), depth: depth})
			}
		}
	}
	walk(items, 0)
	return out
}

func rtuiTreeToggleNode(items []any, visibleIndex int) (bool, bool, string) {
	nodes := rtuiTreeVisibleNodes(items)
	if visibleIndex < 0 || visibleIndex >= len(nodes) {
		return false, false, ""
	}
	n := nodes[visibleIndex]
	if !n.branch || n.node == nil {
		return false, false, n.text
	}
	expanded := !n.expanded
	n.node["expanded"] = expanded
	return expanded, true, n.text
}

func rtuiTreeOffset(w *rtuiWidget, height int) int {
	nodes := rtuiTreeVisibleNodes(w.items)
	if height <= 0 || len(nodes) <= height {
		return 0
	}
	selected := w.selected
	if selected < 0 {
		selected = 0
	}
	if selected >= len(nodes) {
		selected = len(nodes) - 1
	}
	offset := 0
	if selected >= height {
		offset = selected - height + 1
	}
	maxOffset := len(nodes) - height
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}
	return offset
}

func rtuiTreeRowAt(w *rtuiWidget, content rtuiRect, y int) int {
	nodes := rtuiTreeVisibleNodes(w.items)
	offset := rtuiTreeOffset(w, content.h)
	idx := offset + (y - content.y)
	if idx < 0 || idx >= len(nodes) {
		return -1
	}
	return idx
}

func rtuiTreeSelectEvent(w *rtuiWidget, index int) map[string]any {
	nodes := rtuiTreeVisibleNodes(w.items)
	var text string
	depth := 0
	if index >= 0 && index < len(nodes) {
		text = nodes[index].text
		depth = nodes[index].depth
	}
	return map[string]any{
		"type": "select", "widget": w.id, "index": index, "selected": index,
		"value": text, "text": text, "depth": depth,
	}
}

func rtuiTreeToggleEvent(w *rtuiWidget, index int, expanded bool, text string) map[string]any {
	return map[string]any{
		"type": "toggle", "widget": w.id, "index": index,
		"selected": index, "expanded": expanded, "text": text, "value": text,
	}
}

func rtuiMenuItemAt(s *rtuiSession, w *rtuiWidget, x, y int) int {
	content := w.contentRect(s.theme)
	if x < content.x || x >= content.x+content.w || y < content.y || y >= content.y+content.h {
		return -1
	}
	if len(w.items) == 0 {
		return -1
	}
	if w.kind == "dropdown" && !w.open {
		return -1
	}
	offset := rtuiListOffset(w, content.h)
	idx := offset + (y - content.y)
	if idx < 0 || idx >= len(w.items) {
		return -1
	}
	return idx
}

func rtuiTabsContent(w *rtuiWidget, theme *rtuiTheme) (content, body rtuiRect) {
	content = w.contentRect(theme)
	body = content
	if body.h > 0 {
		body.y++
		body.h--
	}
	return content, body
}

func rtuiTabsCount(w *rtuiWidget) int {
	n := len(w.items)
	if n == 0 {
		n = len(w.children)
	}
	return n
}

func rtuiTabsClampSelected(w *rtuiWidget) {
	n := rtuiTabsCount(w)
	if n <= 0 {
		w.selected = 0
		return
	}
	if w.selected < 0 {
		w.selected = 0
	}
	if w.selected >= n {
		w.selected = n - 1
	}
}

func rtuiTabsHeaderIndex(w *rtuiWidget, x, y int) int {
	// Caller has already checked the header row; labels are separated by " │ ".
	_ = y
	col := 0
	for i, raw := range w.tabsLabels() {
		label := fmt.Sprint(raw)
		width := rtuiLineDisplayWidth(label)
		if x >= col && x < col+width {
			return i
		}
		col += width + 3
	}
	return -1
}

func (w *rtuiWidget) tabsLabels() []any {
	if len(w.items) > 0 {
		return w.items
	}
	labels := make([]any, len(w.children))
	for i, child := range w.children {
		labels[i] = child.title
		if labels[i] == "" {
			labels[i] = child.text
		}
	}
	return labels
}

func rtuiMenuAnyItems(v any) []any {
	switch x := v.(type) {
	case []any:
		return x
	case []string:
		out := make([]any, len(x))
		for i, s := range x {
			out[i] = s
		}
		return out
	}
	return nil
}

func rtuiMenuItemMap(item any) map[string]any {
	if m, ok := item.(map[string]any); ok {
		return m
	}
	return nil
}

func rtuiMenuItemRawLabel(item any) string {
	if s, ok := item.(string); ok {
		return s
	}
	if m := rtuiMenuItemMap(item); m != nil {
		if v, ok := m["label"]; ok {
			return fmt.Sprint(v)
		}
		if v, ok := m["text"]; ok {
			return fmt.Sprint(v)
		}
	}
	return ""
}

func rtuiParseMenuLabel(raw string) (display string, mnemonic rune, mnemonicIndex int, hasMnemonic bool) {
	runes := []rune(raw)
	out := make([]rune, 0, len(runes))
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r != '&' {
			out = append(out, r)
			continue
		}
		if i+1 < len(runes) && runes[i+1] == '&' {
			out = append(out, '&')
			i++
			continue
		}
		if i+1 < len(runes) {
			next := runes[i+1]
			if !hasMnemonic {
				mnemonic = next
				mnemonicIndex = len(out)
				hasMnemonic = true
			}
			out = append(out, next)
			i++
		}
	}
	return string(out), mnemonic, mnemonicIndex, hasMnemonic
}

func rtuiMenuItemLabelInfo(item any) (display string, mnemonic rune, mnemonicIndex int, hasMnemonic bool) {
	display, mnemonic, mnemonicIndex, hasMnemonic = rtuiParseMenuLabel(rtuiMenuItemRawLabel(item))
	if m := rtuiMenuItemMap(item); m != nil {
		if v, ok := m["mnemonic"]; ok {
			if s, ok := v.(string); ok && s != "" {
				r := []rune(s)[0]
				mnemonic = r
				hasMnemonic = true
				mnemonicIndex = -1
				for i, dr := range []rune(display) {
					if unicode.ToLower(dr) == unicode.ToLower(r) {
						mnemonicIndex = i
						break
					}
				}
			}
		}
	}
	return display, mnemonic, mnemonicIndex, hasMnemonic
}

func rtuiMenuItemLabel(item any) string {
	display, _, _, _ := rtuiMenuItemLabelInfo(item)
	return display
}

func rtuiMenuItemMnemonic(item any) (rune, bool) {
	_, mnemonic, _, has := rtuiMenuItemLabelInfo(item)
	return mnemonic, has
}

func rtuiMenuItemString(item any, key string) string {
	m := rtuiMenuItemMap(item)
	if m == nil {
		return ""
	}
	if v, ok := m[key]; ok && v != nil {
		if s, ok := v.(string); ok {
			return s
		}
		return fmt.Sprint(v)
	}
	return ""
}

func rtuiMenuItemBool(item any, key string, def bool) bool {
	m := rtuiMenuItemMap(item)
	if m == nil {
		return def
	}
	if v, ok := m[key]; ok {
		if b, ok := rtuiBoolFromAny(v); ok {
			return b
		}
	}
	return def
}

func rtuiMenuItemChildren(item any) []any {
	m := rtuiMenuItemMap(item)
	if m == nil {
		return nil
	}
	return rtuiMenuAnyItems(m["items"])
}

func rtuiMenuItemSeparator(item any) bool {
	return rtuiMenuItemBool(item, "separator", false)
}

func rtuiMenuItemEnabled(item any) bool {
	return rtuiMenuItemBool(item, "enabled", true)
}

func rtuiMenuItemChecked(item any) bool {
	return rtuiMenuItemBool(item, "checked", false)
}

func rtuiMenuItemSelectable(item any) bool {
	if item == nil || rtuiMenuItemSeparator(item) || !rtuiMenuItemEnabled(item) {
		return false
	}
	return rtuiMenuItemLabel(item) != ""
}

func rtuiMenuTopOpenable(item any) bool {
	if !rtuiMenuItemSelectable(item) {
		return false
	}
	for _, child := range rtuiMenuItemChildren(item) {
		if rtuiMenuItemSelectable(child) {
			return true
		}
	}
	return false
}

func rtuiMenuFindSelectable(items []any, start, dir int) int {
	n := len(items)
	if n == 0 {
		return -1
	}
	if dir >= 0 {
		if start < 0 {
			start = 0
		}
		for i := start; i < n; i++ {
			if rtuiMenuItemSelectable(items[i]) {
				return i
			}
		}
		return -1
	}
	if start >= n {
		start = n - 1
	}
	for i := start; i >= 0; i-- {
		if rtuiMenuItemSelectable(items[i]) {
			return i
		}
	}
	return -1
}

func rtuiMenuMoveSelectable(items []any, current, dir int) int {
	n := len(items)
	if n == 0 {
		return -1
	}
	if dir == 0 {
		dir = 1
	}
	if current < 0 || current >= n {
		if dir > 0 {
			current = -1
		} else {
			current = n
		}
	}
	for step := 1; step <= n; step++ {
		idx := (current + dir*step) % n
		if idx < 0 {
			idx += n
		}
		if rtuiMenuItemSelectable(items[idx]) {
			return idx
		}
	}
	return -1
}

func rtuiMenuFindMnemonic(items []any, ch rune) int {
	target := unicode.ToLower(ch)
	for i, item := range items {
		if !rtuiMenuItemSelectable(item) {
			continue
		}
		mnemonic, ok := rtuiMenuItemMnemonic(item)
		if ok && unicode.ToLower(mnemonic) == target {
			return i
		}
	}
	return -1
}

func rtuiMenuMoveTop(w *rtuiWidget, current, dir int) int {
	n := len(w.items)
	if n == 0 {
		return -1
	}
	if dir == 0 {
		dir = 1
	}
	if current < 0 || current >= n {
		if dir > 0 {
			current = -1
		} else {
			current = n
		}
	}
	for step := 1; step <= n; step++ {
		idx := (current + dir*step) % n
		if idx < 0 {
			idx += n
		}
		if rtuiMenuTopOpenable(w.items[idx]) {
			return idx
		}
	}
	return -1
}

func rtuiMenuLevelChildren(w *rtuiWidget, path []int, level int) []any {
	if w == nil || w.selected < 0 || w.selected >= len(w.items) || level < 0 {
		return nil
	}
	children := rtuiMenuItemChildren(w.items[w.selected])
	for i := 0; i < level; i++ {
		if i >= len(path) {
			return nil
		}
		idx := path[i]
		if idx < 0 || idx >= len(children) {
			return nil
		}
		children = rtuiMenuItemChildren(children[idx])
		if len(children) == 0 {
			return nil
		}
	}
	return children
}

func rtuiMenuEnsureState(w *rtuiWidget) bool {
	if w == nil || w.kind != "menubar" || len(w.items) == 0 {
		if w != nil {
			w.open = false
			w.menuPath = nil
		}
		return false
	}
	if w.selected < 0 || w.selected >= len(w.items) || !rtuiMenuTopOpenable(w.items[w.selected]) {
		start := w.selected
		if start < 0 {
			start = 0
		}
		if start >= len(w.items) {
			start = len(w.items) - 1
		}
		found := -1
		for step := 0; step < len(w.items); step++ {
			idx := (start + step) % len(w.items)
			if rtuiMenuTopOpenable(w.items[idx]) {
				found = idx
				break
			}
		}
		if found < 0 {
			w.open = false
			w.menuPath = nil
			return false
		}
		w.selected = found
	}
	if !w.open {
		w.menuPath = nil
		return false
	}
	if len(w.menuPath) == 0 {
		children := rtuiMenuLevelChildren(w, nil, 0)
		first := rtuiMenuFindSelectable(children, 0, 1)
		if first < 0 {
			w.open = false
			w.menuPath = nil
			return false
		}
		w.menuPath = []int{first}
	}
	for level := 0; level < len(w.menuPath); {
		children := rtuiMenuLevelChildren(w, w.menuPath, level)
		if len(children) == 0 {
			w.menuPath = w.menuPath[:level]
			break
		}
		idx := w.menuPath[level]
		if idx < 0 || idx >= len(children) || !rtuiMenuItemSelectable(children[idx]) {
			found := rtuiMenuFindSelectable(children, idx, 1)
			if found < 0 {
				found = rtuiMenuFindSelectable(children, len(children)-1, -1)
			}
			if found < 0 {
				w.open = false
				w.menuPath = nil
				return false
			}
			idx = found
			w.menuPath[level] = idx
		}
		level++
	}
	if len(w.menuPath) == 0 {
		w.open = false
		return false
	}
	return true
}

func rtuiMenuEventPath(w *rtuiWidget) ([]any, []any) {
	labels := make([]any, 0, len(w.menuPath)+1)
	indices := make([]any, 0, len(w.menuPath)+1)
	if w == nil || w.selected < 0 || w.selected >= len(w.items) {
		return labels, indices
	}
	labels = append(labels, rtuiMenuItemLabel(w.items[w.selected]))
	indices = append(indices, w.selected)
	children := rtuiMenuItemChildren(w.items[w.selected])
	for _, idx := range w.menuPath {
		if idx < 0 || idx >= len(children) {
			break
		}
		item := children[idx]
		labels = append(labels, rtuiMenuItemLabel(item))
		indices = append(indices, idx)
		children = rtuiMenuItemChildren(item)
	}
	return labels, indices
}

func rtuiMenuSelectEvent(w *rtuiWidget) map[string]any {
	labels, indices := rtuiMenuEventPath(w)
	ev := map[string]any{
		"type":     "select",
		"widget":   w.id,
		"open":     w.open,
		"selected": w.selected,
		"path":     labels,
		"indices":  indices,
	}
	if len(w.menuPath) > 0 {
		level := len(w.menuPath) - 1
		ev["index"] = w.menuPath[level]
		ev["item_index"] = w.menuPath[level]
	}
	if len(labels) > 0 {
		last := labels[len(labels)-1]
		ev["value"] = last
		ev["text"] = last
	}
	return ev
}

func rtuiMenuOpenEvent(w *rtuiWidget) map[string]any {
	labels, indices := rtuiMenuEventPath(w)
	topLabel := ""
	if w.selected >= 0 && w.selected < len(w.items) {
		topLabel = rtuiMenuItemLabel(w.items[w.selected])
	}
	return map[string]any{
		"type":     "open",
		"widget":   w.id,
		"open":     true,
		"index":    w.selected,
		"selected": w.selected,
		"label":    topLabel,
		"path":     labels,
		"indices":  indices,
	}
}

func rtuiMenuCloseEvent(w *rtuiWidget, reason string, labels, indices []any) map[string]any {
	return map[string]any{
		"type":    "close",
		"widget":  w.id,
		"open":    false,
		"reason":  reason,
		"path":    labels,
		"indices": indices,
	}
}

func rtuiMenuActivateEvent(w *rtuiWidget, item any, labels, indices []any) map[string]any {
	label := rtuiMenuItemLabel(item)
	ev := map[string]any{
		"type":    "activate",
		"widget":  w.id,
		"open":    false,
		"label":   label,
		"checked": rtuiMenuItemChecked(item),
		"path":    labels,
		"indices": indices,
	}
	command, hasCommand := any(nil), false
	if m := rtuiMenuItemMap(item); m != nil {
		command, hasCommand = m["command"]
		if !hasCommand {
			command, hasCommand = m["value"]
		}
	}
	if hasCommand {
		ev["command"] = command
		ev["value"] = command
	} else {
		ev["value"] = label
	}
	if shortcut := rtuiMenuItemString(item, "shortcut"); shortcut != "" {
		ev["shortcut"] = shortcut
	}
	return ev
}

func (w *rtuiWidget) menuRect() rtuiRect {
	return w.rect
}

func rtuiMenuTopRects(w *rtuiWidget, theme *rtuiTheme) []rtuiRect {
	if w == nil {
		return nil
	}
	content := w.contentRect(theme)
	rects := make([]rtuiRect, len(w.items))
	x := content.x
	for i, item := range w.items {
		label := rtuiMenuItemLabel(item)
		width := 0
		if label != "" && !rtuiMenuItemSeparator(item) {
			width = rtuiLineDisplayWidth(label) + 2
		}
		rects[i] = rtuiRect{x: x, y: content.y, w: width, h: 1}
		x += width
	}
	return rects
}

func rtuiMenuTopIndexAt(w *rtuiWidget, theme *rtuiTheme, x, y int) int {
	if w == nil {
		return -1
	}
	content := w.contentRect(theme)
	if y < content.y || y >= content.y+content.h || x < content.x || x >= content.x+content.w {
		return -1
	}
	for i, r := range rtuiMenuTopRects(w, theme) {
		if r.w > 0 && y >= r.y && y < r.y+1 && x >= r.x && x < r.x+r.w {
			return i
		}
	}
	return -1
}

type rtuiMenuMetrics struct {
	checkGlyph   string
	arrowGlyph   string
	dividerGlyph string
	checkW       int
	arrowW       int
	maxLabelW    int
	maxShortcutW int
	hasShortcut  bool
	hasSub       bool
	checkX       int
	labelX       int
	shortcutX    int
	arrowX       int
	contentW     int
}

func rtuiMenuPlaceMetrics(m *rtuiMenuMetrics, contentW int) {
	if contentW < 1 {
		contentW = 1
	}
	m.contentW = contentW
	if m.hasSub {
		m.arrowX = contentW - 1 - m.arrowW
		if m.arrowX < 0 {
			m.arrowX = 0
		}
	} else {
		m.arrowX = -1
	}
	if m.hasShortcut {
		if m.hasSub {
			m.shortcutX = m.arrowX - 2 - m.maxShortcutW
		} else {
			m.shortcutX = contentW - 1 - m.maxShortcutW
		}
		if m.shortcutX < 0 {
			m.shortcutX = 0
		}
	} else {
		m.shortcutX = -1
	}
}

func rtuiMenuLevelMetrics(items []any, theme *rtuiTheme) rtuiMenuMetrics {
	m := rtuiMenuMetrics{
		checkGlyph:   "✓",
		arrowGlyph:   ">",
		dividerGlyph: "─",
	}
	if theme != nil {
		if g := theme.glyphs["menu_checked"]; g != "" {
			m.checkGlyph = g
		} else if theme.colorMode == "mono" {
			m.checkGlyph = "x"
		}
		if g := theme.glyphs["arrow_right"]; g != "" {
			m.arrowGlyph = g
		}
		if g := theme.glyphs["divider_h"]; g != "" {
			m.dividerGlyph = g
		}
	}
	m.checkW = rtuiLineDisplayWidth(m.checkGlyph)
	if m.checkW < 1 {
		m.checkW = 1
	}
	m.arrowW = rtuiLineDisplayWidth(m.arrowGlyph)
	if m.arrowW < 1 {
		m.arrowW = 1
	}
	for _, item := range items {
		if rtuiMenuItemSeparator(item) {
			continue
		}
		lw := rtuiLineDisplayWidth(rtuiMenuItemLabel(item))
		if lw > m.maxLabelW {
			m.maxLabelW = lw
		}
		if shortcut := rtuiMenuItemString(item, "shortcut"); shortcut != "" {
			m.hasShortcut = true
			sw := rtuiLineDisplayWidth(shortcut)
			if sw > m.maxShortcutW {
				m.maxShortcutW = sw
			}
		}
		if len(rtuiMenuItemChildren(item)) > 0 {
			m.hasSub = true
		}
	}
	m.checkX = 1
	m.labelX = 1 + m.checkW + 1
	contentW := 1 + m.checkW + 1 + m.maxLabelW + 1
	if m.hasShortcut {
		contentW += 2 + m.maxShortcutW
	}
	if m.hasSub {
		contentW += 2 + m.arrowW
	}
	if contentW < 8 {
		contentW = 8
	}
	rtuiMenuPlaceMetrics(&m, contentW)
	return m
}

type rtuiMenuPopup struct {
	level       int
	items       []any
	rect        rtuiRect
	content     rtuiRect
	pathIndex   int
	scrollStart int
	maxRows     int
	metrics     rtuiMenuMetrics
}

func rtuiMenuBuildPopups(w *rtuiWidget, theme *rtuiTheme, screenW, screenH int) []rtuiMenuPopup {
	if w == nil || screenW < 4 || screenH < 3 || !rtuiMenuEnsureState(w) {
		return nil
	}
	popups := make([]rtuiMenuPopup, 0, len(w.menuPath))
	for level := 0; level < len(w.menuPath); level++ {
		items := rtuiMenuLevelChildren(w, w.menuPath, level)
		if len(items) == 0 {
			break
		}
		metrics := rtuiMenuLevelMetrics(items, theme)
		outerW := metrics.contentW + 2
		if outerW > screenW {
			outerW = screenW
		}
		if outerW < 3 {
			outerW = 3
		}
		rtuiMenuPlaceMetrics(&metrics, outerW-2)
		var x, y int
		maxRows := len(items)
		if maxRows > screenH-2 {
			maxRows = screenH - 2
		}
		if maxRows < 1 {
			maxRows = 1
		}
		if level == 0 {
			rects := rtuiMenuTopRects(w, theme)
			if w.selected < 0 || w.selected >= len(rects) {
				break
			}
			anchor := rects[w.selected]
			x = anchor.x
			if x+outerW > screenW {
				x = screenW - outerW
			}
			if x < 0 {
				x = 0
			}
			below := w.rect.y + w.rect.h
			if below < anchor.y+1 {
				below = anchor.y + 1
			}
			spaceBelow := screenH - below - 2
			spaceAbove := w.rect.y - 2
			if spaceBelow < 1 && spaceAbove > 0 {
				if maxRows > spaceAbove {
					maxRows = spaceAbove
				}
				if maxRows < 1 {
					maxRows = 1
				}
				y = w.rect.y - (maxRows + 2)
				if y < 0 {
					y = 0
				}
			} else {
				if spaceBelow < 1 {
					spaceBelow = 1
				}
				if maxRows > spaceBelow {
					maxRows = spaceBelow
				}
				if maxRows < 1 {
					maxRows = 1
				}
				y = below
				if y+maxRows+2 > screenH {
					y = screenH - (maxRows + 2)
					if y < 0 {
						y = 0
					}
				}
			}
		} else {
			parent := popups[level-1]
			x = parent.rect.x + parent.rect.w
			if x+outerW > screenW {
				x = parent.rect.x - outerW
			}
			if x < 0 {
				x = 0
			}
			if x+outerW > screenW {
				outerW = screenW - x
				if outerW < 3 {
					outerW = 3
				}
				rtuiMenuPlaceMetrics(&metrics, outerW-2)
			}
			rowOffset := parent.pathIndex - parent.scrollStart
			if rowOffset < 0 {
				rowOffset = 0
			}
			if rowOffset >= parent.maxRows {
				rowOffset = parent.maxRows - 1
			}
			y = parent.content.y + rowOffset
			spaceBelow := screenH - y - 2
			if spaceBelow < 1 {
				spaceBelow = 1
			}
			if maxRows > spaceBelow {
				maxRows = spaceBelow
			}
			if maxRows < 1 {
				maxRows = 1
			}
			if y+maxRows+2 > screenH {
				y = screenH - (maxRows + 2)
				if y < 0 {
					y = 0
				}
			}
		}
		if x < 0 {
			x = 0
		}
		if x+outerW > screenW {
			outerW = screenW - x
			if outerW < 3 {
				outerW = 3
			}
			rtuiMenuPlaceMetrics(&metrics, outerW-2)
		}
		if y < 0 {
			y = 0
		}
		pathIndex := w.menuPath[level]
		scrollStart := 0
		if pathIndex >= maxRows {
			scrollStart = pathIndex - maxRows + 1
		}
		if scrollStart > len(items)-maxRows {
			scrollStart = len(items) - maxRows
		}
		if scrollStart < 0 {
			scrollStart = 0
		}
		rect := rtuiRect{x: x, y: y, w: outerW, h: maxRows + 2}
		content := rtuiRect{x: x + 1, y: y + 1, w: outerW - 2, h: maxRows}
		popups = append(popups, rtuiMenuPopup{
			level:       level,
			items:       items,
			rect:        rect,
			content:     content,
			pathIndex:   pathIndex,
			scrollStart: scrollStart,
			maxRows:     maxRows,
			metrics:     metrics,
		})
	}
	return popups
}

func (r *rtuiRenderer) putMenuLabel(row, col int, item any, style rtuiStyle, clipX, clipY, clipW, clipH int) {
	display, _, mnemonicIndex, hasMnemonic := rtuiMenuItemLabelInfo(item)
	if display == "" {
		return
	}
	if !hasMnemonic || mnemonicIndex < 0 {
		r.putStyledTextClip(row, col, display, style, clipX, clipY, clipW, clipH)
		return
	}
	clusters := rtuiLineClusters(display)
	target := -1
	for i, c := range clusters {
		if mnemonicIndex >= c.start && mnemonicIndex < c.end {
			target = i
			break
		}
	}
	if target < 0 {
		r.putStyledTextClip(row, col, display, style, clipX, clipY, clipW, clipH)
		return
	}
	runes := []rune(display)
	prefix := string(runes[:clusters[target].start])
	marker := clusters[target].text
	suffix := string(runes[clusters[target].end:])
	prefixW := 0
	for i := 0; i < target; i++ {
		prefixW += clusters[i].width
	}
	x := col
	if prefix != "" {
		r.putStyledTextClip(row, x, prefix, style, clipX, clipY, clipW, clipH)
		x += prefixW
	}
	markerStyle := style
	markerStyle.attr |= rtuiAttrUnderline
	r.putStyledTextClip(row, x, marker, markerStyle, clipX, clipY, clipW, clipH)
	x += clusters[target].width
	if suffix != "" {
		r.putStyledTextClip(row, x, suffix, style, clipX, clipY, clipW, clipH)
	}
}

func (r *rtuiRenderer) drawMenubarWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	barStyle := theme.widgetStyle(w, w.styleRole)
	r.fillRect(content.x, content.y, content.w, content.h, barStyle)
	rects := rtuiMenuTopRects(w, theme)
	focused := w.id == r.focusID
	sel := w.selected
	if sel < 0 || sel >= len(w.items) {
		sel = 0
	}
	for i, item := range w.items {
		if i >= len(rects) {
			break
		}
		rect := rects[i]
		if rect.w <= 0 {
			continue
		}
		role := "button"
		if !rtuiMenuItemSelectable(item) {
			role = "disabled"
		} else if (w.open && i == sel) || (!w.open && focused && i == sel) {
			role = "button_focus"
		}
		style := theme.widgetStyle(w, role)
		clipped := rtuiIntersectRect(rect, content)
		if clipped.w > 0 && clipped.h > 0 {
			r.fillRect(clipped.x, clipped.y, clipped.w, clipped.h, style)
		}
		if rtuiMenuItemLabel(item) != "" {
			r.putMenuLabel(content.y, rect.x+1, item, style, content.x, content.y, content.w, content.h)
		}
	}
}

func (r *rtuiRenderer) drawMenubarOverlay(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	popups := rtuiMenuBuildPopups(w, theme, r.width, r.height)
	if len(popups) == 0 {
		return
	}
	panelStyle := theme.widgetStyle(w, "panel")
	panelBg := panelStyle.bg
	selectedStyle := theme.widgetStyle(w, "selected")
	focusedStyle := theme.widgetStyle(w, "focused")
	disabledStyle := theme.widgetStyle(w, "disabled")
	mutedStyle := theme.widgetStyle(w, "muted")
	borderStyle := theme.widgetStyle(w, "panel_border")
	if panelBg != 0 {
		disabledStyle.bg = panelBg
		mutedStyle.bg = panelBg
		borderStyle.bg = panelBg
	}
	chars := theme.borderStyle("panel")
	for pi, p := range popups {
		rect := p.rect
		if rect.x < 0 {
			rect.x = 0
		}
		if rect.y < 0 {
			rect.y = 0
		}
		if rect.x+rect.w > r.width {
			rect.w = r.width - rect.x
		}
		if rect.y+rect.h > r.height {
			rect.h = r.height - rect.y
		}
		if rect.w <= 0 || rect.h <= 0 {
			continue
		}
		r.fillRect(rect.x, rect.y, rect.w, rect.h, panelStyle)
		if rect.w >= 2 && rect.h >= 2 {
			top := chars.TL + strings.Repeat(chars.TM, rect.w-2) + chars.TR
			r.putStyledTextClip(rect.y, rect.x, top, borderStyle, rect.x, rect.y, rect.w, 1)
			bottom := chars.BL + strings.Repeat(chars.BM, rect.w-2) + chars.BR
			r.putStyledTextClip(rect.y+rect.h-1, rect.x, bottom, borderStyle, rect.x, rect.y+rect.h-1, rect.w, 1)
			for yy := rect.y + 1; yy < rect.y+rect.h-1; yy++ {
				r.putStyledTextClip(yy, rect.x, chars.LM, borderStyle, rect.x, yy, 1, 1)
				r.putStyledTextClip(yy, rect.x+rect.w-1, chars.RM, borderStyle, rect.x+rect.w-1, yy, 1, 1)
			}
		}
		for rowOffset := 0; rowOffset < p.maxRows; rowOffset++ {
			idx := p.scrollStart + rowOffset
			if idx >= len(p.items) {
				break
			}
			item := p.items[idx]
			y := p.content.y + rowOffset
			if y < p.content.y || y >= p.content.y+p.content.h {
				continue
			}
			if rtuiMenuItemSeparator(item) {
				r.fillRect(p.content.x, y, p.content.w, 1, panelStyle)
				if p.metrics.dividerGlyph != "" && p.content.w > 0 {
					line := strings.Repeat(p.metrics.dividerGlyph, p.content.w)
					r.putStyledTextClip(y, p.content.x, line, mutedStyle, p.content.x, y, p.content.w, 1)
				}
				continue
			}
			highlighted := idx == p.pathIndex
			rowStyle := panelStyle
			if highlighted {
				if pi == len(popups)-1 && w.id == r.focusID {
					rowStyle = focusedStyle
				} else {
					rowStyle = selectedStyle
				}
			}
			r.fillRect(p.content.x, y, p.content.w, 1, rowStyle)
			textStyle := rowStyle
			if !rtuiMenuItemEnabled(item) {
				textStyle = disabledStyle
			}
			check := ""
			if rtuiMenuItemChecked(item) {
				check = p.metrics.checkGlyph
			}
			if check != "" {
				r.putStyledTextClip(y, p.content.x+p.metrics.checkX, check, textStyle, p.content.x, y, p.content.w, 1)
			}
			r.putMenuLabel(y, p.content.x+p.metrics.labelX, item, textStyle, p.content.x, y, p.content.w, 1)
			if p.metrics.hasShortcut {
				if shortcut := rtuiMenuItemString(item, "shortcut"); shortcut != "" {
					style := textStyle
					if !highlighted && rtuiMenuItemEnabled(item) {
						style = mutedStyle
					}
					r.putStyledTextClip(y, p.content.x+p.metrics.shortcutX, shortcut, style, p.content.x, y, p.content.w, 1)
				}
			}
			if p.metrics.hasSub && len(rtuiMenuItemChildren(item)) > 0 {
				r.putStyledTextClip(y, p.content.x+p.metrics.arrowX, p.metrics.arrowGlyph, textStyle, p.content.x, y, p.content.w, 1)
			}
		}
	}
}

func rtuiSplitIsVertical(w *rtuiWidget) bool {
	if w == nil {
		return false
	}
	if w.kind == "splitter" {
		return w.orientation == "vertical"
	}
	return w.layout == "vertical"
}

func rtuiSplitAxis(vertical bool, r rtuiRect) (mainStart, mainLen, crossStart, crossLen int) {
	if vertical {
		return r.y, r.h, r.x, r.w
	}
	return r.x, r.w, r.y, r.h
}

func rtuiSplitChildBounds(child *rtuiWidget, vertical bool) (minMain, maxMain int) {
	if vertical {
		minMain = child.minHeight
		maxMain = child.maxHeight
	} else {
		minMain = child.minWidth
		maxMain = child.maxWidth
	}
	if minMain < 0 {
		minMain = 0
	}
	return minMain, maxMain
}

func rtuiSplitWeights(w *rtuiWidget, visible []*rtuiWidget) []float64 {
	weights := make([]float64, len(visible))
	total := 0.0
	for i, child := range visible {
		weight := 0.0
		for ci, c := range w.children {
			if c == child && ci < len(w.splitRatios) && w.splitRatios[ci] > 0 {
				weight = w.splitRatios[ci]
				break
			}
		}
		if weight <= 0 {
			weight = 1
		}
		weights[i] = weight
		total += weight
	}
	if total <= 0 && len(weights) > 0 {
		for i := range weights {
			weights[i] = 1
		}
	}
	return weights
}

func rtuiSplitAllocateSizes(visible []*rtuiWidget, weights []float64, available int, vertical bool) []int {
	n := len(visible)
	sizes := make([]int, n)
	if n == 0 {
		return sizes
	}
	if available < 0 {
		available = 0
	}
	totalWeight := 0.0
	for _, w := range weights {
		totalWeight += w
	}
	if totalWeight <= 0 {
		totalWeight = float64(n)
		for i := range weights {
			weights[i] = 1
		}
	}
	for i := range visible {
		sizes[i] = int(math.Round(float64(available) * weights[i] / totalWeight))
		minMain, maxMain := rtuiSplitChildBounds(visible[i], vertical)
		if sizes[i] < minMain {
			sizes[i] = minMain
		}
		if maxMain > 0 && sizes[i] > maxMain {
			sizes[i] = maxMain
		}
		if sizes[i] < 0 {
			sizes[i] = 0
		}
	}
	sum := 0
	for _, s := range sizes {
		sum += s
	}
	for sum > available {
		largest := -1
		for i := range sizes {
			if sizes[i] > 0 && (largest < 0 || sizes[i] > sizes[largest]) {
				largest = i
			}
		}
		if largest < 0 {
			break
		}
		sizes[largest]--
		sum--
	}
	for sum < available {
		added := false
		for i := range sizes {
			_, maxMain := rtuiSplitChildBounds(visible[i], vertical)
			if maxMain > 0 && sizes[i] >= maxMain {
				continue
			}
			sizes[i]++
			sum++
			added = true
			if sum >= available {
				break
			}
		}
		if !added {
			break
		}
	}
	return sizes
}

func rtuiLayoutSplitWidget(w *rtuiWidget, content rtuiRect, theme *rtuiTheme, visible []*rtuiWidget) bool {
	if len(visible) == 0 {
		return true
	}
	vertical := w.orientation == "vertical"
	gaps := len(visible) - 1
	mainStart, mainLen, crossStart, crossLen := rtuiSplitAxis(vertical, content)
	available := mainLen - gaps
	if available < 0 {
		available = 0
	}
	weights := rtuiSplitWeights(w, visible)
	sizes := rtuiSplitAllocateSizes(visible, weights, available, vertical)
	pos := mainStart
	for i, child := range visible {
		main := sizes[i]
		if vertical {
			child.rect = rtuiRect{x: crossStart, y: pos, w: crossLen, h: main}
		} else {
			child.rect = rtuiRect{x: pos, y: crossStart, w: main, h: crossLen}
		}
		rtuiLayoutWidget(child, theme)
		pos += main
		if i < len(visible)-1 {
			pos++
		}
	}
	return true
}

func rtuiSplitDividerRect(w *rtuiWidget, idx int) (rtuiRect, bool) {
	visible := make([]*rtuiWidget, 0, len(w.children))
	for _, child := range w.children {
		if !child.hidden {
			visible = append(visible, child)
		}
	}
	if idx < 0 || idx >= len(visible)-1 {
		return rtuiRect{}, false
	}
	left := visible[idx]
	right := visible[idx+1]
	if w.orientation == "vertical" {
		y := left.rect.y + left.rect.h
		h := right.rect.y - y
		if h < 1 {
			h = 1
		}
		return rtuiRect{x: left.rect.x, y: y, w: left.rect.w, h: h}, true
	}
	x := left.rect.x + left.rect.w
	width := right.rect.x - x
	if width < 1 {
		width = 1
	}
	return rtuiRect{x: x, y: left.rect.y, w: width, h: left.rect.h}, true
}

func rtuiSplitDividerAtPoint(w *rtuiWidget, x, y int) int {
	if w == nil || w.kind != "splitter" || !w.resizable {
		return -1
	}
	for i := 0; i < len(w.children)-1; i++ {
		rect, ok := rtuiSplitDividerRect(w, i)
		if !ok {
			continue
		}
		if x >= rect.x && x < rect.x+rect.w && y >= rect.y && y < rect.y+rect.h {
			return i
		}
	}
	return -1
}

func rtuiSplitVisibleChildren(w *rtuiWidget) []*rtuiWidget {
	out := make([]*rtuiWidget, 0, len(w.children))
	for _, child := range w.children {
		if !child.hidden {
			out = append(out, child)
		}
	}
	return out
}

func rtuiSplitCurrentSizes(w *rtuiWidget, visible []*rtuiWidget) []int {
	sizes := make([]int, len(visible))
	vertical := rtuiSplitIsVertical(w)
	for i, child := range visible {
		if vertical {
			sizes[i] = child.rect.h
		} else {
			sizes[i] = child.rect.w
		}
	}
	return sizes
}

func rtuiSplitStoreSizes(w *rtuiWidget, visible []*rtuiWidget, sizes []int) {
	total := 0
	for _, s := range sizes {
		if s > 0 {
			total += s
		}
	}
	if total <= 0 {
		return
	}
	ratios := make([]float64, len(w.children))
	for ci := range w.children {
		ratios[ci] = 1
	}
	for vi, child := range visible {
		for ci, c := range w.children {
			if c == child {
				if sizes[vi] > 0 {
					ratios[ci] = float64(sizes[vi]) / float64(total)
				} else {
					ratios[ci] = 0.0001
				}
				break
			}
		}
	}
	w.splitRatios = ratios
}

func rtuiSplitSyncRatiosFromGeometry(w *rtuiWidget, theme *rtuiTheme) {
	if w == nil || w.kind != "splitter" {
		return
	}
	visible := rtuiSplitVisibleChildren(w)
	sizes := rtuiSplitCurrentSizes(w, visible)
	total := 0
	for _, s := range sizes {
		if s > 0 {
			total += s
		}
	}
	if total > 0 {
		rtuiSplitStoreSizes(w, visible, sizes)
	}
}

func rtuiSplitApplyDelta(w *rtuiWidget, baseSizes []int, divider int, delta int, linked bool) []int {
	visible := rtuiSplitVisibleChildren(w)
	n := len(visible)
	sizes := append([]int(nil), baseSizes...)
	if divider < 0 || divider >= n-1 || len(sizes) != n {
		return sizes
	}
	mins := make([]int, n)
	maxs := make([]int, n)
	for i, child := range visible {
		mins[i], maxs[i] = rtuiSplitChildBounds(child, rtuiSplitIsVertical(w))
	}
	left := sizes[divider]
	right := sizes[divider+1]
	leftNew := left + delta
	rightNew := right - delta
	if mins[divider] > leftNew {
		leftNew = mins[divider]
	}
	if maxs[divider] > 0 && leftNew > maxs[divider] {
		leftNew = maxs[divider]
	}
	if mins[divider+1] > rightNew {
		rightNew = mins[divider+1]
	}
	if maxs[divider+1] > 0 && rightNew > maxs[divider+1] {
		rightNew = maxs[divider+1]
	}
	sizes[divider] = leftNew
	sizes[divider+1] = rightNew
	remaining := (left + right) - (leftNew + rightNew)
	if linked && remaining != 0 {
		if remaining > 0 {
			for i := divider + 2; i < n && remaining > 0; i++ {
				room := sizes[i] - mins[i]
				if room <= 0 {
					continue
				}
				move := remaining
				if move > room {
					move = room
				}
				sizes[i] -= move
				sizes[divider] += move
				remaining -= move
			}
		} else {
			need := -remaining
			for i := divider - 1; i >= 0 && need > 0; i-- {
				room := sizes[i] - mins[i]
				if room <= 0 {
					continue
				}
				move := need
				if move > room {
					move = room
				}
				sizes[i] -= move
				sizes[divider+1] += move
				need -= move
			}
		}
	}
	return sizes
}

type rtuiTileRow struct {
	children []*rtuiWidget
	height   int
	weight   float64
}

func rtuiPanelRows(w *rtuiWidget) []rtuiTileRow {
	rows := []rtuiTileRow{}
	if w == nil {
		return rows
	}
	for _, child := range w.children {
		if child.hidden || child.floating {
			continue
		}
		if len(rows) == 0 || child.tileBreak {
			weight := child.tileRowWeight
			if weight <= 0 {
				weight = 1
			}
			rows = append(rows, rtuiTileRow{children: []*rtuiWidget{child}, height: child.tileRowHeight, weight: weight})
			continue
		}
		ri := len(rows) - 1
		rows[ri].children = append(rows[ri].children, child)
		if rows[ri].height <= 0 && child.tileRowHeight > 0 {
			rows[ri].height = child.tileRowHeight
		}
	}
	return rows
}

func rtuiPanelApplyRows(w *rtuiWidget, rows []rtuiTileRow) {
	if w == nil {
		return
	}
	nonTiled := []*rtuiWidget{}
	for _, child := range w.children {
		if child.hidden || child.floating {
			nonTiled = append(nonTiled, child)
		}
	}
	children := []*rtuiWidget{}
	for _, row := range rows {
		if len(row.children) == 0 {
			continue
		}
		weight := row.weight
		if weight <= 0 {
			weight = 1
		}
		for i, child := range row.children {
			child.tileBreak = i == 0
			child.tileRowHeight = row.height
			child.tileRowWeight = weight
			children = append(children, child)
		}
	}
	children = append(children, nonTiled...)
	w.children = children
}

func rtuiPanelFloatingChildren(w *rtuiWidget) []*rtuiWidget {
	out := []*rtuiWidget{}
	if w == nil {
		return out
	}
	for _, child := range w.children {
		if child.hidden || !child.floating {
			continue
		}
		out = append(out, child)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].floatZ == out[j].floatZ {
			return out[i].id < out[j].id
		}
		return out[i].floatZ < out[j].floatZ
	})
	return out
}

func rtuiPanelNextFloatZ(area *rtuiWidget) int {
	max := 0
	if area != nil {
		for _, child := range area.children {
			if child.floating && !child.hidden && child.floatZ > max {
				max = child.floatZ
			}
		}
	}
	return max + 1
}

func rtuiClampFloatRect(area, panel *rtuiWidget, theme *rtuiTheme, x, y, width, height int) (int, int, int, int) {
	if area == nil || panel == nil || theme == nil {
		return x, y, width, height
	}
	content := area.contentRect(theme)
	if content.w <= 0 || content.h <= 0 {
		return 1, 1, 1, 1
	}
	minW := panel.minWidth
	if minW < 4 {
		minW = 4
	}
	if minW > content.w {
		minW = content.w
	}
	minH := panel.minHeight
	if minH < 3 {
		minH = 3
	}
	if minH > content.h {
		minH = content.h
	}
	if width <= 0 {
		width = content.w / 2
		if width < minW {
			width = minW
		}
	}
	if height <= 0 {
		height = content.h / 2
		if height < minH {
			height = minH
		}
	}
	if width > content.w {
		width = content.w
	}
	if height > content.h {
		height = content.h
	}
	if width < minW {
		width = minW
	}
	if height < minH {
		height = minH
	}
	if x < 1 {
		x = 1
	}
	if y < 1 {
		y = 1
	}
	if x+width-1 > content.w {
		x = content.w - width + 1
	}
	if y+height-1 > content.h {
		y = content.h - height + 1
	}
	if x < 1 {
		x = 1
	}
	if y < 1 {
		y = 1
	}
	return x, y, width, height
}

func rtuiLayoutFloatingPanel(area, child *rtuiWidget, content rtuiRect, theme *rtuiTheme) {
	if area == nil || child == nil || child.hidden || !child.floating {
		return
	}
	fx, fy, fw, fh := rtuiClampFloatRect(area, child, theme, child.floatX, child.floatY, child.floatWidth, child.floatHeight)
	child.floatX = fx
	child.floatY = fy
	child.floatWidth = fw
	child.floatHeight = fh
	child.rect = rtuiRect{x: content.x + fx - 1, y: content.y + fy - 1, w: fw, h: fh}
	rtuiLayoutWidget(child, theme)
}

func rtuiPanelRowSpan(child *rtuiWidget) int {
	if child == nil || child.tileRowSpan < 1 {
		return 1
	}
	return child.tileRowSpan
}

type rtuiPanelPlacement struct {
	child *rtuiWidget
	col   int
	span  int
}

func rtuiPanelLayoutHasSpan(w *rtuiWidget) bool {
	if w == nil {
		return false
	}
	for _, child := range w.children {
		if !child.hidden && !child.floating && rtuiPanelRowSpan(child) > 1 {
			return true
		}
	}
	return false
}

func rtuiPanelSpanGroup(root []int, i int) int {
	for root[i] != i {
		root[i] = root[root[i]]
		i = root[i]
	}
	return i
}

func rtuiPanelSpanUnion(root []int, a, b int) {
	ra := rtuiPanelSpanGroup(root, a)
	rb := rtuiPanelSpanGroup(root, b)
	if ra != rb {
		root[rb] = ra
	}
}

func rtuiPanelSpanEffectiveWeight(child *rtuiWidget) float64 {
	if child == nil {
		return 1
	}
	if child.flex > 0 {
		return child.flex
	}
	if child.expand {
		return 1
	}
	if child.width > 0 {
		return float64(child.width)
	}
	return 1
}

func rtuiLayoutPanelAreaSpannedRows(w *rtuiWidget, content rtuiRect, theme *rtuiTheme, rows []rtuiTileRow, spacing, rowGap int, heights []int) {
	if w == nil || len(rows) == 0 {
		return
	}
	n := len(rows)
	placements := make([][]rtuiPanelPlacement, n)
	maxColsRow := make([]int, n)
	blockedUntil := map[int]int{}
	root := make([]int, n)
	for i := range root {
		root[i] = i
	}
	for ri, row := range rows {
		nextCol := 0
		for _, child := range row.children {
			span := rtuiPanelRowSpan(child)
			for {
				if until, ok := blockedUntil[nextCol]; !ok || until < ri {
					break
				}
				nextCol++
			}
			placements[ri] = append(placements[ri], rtuiPanelPlacement{child: child, col: nextCol, span: span})
			if span > 1 {
				blockedUntil[nextCol] = ri + span - 1
				for r := ri + 1; r <= ri+span-1 && r < n; r++ {
					rtuiPanelSpanUnion(root, ri, r)
				}
			}
			if nextCol+1 > maxColsRow[ri] {
				maxColsRow[ri] = nextCol + 1
			}
			nextCol++
		}
	}
	groupMaxCols := map[int]int{}
	for ri := range rows {
		g := rtuiPanelSpanGroup(root, ri)
		if maxColsRow[ri] > groupMaxCols[g] {
			groupMaxCols[g] = maxColsRow[ri]
		}
	}
	groupColWeights := map[int][]float64{}
	groupColSet := map[int][]bool{}
	for ri := range rows {
		g := rtuiPanelSpanGroup(root, ri)
		maxCols := groupMaxCols[g]
		if maxCols < 1 {
			maxCols = 1
		}
		if _, ok := groupColWeights[g]; !ok {
			groupColWeights[g] = make([]float64, maxCols)
			groupColSet[g] = make([]bool, maxCols)
		}
		for _, p := range placements[ri] {
			if p.col >= maxCols {
				continue
			}
			if !groupColSet[g][p.col] {
				groupColWeights[g][p.col] = rtuiPanelSpanEffectiveWeight(p.child)
				groupColSet[g][p.col] = true
			}
		}
	}
	groupColSizes := map[int][]int{}
	for g, weights := range groupColWeights {
		maxCols := groupMaxCols[g]
		if maxCols < 1 {
			maxCols = 1
		}
		avail := content.w - spacing*(maxCols-1)
		if avail < 0 {
			avail = 0
		}
		total := 0.0
		for i := range weights {
			if weights[i] <= 0 {
				weights[i] = 1
			}
			total += weights[i]
		}
		if total <= 0 {
			total = float64(maxCols)
		}
		sizes := make([]int, maxCols)
		cum := 0.0
		prev := 0
		for c := 0; c < maxCols; c++ {
			wgt := weights[c]
			if wgt <= 0 {
				wgt = 1
			}
			cum += wgt
			target := int(math.Round(float64(avail) * cum / total))
			size := target - prev
			prev = target
			if size < 1 {
				size = 1
			}
			sizes[c] = size
		}
		groupColSizes[g] = sizes
	}
	rowY := make([]int, n)
	y := content.y
	if w.scrollable {
		y -= w.scroll
	}
	for ri := range rows {
		rowY[ri] = y
		y += heights[ri] + rowGap
	}
	for ri := range rows {
		g := rtuiPanelSpanGroup(root, ri)
		sizes := groupColSizes[g]
		for _, p := range placements[ri] {
			if p.col >= len(sizes) {
				continue
			}
			x := content.x
			for c := 0; c < p.col && c < len(sizes); c++ {
				x += sizes[c] + spacing
			}
			endRow := ri + p.span - 1
			if endRow >= n {
				endRow = n - 1
			}
			height := 0
			for r := ri; r <= endRow; r++ {
				height += heights[r]
				if r < endRow {
					height += rowGap
				}
			}
			p.child.rect = rtuiRect{x: x, y: rowY[ri], w: sizes[p.col], h: height}
			rtuiLayoutWidget(p.child, theme)
		}
	}
}

func rtuiPanelRowMinHeight(row rtuiTileRow) int {
	height := 0
	for _, child := range row.children {
		if child.minHeight > height {
			height = child.minHeight
		}
	}
	if height < 1 {
		height = 1
	}
	return height
}

func rtuiPanelRowHeight(row rtuiTileRow, fallback int) int {
	height := row.height
	if height <= 0 {
		height = fallback
	}
	if height <= 0 {
		for _, child := range row.children {
			if child.height > height {
				height = child.height
			}
		}
	}
	if height <= 0 {
		height = 5
	}
	minHeight := rtuiPanelRowMinHeight(row)
	if height < minHeight {
		height = minHeight
	}
	return height
}

func rtuiPanelAllocateRowHeights(rows []rtuiTileRow, available int) []int {
	n := len(rows)
	sizes := make([]int, n)
	if n == 0 {
		return sizes
	}
	if available < 0 {
		available = 0
	}
	totalWeight := 0.0
	for _, row := range rows {
		w := row.weight
		if w <= 0 {
			w = 1
		}
		totalWeight += w
	}
	if totalWeight <= 0 {
		totalWeight = float64(n)
	}
	mins := make([]int, n)
	minSum := 0
	for i, row := range rows {
		mins[i] = rtuiPanelRowMinHeight(row)
		minSum += mins[i]
	}
	if minSum >= available {
		for i := range sizes {
			sizes[i] = mins[i]
		}
		return sizes
	}
	cum := 0.0
	prev := 0
	for i, row := range rows {
		w := row.weight
		if w <= 0 {
			w = 1
		}
		cum += w
		target := int(math.Round(float64(available) * cum / totalWeight))
		size := target - prev
		prev = target
		if size < mins[i] {
			size = mins[i]
		}
		sizes[i] = size
	}
	sum := 0
	for _, size := range sizes {
		sum += size
	}
	for sum > available {
		largest := -1
		for i := range sizes {
			if sizes[i] > mins[i] && (largest < 0 || sizes[i] > sizes[largest]) {
				largest = i
			}
		}
		if largest < 0 {
			break
		}
		sizes[largest]--
		sum--
	}
	for sum < available {
		added := false
		for i := range sizes {
			sizes[i]++
			sum++
			added = true
			if sum >= available {
				break
			}
		}
		if !added {
			break
		}
	}
	return sizes
}

func rtuiPanelRowWidths(children []*rtuiWidget, available, spacing int) []int {
	n := len(children)
	sizes := make([]int, n)
	if n == 0 {
		return sizes
	}
	gaps := spacing * (n - 1)
	if gaps < 0 {
		gaps = 0
	}
	budget := available - gaps
	if budget < 0 {
		budget = 0
	}
	fixed := 0
	totalWeight := 0.0
	weights := make([]float64, n)
	for i, child := range children {
		weight := 0.0
		if child.flex > 0 {
			weight = child.flex
		} else if child.expand {
			weight = 1
		} else if child.width > 0 || child.widthPct > 0 {
			main := child.width
			if main <= 0 && child.widthPct > 0 {
				main = int(float64(budget)*child.widthPct/100.0 + 0.5)
			}
			main = rtuiClampMainSize(child, main, true)
			if main > budget {
				main = budget
			}
			sizes[i] = main
			fixed += main
			continue
		} else {
			weight = 1
		}
		weights[i] = weight
		totalWeight += weight
	}
	remaining := budget - fixed
	if remaining < 0 {
		remaining = 0
	}
	if totalWeight > 0 {
		cum := 0.0
		prev := 0
		for i, child := range children {
			if weights[i] <= 0 {
				continue
			}
			cum += weights[i]
			target := int(math.Round(float64(remaining) * cum / totalWeight))
			main := target - prev
			prev = target
			main = rtuiClampMainSize(child, main, true)
			if main > budget {
				main = budget
			}
			if main < 0 {
				main = 0
			}
			sizes[i] = main
		}
	}
	return sizes
}

func rtuiLayoutPanelAreaWidget(w *rtuiWidget, content rtuiRect, theme *rtuiTheme, visible []*rtuiWidget) bool {
	rows := rtuiPanelRows(w)
	if len(rows) > 0 {
		rowGap := w.rowSpacing
		if rowGap < 0 {
			rowGap = 0
		}
		spacing := w.spacing
		if spacing < 0 {
			spacing = 0
		}
		heights := make([]int, len(rows))
		if w.scrollable {
			total := 0
			for i, row := range rows {
				heights[i] = rtuiPanelRowHeight(row, 0)
				total += heights[i]
				if i < len(rows)-1 {
					total += rowGap
				}
			}
			w.scrollMax = total - content.h
			if w.scrollMax < 0 {
				w.scrollMax = 0
			}
			if w.scroll > w.scrollMax {
				w.scroll = w.scrollMax
			}
			if w.scroll < 0 {
				w.scroll = 0
			}
		} else {
			w.scrollMax = 0
			if w.scroll != 0 {
				w.scroll = 0
			}
			available := content.h - rowGap*(len(rows)-1)
			if available < 0 {
				available = 0
			}
			heights = rtuiPanelAllocateRowHeights(rows, available)
		}
		if rtuiPanelLayoutHasSpan(w) {
			rtuiLayoutPanelAreaSpannedRows(w, content, theme, rows, spacing, rowGap, heights)
		} else {
			y := content.y
			if w.scrollable {
				y -= w.scroll
			}
			for ri, row := range rows {
				rowH := heights[ri]
				widths := rtuiPanelRowWidths(row.children, content.w, spacing)
				x := content.x
				for ci, child := range row.children {
					child.rect = rtuiRect{x: x, y: y, w: widths[ci], h: rowH}
					rtuiLayoutWidget(child, theme)
					x += widths[ci] + spacing
				}
				y += rowH + rowGap
			}
		}
	} else {
		w.scrollMax = 0
		if w.scroll != 0 {
			w.scroll = 0
		}
	}
	for _, child := range w.children {
		if child.hidden || !child.floating {
			continue
		}
		rtuiLayoutFloatingPanel(w, child, content, theme)
	}
	return true
}

func rtuiLayoutAdvancedWidget(w *rtuiWidget, content rtuiRect, theme *rtuiTheme, visible []*rtuiWidget) bool {
	layoutKind := w.kind
	if layoutKind == "root" && (w.layout == "grid" || w.layout == "dock") {
		layoutKind = w.layout
	}
	switch layoutKind {
	case "panel_area":
		return rtuiLayoutPanelAreaWidget(w, content, theme, visible)
	case "grid", "dock":
		return rtuiLayoutStage7Widget(w, content, theme, visible)
	case "splitter":
		return rtuiLayoutSplitWidget(w, content, theme, visible)
	case "scroll_view":
		total := 0
		heights := make([]int, len(visible))
		for i, child := range visible {
			h := child.height
			if child.flex > 0 {
				h = int(math.Round(child.flex))
			} else if h <= 0 {
				pref := rtuiPreferredHeight(child)
				if pref <= 0 && child.expand {
					pref = content.h
				}
				if pref <= 0 {
					pref = 1
				}
				h = pref
			}
			if h < child.minHeight {
				h = child.minHeight
			}
			if h < 1 {
				h = 1
			}
			heights[i] = h
			total += h
			if i > 0 {
				total += w.spacing
			}
		}
		w.scrollMax = total - content.h
		if w.scrollMax < 0 {
			w.scrollMax = 0
		}
		if w.scroll > w.scrollMax {
			w.scroll = w.scrollMax
		}
		if w.scroll < 0 {
			w.scroll = 0
		}
		y := content.y - w.scroll
		for i, child := range visible {
			h := heights[i]
			cross := child.width
			autoCross := cross <= 0
			if autoCross {
				cross = content.w
			}
			if cross < child.minWidth && child.minWidth <= content.w {
				cross = child.minWidth
			}
			if cross > content.w {
				cross = content.w
			}
			if cross < 0 {
				cross = 0
			}
			x := content.x
			if !autoCross && cross < content.w {
				switch child.align {
				case "center":
					x += (content.w - cross) / 2
				case "right":
					x += content.w - cross
				}
			}
			child.rect = rtuiRect{x: x, y: y, w: cross, h: h}
			rtuiLayoutWidget(child, theme)
			y += h + w.spacing
		}
		return true
	case "tabs":
		rtuiTabsClampSelected(w)
		_, body := rtuiTabsContent(w, theme)
		for i, child := range w.children {
			if child.hidden || i != w.selected {
				child.rect = rtuiRect{}
				continue
			}
			child.rect = body
			rtuiLayoutWidget(child, theme)
		}
		return true
	case "split_pane":
		if len(visible) == 0 {
			return true
		}
		first := visible[0]
		var second *rtuiWidget
		if len(visible) > 1 {
			second = visible[1]
		}
		ratio := w.ratio
		if ratio < 0 {
			ratio = 0
		}
		if ratio > 1 {
			ratio = 1
		}
		if w.orientation == "vertical" {
			split := int(float64(content.h) * ratio)
			if split < 0 {
				split = 0
			}
			if second != nil && split >= content.h {
				split = content.h - 1
			}
			if split < 0 {
				split = 0
			}
			first.rect = rtuiRect{x: content.x, y: content.y, w: content.w, h: split}
			rtuiLayoutWidget(first, theme)
			if second != nil {
				rem := content.h - split - 1
				if rem < 0 {
					rem = 0
				}
				second.rect = rtuiRect{x: content.x, y: content.y + split + 1, w: content.w, h: rem}
				rtuiLayoutWidget(second, theme)
			}
		} else {
			split := int(float64(content.w) * ratio)
			if split < 0 {
				split = 0
			}
			if second != nil && split >= content.w {
				split = content.w - 1
			}
			if split < 0 {
				split = 0
			}
			first.rect = rtuiRect{x: content.x, y: content.y, w: split, h: content.h}
			rtuiLayoutWidget(first, theme)
			if second != nil {
				rem := content.w - split - 1
				if rem < 0 {
					rem = 0
				}
				second.rect = rtuiRect{x: content.x + split + 1, y: content.y, w: rem, h: content.h}
				rtuiLayoutWidget(second, theme)
			}
		}
		return true
	}
	return false
}

func rtuiWidgetDescendantOf(w, ancestor *rtuiWidget) bool {
	if w == nil || ancestor == nil {
		return false
	}
	for p := w; p != nil; p = p.parent {
		if p == ancestor {
			return true
		}
	}
	return false
}

func (s *rtuiSession) activeModalLocked() *rtuiWidget {
	var top *rtuiWidget
	if s.root == nil {
		return nil
	}
	var walk func(*rtuiWidget)
	walk = func(w *rtuiWidget) {
		if w == nil || w.hidden || !w.enabled {
			return
		}
		if w.kind == "modal" {
			top = w
		}
		for _, child := range w.children {
			walk(child)
		}
	}
	walk(s.root)
	return top
}

func (s *rtuiSession) afterModalChangeLocked(beforeTop *rtuiWidget) {
	afterTop := s.activeModalLocked()
	if beforeTop == afterTop {
		return
	}
	if beforeTop != nil {
		if prev, ok := s.modalPrevFocus[beforeTop.id]; ok {
			delete(s.modalPrevFocus, beforeTop.id)
			s.focusID = -1
			if w, exists := s.widgets[prev]; exists && s.widgetFocusableLocked(w) {
				s.focusID = prev
			}
		}
	}
	if afterTop != nil {
		if _, exists := s.modalPrevFocus[afterTop.id]; !exists {
			saved := s.focusID
			if saved >= 0 {
				if w, ok := s.widgets[saved]; ok && rtuiWidgetDescendantOf(w, afterTop) {
					saved = -1
				}
			}
			s.modalPrevFocus[afterTop.id] = saved
		}
		if s.focusID < 0 {
			s.ensureFocusLocked()
		} else if w, ok := s.widgets[s.focusID]; !ok || !s.widgetFocusableLocked(w) {
			s.focusID = -1
			s.ensureFocusLocked()
		}
	} else {
		s.ensureFocusLocked()
	}
	s.renderDirty = true
}

func (r *rtuiRenderer) drawPanelAreaScrollbar(w *rtuiWidget, theme *rtuiTheme, content rtuiRect) {
	if w == nil || theme == nil || w.scrollMax <= 0 || content.w <= 0 {
		return
	}
	track := theme.glyphs["scrollbar_track"]
	if track == "" {
		track = "░"
	}
	thumbGlyph := theme.glyphs["scrollbar_thumb"]
	if thumbGlyph == "" {
		thumbGlyph = "█"
	}
	style := theme.widgetStyle(w, "muted")
	thumbH := content.h * content.h / (content.h + w.scrollMax)
	if thumbH < 1 {
		thumbH = 1
	}
	if thumbH > content.h {
		thumbH = content.h
	}
	thumbStart := 0
	if w.scrollMax > 0 {
		thumbStart = w.scroll * (content.h - thumbH) / w.scrollMax
	}
	for row := 0; row < content.h; row++ {
		glyph := track
		if row >= thumbStart && row < thumbStart+thumbH {
			glyph = thumbGlyph
		}
		r.putStyledTextClip(content.y+row, content.x+content.w-1, glyph, style, content.x+content.w-1, content.y+row, 1, 1)
	}
}

func (r *rtuiRenderer) drawAdvancedContainerWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	switch w.kind {
	case "scroll_view":
		content := rtuiIntersectRect(w.contentRect(theme), clip)
		if content.w <= 0 || content.h <= 0 {
			return
		}
		for _, child := range w.children {
			r.drawWidgetTree(child, theme, content)
		}
		r.drawPanelAreaScrollbar(w, theme, content)
	case "panel_area":
		content := rtuiIntersectRect(w.contentRect(theme), clip)
		if content.w <= 0 || content.h <= 0 {
			return
		}
		for _, child := range w.children {
			if child.floating {
				continue
			}
			r.drawWidgetTree(child, theme, content)
		}
		for _, child := range rtuiPanelFloatingChildren(w) {
			r.drawWidgetTree(child, theme, content)
		}
		r.drawPanelAreaScrollbar(w, theme, content)
	case "tabs":
		content, body := rtuiTabsContent(w, theme)
		contentClip := rtuiIntersectRect(content, clip)
		if contentClip.w <= 0 || contentClip.h <= 0 {
			return
		}
		labels := w.tabsLabels()
		baseStyle := theme.widgetStyle(w, w.styleRole)
		selStyle := theme.widgetStyle(w, "selected")
		x := content.x
		for i, raw := range labels {
			if x >= content.x+content.w {
				break
			}
			label := fmt.Sprint(raw)
			style := baseStyle
			if i == w.selected {
				style = selStyle
			}
			width := rtuiLineDisplayWidth(label)
			r.putStyledTextClip(content.y, x, label, style, content.x, content.y, content.w, 1)
			x += width
			if i < len(labels)-1 {
				r.putStyledTextClip(content.y, x, " │ ", baseStyle, content.x, content.y, content.w, 1)
				x += 3
			}
		}
		if w.selected >= 0 && w.selected < len(w.children) {
			child := w.children[w.selected]
			r.drawWidgetTree(child, theme, rtuiIntersectRect(body, clip))
		}
	case "splitter":
		content := rtuiIntersectRect(w.contentRect(theme), clip)
		if content.w <= 0 || content.h <= 0 {
			return
		}
		for _, child := range w.children {
			r.drawWidgetTree(child, theme, content)
		}
		dividers := len(rtuiSplitVisibleChildren(w)) - 1
		glyph := theme.glyphs["divider_v"]
		if w.orientation == "vertical" {
			glyph = theme.glyphs["divider_h"]
		}
		if glyph == "" {
			if w.orientation == "vertical" {
				glyph = "─"
			} else {
				glyph = "│"
			}
		}
		role := "panel_border"
		if w.resizable && (w.id == r.hoverID || w.id == r.pressedID) {
			role = "focused"
		}
		style := theme.widgetStyle(w, role)
		for i := 0; i < dividers; i++ {
			rect, ok := rtuiSplitDividerRect(w, i)
			if !ok {
				continue
			}
			clipped := rtuiIntersectRect(rect, content)
			if clipped.w <= 0 || clipped.h <= 0 {
				continue
			}
			for yy := clipped.y; yy < clipped.y+clipped.h; yy++ {
				for xx := clipped.x; xx < clipped.x+clipped.w; xx++ {
					r.putStyledTextClip(yy, xx, glyph, style, clipped.x, clipped.y, clipped.w, clipped.h)
				}
			}
		}
	case "split_pane":
		content := rtuiIntersectRect(w.contentRect(theme), clip)
		if content.w <= 0 || content.h <= 0 {
			return
		}
		for i, child := range w.children {
			if i > 1 {
				break
			}
			r.drawWidgetTree(child, theme, content)
		}
		style := theme.widgetStyle(w, "panel_border")
		if len(w.children) >= 2 && !w.children[0].hidden && !w.children[1].hidden {
			if w.orientation == "vertical" {
				row := content.y + w.children[0].rect.h
				if row >= content.y && row < content.y+content.h {
					r.putStyledTextClip(row, content.x, "─", style, content.x, row, content.w, 1)
				}
			} else {
				col := content.x + w.children[0].rect.w
				if col >= content.x && col < content.x+content.w {
					for row := content.y; row < content.y+content.h; row++ {
						r.putStyledTextClip(row, col, "│", style, col, row, 1, 1)
					}
				}
			}
		}
	}
}

func rtuiSanitizeSingleLine(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\n', '\r', '\t':
			b.WriteByte(' ')
		default:
			if r >= 0x20 && r != 0x7f && !unicode.IsControl(r) {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func rtuiSanitizeMultiline(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteByte('\n')
		case '\t':
			b.WriteString("    ")
		default:
			if r >= 0x20 && r != 0x7f && !unicode.IsControl(r) {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func (r *rtuiRenderer) drawStatusBarWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	style := theme.widgetStyle(w, w.styleRole)
	r.fillRect(content.x, content.y, content.w, content.h, style)
	if w.text != "" {
		r.putStyledTextClip(content.y, content.x, w.text, style, content.x, content.y, content.w, content.h)
	}
	if w.detail != "" {
		dw := rtuiLineDisplayWidth(w.detail)
		x := content.x + content.w - dw
		if x < content.x {
			x = content.x
		}
		r.putStyledTextClip(content.y, x, w.detail, style, x, content.y, content.x+content.w-x, content.h)
	}
}

func (r *rtuiRenderer) drawInputWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	baseRole := w.styleRole
	if !w.enabled {
		baseRole = "disabled"
	}
	baseStyle := theme.widgetStyle(w, baseRole)
	cursorStyle := theme.widgetStyle(w, "cursor")
	selectedStyle := theme.widgetStyle(w, "selected")
	placeholderStyle := theme.widgetStyle(w, "muted")
	if w.text == "" {
		if w.placeholder != "" && w.id != r.focusID {
			r.putStyledTextClip(content.y, content.x, w.placeholder, placeholderStyle, content.x, content.y, content.w, 1)
		}
		if w.id == r.focusID && w.enabled {
			r.putStyledTextClip(content.y, content.x, " ", cursorStyle, content.x, content.y, content.w, 1)
		}
		return
	}
	runes := []rune(w.text)
	displayText := w.text
	if w.masked {
		displayText = rtuiMaskedText(w.text)
	}
	cursor := w.inputCursor
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(runes) {
		cursor = len(runes)
	}
	lo, hi := cursor, cursor
	if w.inputSelect >= 0 {
		a := w.inputSelect
		if a < 0 {
			a = 0
		}
		if a > len(runes) {
			a = len(runes)
		}
		if a < cursor {
			lo, hi = a, cursor
		} else {
			lo, hi = cursor, a
		}
	}
	cursorDisplay := rtuiTextDisplayCol(displayText, cursor)
	totalDisplay := rtuiTextDisplayCol(displayText, len(runes))
	startDisplay := 0
	if totalDisplay > content.w && cursorDisplay >= content.w {
		startDisplay = cursorDisplay - content.w + 1
	}
	col := 0
	for _, c := range rtuiLineClusters(displayText) {
		ccol := col
		col += c.width
		if ccol+c.width <= startDisplay {
			continue
		}
		x := content.x + ccol - startDisplay
		if x >= content.x+content.w {
			break
		}
		style := baseStyle
		if w.inputSelect >= 0 && lo < hi && c.start < hi && c.end > lo {
			style = selectedStyle
		}
		if w.id == r.focusID && w.enabled && cursor >= c.start && cursor < c.end {
			style = cursorStyle
		}
		r.putStyledTextClip(content.y, x, c.text, style, content.x, content.y, content.w, 1)
	}
	if w.id == r.focusID && w.enabled && cursor >= len(runes) {
		cpos := cursorDisplay - startDisplay
		if cpos >= 0 && cpos < content.w {
			r.putStyledTextClip(content.y, content.x+cpos, " ", cursorStyle, content.x, content.y, content.w, 1)
		}
	}
}

func (r *rtuiRenderer) selectionStyleRole(w *rtuiWidget) string {
	if w == nil || !w.enabled {
		return "disabled"
	}
	if r != nil && w.id == r.focusID {
		return "focused"
	}
	return "selected"
}

func (r *rtuiRenderer) drawTableRowWidget(w *rtuiWidget, theme *rtuiTheme, content rtuiRect, y int, tr rtuiTableTreeRow, widths []int, lineW int, baseRole string, selected bool) {
	rowRole := baseRole
	if selected {
		rowRole = r.selectionStyleRole(w)
	}
	rowStyle := theme.widgetStyle(w, rowRole)
	if role := rtuiTableRowStyleRole(tr.row); role != "" && !selected && theme.hasStyleRole(role) {
		rowStyle = theme.widgetStyle(w, role)
	}
	if lineW > 0 {
		r.putStyledTextClip(y, content.x, strings.Repeat(" ", lineW), rowStyle, content.x, y, lineW, 1)
	}
	cellStyles := rtuiTableRowCellStyles(tr.row)
	right := content.x + lineW
	x := content.x
	if w.hscroll {
		x -= w.scrollX
	}
	for i, width := range widths {
		if x >= right {
			break
		}
		cellWidth := width
		if w.hscroll {
			if x+cellWidth > right {
				cellWidth = right - x
			}
		} else if x+cellWidth > right {
			cellWidth = right - x
		}
		if cellWidth <= 0 {
			x += width
			if i < len(widths)-1 {
				x += 3
			}
			continue
		}
		cellText := ""
		if i < len(tr.cells) {
			cellText = fmt.Sprint(tr.cells[i])
		}
		if w.ellipsis && cellWidth > 0 {
			cellText = rtuiEllipsisText(cellText, cellWidth)
		}
		cellStyle := rowStyle
		if !selected && i < len(cellStyles) {
			if role, ok := cellStyles[i].(string); ok && role != "" && theme.hasStyleRole(role) {
				cellStyle = theme.widgetStyle(w, role)
			}
		}
		if w.tree && i == w.treeColumn {
			prefix := tr.prefix
			prefixStyle := cellStyle
			if !selected && w.treeRole != "" && theme.hasStyleRole(w.treeRole) {
				prefixStyle = theme.widgetStyle(w, w.treeRole)
			}
			r.putStyledTextClip(y, x, prefix, prefixStyle, x, y, cellWidth, 1)
			prefixW := rtuiLineDisplayWidth(prefix)
			if prefixW < cellWidth {
				r.putStyledTextClip(y, x+prefixW, cellText, cellStyle, x+prefixW, y, cellWidth-prefixW, 1)
			}
		} else {
			r.putStyledTextClip(y, x, cellText, cellStyle, x, y, cellWidth, 1)
		}
		x += width
		if i < len(widths)-1 {
			if x+3 <= right {
				r.putStyledTextClip(y, x, " │ ", rowStyle, content.x, y, lineW, 1)
			}
			x += 3
		}
	}
}

func (r *rtuiRenderer) drawTableWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	widths := rtuiTableColumnWidths(w)
	if len(widths) == 0 {
		return
	}
	if w.hscroll {
		totalW := 0
		for i, cw := range widths {
			totalW += cw
			if i < len(widths)-1 {
				totalW += 3
			}
		}
		maxX := totalW - content.w
		if maxX < 0 {
			maxX = 0
		}
		if w.scrollX < 0 {
			w.scrollX = 0
		}
		if w.scrollX > maxX {
			w.scrollX = maxX
		}
	} else {
		w.scrollX = 0
	}
	visibleCount := rtuiTableVisibleRowCount(w)
	var visibleRows []rtuiTableTreeRow
	if w.tree {
		visibleRows = rtuiTableVisibleRows(w)
	}
	offset, _, available := rtuiTableVisible(w, content.h)
	scrollable := visibleCount > available
	lineW := content.w
	if scrollable && content.w > 1 {
		lineW = content.w - 1
	}
	y := content.y
	if len(w.headers) > 0 {
		headerCells := make([]any, len(w.headers))
		copy(headerCells, w.headers)
		if w.sortable && w.sortColumn >= 0 && w.sortColumn < len(headerCells) {
			arrow := "▲"
			if w.sortDesc {
				arrow = "▼"
			}
			headerCells[w.sortColumn] = fmt.Sprint(headerCells[w.sortColumn]) + arrow
		}
		line := rtuiTableLine(headerCells, widths)
		style := theme.widgetStyle(w, "panel_title")
		if !w.enabled {
			style = theme.widgetStyle(w, "disabled")
		}
		headerX := content.x
		if w.hscroll {
			headerX -= w.scrollX
		}
		r.putStyledTextClip(y, headerX, line, style, content.x, y, lineW, 1)
		if r.tableResizeID == w.id && r.tableResizeCol >= 0 && r.tableResizeCol < len(widths) {
			sepOffset := 0
			if r.tableResizeCol < len(widths)-1 {
				for i := 0; i <= r.tableResizeCol && i < len(widths); i++ {
					sepOffset += widths[i]
					if i < r.tableResizeCol {
						sepOffset += 3
					}
				}
			} else {
				sepOffset = rtuiTableLastColumnEnd(widths)
			}
			sepX := content.x - w.scrollX + sepOffset
			focusStyle := theme.widgetStyle(w, "focused")
			if sepX < content.x+lineW {
				r.putStyledTextClip(y, sepX, "━━━", focusStyle, content.x, y, lineW, 1)
			} else if sepX-1 >= content.x && sepX-1 < content.x+lineW {
				r.putStyledTextClip(y, sepX-1, "━", focusStyle, content.x, y, lineW, 1)
			}
		}
		y++
	}
	baseRole := w.styleRole
	if !w.enabled {
		baseRole = "disabled"
	}
	if w.tree {
		for row := 0; y+row < content.y+content.h && offset+row < len(visibleRows); row++ {
			idx := offset + row
			tr := visibleRows[idx]
			selected := idx == w.selected && w.enabled
			r.drawTableRowWidget(w, theme, content, y+row, tr, widths, lineW, baseRole, selected)
		}
	} else {
		for row := 0; y+row < content.y+content.h && offset+row < len(w.rows); row++ {
			idx := offset + row
			tr := rtuiTableTreeRow{row: w.rows[idx], cells: rtuiTableRowCells(w.rows[idx])}
			selected := idx == w.selected && w.enabled
			r.drawTableRowWidget(w, theme, content, y+row, tr, widths, lineW, baseRole, selected)
		}
	}
	if scrollable && content.w > 1 {
		bodyRows := content.h - rtuiTableHeaderRows(w)
		if bodyRows > 0 {
			track := theme.glyphs["scrollbar_track"]
			if track == "" {
				track = "░"
			}
			thumbGlyph := theme.glyphs["scrollbar_thumb"]
			if thumbGlyph == "" {
				thumbGlyph = "█"
			}
			style := theme.widgetStyle(w, "panel_border")
			totalRows := visibleCount
			if totalRows < 1 {
				totalRows = 1
			}
			thumbH := bodyRows * bodyRows / totalRows
			if thumbH < 1 {
				thumbH = 1
			}
			if thumbH > bodyRows {
				thumbH = bodyRows
			}
			maxOffset := totalRows - bodyRows
			thumbStart := 0
			if maxOffset > 0 && bodyRows > thumbH {
				thumbStart = offset * (bodyRows - thumbH) / maxOffset
			}
			x := content.x + content.w - 1
			for row := 0; row < bodyRows; row++ {
				glyph := track
				if row >= thumbStart && row < thumbStart+thumbH {
					glyph = thumbGlyph
				}
				rowY := content.y + rtuiTableHeaderRows(w) + row
				r.putStyledTextClip(rowY, x, glyph, style, x, rowY, 1, 1)
			}
		}
	}
}

func (r *rtuiRenderer) drawDropdownWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 || len(w.items) == 0 {
		return
	}
	focused := w.id == r.focusID
	if !w.open {
		role := w.styleRole
		if !w.enabled {
			role = "disabled"
		} else if focused {
			role = "focused"
		}
		style := theme.widgetStyle(w, role)
		sel := w.selected
		if sel < 0 {
			sel = 0
		}
		if sel >= len(w.items) {
			sel = len(w.items) - 1
		}
		arrow := theme.glyphs["arrow_down"]
		if arrow == "" {
			arrow = "v"
		}
		line := fmt.Sprint(w.items[sel]) + " " + arrow
		r.putStyledTextClip(content.y, content.x, line, style, content.x, content.y, content.w, content.h)
		return
	}
	r.drawListChoiceWidget(w, theme, clip)
}

func (r *rtuiRenderer) drawLogViewWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 || len(w.items) == 0 {
		return
	}
	start := 0
	if w.follow || w.followSet && w.follow {
		start = len(w.items) - content.h
	} else {
		start = w.scroll
	}
	if start > len(w.items)-content.h {
		start = len(w.items) - content.h
	}
	if start < 0 {
		start = 0
	}
	role := w.styleRole
	if !w.enabled {
		role = "disabled"
	}
	style := theme.widgetStyle(w, role)
	for row := 0; row < content.h && start+row < len(w.items); row++ {
		line := fmt.Sprint(w.items[start+row])
		r.putStyledTextClip(content.y+row, content.x, line, style, content.x, content.y+row, content.w, 1)
	}
}

func (r *rtuiRenderer) drawTaggedWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	r.drawListChoiceWidget(w, theme, clip)
}

func (r *rtuiRenderer) drawTreeWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	nodes := rtuiTreeVisibleNodes(w.items)
	if len(nodes) == 0 {
		return
	}
	selected := w.selected
	if selected < 0 {
		selected = 0
	}
	if selected >= len(nodes) {
		selected = len(nodes) - 1
	}
	offset := rtuiTreeOffset(w, content.h)
	baseRole := w.styleRole
	if !w.enabled {
		baseRole = "disabled"
	}
	for row := 0; row < content.h && offset+row < len(nodes); row++ {
		idx := offset + row
		n := nodes[offset+row]
		prefix := strings.Repeat("  ", n.depth)
		if n.branch {
			if n.expanded {
				prefix += "▾ "
			} else {
				prefix += "▸ "
			}
		} else {
			prefix += "• "
		}
		role := baseRole
		if idx == selected && w.enabled {
			role = r.selectionStyleRole(w)
		}
		style := theme.widgetStyle(w, role)
		r.putStyledTextClip(content.y+row, content.x, prefix+n.text, style, content.x, content.y+row, content.w, 1)
	}
}

func rtuiTextAreaCursorPos(text string, cursor int) (line, col int) {
	runes := []rune(text)
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(runes) {
		cursor = len(runes)
	}
	for i := 0; i < cursor; i++ {
		if runes[i] == '\n' {
			line++
			col = 0
		} else {
			col++
		}
	}
	return line, col
}

func rtuiTextAreaLineStart(text string, line int) int {
	if line <= 0 {
		return 0
	}
	runes := []rune(text)
	cur := 0
	for _, r := range runes {
		if r == '\n' {
			if cur == line-1 {
				return cur + 1
			}
			cur++
		}
	}
	if cur == line-1 {
		return 0
	}
	return len(runes)
}

func rtuiTextAreaCursorLineCol(text string, targetLine, targetCol int) int {
	lines := strings.Split(text, "\n")
	if targetLine < 0 {
		targetLine = 0
	}
	if targetLine >= len(lines) {
		targetLine = len(lines) - 1
	}
	pos := 0
	for i := 0; i < targetLine; i++ {
		pos += len([]rune(lines[i])) + 1
	}
	lineRunes := len([]rune(lines[targetLine]))
	if targetCol < 0 {
		targetCol = 0
	}
	if targetCol > lineRunes {
		targetCol = lineRunes
	}
	return pos + targetCol
}

type rtuiTextCluster struct {
	text  string
	start int
	end   int
	width int
}

func rtuiLineClusters(line string) []rtuiTextCluster {
	runes := []rune(line)
	clusters := make([]rtuiTextCluster, 0, len(runes))
	for i := 0; i < len(runes); {
		next, width := rtuiNextGraphemeCluster(runes, i)
		if next <= i {
			next = i + 1
			width = rtuiRuneWidth(runes[i])
		}
		clusters = append(clusters, rtuiTextCluster{
			text:  string(runes[i:next]),
			start: i,
			end:   next,
			width: width,
		})
		i = next
	}
	return clusters
}

func rtuiGraphemeBounds(text string) []int {
	runes := []rune(text)
	bounds := make([]int, 0, len(runes)+1)
	bounds = append(bounds, 0)
	for i := 0; i < len(runes); {
		next, _ := rtuiNextGraphemeCluster(runes, i)
		if next <= i {
			next = i + 1
		}
		bounds = append(bounds, next)
		i = next
	}
	return bounds
}

func rtuiGraphemePrev(text string, pos int) int {
	n := len([]rune(text))
	if pos <= 0 {
		return 0
	}
	if pos > n {
		pos = n
	}
	prev := 0
	for _, b := range rtuiGraphemeBounds(text) {
		if b >= pos {
			break
		}
		prev = b
	}
	return prev
}

func rtuiGraphemeNext(text string, pos int) int {
	n := len([]rune(text))
	if pos < 0 {
		pos = 0
	}
	if pos >= n {
		return n
	}
	for _, b := range rtuiGraphemeBounds(text) {
		if b > pos {
			return b
		}
	}
	return n
}

func rtuiGraphemeSnap(text string, pos int) int {
	n := len([]rune(text))
	if pos <= 0 {
		return 0
	}
	if pos >= n {
		return n
	}
	best := 0
	for _, b := range rtuiGraphemeBounds(text) {
		if b > pos {
			break
		}
		best = b
	}
	return best
}

func rtuiTextDisplayCol(line string, runeCol int) int {
	clusters := rtuiLineClusters(line)
	col := 0
	for _, c := range clusters {
		if runeCol <= c.start {
			return col
		}
		if runeCol < c.end {
			return col
		}
		col += c.width
	}
	return col
}

func rtuiTextDisplayColToRune(line string, displayCol int) int {
	if displayCol <= 0 {
		return 0
	}
	clusters := rtuiLineClusters(line)
	col := 0
	for _, c := range clusters {
		if displayCol <= col {
			return c.start
		}
		if displayCol < col+c.width {
			return c.end
		}
		col += c.width
	}
	return len([]rune(line))
}

func (r *rtuiRenderer) drawTextAreaWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	baseRole := w.styleRole
	if !w.enabled {
		baseRole = "disabled"
	}
	baseStyle := theme.widgetStyle(w, baseRole)
	cursorStyle := theme.widgetStyle(w, "cursor")
	selectedStyle := theme.widgetStyle(w, "selected")
	cursor := w.inputCursor
	runes := []rune(w.text)
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(runes) {
		cursor = len(runes)
	}
	lines := strings.Split(w.text, "\n")
	displayText := w.text
	if w.masked {
		displayText = rtuiMaskedText(w.text)
	}
	displayLines := strings.Split(displayText, "\n")
	cursorLine, cursorCol := rtuiTextAreaCursorPos(w.text, cursor)
	if cursorLine < 0 {
		cursorLine = 0
	}
	if cursorLine >= len(lines) {
		cursorLine = len(lines) - 1
	}
	cursorDisplayCol := rtuiTextDisplayCol(displayLines[cursorLine], cursorCol)
	if cursorLine < w.scroll {
		w.scroll = cursorLine
	}
	if cursorLine >= w.scroll+content.h {
		w.scroll = cursorLine - content.h + 1
	}
	if w.scroll < 0 {
		w.scroll = 0
	}
	if cursorDisplayCol < w.scrollX {
		w.scrollX = cursorDisplayCol
	}
	if cursorDisplayCol >= w.scrollX+content.w {
		w.scrollX = cursorDisplayCol - content.w + 1
	}
	if w.scrollX < 0 {
		w.scrollX = 0
	}
	lo, hi := cursor, cursor
	if w.inputSelect >= 0 {
		a := w.inputSelect
		if a > len(runes) {
			a = len(runes)
		}
		if a < 0 {
			a = 0
		}
		if a < cursor {
			lo, hi = a, cursor
		} else {
			lo, hi = cursor, a
		}
	}
	lineBase := 0
	for li, line := range lines {
		lineRunes := []rune(line)
		displayLine := line
		if li < len(displayLines) {
			displayLine = displayLines[li]
		}
		if li >= w.scroll && li < w.scroll+content.h {
			row := content.y + li - w.scroll
			col := 0
			for _, c := range rtuiLineClusters(displayLine) {
				ccol := col
				col += c.width
				if ccol+c.width <= w.scrollX {
					continue
				}
				x := content.x + ccol - w.scrollX
				if x >= content.x+content.w {
					break
				}
				style := baseStyle
				absStart := lineBase + c.start
				absEnd := lineBase + c.end
				if w.inputSelect >= 0 && lo < hi && absStart < hi && absEnd > lo {
					style = selectedStyle
				}
				if w.id == r.focusID && w.enabled && li == cursorLine && cursorCol >= c.start && cursorCol < c.end {
					style = cursorStyle
				}
				r.putStyledTextClip(row, x, c.text, style, content.x, row, content.w, 1)
			}
			if w.id == r.focusID && w.enabled && li == cursorLine && cursorCol >= len(lineRunes) {
				cpos := cursorDisplayCol - w.scrollX
				if cpos >= 0 && cpos < content.w {
					r.putStyledTextClip(row, content.x+cpos, " ", cursorStyle, content.x, row, content.w, 1)
				}
			}
		}
		lineBase += len(lineRunes) + 1
	}
}

func (r *rtuiRenderer) drawSliderWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	ratio := rtuiProgressRatio(w)
	fillStyle := theme.widgetStyle(w, w.fillRole)
	emptyStyle := theme.widgetStyle(w, w.emptyRole)
	thumbStyle := theme.widgetStyle(w, "focused")
	if !w.enabled {
		fillStyle = theme.widgetStyle(w, "disabled")
		emptyStyle = fillStyle
		thumbStyle = fillStyle
	}
	trackGlyph := theme.glyphs["slider_track"]
	if trackGlyph == "" {
		trackGlyph = "─"
	}
	fillGlyph := theme.glyphs["slider_fill"]
	if fillGlyph == "" {
		fillGlyph = "━"
	}
	thumbGlyph := theme.glyphs["slider_thumb"]
	if thumbGlyph == "" {
		thumbGlyph = "◆"
	}
	row := content.y
	if content.h > 1 {
		row += (content.h - 1) / 2
	}
	if w.orientation == "vertical" {
		for i := 0; i < content.h; i++ {
			frac := 0.0
			if content.h > 1 {
				frac = float64(i) / float64(content.h-1)
			}
			if frac <= ratio {
				r.putStyledTextClip(content.y+i, content.x, fillGlyph, fillStyle, content.x, content.y, content.w, content.h)
			} else {
				r.putStyledTextClip(content.y+i, content.x, trackGlyph, emptyStyle, content.x, content.y, content.w, content.h)
			}
		}
		thumbY := content.y + content.h - 1 - int(math.Round(ratio*float64(content.h-1)))
		r.putStyledTextClip(thumbY, content.x, thumbGlyph, thumbStyle, content.x, content.y, content.w, content.h)
		return
	}
	thumbX := 0
	if content.w > 1 {
		thumbX = int(math.Round(ratio * float64(content.w-1)))
	}
	for i := 0; i < content.w; i++ {
		if i < thumbX {
			r.putStyledTextClip(row, content.x+i, fillGlyph, fillStyle, content.x, content.y, content.w, content.h)
		} else if i == thumbX {
			r.putStyledTextClip(row, content.x+i, thumbGlyph, thumbStyle, content.x, content.y, content.w, content.h)
		} else {
			r.putStyledTextClip(row, content.x+i, trackGlyph, emptyStyle, content.x, content.y, content.w, content.h)
		}
	}
}

func (r *rtuiRenderer) drawSpinnerWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 || len(w.items) == 0 {
		return
	}
	idx := 0
	if w.intervalMs > 0 && len(w.items) > 1 {
		idx = int((time.Now().UnixMilli() / int64(w.intervalMs)) % int64(len(w.items)))
	} else if w.selected >= 0 && w.selected < len(w.items) {
		idx = w.selected
	}
	role := w.styleRole
	if !w.enabled {
		role = "disabled"
	}
	style := theme.widgetStyle(w, role)
	line := fmt.Sprint(w.items[idx])
	x := content.x
	if w.align == "center" && len(line) < content.w {
		x += (content.w - rtuiLineDisplayWidth(line)) / 2
	} else if w.align == "right" && len(line) < content.w {
		x += content.w - rtuiLineDisplayWidth(line)
	}
	r.putStyledTextClip(content.y, x, line, style, content.x, content.y, content.w, content.h)
}

func (r *rtuiRenderer) drawAdvancedLeafWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	switch w.kind {
	case "input":
		r.drawInputWidget(w, theme, clip)
	case "status_bar":
		r.drawStatusBarWidget(w, theme, clip)
	case "table":
		r.drawTableWidget(w, theme, clip)
	case "menu":
		r.drawTaggedWidget(w, theme, clip)
	case "dropdown":
		r.drawDropdownWidget(w, theme, clip)
	case "log_view":
		r.drawLogViewWidget(w, theme, clip)
	case "text_area":
		r.drawTextAreaWidget(w, theme, clip)
	case "tree":
		r.drawTreeWidget(w, theme, clip)
	case "markdown":
		r.drawMarkdownWidget(w, theme, clip)
	case "slider":
		r.drawSliderWidget(w, theme, clip)
	case "spinner":
		r.drawSpinnerWidget(w, theme, clip)
	}
}

func rtuiLayoutStage7Widget(w *rtuiWidget, content rtuiRect, theme *rtuiTheme, visible []*rtuiWidget) bool {
	layoutKind := w.kind
	if layoutKind == "root" && (w.layout == "grid" || w.layout == "dock") {
		layoutKind = w.layout
	}
	switch layoutKind {
	case "grid":
		if len(visible) == 0 {
			return true
		}
		cols := w.columns
		if cols < 1 {
			cols = 1
		}
		rows := (len(visible) + cols - 1) / cols
		if rows < 1 {
			rows = 1
		}
		totalSpacingX := (cols - 1) * w.spacing
		totalSpacingY := (rows - 1) * w.spacing
		usableW := content.w - totalSpacingX
		usableH := content.h - totalSpacingY
		if usableW < 0 {
			usableW = 0
		}
		if usableH < 0 {
			usableH = 0
		}
		colWidths := make([]int, cols)
		baseW := usableW / cols
		remW := usableW % cols
		for c := range colWidths {
			colWidths[c] = baseW
			if c < remW {
				colWidths[c]++
			}
		}
		rowHeights := make([]int, rows)
		baseH := usableH / rows
		remH := usableH % rows
		for r := range rowHeights {
			rowHeights[r] = baseH
			if r < remH {
				rowHeights[r]++
			}
		}
		colXs := make([]int, cols)
		x := content.x
		for c, width := range colWidths {
			colXs[c] = x
			x += width + w.spacing
		}
		rowYs := make([]int, rows)
		y := content.y
		for r, height := range rowHeights {
			rowYs[r] = y
			y += height + w.spacing
		}
		for i, child := range visible {
			r := i / cols
			c := i % cols
			child.rect = rtuiRect{x: colXs[c], y: rowYs[r], w: colWidths[c], h: rowHeights[r]}
			rtuiLayoutWidget(child, theme)
		}
		return true
	case "dock":
		rem := content
		for _, child := range visible {
			edge := child.dock
			if edge == "" {
				edge = "fill"
			}
			rect := rtuiRect{}
			switch edge {
			case "top", "bottom":
				h := child.height
				if h <= 0 {
					h = rtuiPreferredHeight(child)
				}
				if h < 1 {
					h = 1
				}
				if h > rem.h {
					h = rem.h
				}
				if edge == "top" {
					rect = rtuiRect{x: rem.x, y: rem.y, w: rem.w, h: h}
					rem.y += h
					rem.h -= h
					if h > 0 && rem.h > 0 {
						rem.y += w.spacing
						rem.h -= w.spacing
					}
				} else {
					rect = rtuiRect{x: rem.x, y: rem.y + rem.h - h, w: rem.w, h: h}
					rem.h -= h
					if h > 0 && rem.h > 0 {
						rem.h -= w.spacing
					}
				}
			case "left", "right":
				width := child.width
				if width <= 0 {
					width = rtuiPreferredWidth(child)
				}
				if width < 1 {
					width = 1
				}
				if width > rem.w {
					width = rem.w
				}
				if edge == "left" {
					rect = rtuiRect{x: rem.x, y: rem.y, w: width, h: rem.h}
					rem.x += width
					rem.w -= width
					if width > 0 && rem.w > 0 {
						rem.x += w.spacing
						rem.w -= w.spacing
					}
				} else {
					rect = rtuiRect{x: rem.x + rem.w - width, y: rem.y, w: width, h: rem.h}
					rem.w -= width
					if width > 0 && rem.w > 0 {
						rem.w -= w.spacing
					}
				}
			default:
				rect = rem
				rem = rtuiRect{x: rem.x, y: rem.y}
			}
			if rem.w < 0 {
				rem.w = 0
			}
			if rem.h < 0 {
				rem.h = 0
			}
			child.rect = rect
			rtuiLayoutWidget(child, theme)
		}
		return true
	}
	return false
}

func rtuiFileSelectorRefresh(w *rtuiWidget) {
	path := w.path
	if path == "" {
		path = "."
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		w.items = nil
		w.selected = 0
		return
	}
	type entry struct {
		name string
		dir  bool
	}
	var list []entry
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			// Keep hidden files visible; file selectors commonly need them.
		}
		dir := e.IsDir()
		if e.Type()&os.ModeSymlink != 0 {
			if info, err := os.Stat(filepath.Join(path, name)); err == nil {
				dir = info.IsDir()
			}
		}
		list = append(list, entry{name: name, dir: dir})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].dir != list[j].dir {
			return list[i].dir
		}
		return strings.ToLower(list[i].name) < strings.ToLower(list[j].name)
	})
	items := make([]any, 0, len(list)+1)
	items = append(items, "..")
	for _, e := range list {
		if e.dir {
			items = append(items, e.name+"/")
		} else {
			items = append(items, e.name)
		}
	}
	w.items = items
	if w.selected < 0 || w.selected >= len(items) {
		w.selected = 0
	}
}

func rtuiFuzzyMatch(pattern, text string) bool {
	p := []rune(strings.ToLower(pattern))
	if len(p) == 0 {
		return true
	}
	t := []rune(strings.ToLower(text))
	pi := 0
	for _, r := range t {
		if r == p[pi] {
			pi++
			if pi == len(p) {
				return true
			}
		}
	}
	return false
}

func rtuiStage7ItemLabel(item any) string {
	switch v := item.(type) {
	case map[string]any:
		for _, key := range []string{"label", "text", "command", "value"} {
			if raw, ok := v[key]; ok {
				return fmt.Sprint(raw)
			}
		}
	}
	return fmt.Sprint(item)
}

func rtuiFuzzyFiltered(w *rtuiWidget) []any {
	query := w.text
	if query == "" {
		out := make([]any, len(w.items))
		copy(out, w.items)
		return out
	}
	var out []any
	for _, item := range w.items {
		if rtuiFuzzyMatch(query, rtuiStage7ItemLabel(item)) {
			out = append(out, item)
		}
	}
	return out
}

func rtuiStage7ClampSelected(w *rtuiWidget, count int) {
	if count <= 0 {
		w.selected = 0
		return
	}
	if w.selected < 0 {
		w.selected = 0
	}
	if w.selected >= count {
		w.selected = count - 1
	}
}

func rtuiStage7FuzzyEventChange(w *rtuiWidget) map[string]any {
	filtered := rtuiFuzzyFiltered(w)
	rtuiStage7ClampSelected(w, len(filtered))
	return map[string]any{
		"type": "change", "widget": w.id, "value": w.text, "text": w.text,
		"query": w.text, "selected": w.selected, "count": len(filtered),
	}
}

func rtuiStage7FuzzyActivateEvent(w *rtuiWidget) map[string]any {
	filtered := rtuiFuzzyFiltered(w)
	rtuiStage7ClampSelected(w, len(filtered))
	var value any
	if len(filtered) > 0 {
		value = filtered[w.selected]
	}
	ev := map[string]any{
		"type": "activate", "widget": w.id, "index": w.selected, "selected": w.selected,
		"value": value, "query": w.text,
	}
	if m, ok := value.(map[string]any); ok {
		if cmd, ok := m["command"]; ok {
			ev["command"] = cmd
		}
		if label, ok := m["label"]; ok {
			ev["label"] = label
		}
	}
	return ev
}

func (s *rtuiSession) handleFileSelectorKeyLocked(w *rtuiWidget, ev map[string]any, key string) (map[string]any, bool) {
	if len(w.items) == 0 {
		rtuiFileSelectorRefresh(w)
	}
	rtuiStage7ClampSelected(w, len(w.items))
	idx := w.selected
	old := idx
	switch key {
	case "up":
		idx = (idx - 1 + len(w.items)) % len(w.items)
	case "down":
		idx = (idx + 1) % len(w.items)
	case "home":
		idx = 0
	case "end":
		idx = len(w.items) - 1
	case "page_up":
		content := w.contentRect(s.theme)
		idx -= content.h
		if idx < 0 {
			idx = 0
		}
	case "page_down":
		content := w.contentRect(s.theme)
		idx += content.h
		if idx >= len(w.items) {
			idx = len(w.items) - 1
		}
	case "enter", "space":
		if len(w.items) == 0 {
			return ev, false
		}
		name := fmt.Sprint(w.items[idx])
		if name == ".." || strings.HasSuffix(name, "/") {
			base := strings.TrimSuffix(name, "/")
			next := filepath.Clean(filepath.Join(w.path, base))
			if w.path == "" {
				next = base
			}
			w.path = next
			w.selected = 0
			rtuiFileSelectorRefresh(w)
			s.renderDirty = true
			return map[string]any{"type": "navigate", "widget": w.id, "path": w.path, "value": w.path}, true
		}
		full := filepath.Join(w.path, name)
		s.renderDirty = true
		return map[string]any{"type": "activate", "widget": w.id, "value": full, "path": full, "selected": idx}, true
	default:
		if key == "char" {
			ch, _ := ev["ch"].(string)
			if ch != "" {
				// Type-ahead jumps to the first entry starting with the letter.
				lower := strings.ToLower(ch)
				for step := 1; step <= len(w.items); step++ {
					i := (idx + step) % len(w.items)
					if strings.HasPrefix(strings.ToLower(strings.TrimSuffix(fmt.Sprint(w.items[i]), "/")), lower) {
						idx = i
						break
					}
				}
			}
		}
	}
	if idx != old {
		w.selected = idx
		s.renderDirty = true
		return map[string]any{"type": "select", "widget": w.id, "index": idx, "selected": idx, "value": w.items[idx]}, true
	}
	if key == "enter" || key == "space" {
		return ev, true
	}
	return ev, false
}

func (s *rtuiSession) handleStage7KeyLocked(w *rtuiWidget, ev map[string]any, key, ch string, space bool) (map[string]any, bool) {
	switch w.kind {
	case "file_selector":
		return s.handleFileSelectorKeyLocked(w, ev, key)
	case "fuzzy_selector", "command_palette":
		filtered := rtuiFuzzyFiltered(w)
		rtuiStage7ClampSelected(w, len(filtered))
		switch key {
		case "char":
			if ch == "" {
				return ev, true
			}
			w.text += rtuiSanitizeSingleLine(ch)
			w.selected = 0
			s.renderDirty = true
			return rtuiStage7FuzzyEventChange(w), true
		case "backspace":
			runes := []rune(w.text)
			if len(runes) > 0 {
				w.text = string(runes[:len(runes)-1])
				w.selected = 0
				s.renderDirty = true
				return rtuiStage7FuzzyEventChange(w), true
			}
			return ev, true
		case "ctrl_u":
			if w.text != "" {
				w.text = ""
				w.selected = 0
				s.renderDirty = true
				return rtuiStage7FuzzyEventChange(w), true
			}
			return ev, true
		case "up":
			if len(filtered) > 0 {
				idx := w.selected - 1
				if idx < 0 {
					idx = len(filtered) - 1
				}
				if idx != w.selected {
					w.selected = idx
					s.renderDirty = true
					return map[string]any{"type": "select", "widget": w.id, "index": idx, "selected": idx, "value": filtered[idx]}, true
				}
			}
			return ev, true
		case "down":
			if len(filtered) > 0 {
				idx := (w.selected + 1) % len(filtered)
				if idx != w.selected {
					w.selected = idx
					s.renderDirty = true
					return map[string]any{"type": "select", "widget": w.id, "index": idx, "selected": idx, "value": filtered[idx]}, true
				}
			}
			return ev, true
		case "home":
			w.selected = 0
			return ev, true
		case "end":
			if len(filtered) > 0 {
				w.selected = len(filtered) - 1
			}
			return ev, true
		case "enter":
			s.renderDirty = true
			return rtuiStage7FuzzyActivateEvent(w), true
		case "escape":
			if w.text != "" {
				w.text = ""
				w.selected = 0
				s.renderDirty = true
				return rtuiStage7FuzzyEventChange(w), true
			}
			return ev, true
		}
	}
	return ev, false
}

func (s *rtuiSession) handleStage7PasteLocked(w *rtuiWidget, text string) map[string]any {
	if w.kind == "fuzzy_selector" || w.kind == "command_palette" {
		w.text += rtuiSanitizeSingleLine(text)
		w.selected = 0
		s.renderDirty = true
		return rtuiStage7FuzzyEventChange(w)
	}
	return nil
}

func rtuiStage7FileRowAt(w *rtuiWidget, content rtuiRect, y int) int {
	if len(w.items) == 0 {
		return -1
	}
	offset := 0
	n := len(w.items)
	if n > content.h && w.selected >= content.h {
		offset = w.selected - content.h + 1
	}
	idx := offset + (y - content.y)
	if idx < 0 || idx >= n {
		return -1
	}
	return idx
}

func (s *rtuiSession) handleStage7MouseLocked(w *rtuiWidget, ev map[string]any, action string, button, x, y int) (map[string]any, bool) {
	if action != "press" || button != 1 {
		return nil, false
	}
	switch w.kind {
	case "file_selector":
		content := w.contentRect(s.theme)
		if idx := rtuiStage7FileRowAt(w, content, y); idx >= 0 {
			w.selected = idx
			s.renderDirty = true
			return map[string]any{"type": "select", "widget": w.id, "index": idx, "selected": idx, "value": w.items[idx]}, true
		}
		return ev, true
	case "fuzzy_selector", "command_palette":
		content := w.contentRect(s.theme)
		if y <= content.y {
			return ev, true
		}
		filtered := rtuiFuzzyFiltered(w)
		if len(filtered) == 0 {
			return ev, true
		}
		offset := 0
		listH := content.h - 1
		if listH < 1 {
			listH = 1
		}
		if len(filtered) > listH && w.selected >= listH {
			offset = w.selected - listH + 1
		}
		idx := offset + (y - content.y - 1)
		if idx < 0 || idx >= len(filtered) {
			return ev, true
		}
		w.selected = idx
		s.renderDirty = true
		return rtuiStage7FuzzyActivateEvent(w), true
	}
	return nil, false
}

func (r *rtuiRenderer) drawFileSelectorWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	if len(w.items) == 0 {
		style := theme.widgetStyle(w, "muted")
		r.putStyledTextClip(content.y, content.x, "(empty)", style, content.x, content.y, content.w, content.h)
		return
	}
	rtuiStage7ClampSelected(w, len(w.items))
	offset := 0
	if len(w.items) > content.h && w.selected >= content.h {
		offset = w.selected - content.h + 1
	}
	selectionGlyph := theme.glyphs["selection"]
	if selectionGlyph == "" {
		selectionGlyph = ">"
	}
	for row := 0; row < content.h && offset+row < len(w.items); row++ {
		idx := offset + row
		prefix := " "
		if idx == w.selected {
			prefix = selectionGlyph
		}
		role := w.styleRole
		if !w.enabled {
			role = "disabled"
		} else if idx == w.selected {
			role = r.selectionStyleRole(w)
		}
		style := theme.widgetStyle(w, role)
		r.putStyledTextClip(content.y+row, content.x, prefix+" "+fmt.Sprint(w.items[idx]), style, content.x, content.y+row, content.w, 1)
	}
}

func (r *rtuiRenderer) drawFuzzyWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	baseRole := w.styleRole
	if !w.enabled {
		baseRole = "disabled"
	}
	inputStyle := theme.widgetStyle(w, baseRole)
	cursorStyle := theme.widgetStyle(w, "cursor")
	line := "> " + w.text
	if content.w > 0 {
		visible := []rune(line)
		if len(visible) > content.w {
			visible = visible[len(visible)-content.w:]
		}
		r.putStyledTextClip(content.y, content.x, string(visible), inputStyle, content.x, content.y, content.w, 1)
		if w.id == r.focusID && w.enabled && len(visible) < content.w {
			r.putStyledTextClip(content.y, content.x+len(visible), " ", cursorStyle, content.x, content.y, content.w, 1)
		}
	}
	if content.h <= 1 {
		return
	}
	filtered := rtuiFuzzyFiltered(w)
	rtuiStage7ClampSelected(w, len(filtered))
	listH := content.h - 1
	offset := 0
	if len(filtered) > listH && w.selected >= listH {
		offset = w.selected - listH + 1
	}
	selectionGlyph := theme.glyphs["selection"]
	if selectionGlyph == "" {
		selectionGlyph = ">"
	}
	for row := 0; row < listH && offset+row < len(filtered); row++ {
		idx := offset + row
		prefix := " "
		if idx == w.selected {
			prefix = selectionGlyph
		}
		role := w.styleRole
		if !w.enabled {
			role = "disabled"
		} else if idx == w.selected {
			role = r.selectionStyleRole(w)
		}
		style := theme.widgetStyle(w, role)
		r.putStyledTextClip(content.y+1+row, content.x, prefix+" "+rtuiStage7ItemLabel(filtered[idx]), style, content.x, content.y+1+row, content.w, 1)
	}
}

type rtuiChartDrawSeries struct {
	values   []float64
	style    rtuiStyle
	gradient bool
}

func (w *rtuiWidget) chartDrawSeries(theme *rtuiTheme) []rtuiChartDrawSeries {
	baseStyle := theme.widgetStyle(w, w.fillRole)
	if !w.enabled {
		baseStyle = theme.widgetStyle(w, "disabled")
	}
	if len(w.chartSeries) == 0 {
		if len(w.series) == 0 {
			return nil
		}
		return []rtuiChartDrawSeries{{values: w.series, style: baseStyle}}
	}
	out := make([]rtuiChartDrawSeries, 0, len(w.chartSeries))
	for _, s := range w.chartSeries {
		st := baseStyle
		if len(s.styleOverrides) > 0 {
			if parsed, err := rtuiStyleFromMap(s.styleOverrides, baseStyle, theme); err == nil {
				st = parsed
			}
		}
		st = rtuiQuantizeStyle(st, theme.colorMode)
		out = append(out, rtuiChartDrawSeries{values: s.values, style: st, gradient: s.gradient})
	}
	return out
}

func rtuiChartBounds(w *rtuiWidget, sets []rtuiChartDrawSeries) (float64, float64) {
	min := 0.0
	if w.minSet {
		min = w.min
	}
	if w.maxSet {
		max := w.max
		if max <= min {
			max = min + 1
		}
		return min, max
	}
	max := min
	for _, s := range sets {
		for _, v := range s.values {
			if v > max {
				max = v
			}
		}
	}
	if max <= min {
		max = min + 1
	}
	return min, max
}

func rtuiChartRatio(v, min, max float64) float64 {
	if max <= min {
		return 0
	}
	ratio := (v - min) / (max - min)
	if ratio < 0 {
		return 0
	}
	if ratio > 1 {
		return 1
	}
	return ratio
}

func rtuiChartColumns(values []float64, count int) []float64 {
	cols := make([]float64, count)
	if count <= 0 || len(values) == 0 {
		return cols
	}
	if len(values) >= count {
		for i := 0; i < count; i++ {
			start := i * len(values) / count
			end := (i + 1) * len(values) / count
			if end <= start {
				end = start + 1
			}
			if end > len(values) {
				end = len(values)
			}
			peak := values[start]
			for j := start + 1; j < end; j++ {
				if values[j] > peak {
					peak = values[j]
				}
			}
			cols[i] = peak
		}
		return cols
	}
	copy(cols[count-len(values):], values)
	return cols
}

func rtuiChartWindowColumns(values []float64, count int) []float64 {
	cols := make([]float64, count)
	if count <= 0 || len(values) == 0 {
		return cols
	}
	if len(values) >= count {
		copy(cols, values[len(values)-count:])
		return cols
	}
	copy(cols[count-len(values):], values)
	return cols
}

func rtuiChartColumnsMode(values []float64, count int, mode string) []float64 {
	if mode == "window" {
		return rtuiChartWindowColumns(values, count)
	}
	return rtuiChartColumns(values, count)
}

func rtuiChartGradientColor(fg, bg uint32, amount float64, mode string) uint32 {
	if fg == 0 {
		return 0
	}
	fr, fgPart, fb, ok := rtuiColorRGBParts(fg)
	if !ok {
		return fg
	}
	br, bgPart, bb := 0, 0, 0
	if bg != 0 {
		if r, g, b, ok := rtuiColorRGBParts(bg); ok {
			br, bgPart, bb = r, g, b
		}
	}
	if amount < 0 {
		amount = 0
	}
	if amount > 1 {
		amount = 1
	}
	r := int(math.Round(float64(br)*(1-amount) + float64(fr)*amount))
	g := int(math.Round(float64(bgPart)*(1-amount) + float64(fgPart)*amount))
	b := int(math.Round(float64(bb)*(1-amount) + float64(fb)*amount))
	if r < 0 {
		r = 0
	} else if r > 255 {
		r = 255
	}
	if g < 0 {
		g = 0
	} else if g > 255 {
		g = 255
	}
	if b < 0 {
		b = 0
	} else if b > 255 {
		b = 255
	}
	return rtuiQuantizeColor(rtuiColorRGB(uint8(r), uint8(g), uint8(b)), mode)
}

func rtuiChartGradientStyle(ds rtuiChartDrawSeries, rowFromTop, height int, mode string, down bool) rtuiStyle {
	st := ds.style
	if !ds.gradient || st.fg == 0 {
		return st
	}
	amount := 0.75
	if height > 1 {
		if down {
			amount = 0.35 + 0.65*float64(rowFromTop)/float64(height-1)
		} else {
			amount = 0.35 + 0.65*float64(height-1-rowFromTop)/float64(height-1)
		}
	}
	st.fg = rtuiChartGradientColor(st.fg, st.bg, amount, mode)
	return st
}

func rtuiBrailleBit(col, row int) uint8 {
	if col == 0 {
		switch row {
		case 0:
			return 0x01
		case 1:
			return 0x02
		case 2:
			return 0x04
		case 3:
			return 0x40
		}
		return 0
	}
	switch row {
	case 0:
		return 0x08
	case 1:
		return 0x10
	case 2:
		return 0x20
	case 3:
		return 0x80
	}
	return 0
}

func (r *rtuiRenderer) drawBrailleChart(theme *rtuiTheme, content rtuiRect, sets []rtuiChartDrawSeries, min, max float64, down, placeholder bool, placeholderStyle rtuiStyle, resample string) {
	if content.w <= 0 || content.h <= 0 {
		return
	}
	pixelW := content.w * 2
	pixelH := content.h * 4
	masks := make([]uint8, content.w*content.h)
	owners := make([]int, content.w*content.h)
	for i := range owners {
		owners[i] = -1
	}
	for si, ds := range sets {
		if resample == "window" {
			// Window mode maps one sample per character cell and fills both
			// braille columns symmetrically, so history scrolls cell-by-cell
			// without alternating left/right half-cell peak shapes.
			cols := rtuiChartWindowColumns(ds.values, content.w)
			for x := 0; x < content.w; x++ {
				ratio := rtuiChartRatio(cols[x], min, max)
				filled := int(math.Round(ratio * float64(pixelH)))
				if filled < 0 {
					filled = 0
				}
				if filled > pixelH {
					filled = pixelH
				}
				for y := 0; y < filled; y++ {
					cellY := content.h - 1 - y/4
					localRow := 3 - (y % 4)
					if down {
						cellY = y / 4
						localRow = y % 4
					}
					if cellY < 0 || cellY >= content.h {
						continue
					}
					idx := cellY*content.w + x
					masks[idx] |= rtuiBrailleBit(0, localRow) | rtuiBrailleBit(1, localRow)
					owners[idx] = si
				}
			}
			continue
		}
		cols := rtuiChartColumnsMode(ds.values, pixelW, resample)
		for x := 0; x < pixelW; x++ {
			ratio := rtuiChartRatio(cols[x], min, max)
			filled := int(math.Round(ratio * float64(pixelH)))
			if filled < 0 {
				filled = 0
			}
			if filled > pixelH {
				filled = pixelH
			}
			for y := 0; y < filled; y++ {
				cellX := x / 2
				cellY := content.h - 1 - y/4
				localRow := 3 - (y % 4)
				if down {
					cellY = y / 4
					localRow = y % 4
				}
				if cellX < 0 || cellX >= content.w || cellY < 0 || cellY >= content.h {
					continue
				}
				idx := cellY*content.w + cellX
				masks[idx] |= rtuiBrailleBit(x%2, localRow)
				owners[idx] = si
			}
		}
	}
	baselineMask := uint8(0xC0)
	baselineRow := content.h - 1
	if down {
		baselineMask = 0x09
		baselineRow = 0
	}
	for row := 0; row < content.h; row++ {
		for col := 0; col < content.w; col++ {
			idx := row*content.w + col
			if masks[idx] == 0 {
				if placeholder && row == baselineRow {
					r.putStyledTextClip(content.y+row, content.x+col, string(rune(0x2800+int(baselineMask))), placeholderStyle, content.x, content.y, content.w, content.h)
				}
				continue
			}
			mask := masks[idx]
			if placeholder && row == baselineRow {
				mask |= baselineMask
			}
			style := placeholderStyle
			if owners[idx] >= 0 {
				style = rtuiChartGradientStyle(sets[owners[idx]], row, content.h, theme.colorMode, down)
			}
			r.putStyledTextClip(content.y+row, content.x+col, string(rune(0x2800+int(mask))), style, content.x, content.y, content.w, content.h)
		}
	}
}

func (r *rtuiRenderer) drawBlocksChart(theme *rtuiTheme, content rtuiRect, sets []rtuiChartDrawSeries, min, max float64, down bool, resample string) {
	if content.w <= 0 || content.h <= 0 {
		return
	}
	blocks := []string{"", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
	maxEighths := content.h * 8
	for _, ds := range sets {
		cols := rtuiChartColumnsMode(ds.values, content.w, resample)
		for x := 0; x < content.w; x++ {
			ratio := rtuiChartRatio(cols[x], min, max)
			eighths := int(math.Round(ratio * float64(maxEighths)))
			if eighths < 0 {
				eighths = 0
			}
			if eighths > maxEighths {
				eighths = maxEighths
			}
			if eighths == 0 {
				continue
			}
			full := eighths / 8
			rem := eighths % 8
			if full > content.h {
				full = content.h
				rem = 0
			}
			if down {
				for j := 0; j < full; j++ {
					style := rtuiChartGradientStyle(ds, j, content.h, theme.colorMode, true)
					r.putStyledTextClip(content.y+j, content.x+x, "█", style, content.x, content.y, content.w, content.h)
				}
				if rem > 0 && full < content.h {
					glyph := "▔"
					if rem >= 4 {
						glyph = "▀"
					}
					style := rtuiChartGradientStyle(ds, full, content.h, theme.colorMode, true)
					r.putStyledTextClip(content.y+full, content.x+x, glyph, style, content.x, content.y, content.w, content.h)
				}
				continue
			}
			for j := 0; j < full; j++ {
				row := content.h - 1 - j
				style := rtuiChartGradientStyle(ds, row, content.h, theme.colorMode, false)
				r.putStyledTextClip(content.y+row, content.x+x, "█", style, content.x, content.y, content.w, content.h)
			}
			if rem > 0 && full < content.h {
				row := content.h - 1 - full
				style := rtuiChartGradientStyle(ds, row, content.h, theme.colorMode, false)
				r.putStyledTextClip(content.y+row, content.x+x, blocks[rem], style, content.x, content.y, content.w, content.h)
			}
		}
	}
}

func (r *rtuiRenderer) drawChartWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	sets := w.chartDrawSeries(theme)
	if content.w <= 0 || content.h <= 0 || len(sets) == 0 {
		return
	}
	min, max := rtuiChartBounds(w, sets)
	down := w.direction == "ttb" || w.direction == "down"
	switch w.chartMode {
	case "braille":
		placeholderStyle := theme.widgetStyle(w, w.emptyRole)
		r.drawBrailleChart(theme, content, sets, min, max, down, w.graphBackground, placeholderStyle, w.chartResample)
		return
	case "blocks":
		r.drawBlocksChart(theme, content, sets, min, max, down, w.chartResample)
		return
	}
	ds := sets[0]
	values := ds.values
	style := ds.style
	switch w.chartMode {
	case "sparkline":
		blocks := []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
		for i := 0; i < len(values) && i < content.w; i++ {
			level := int(math.Round(rtuiChartRatio(values[i], min, max) * 7))
			if level < 0 {
				level = 0
			}
			if level > 7 {
				level = 7
			}
			r.putStyledTextClip(content.y, content.x+i, string(blocks[level]), style, content.x, content.y, content.w, content.h)
		}
	case "line":
		n := len(values)
		if n > content.w {
			n = content.w
		}
		if n <= 0 {
			return
		}
		for i := 0; i < n; i++ {
			level := rtuiChartRatio(values[i], min, max)
			row := content.y + content.h - 1
			if content.h > 1 {
				row -= int(math.Round(level * float64(content.h-1)))
			}
			col := content.x
			if n > 1 {
				col = content.x + i*(content.w-1)/(n-1)
			}
			r.putStyledTextClip(row, col, "•", style, content.x, content.y, content.w, content.h)
		}
	default:
		n := len(values)
		if n > content.w {
			n = content.w
		}
		if n <= 0 {
			return
		}
		barW := content.w / n
		if barW < 1 {
			barW = 1
		}
		for i := 0; i < n; i++ {
			v := values[i]
			if v < min {
				v = min
			}
			filled := int(math.Round(rtuiChartRatio(v, min, max) * float64(content.h)))
			if filled < 0 {
				filled = 0
			}
			if filled > content.h {
				filled = content.h
			}
			x := content.x + i*barW
			for k := 0; k < barW && x+k < content.x+content.w; k++ {
				if down {
					for row := 0; row < filled; row++ {
						r.putStyledTextClip(content.y+row, x+k, "█", style, x+k, content.y+row, 1, 1)
					}
				} else {
					for row := content.h - filled; row < content.h; row++ {
						r.putStyledTextClip(content.y+row, x+k, "█", style, x+k, content.y+row, 1, 1)
					}
				}
			}
		}
	}
}

func (r *rtuiRenderer) drawStage7LeafWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	switch w.kind {
	case "file_selector":
		r.drawFileSelectorWidget(w, theme, clip)
	case "fuzzy_selector", "command_palette":
		r.drawFuzzyWidget(w, theme, clip)
	case "chart":
		r.drawChartWidget(w, theme, clip)
	}
}

func rtuiTuiColorCode(code string) (uint32, bool) {
	code = strings.TrimSpace(code)
	if code == "" {
		return 0, true
	}
	if strings.HasPrefix(code, "[#") && strings.HasSuffix(code, "]") {
		code = code[2 : len(code)-1]
	}
	code = strings.TrimPrefix(code, "b")
	if code == "" {
		return 0, false
	}
	n := 0
	for _, r := range code {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
		if n > 255 {
			return 0, false
		}
	}
	return rtuiColorIndexed(uint8(n)), true
}

func rtuiThemeMapFromTUI(styleMap, baseMap map[string]any) (map[string]any, error) {
	if styleMap == nil {
		return nil, errors.New("theme_from_tui requires a TUI style map")
	}
	theme, err := rtuiBuildTheme(baseMap)
	if err != nil {
		return nil, err
	}
	s := mapToTuiStyle(styleMap)
	if s.bg != "" || s.fg != "" {
		st := theme.styles["base"]
		if s.bg != "" {
			c, ok := rtuiTuiColorCode(s.bg)
			if !ok {
				return nil, fmt.Errorf("invalid TUI background colour %q", s.bg)
			}
			st.bg = c
		}
		if s.fg != "" {
			c, ok := rtuiTuiColorCode(s.fg)
			if !ok {
				return nil, fmt.Errorf("invalid TUI foreground colour %q", s.fg)
			}
			st.fg = c
		}
		theme.styles["base"] = st
	}
	if s.hi_bg != "" || s.hi_fg != "" {
		st := rtuiStyle{}
		if s.hi_bg != "" {
			c, ok := rtuiTuiColorCode(s.hi_bg)
			if !ok {
				return nil, fmt.Errorf("invalid TUI highlight background colour %q", s.hi_bg)
			}
			st.bg = c
		}
		if s.hi_fg != "" {
			c, ok := rtuiTuiColorCode(s.hi_fg)
			if !ok {
				return nil, fmt.Errorf("invalid TUI highlight foreground colour %q", s.hi_fg)
			}
			st.fg = c
		}
		theme.styles["focused"] = st
		theme.styles["button_focus"] = st
	}
	if s.select_bg != "" || s.select_fg != "" {
		st := rtuiStyle{}
		if s.select_bg != "" {
			c, ok := rtuiTuiColorCode(s.select_bg)
			if !ok {
				return nil, fmt.Errorf("invalid TUI select background colour %q", s.select_bg)
			}
			st.bg = c
		}
		if s.select_fg != "" {
			c, ok := rtuiTuiColorCode(s.select_fg)
			if !ok {
				return nil, fmt.Errorf("invalid TUI select foreground colour %q", s.select_fg)
			}
			st.fg = c
		}
		theme.styles["selected"] = st
	}
	if len(s.border) > 0 {
		borderMap := make(map[string]any, len(s.border))
		for _, key := range []string{"tl", "tr", "bl", "br", "tm", "bm", "lm", "rm", "iv", "ih"} {
			if val, ok := s.border[key]; ok && val != "" {
				borderMap[key] = val
			}
		}
		if err := theme.applyBorderMap("tui", borderMap); err != nil {
			return nil, err
		}
		theme.borderRoles["default"] = "tui"
		theme.borderRoles["panel"] = "tui"
		theme.borderRoles["modal"] = "tui"
		bs := theme.styles["panel_border"]
		if code, ok := s.border["fg"]; ok && code != "" {
			c, valid := rtuiTuiColorCode(code)
			if !valid {
				return nil, fmt.Errorf("invalid TUI border foreground colour %q", code)
			}
			bs.fg = c
		}
		if code, ok := s.border["bg"]; ok && code != "" {
			c, valid := rtuiTuiColorCode(code)
			if !valid {
				return nil, fmt.Errorf("invalid TUI border background colour %q", code)
			}
			bs.bg = c
		}
		theme.styles["panel_border"] = bs
	}
	return theme.toMap(), nil
}

func (s *rtuiSession) suspendLocked() (bool, error) {
	if s.suspended {
		return true, nil
	}
	var firstErr error
	record := func(err error) {
		if firstErr == nil && err != nil {
			firstErr = err
		}
	}
	if s.mouse {
		record(s.term.disableMouse())
		s.mouse = false
	}
	if s.alt || s.cursorHidden {
		record(s.term.write([]byte("\x1b[0m")))
	}
	if s.cursorHidden {
		record(s.term.showCursor())
		s.cursorHidden = false
	}
	if s.alt {
		record(s.term.leaveAlt())
		s.alt = false
	}
	if s.raw {
		record(s.term.leaveRaw())
		s.raw = false
	}
	s.suspended = true
	return true, firstErr
}

func (s *rtuiSession) resumeLocked() (bool, error) {
	if !s.suspended {
		return true, nil
	}
	if err := s.term.enterRaw(); err != nil {
		return false, err
	}
	s.raw = true
	if err := s.term.enterAlt(); err != nil {
		_ = s.term.leaveRaw()
		s.raw = false
		return false, err
	}
	s.alt = true
	if err := s.term.hideCursor(); err != nil {
		_ = s.term.leaveAlt()
		s.alt = false
		_ = s.term.leaveRaw()
		s.raw = false
		return false, err
	}
	s.cursorHidden = true
	if err := s.term.enableMouse(); err != nil {
		_ = s.term.showCursor()
		s.cursorHidden = false
		_ = s.term.leaveAlt()
		s.alt = false
		_ = s.term.leaveRaw()
		s.raw = false
		return false, err
	}
	s.mouse = true
	s.suspended = false
	if err := s.refreshSizeLocked(); err != nil {
		return true, err
	}
	s.renderer.invalidate()
	s.renderDirty = true
	return true, nil
}

func rtuiSessionSuspend() (bool, error) {
	var ok bool
	err := rtuiWithSession(func(s *rtuiSession) error {
		var err error
		ok, err = s.suspendLocked()
		return err
	})
	return ok, err
}

func rtuiSessionResume() (bool, error) {
	var ok bool
	err := rtuiWithSession(func(s *rtuiSession) error {
		var err error
		ok, err = s.resumeLocked()
		if err == nil && ok {
			err = s.renderLocked()
		}
		return err
	})
	return ok, err
}
