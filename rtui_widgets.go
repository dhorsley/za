package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type rtuiRect struct {
	x, y, w, h int
}

type rtuiPadding struct {
	top, right, bottom, left int
}

type rtuiChartPoint struct {
	x, y float64
}

type rtuiChartSeries struct {
	values         []float64
	points         []rtuiChartPoint
	label          string
	gradient       bool
	styleOverrides map[string]any
}

type rtuiChartThreshold struct {
	value float64
	label string
	role  string
}

type rtuiEditSnapshot struct {
	text        string
	cursor      int
	selectStart int
}

type rtuiSyntaxSpan struct {
	start int
	end   int
	role  string
}

type rtuiSyntaxRegion struct {
	start *regexp.Regexp
	end   *regexp.Regexp
	skip  *regexp.Regexp
	role  string
	rules []rtuiSyntaxRule
}

type rtuiSyntaxRule struct {
	group  string
	role   string
	regex  *regexp.Regexp
	region *rtuiSyntaxRegion
}

type rtuiSyntaxSpec struct {
	filetype   string
	rules      []rtuiSyntaxRule
	roleMap    map[string]string
	hasRegions bool
}

type rtuiSyntaxCache struct {
	valid bool
	text  string
	lines []string
	spans [][]rtuiSyntaxSpan
}

// rtuiSyntaxSystemDir overrides the standard system syntax directory for tests.
var rtuiSyntaxSystemDir string

type rtuiWidget struct {
	id       int
	kind     string
	parent   *rtuiWidget
	children []*rtuiWidget

	// Requested/configured state.
	x, y                  int
	width, height         int
	minWidth              int
	minHeight             int
	maxWidth              int
	maxHeight             int
	flex                  float64
	widthPct              float64
	heightPct             float64
	tileBreak             bool
	tileRowHeight         int
	tileRowWeight         float64
	tileRowSpan           int
	scrollable            bool
	rowSpacing            int
	floating              bool
	floatX                int
	floatY                int
	floatWidth            int
	floatHeight           int
	floatZ                int
	dockModifier          string
	dateValue             string
	minDate               string
	maxDate               string
	rangeEnd              string
	rangeSelect           bool
	calRangeAnchor        string
	disabledDates         []string
	markedDates           []string
	markedRole            string
	monthNames            []string
	weekdayNames          []string
	weekStart             int
	calYear               int
	calMonth              int
	calDay                int
	timeValue             string
	timeHour              int
	timeMinute            int
	timeSecond            int
	timePart              int
	showSeconds           bool
	hour12                bool
	timezone              string
	timezoneOffset        int
	dateTimeTime          bool
	colorValue            uint32
	pickerMode            string
	colorChannel          int
	indeterminate         bool
	tristate              bool
	groupChecked          map[int]bool
	chartAxes             bool
	chartLegend           bool
	chartGrid             bool
	chartThresholds       []rtuiChartThreshold
	chartXLabels          []string
	chartXLabel           string
	chartYLabel           string
	xMin                  float64
	xMax                  float64
	xMinSet               bool
	xMaxSet               bool
	backgroundText        string
	backgroundRole        string
	backgroundArt         []any
	backgroundFit         string
	backgroundAlign       string
	backgroundValign      string
	artFit                string
	artAlign              string
	artValign             string
	artOffsetX            int
	artOffsetY            int
	effect                string
	effectDir             string
	effectMs              int
	effectLoop            bool
	effectEasing          string
	effectFps             int
	reducedMotion         bool
	tooltip               string
	tooltipRole           string
	tooltipBorderRole     string
	tooltipDelayMs        int
	effectActive          bool
	effectStart           time.Time
	draggable             bool
	droppable             bool
	dragData              any
	dragType              string
	dropTypes             []string
	dropFilter            map[string]any
	dragThreshold         int
	dragGhost             bool
	wrap                  bool
	ellipsis              bool
	tabIndex              int
	masked                bool
	readOnly              bool
	columnWidths          []int
	cachedColumnWidths    []int
	hscroll               bool
	resizableColumns      bool
	multiSelect           bool
	selectedRows          map[int]bool
	splitRatios           []float64
	resizable             bool
	linked                bool
	reorderable           bool
	moveModifier          string
	movable               bool
	undoStack             []rtuiEditSnapshot
	redoStack             []rtuiEditSnapshot
	layout                string
	padding               rtuiPadding
	spacing               int
	align                 string
	valign                string
	expand                bool
	expandSet             bool
	hidden                bool
	enabled               bool
	focusable             bool
	border                string
	title                 string
	text                  string
	syntax                *rtuiSyntaxSpec
	syntaxCache           rtuiSyntaxCache
	value                 float64
	min                   float64
	max                   float64
	minSet                bool
	maxSet                bool
	step                  float64
	intervalMs            int
	accessibleRole        string
	accessibleLabel       string
	accessibleDesc        string
	textDirection         string
	orientation           string
	direction             string
	format                string
	checked               bool
	items                 []any
	selected              int
	placeholder           string
	detail                string
	maxLength             int
	inputCursor           int
	inputSelect           int
	scroll                int
	scrollManual          bool
	scrollX               int
	fileNavClickTime      time.Time
	fileNavClickX         int
	fileNavClickY         int
	fileNavClickSet       bool
	scrollMax             int
	open                  bool
	activateOnSelect      bool
	filterable            bool
	menuFilterText        string
	menuFilterMode        string
	menuFilterPlaceholder string
	menuPath              []int
	follow                bool
	followSet             bool
	headers               []any
	rows                  []any
	sortable              bool
	sortColumn            int
	sortDesc              bool
	tree                  bool
	treeColumn            int
	treeRole              string
	ratio                 float64
	columns               int
	dock                  string
	path                  string
	series                []float64
	chartSeries           []rtuiChartSeries
	chartMode             string
	chartResample         string
	graphBackground       bool
	gradient              bool
	gradientRoles         []string
	styleRole             string
	borderRole            string
	titleRole             string
	fillRole              string
	emptyRole             string
	labelRole             string
	fg, bg                uint32
	fgSet, bgSet          bool
	attr                  uint16
	attrMask              uint16

	// Computed render geometry (0-based cells).
	rect rtuiRect
}

func newRTUIWidget(id int, kind string) *rtuiWidget {
	w := &rtuiWidget{
		id: id, kind: kind,
		x: 1, y: 1,
		layout:            "vertical",
		align:             "left",
		valign:            "top",
		enabled:           true,
		border:            "none",
		orientation:       "horizontal",
		format:            "percent",
		moveModifier:      "alt",
		dockModifier:      "ctrl",
		movable:           true,
		floatX:            1,
		floatY:            1,
		weekStart:         1,
		showSeconds:       true,
		effectDir:         "left",
		effectMs:          300,
		effectEasing:      "linear",
		effectFps:         30,
		tooltipDelayMs:    500,
		tooltipRole:       "tooltip",
		tooltipBorderRole: "tooltip_border",
		markedRole:        "marked",
		pickerMode:        "palette",
		dragThreshold:     2,
		dragGhost:         true,
		backgroundRole:    "muted",
		backgroundFit:     "tile",
		backgroundAlign:   "left",
		backgroundValign:  "top",
		artFit:            "none",
		artAlign:          "left",
		artValign:         "top",
		styleRole:         "base",
		borderRole:        "panel_border",
		titleRole:         "panel_title",
		fillRole:          "progress_fill",
		emptyRole:         "progress_empty",
		labelRole:         "progress_label",
		value:             0,
		min:               0,
		max:               100,
		step:              1,
		intervalMs:        100,
		inputSelect:       -1,
		ratio:             0.5,
		chartMode:         "bar",
		chartResample:     "peak",
		sortColumn:        -1,
		treeColumn:        -1,
		treeRole:          "muted",
		menuFilterMode:    "prefix",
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
	case "switch":
		w.layout = ""
		w.focusable = true
	case "checkbox_group":
		w.layout = ""
		w.focusable = true
	case "calendar":
		w.layout = ""
		w.focusable = true
		w.minWidth = 22
	case "datetime_picker":
		w.layout = ""
		w.focusable = true
		w.minWidth = 22
	case "time_picker":
		w.layout = ""
		w.focusable = true
	case "color_picker":
		w.layout = ""
		w.focusable = true
		w.colorValue = rtuiColorRGB(255, 255, 255)
	case "canvas":
		w.layout = ""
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

func rtuiParseDateValue(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func rtuiFormatDateValue(t time.Time) string {
	return t.Format("2006-01-02")
}

func rtuiParseTimeValue(s string) (int, int, int, bool) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 && len(parts) != 3 {
		return 0, 0, 0, false
	}
	nums := make([]int, 3)
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return 0, 0, 0, false
		}
		nums[i] = n
	}
	if nums[0] > 23 || nums[1] > 59 || nums[2] > 59 {
		return 0, 0, 0, false
	}
	return nums[0], nums[1], nums[2], true
}

func rtuiFormatTimeValue(h, m, sec int, showSeconds bool) string {
	if h < 0 {
		h = 0
	}
	if h > 23 {
		h = 23
	}
	if m < 0 {
		m = 0
	}
	if m > 59 {
		m = 59
	}
	if sec < 0 {
		sec = 0
	}
	if sec > 59 {
		sec = 59
	}
	if showSeconds {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%02d:%02d", h, m)
}

func rtuiCheckboxGroupLabel(item any) string {
	if m, ok := item.(map[string]any); ok {
		for _, k := range []string{"label", "text", "value"} {
			if raw, ok := m[k]; ok {
				return fmt.Sprint(raw)
			}
		}
	}
	return fmt.Sprint(item)
}

func rtuiCheckboxGroupDisabled(item any) bool {
	if m, ok := item.(map[string]any); ok {
		if raw, ok := m["disabled"]; ok {
			if b, ok := raw.(bool); ok {
				return b
			}
		}
	}
	return false
}

func rtuiCheckboxGroupChecked(item any, idx int, existing map[int]bool) bool {
	if m, ok := item.(map[string]any); ok {
		if raw, ok := m["checked"]; ok {
			if b, ok := raw.(bool); ok {
				return b
			}
		}
	}
	if existing != nil {
		return existing[idx]
	}
	return false
}

func rtuiCheckboxGroupIndeterminate(item any) bool {
	if m, ok := item.(map[string]any); ok {
		if raw, ok := m["indeterminate"]; ok {
			if b, ok := raw.(bool); ok {
				return b
			}
		}
	}
	return false
}

func rtuiCheckboxGroupMetadata(item any, keys ...string) string {
	if m, ok := item.(map[string]any); ok {
		for _, key := range keys {
			if raw, ok := m[key]; ok && raw != nil {
				return fmt.Sprint(raw)
			}
		}
	}
	return ""
}

func rtuiCheckboxGroupDescription(item any) string {
	return rtuiCheckboxGroupMetadata(item, "description", "help")
}

func rtuiCheckboxGroupTooltip(item any) string {
	if tip := rtuiCheckboxGroupMetadata(item, "tooltip"); tip != "" {
		return tip
	}
	if desc := rtuiCheckboxGroupMetadata(item, "description"); desc != "" {
		return desc
	}
	return rtuiCheckboxGroupMetadata(item, "help")
}

func rtuiCheckboxGroupAccessibleLabel(item any) string {
	if label := rtuiCheckboxGroupMetadata(item, "accessible_label"); label != "" {
		return label
	}
	return rtuiCheckboxGroupLabel(item)
}

func rtuiCheckboxGroupStates(w *rtuiWidget) map[string]any {
	checked := []any{}
	indeterminate := []any{}
	labels := []any{}
	total := 0
	for i, item := range w.items {
		if rtuiCheckboxGroupDisabled(item) {
			continue
		}
		total++
		labels = append(labels, rtuiCheckboxGroupAccessibleLabel(item))
		if rtuiCheckboxGroupIndeterminate(item) {
			indeterminate = append(indeterminate, i)
		} else if w.groupChecked != nil && w.groupChecked[i] {
			checked = append(checked, i)
		}
	}
	state := "unchecked"
	if len(indeterminate) > 0 && len(checked) == 0 {
		state = "mixed"
	} else if len(indeterminate) > 0 || (len(checked) > 0 && len(checked) < total) {
		state = "mixed"
	} else if len(checked) == total && total > 0 {
		state = "checked"
	}
	return map[string]any{
		"checked_items": checked, "checked_indices": checked,
		"indeterminate_items": indeterminate, "mixed": len(indeterminate) > 0,
		"group_state": state, "labels": labels,
	}
}

func rtuiColorHex(c uint32) string {
	r, g, b, ok := rtuiColorRGBParts(c)
	if !ok {
		return "#000000"
	}
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func rtuiColorWithParts(c uint32) (int, int, int) {
	r, g, b, ok := rtuiColorRGBParts(c)
	if !ok {
		return 0, 0, 0
	}
	return r, g, b
}

var rtuiDefaultMonthNames = []string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

var rtuiDefaultWeekdayNames = []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}

func rtuiCalendarMonthName(w *rtuiWidget, month int) string {
	if month < 1 {
		month = 1
	}
	idx := (month - 1) % 12
	if w != nil && len(w.monthNames) == 12 {
		return w.monthNames[idx]
	}
	return rtuiDefaultMonthNames[idx]
}

func rtuiCalendarWeekdayLabels(w *rtuiWidget) []string {
	names := rtuiDefaultWeekdayNames
	if w != nil && len(w.weekdayNames) == 7 {
		names = w.weekdayNames
	}
	if w != nil && w.weekStart == 1 {
		out := make([]string, 0, 7)
		for i := 1; i < 7; i++ {
			out = append(out, names[i])
		}
		out = append(out, names[0])
		return out
	}
	out := make([]string, len(names))
	copy(out, names)
	return out
}

func rtuiCalendarDateDisabled(w *rtuiWidget, t time.Time) bool {
	if w == nil {
		return false
	}
	date := rtuiFormatDateValue(t)
	for _, raw := range w.disabledDates {
		if raw == date {
			return true
		}
	}
	if minT, ok := rtuiParseDateValue(w.minDate); ok && t.Before(minT) {
		return true
	}
	if maxT, ok := rtuiParseDateValue(w.maxDate); ok && t.After(maxT) {
		return true
	}
	return false
}

func rtuiCalendarDateMarked(w *rtuiWidget, t time.Time) bool {
	if w == nil {
		return false
	}
	date := rtuiFormatDateValue(t)
	for _, raw := range w.markedDates {
		if raw == date {
			return true
		}
	}
	return false
}

func rtuiCalendarRangeBounds(w *rtuiWidget) (time.Time, time.Time, bool) {
	if w == nil {
		return time.Time{}, time.Time{}, false
	}
	if w.rangeSelect {
		if anchor, ok := rtuiParseDateValue(w.calRangeAnchor); ok {
			end, okEnd := rtuiParseDateValue(w.dateValue)
			if !okEnd {
				end = anchor
			}
			if end.Before(anchor) {
				anchor, end = end, anchor
			}
			return anchor, end, true
		}
	}
	start, ok := rtuiParseDateValue(w.dateValue)
	if !ok {
		return time.Time{}, time.Time{}, false
	}
	end, ok := rtuiParseDateValue(w.rangeEnd)
	if !ok {
		return start, start, false
	}
	if end.Before(start) {
		start, end = end, start
	}
	return start, end, true
}

func rtuiDateListFromValue(value any, key string) ([]string, error) {
	arr, err := rtuiParseAnyArray(value, key)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for i, raw := range arr {
		switch v := raw.(type) {
		case string:
			t, ok := rtuiParseDateValue(v)
			if !ok {
				return nil, fmt.Errorf("option %s[%d] must be YYYY-MM-DD", key, i)
			}
			out = append(out, rtuiFormatDateValue(t))
		case map[string]any:
			startRaw, _ := v["start"].(string)
			endRaw, _ := v["end"].(string)
			if startRaw == "" {
				startRaw, _ = v["date"].(string)
			}
			startT, ok := rtuiParseDateValue(startRaw)
			if !ok {
				return nil, fmt.Errorf("option %s[%d].start or date must be YYYY-MM-DD", key, i)
			}
			endT := startT
			if endRaw != "" {
				var okEnd bool
				endT, okEnd = rtuiParseDateValue(endRaw)
				if !okEnd {
					return nil, fmt.Errorf("option %s[%d].end must be YYYY-MM-DD", key, i)
				}
			}
			if endT.Before(startT) {
				startT, endT = endT, startT
			}
			for d := startT; !d.After(endT); d = d.AddDate(0, 0, 1) {
				out = append(out, rtuiFormatDateValue(d))
			}
		default:
			return nil, fmt.Errorf("option %s[%d] must be a date string or map", key, i)
		}
	}
	return out, nil
}

func rtuiColorPickerPalette(w *rtuiWidget) []uint32 {
	if w != nil && len(w.items) > 0 {
		out := make([]uint32, 0, len(w.items))
		for _, item := range w.items {
			if c, err := rtuiColorFromAny(item); err == nil {
				out = append(out, c)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	out := make([]uint32, 16)
	for i := 0; i < 16; i++ {
		out[i] = rtuiColorIndexed(uint8(i))
	}
	return out
}

func rtuiColorPickerColumns(w *rtuiWidget) int {
	if w == nil {
		return 8
	}
	width := w.width
	if width <= 0 && w.rect.w > 0 {
		width = w.rect.w
	}
	if width <= 0 {
		width = 24
	}
	cols := 8
	if width >= 32 {
		cols = 12
	}
	if max := width / 3; max < cols {
		cols = max
	}
	if cols < 1 {
		cols = 1
	}
	return cols
}

func rtuiEffectEase(progress float64, easing string) float64 {
	if progress <= 0 {
		return 0
	}
	if progress >= 1 {
		return 1
	}
	switch strings.ToLower(strings.TrimSpace(easing)) {
	case "ease_in":
		return progress * progress
	case "ease_out":
		return 1 - (1-progress)*(1-progress)
	case "ease_in_out":
		if progress < 0.5 {
			return 2 * progress * progress
		}
		return 1 - math.Pow(-2*progress+2, 2)/2
	}
	return progress
}

func rtuiClampDate(t time.Time, minT, maxT time.Time, hasMin, hasMax bool) time.Time {
	if hasMin && t.Before(minT) {
		t = minT
	}
	if hasMax && t.After(maxT) {
		t = maxT
	}
	return t
}

func rtuiCalendarState(w *rtuiWidget) time.Time {
	t, ok := rtuiParseDateValue(w.dateValue)
	if !ok {
		now := time.Now()
		t = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
		w.dateValue = rtuiFormatDateValue(t)
	}
	if w.weekStart != 0 {
		w.weekStart = 1
	}
	return t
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
	case "width", "height", "min_width", "min_height", "max_width", "max_height", "spacing", "row_spacing", "tile_row_height", "tile_row_span", "float_x", "float_y", "float_width", "float_height", "float_z", "week_start", "effect_ms", "effect_fps", "tooltip_delay_ms", "timezone_offset", "art_offset_x", "art_offset_y", "drag_threshold", "tab_index":
		n, err := needInt()
		if err != nil {
			return err
		}
		if n < 0 && key != "tab_index" && key != "timezone_offset" {
			return fmt.Errorf("option %q cannot be negative", key)
		}
		if key == "timezone_offset" && (n < -14*60 || n > 14*60) {
			return errors.New("option \"timezone_offset\" must be between -840 and 840 minutes")
		}
		if key == "effect_fps" && (n < 1 || n > 120) {
			return errors.New("option \"effect_fps\" must be between 1 and 120")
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
		case "week_start":
			if n != 0 && n != 1 {
				return errors.New("option \"week_start\" must be 0 (Sunday) or 1 (Monday)")
			}
			w.weekStart = n
		case "effect_ms":
			w.effectMs = n
		case "effect_fps":
			w.effectFps = n
		case "tooltip_delay_ms":
			w.tooltipDelayMs = n
		case "timezone_offset":
			w.timezoneOffset = n
		case "art_offset_x":
			w.artOffsetX = n
		case "art_offset_y":
			w.artOffsetY = n
		case "drag_threshold":
			if n < 1 {
				return errors.New("option \"drag_threshold\" must be >= 1")
			}
			w.dragThreshold = n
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
	case "hidden", "enabled", "focusable", "wrap", "ellipsis", "masked", "password", "read_only", "readonly", "hscroll", "resizable_columns", "multi_select", "resizable", "linked", "reorderable", "movable", "scrollable", "tile_break", "floating", "indeterminate", "tristate", "axes", "legend", "grid", "effect_loop", "show_seconds", "hour12", "range_select", "time_focused", "draggable", "droppable", "drag_ghost", "reduced_motion", "activate_on_select", "filterable":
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
		case "read_only", "readonly":
			w.readOnly = b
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
		case "activate_on_select":
			w.activateOnSelect = b
		case "filterable":
			w.filterable = b
		case "indeterminate":
			w.indeterminate = b
			if b {
				w.checked = false
			}
		case "tristate":
			w.tristate = b
		case "axes":
			w.chartAxes = b
		case "legend":
			w.chartLegend = b
		case "grid":
			w.chartGrid = b
		case "effect_loop":
			w.effectLoop = b
		case "show_seconds":
			w.showSeconds = b
			w.timeValue = rtuiFormatTimeValue(w.timeHour, w.timeMinute, w.timeSecond, w.showSeconds)
		case "hour12":
			w.hour12 = b
		case "range_select":
			w.rangeSelect = b
			if b && w.rangeEnd == "" {
				w.rangeEnd = w.dateValue
			}
		case "time_focused":
			w.dateTimeTime = b
		case "draggable":
			w.draggable = b
		case "droppable":
			w.droppable = b
		case "drag_ghost":
			w.dragGhost = b
		case "reduced_motion":
			w.reducedMotion = b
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
				w.scrollManual = false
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
			valuesRaw, hasValues := m["values"]
			pointsRaw, hasPoints := m["points"]
			if !hasValues && !hasPoints {
				return fmt.Errorf("option \"series[%d].values\" or \"points\" is required", i)
			}
			values := []float64{}
			if hasValues {
				valuesArr, err := rtuiParseAnyArray(valuesRaw, fmt.Sprintf("series[%d].values", i))
				if err != nil {
					return err
				}
				values = make([]float64, 0, len(valuesArr))
				for _, rawValue := range valuesArr {
					f, ok := rtuiFloatFromAny(rawValue)
					if !ok {
						return fmt.Errorf("option \"series[%d].values\" must contain numbers", i)
					}
					values = append(values, f)
				}
			}
			points := []rtuiChartPoint{}
			if hasPoints {
				pointsArr, err := rtuiParseAnyArray(pointsRaw, fmt.Sprintf("series[%d].points", i))
				if err != nil {
					return err
				}
				for pi, rawPoint := range pointsArr {
					var px, py float64
					switch rp := rawPoint.(type) {
					case map[string]any:
						xv, okx := rtuiFloatFromAny(rp["x"])
						yv, oky := rtuiFloatFromAny(rp["y"])
						if !okx || !oky {
							return fmt.Errorf("option \"series[%d].points[%d]\" needs numeric x and y", i, pi)
						}
						px, py = xv, yv
					default:
						pair, err := rtuiParseAnyArray(rawPoint, fmt.Sprintf("series[%d].points[%d]", i, pi))
						if err != nil || len(pair) != 2 {
							return fmt.Errorf("option \"series[%d].points[%d]\" must be {x,y} or [x,y]", i, pi)
						}
						xv, okx := rtuiFloatFromAny(pair[0])
						yv, oky := rtuiFloatFromAny(pair[1])
						if !okx || !oky {
							return fmt.Errorf("option \"series[%d].points[%d]\" needs numeric coordinates", i, pi)
						}
						px, py = xv, yv
					}
					points = append(points, rtuiChartPoint{x: px, y: py})
				}
			}
			gradient := false
			if rawGradient, exists := m["gradient"]; exists {
				b, ok := rtuiBoolFromAny(rawGradient)
				if !ok {
					return fmt.Errorf("option \"series[%d].gradient\" must be boolean", i)
				}
				gradient = b
			}
			label := ""
			if rawLabel, exists := m["label"]; exists {
				s, ok := rawLabel.(string)
				if !ok {
					return fmt.Errorf("option \"series[%d].label\" must be a string", i)
				}
				label = s
			}
			overrides := make(map[string]any)
			for k, v := range m {
				if k == "values" || k == "points" || k == "gradient" || k == "label" {
					continue
				}
				overrides[k] = v
			}
			if _, err := rtuiStyleFromMap(overrides, rtuiStyle{}, theme); err != nil {
				return fmt.Errorf("option \"series[%d]\": %w", i, err)
			}
			chartSeries = append(chartSeries, rtuiChartSeries{values: values, points: points, label: label, gradient: gradient, styleOverrides: overrides})
		}
		w.series = nil
		w.chartSeries = chartSeries
	case "chart":
		s, err := needString()
		if err != nil {
			return err
		}
		switch s {
		case "bar", "stacked", "sparkline", "line", "braille", "blocks", "area", "scatter", "histogram", "pie", "donut":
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
	case "filter_text", "filter_mode", "filter_placeholder":
		s, err := needString()
		if err != nil {
			return err
		}
		switch key {
		case "filter_text":
			w.menuFilterText = rtuiSanitizeSingleLine(s)
		case "filter_mode":
			m := strings.ToLower(strings.TrimSpace(s))
			if m == "" {
				m = "prefix"
			}
			if m != "prefix" && m != "contains" && m != "fuzzy" {
				return errors.New("option \"filter_mode\" must be prefix, contains, or fuzzy")
			}
			w.menuFilterMode = m
		case "filter_placeholder":
			w.menuFilterPlaceholder = s
		}
	case "syntax":
		var raw any
		switch v := value.(type) {
		case nil:
			w.syntax = nil
			w.syntaxCache = rtuiSyntaxCache{}
			return nil
		case string:
			trimmed := strings.TrimSpace(v)
			if trimmed == "" {
				w.syntax = nil
				w.syntaxCache = rtuiSyntaxCache{}
				return nil
			}
			if rtuiSyntaxFileTypeName(trimmed) {
				// File-based definitions live in the standard system directory.
				// A missing or unusable file falls back to plain text.
				w.syntax = rtuiLoadSyntaxFile(trimmed)
				w.syntaxCache = rtuiSyntaxCache{}
				return nil
			}
			if err := yaml.Unmarshal([]byte(v), &raw); err != nil {
				return fmt.Errorf("option \"syntax\": %v", err)
			}
		case map[string]any:
			raw = v
		default:
			return errors.New("option \"syntax\" must be a YAML string, map, or nil")
		}
		spec, err := rtuiCompileSyntaxSpec(raw)
		if err != nil {
			return err
		}
		w.syntax = spec
		w.syntaxCache = rtuiSyntaxCache{}
		return nil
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
		w.scrollManual = false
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
			if w.kind == "text_area" {
				w.scrollManual = true
			}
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
		if w.kind == "color_picker" {
			colors := make([]any, len(items))
			for i, item := range items {
				c, err := rtuiColorFromAny(item)
				if err != nil {
					return fmt.Errorf("option \"items[%d]\": %w", i, err)
				}
				colors[i] = int(c)
			}
			items = colors
		}
		w.items = items
		if w.kind == "checkbox_group" {
			checked := map[int]bool{}
			for i, item := range items {
				if rtuiCheckboxGroupChecked(item, i, nil) {
					checked[i] = true
				}
			}
			w.groupChecked = checked
		}
		if len(items) == 0 {
			w.selected = 0
		} else if w.selected >= len(items) {
			w.selected = len(items) - 1
		}
		if rtuiMenuFilterable(w) {
			rtuiMenuEnsureFilterSelection(w)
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
	case "date", "min_date", "max_date", "range_end":
		s, err := needString()
		if err != nil {
			return err
		}
		if s != "" {
			if _, ok := rtuiParseDateValue(s); !ok {
				return fmt.Errorf("option %q must be YYYY-MM-DD", key)
			}
		}
		switch key {
		case "date":
			w.dateValue = s
			if t, ok := rtuiParseDateValue(s); ok {
				w.calYear, w.calMonth, w.calDay = t.Year(), int(t.Month()), t.Day()
			}
			if w.rangeSelect && w.rangeEnd == "" {
				w.rangeEnd = s
			}
			w.calRangeAnchor = s
		case "min_date":
			w.minDate = s
		case "max_date":
			w.maxDate = s
		case "range_end":
			w.rangeEnd = s
		}
	case "disabled_dates", "marked_dates":
		dates, err := rtuiDateListFromValue(value, key)
		if err != nil {
			return err
		}
		if key == "disabled_dates" {
			w.disabledDates = dates
		} else {
			w.markedDates = dates
		}
	case "month_names", "weekday_names":
		arr, err := rtuiParseAnyArray(value, key)
		if err != nil {
			return err
		}
		names := make([]string, len(arr))
		for i, raw := range arr {
			name, ok := raw.(string)
			if !ok || name == "" {
				return fmt.Errorf("option %q[%d] must be a non-empty string", key, i)
			}
			names[i] = name
		}
		if key == "month_names" && len(names) != 12 {
			return errors.New("option \"month_names\" must contain 12 names")
		}
		if key == "weekday_names" && len(names) != 7 {
			return errors.New("option \"weekday_names\" must contain 7 names")
		}
		if key == "month_names" {
			w.monthNames = names
		} else {
			w.weekdayNames = names
		}
	case "time":
		s, err := needString()
		if err != nil {
			return err
		}
		h, m, sec, ok := rtuiParseTimeValue(s)
		if !ok {
			return errors.New("option \"time\" must be HH:MM or HH:MM:SS")
		}
		w.timeHour, w.timeMinute, w.timeSecond = h, m, sec
		w.timeValue = rtuiFormatTimeValue(h, m, sec, w.showSeconds)
	case "timezone":
		s, err := needString()
		if err != nil {
			return err
		}
		w.timezone = s
	case "color":
		c, err := rtuiColorFromAny(value)
		if err != nil {
			return fmt.Errorf("option \"color\": %w", err)
		}
		w.colorValue = c
	case "picker_mode":
		s, err := needString()
		if err != nil {
			return err
		}
		if s != "palette" && s != "rgb" {
			return errors.New("option \"picker_mode\" must be palette or rgb")
		}
		w.pickerMode = s
	case "x_labels":
		arr, err := rtuiParseAnyArray(value, "x_labels")
		if err != nil {
			return err
		}
		labels := make([]string, 0, len(arr))
		for _, raw := range arr {
			labels = append(labels, fmt.Sprint(raw))
		}
		w.chartXLabels = labels
	case "x_label", "y_label":
		s, err := needString()
		if err != nil {
			return err
		}
		if key == "x_label" {
			w.chartXLabel = s
		} else {
			w.chartYLabel = s
		}
	case "x_min", "x_max":
		f, ok := rtuiFloatFromAny(value)
		if !ok {
			return fmt.Errorf("option %q must be numeric", key)
		}
		if key == "x_min" {
			w.xMin = f
			w.xMinSet = true
		} else {
			w.xMax = f
			w.xMaxSet = true
		}
	case "effect":
		s, err := needString()
		if err != nil {
			return err
		}
		s = strings.ToLower(strings.TrimSpace(s))
		switch s {
		case "", "none", "off":
			w.effect = ""
		case "wipe", "fade", "dissolve", "slide", "clear":
			w.effect = s
		default:
			return fmt.Errorf("unknown effect %q", s)
		}
	case "effect_direction":
		s, err := needString()
		if err != nil {
			return err
		}
		s = strings.ToLower(strings.TrimSpace(s))
		switch s {
		case "left", "right", "up", "down":
			w.effectDir = s
		default:
			return errors.New("option \"effect_direction\" must be left, right, up, or down")
		}
	case "effect_easing":
		s, err := needString()
		if err != nil {
			return err
		}
		s = strings.ToLower(strings.TrimSpace(s))
		switch s {
		case "linear", "ease_in", "ease_out", "ease_in_out":
			w.effectEasing = s
		default:
			return errors.New("option \"effect_easing\" must be linear, ease_in, ease_out, or ease_in_out")
		}
	case "tooltip":
		s, err := needString()
		if err != nil {
			return err
		}
		w.tooltip = s
	case "tooltip_role", "tooltip_border_role", "marked_role":
		s, err := needString()
		if err != nil {
			return err
		}
		if s == "" || !theme.hasStyleRole(s) {
			return fmt.Errorf("unknown theme style role %q", s)
		}
		switch key {
		case "tooltip_role":
			w.tooltipRole = s
		case "tooltip_border_role":
			w.tooltipBorderRole = s
		case "marked_role":
			w.markedRole = s
		}
	case "drop_filter":
		m, ok := value.(map[string]any)
		if !ok {
			return errors.New("option \"drop_filter\" must be a map")
		}
		copied := make(map[string]any, len(m))
		for k, v := range m {
			switch k {
			case "prefix", "contains", "keys", "match", "min_items", "max_items":
				copied[k] = v
			default:
				return fmt.Errorf("unknown drop_filter key %q", k)
			}
		}
		w.dropFilter = copied
	case "background":
		s, err := needString()
		if err != nil {
			return err
		}
		w.backgroundText = s
		w.backgroundArt = nil
	case "background_role":
		s, err := needString()
		if err != nil {
			return err
		}
		if s != "" && !theme.hasStyleRole(s) {
			return fmt.Errorf("unknown theme style role %q", s)
		}
		w.backgroundRole = s
	case "background_ansi", "ansi":
		s, err := needString()
		if err != nil {
			return err
		}
		rows, err := rtuiParseANSIArtChecked(s)
		if err != nil {
			return err
		}
		if key == "ansi" {
			w.items = rows
		} else {
			w.backgroundText = ""
			w.backgroundArt = rows
		}
	case "background_art":
		rows, err := rtuiParseArtRows(value, "background_art")
		if err != nil {
			return err
		}
		w.backgroundText = ""
		w.backgroundArt = rows
	case "background_fit", "art_fit":
		s, err := needString()
		if err != nil {
			return err
		}
		s = strings.ToLower(strings.TrimSpace(s))
		if key == "art_fit" {
			switch s {
			case "none", "contain", "stretch", "cover":
				w.artFit = s
			default:
				return errors.New("option \"art_fit\" must be none, contain, stretch, or cover")
			}
		} else {
			switch s {
			case "tile", "none", "contain", "stretch", "cover":
				w.backgroundFit = s
			default:
				return errors.New("option \"background_fit\" must be tile, none, contain, stretch, or cover")
			}
		}
	case "background_align", "art_align":
		s, err := needString()
		if err != nil {
			return err
		}
		s = strings.ToLower(strings.TrimSpace(s))
		switch s {
		case "left", "start":
			s = "left"
		case "center":
			s = "center"
		case "right", "end":
			s = "right"
		default:
			return fmt.Errorf("option %q must be left, center, or right", key)
		}
		if key == "art_align" {
			w.artAlign = s
		} else {
			w.backgroundAlign = s
		}
	case "background_valign", "art_valign":
		s, err := needString()
		if err != nil {
			return err
		}
		s = strings.ToLower(strings.TrimSpace(s))
		switch s {
		case "top", "start":
			s = "top"
		case "middle", "center":
			s = "middle"
		case "bottom", "end":
			s = "bottom"
		default:
			return fmt.Errorf("option %q must be top, middle, or bottom", key)
		}
		if key == "art_valign" {
			w.artValign = s
		} else {
			w.backgroundValign = s
		}
	case "drag_type":
		s, err := needString()
		if err != nil {
			return err
		}
		w.dragType = s
	case "drag_data":
		w.dragData = value
	case "drop_types":
		arr, err := rtuiParseAnyArray(value, "drop_types")
		if err != nil {
			return err
		}
		types := make([]string, 0, len(arr))
		for _, raw := range arr {
			s, ok := raw.(string)
			if !ok || s == "" {
				return errors.New("option \"drop_types\" must contain non-empty strings")
			}
			types = append(types, s)
		}
		w.dropTypes = types
	case "thresholds":
		arr, err := rtuiParseAnyArray(value, "thresholds")
		if err != nil {
			return err
		}
		ths := make([]rtuiChartThreshold, 0, len(arr))
		for i, raw := range arr {
			th := rtuiChartThreshold{role: "warning"}
			if f, ok := rtuiFloatFromAny(raw); ok {
				th.value = f
				ths = append(ths, th)
				continue
			}
			m, ok := raw.(map[string]any)
			if !ok {
				return fmt.Errorf("option \"thresholds[%d]\" must be numeric or a map", i)
			}
			rawVal, exists := m["value"]
			if !exists {
				return fmt.Errorf("option \"thresholds[%d].value\" is required", i)
			}
			f, ok := rtuiFloatFromAny(rawVal)
			if !ok {
				return fmt.Errorf("option \"thresholds[%d].value\" must be numeric", i)
			}
			th.value = f
			if rawLabel, exists := m["label"]; exists {
				th.label = fmt.Sprint(rawLabel)
			}
			if rawRole, exists := m["style_role"]; exists {
				role, ok := rawRole.(string)
				if !ok || !theme.hasStyleRole(role) {
					return fmt.Errorf("option \"thresholds[%d].style_role\" is invalid", i)
				}
				th.role = role
			}
			ths = append(ths, th)
		}
		w.chartThresholds = ths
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

func (t *rtuiTheme) syntaxStyle(w *rtuiWidget, baseStyle rtuiStyle, role string) rtuiStyle {
	if t == nil || role == "" {
		return baseStyle
	}
	if _, ok := t.styles[role]; !ok {
		return baseStyle
	}
	st := t.widgetStyle(w, role)
	if !t.bgExplicit[role] {
		st.bg = baseStyle.bg
	}
	return st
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
	case "button", "switch":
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
	case "checkbox_group":
		max := 0
		for _, item := range w.items {
			width := 4 + rtuiLineDisplayWidth(rtuiCheckboxGroupLabel(item))
			if desc := rtuiCheckboxGroupDescription(item); desc != "" {
				width += 3 + rtuiLineDisplayWidth(desc)
			}
			if width > max {
				max = width
			}
		}
		if max < w.minWidth {
			max = w.minWidth
		}
		return max
	case "calendar", "datetime_picker":
		if w.minWidth > 0 {
			return w.minWidth
		}
		return 22
	case "time_picker":
		width := 8
		if w.showSeconds {
			width = 8
		}
		if w.hour12 {
			width += 3
		}
		if w.timezone != "" {
			width += 1 + rtuiLineDisplayWidth(w.timezone)
		}
		if w.minWidth > 0 && w.minWidth > width {
			width = w.minWidth
		}
		return width
	case "color_picker":
		width := 24
		if w.minWidth > 0 && w.minWidth > width {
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
			if width := rtuiLineDisplayWidth(rtuiMenuItemLabel(item)); width > max {
				max = width
			}
		}
		width := max + 2
		if rtuiMenuFilterable(w) {
			if fw := rtuiLineDisplayWidth(w.menuFilterText) + 2; fw > width {
				width = fw
			}
		}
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
	case "canvas":
		if w.minWidth > 0 {
			return w.minWidth
		}
		return 1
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
	case "button", "checkbox", "switch":
		height := 1
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "checkbox_group":
		height := len(w.items)
		if height < 1 {
			height = 1
		}
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "calendar":
		if w.minHeight > 0 {
			return w.minHeight
		}
		return 8
	case "datetime_picker":
		if w.minHeight > 0 {
			return w.minHeight
		}
		return 9
	case "time_picker":
		height := 1
		if height < w.minHeight {
			height = w.minHeight
		}
		return height
	case "color_picker":
		height := 5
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
		if rtuiMenuFilterable(w) {
			height++
		}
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
	case "canvas":
		if w.minHeight > 0 {
			return w.minHeight
		}
		return 1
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

type rtuiANSIState struct {
	fg, bg                              uint32
	bold, dim, italic, underline, blink bool
	reverse, hidden, crossed            bool
}

func (st *rtuiANSIState) reset() {
	*st = rtuiANSIState{}
}

func (st *rtuiANSIState) cell(glyph string) map[string]any {
	m := map[string]any{"glyph": glyph}
	fg := st.fg
	if st.bold && fg&0xff000000 == rtuiColorIndexedFlag {
		if idx := fg & 0xff; idx < 8 {
			fg = rtuiColorIndexed(uint8(idx + 8))
		}
	}
	if fg != 0 {
		m["fg"] = int(fg)
	}
	if st.bg != 0 {
		m["bg"] = int(st.bg)
	}
	if st.bold {
		m["bold"] = true
	}
	if st.dim {
		m["dim"] = true
	}
	if st.italic {
		m["italic"] = true
	}
	if st.underline {
		m["underline"] = true
	}
	if st.blink {
		m["blink"] = true
	}
	if st.reverse {
		m["reverse"] = true
	}
	if st.hidden {
		m["hidden"] = true
	}
	if st.crossed {
		m["crossed"] = true
	}
	return m
}

func rtuiANSIParseSGR(st *rtuiANSIState, body string) {
	params := []int{}
	if body == "" {
		params = []int{0}
	} else {
		for _, part := range strings.Split(body, ";") {
			if part == "" {
				params = append(params, 0)
				continue
			}
			n, err := strconv.Atoi(part)
			if err != nil {
				return
			}
			params = append(params, n)
		}
	}
	for i := 0; i < len(params); i++ {
		p := params[i]
		switch {
		case p == 0:
			st.reset()
		case p == 1:
			st.bold = true
		case p == 2:
			st.dim = true
		case p == 3:
			st.italic = true
		case p == 4:
			st.underline = true
		case p == 5 || p == 6:
			st.blink = true
		case p == 7:
			st.reverse = true
		case p == 8:
			st.hidden = true
		case p == 9:
			st.crossed = true
		case p == 22:
			st.bold = false
			st.dim = false
		case p == 23:
			st.italic = false
		case p == 24:
			st.underline = false
		case p == 25:
			st.blink = false
		case p == 27:
			st.reverse = false
		case p == 28:
			st.hidden = false
		case p == 29:
			st.crossed = false
		case p >= 30 && p <= 37:
			st.fg = rtuiColorIndexed(uint8(p - 30))
		case p == 39:
			st.fg = 0
		case p >= 40 && p <= 47:
			st.bg = rtuiColorIndexed(uint8(p - 40))
		case p == 49:
			st.bg = 0
		case p >= 90 && p <= 97:
			st.fg = rtuiColorIndexed(uint8(p - 90 + 8))
		case p >= 100 && p <= 107:
			st.bg = rtuiColorIndexed(uint8(p - 100 + 8))
		case p == 38 || p == 48:
			if i+1 >= len(params) {
				continue
			}
			mode := params[i+1]
			var c uint32
			ok := false
			if mode == 5 && i+2 < len(params) {
				idx := params[i+2]
				if idx >= 0 && idx <= 255 {
					c = rtuiColorIndexed(uint8(idx))
					ok = true
				}
				i += 2
			} else if mode == 2 && i+4 < len(params) {
				r, g, b := params[i+2], params[i+3], params[i+4]
				if r >= 0 && r <= 255 && g >= 0 && g <= 255 && b >= 0 && b <= 255 {
					c = rtuiColorRGB(uint8(r), uint8(g), uint8(b))
					ok = true
				}
				i += 4
			}
			if ok {
				if p == 38 {
					st.fg = c
				} else {
					st.bg = c
				}
			}
		}
	}
}

const rtuiCP437High = "ÇüéâäàåçêëèïîìÄÅÉæÆôöòûùÿÖÜ¢£¥₧ƒáíóúñÑªº¿⌐¬½¼¡«»░▒▓│┤╡╢╖╕╣║╗╝╜╛┐└┴┬├─┼╞╟╚╔╩╦╠═╬╧╨╤╥╙╘╒╓╫╪┘┌█▄▌▐▀αßΓπΣσµτΦΘΩδ∞φε∩≡±≥≤⌠⌡÷≈°∙·√ⁿ²■\u00a0"

func rtuiDecodeANSIText(data []byte, encoding string) (string, error) {
	enc := strings.ToLower(strings.TrimSpace(encoding))
	if enc == "" {
		enc = "auto"
	}
	as := []rune(rtuiCP437High)
	switch enc {
	case "auto":
		if utf8.Valid(data) {
			return string(data), nil
		}
		enc = "cp437"
	case "utf8", "utf-8":
		return string(data), nil
	case "cp437", "ibm437", "dos":
	default:
		return "", fmt.Errorf("unsupported ANSI art encoding %q", encoding)
	}
	if len(as) != 128 {
		// Defensive fallback: treat high bytes as replacement characters rather
		// than producing a short/incorrect table lookup.
		as = nil
	}
	var b strings.Builder
	b.Grow(len(data))
	for _, c := range data {
		if c < 0x80 {
			b.WriteByte(c)
			continue
		}
		if as != nil {
			b.WriteRune(as[int(c)-0x80])
		} else {
			b.WriteRune(utf8.RuneError)
		}
	}
	return b.String(), nil
}

const (
	rtuiMaxANSIArtWidth  = 4096
	rtuiMaxANSIArtHeight = 4096
	rtuiMaxANSIArtCells  = 1 << 18
)

func rtuiANSIDimensionsValid(width, height int) bool {
	if width < 0 || height < 0 || width > rtuiMaxANSIArtWidth || height > rtuiMaxANSIArtHeight {
		return false
	}
	if width > 0 && height > 0 && width*height > rtuiMaxANSIArtCells {
		return false
	}
	return true
}

func rtuiParseSAUCEMetadataChecked(data []byte) (int, int, error) {
	idx := bytes.LastIndex(data, []byte("SAUCE00"))
	if idx < 0 || idx+128 > len(data) {
		return 0, 0, nil
	}
	rec := data[idx : idx+128]
	width := int(binary.LittleEndian.Uint16(rec[96:98]))
	height := int(binary.LittleEndian.Uint16(rec[98:100]))
	if width < 1 || height < 1 {
		return 0, 0, fmt.Errorf("ANSI artwork SAUCE dimensions %dx%d are invalid", width, height)
	}
	if !rtuiANSIDimensionsValid(width, height) {
		return 0, 0, fmt.Errorf("ANSI artwork SAUCE dimensions %dx%d exceed resource limits", width, height)
	}
	return width, height, nil
}

func rtuiParseSAUCEMetadata(data []byte) (int, int) {
	width, height, _ := rtuiParseSAUCEMetadataChecked(data)
	return width, height
}

func rtuiParseANSIArtChecked(text string) ([]any, error) {
	width, height, err := rtuiParseSAUCEMetadataChecked([]byte(text))
	if err != nil {
		return nil, err
	}
	raw := []byte(text)
	if decoded, decErr := rtuiDecodeANSIText(raw, "auto"); decErr == nil {
		text = decoded
	}
	return rtuiParseANSIArtDecodedChecked(text, width, height)
}

func rtuiParseANSIArt(text string) []any {
	rows, _ := rtuiParseANSIArtChecked(text)
	return rows
}

func rtuiParseANSIArtWithEncoding(text, encoding string) ([]any, error) {
	width, height, err := rtuiParseSAUCEMetadataChecked([]byte(text))
	if err != nil {
		return nil, err
	}
	decoded, err := rtuiDecodeANSIText([]byte(text), encoding)
	if err != nil {
		return nil, err
	}
	return rtuiParseANSIArtDecodedChecked(decoded, width, height)
}

func rtuiParseANSIArtBytes(data []byte, encoding string) ([]any, error) {
	width, height, err := rtuiParseSAUCEMetadataChecked(data)
	if err != nil {
		return nil, err
	}
	decoded, err := rtuiDecodeANSIText(data, encoding)
	if err != nil {
		return nil, err
	}
	return rtuiParseANSIArtDecodedChecked(decoded, width, height)
}

func rtuiANSIParams(body string) []int {
	if body == "" {
		return nil
	}
	parts := strings.Split(body, ";")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			out = append(out, 0)
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil
		}
		out = append(out, n)
	}
	return out
}

func rtuiANSIParam(params []int, index, def int) int {
	if index < 0 || index >= len(params) {
		return def
	}
	return params[index]
}

type rtuiANSIContinuation struct{}

type rtuiANSIEmulator struct {
	width, height  int
	rows           [][]any
	cx, cy         int
	savedX, savedY int
	autowrap       bool
	cells          int
	st             rtuiANSIState
	err            error
}

func newRTUIANSIEmulator(width, height int) *rtuiANSIEmulator {
	e := &rtuiANSIEmulator{width: width, height: height, autowrap: true}
	if !rtuiANSIDimensionsValid(width, height) {
		e.err = fmt.Errorf("ANSI artwork dimensions %dx%d exceed resource limits", width, height)
	}
	return e
}

func (e *rtuiANSIEmulator) setLimitError(detail string) {
	if e.err == nil {
		e.err = fmt.Errorf("ANSI artwork exceeds resource limits: %s", detail)
	}
}

func (e *rtuiANSIEmulator) widthLimit() int {
	if e.width > 0 {
		return e.width
	}
	return rtuiMaxANSIArtWidth
}

func (e *rtuiANSIEmulator) heightLimit() int {
	if e.height > 0 {
		return e.height
	}
	return rtuiMaxANSIArtHeight
}

func (e *rtuiANSIEmulator) inYBounds(y int) bool {
	if e.err != nil || y < 0 {
		return false
	}
	if e.height > 0 {
		return y < e.height
	}
	if y >= rtuiMaxANSIArtHeight {
		e.setLimitError("height")
		return false
	}
	return true
}

func (e *rtuiANSIEmulator) ensureRow(y int) ([]any, bool) {
	if !e.inYBounds(y) {
		return nil, false
	}
	for len(e.rows) <= y {
		e.rows = append(e.rows, nil)
	}
	return e.rows[y], true
}

func (e *rtuiANSIEmulator) ensureRowLen(y, need int) ([]any, bool) {
	if e.err != nil || need < 0 || need > e.widthLimit() {
		if need > e.widthLimit() && e.width == 0 {
			e.setLimitError("width")
		}
		return nil, false
	}
	row, ok := e.ensureRow(y)
	if !ok {
		return nil, false
	}
	if need <= len(row) {
		return row, true
	}
	delta := need - len(row)
	if e.cells+delta > rtuiMaxANSIArtCells {
		e.setLimitError("cell count")
		return nil, false
	}
	oldLen := len(row)
	if need <= cap(row) {
		row = row[:need]
		for i := oldLen; i < need; i++ {
			row[i] = nil
		}
	} else {
		newRow := make([]any, need)
		copy(newRow, row)
		row = newRow
	}
	e.rows[y] = row
	e.cells += delta
	return row, true
}

func rtuiANSIBlankCell() map[string]any {
	return map[string]any{"glyph": " "}
}

func rtuiANSICellIsContinuation(cell any) bool {
	_, ok := cell.(rtuiANSIContinuation)
	return ok
}

func rtuiANSICellWidth(cell any) int {
	if rtuiANSICellIsContinuation(cell) {
		return 0
	}
	if m, ok := cell.(map[string]any); ok {
		return rtuiLineDisplayWidth(fmt.Sprint(m["glyph"]))
	}
	return 0
}

func rtuiANSIRepairWideRow(row []any) {
	for x := 0; x < len(row); x++ {
		cell := row[x]
		if rtuiANSICellIsContinuation(cell) {
			if x == 0 || rtuiANSICellWidth(row[x-1]) != 2 {
				row[x] = rtuiANSIBlankCell()
			}
			continue
		}
		if rtuiANSICellWidth(cell) != 2 {
			continue
		}
		if x+1 >= len(row) || !rtuiANSICellIsContinuation(row[x+1]) {
			row[x] = rtuiANSIBlankCell()
			continue
		}
		x++
	}
}

func (e *rtuiANSIEmulator) setCellRaw(y, x int, cell any, width int) {
	if e.err != nil || y < 0 || x < 0 || width < 1 {
		return
	}
	if !e.inYBounds(y) {
		return
	}
	if e.width > 0 {
		if x >= e.width || x+width > e.width {
			return
		}
	} else if x+width > rtuiMaxANSIArtWidth {
		e.setLimitError("width")
		return
	}
	need := x + width
	row, ok := e.ensureRowLen(y, need)
	if !ok {
		return
	}
	if x < len(row) {
		if rtuiANSICellIsContinuation(row[x]) {
			if x > 0 {
				row[x-1] = nil
			}
			row[x] = nil
		}
		if x+1 < len(row) && rtuiANSICellIsContinuation(row[x+1]) {
			row[x+1] = nil
		}
	}
	row[x] = cell
	for k := 1; k < width; k++ {
		row[x+k] = rtuiANSIContinuation{}
	}
	e.rows[y] = row
}

func (e *rtuiANSIEmulator) clearCell(y, x int) {
	if !e.inYBounds(y) || y < 0 || x < 0 {
		return
	}
	if e.width > 0 && x >= e.width {
		return
	}
	if e.width == 0 && (y >= len(e.rows) || x >= len(e.rows[y])) {
		return
	}
	e.setCellRaw(y, x, e.st.cell(" "), 1)
}

func (e *rtuiANSIEmulator) writePrintable(glyph string, width int) {
	if e.err != nil || width <= 0 {
		return
	}
	if e.width > 0 {
		if e.autowrap && e.cx+width > e.width {
			e.cx = 0
			e.cy++
		}
		if e.cx < 0 {
			e.cx = 0
		}
		if e.cx+width > e.width {
			e.cx = e.width
			return
		}
	} else {
		if e.cx < 0 {
			e.cx = 0
		}
		if e.cx+width > rtuiMaxANSIArtWidth {
			e.setLimitError("width")
			return
		}
	}
	if !e.inYBounds(e.cy) {
		return
	}
	e.setCellRaw(e.cy, e.cx, e.st.cell(glyph), width)
	e.cx += width
	if e.width > 0 && e.cx > e.width {
		e.cx = e.width
	}
}

func (e *rtuiANSIEmulator) clampCursor() {
	if e.cx < 0 {
		e.cx = 0
	}
	if e.width > 0 && e.cx >= e.width {
		e.cx = e.width - 1
	}
	if e.cy < 0 {
		e.cy = 0
	}
	if e.height > 0 && e.cy >= e.height {
		e.cy = e.height - 1
	}
}

func (e *rtuiANSIEmulator) eraseRow(y, x0, x1 int) {
	if !e.inYBounds(y) {
		return
	}
	if x0 < 0 {
		x0 = 0
	}
	if e.width > 0 {
		if x1 >= e.width {
			x1 = e.width - 1
		}
	} else {
		if y >= len(e.rows) {
			return
		}
		if x1 >= len(e.rows[y]) {
			x1 = len(e.rows[y]) - 1
		}
	}
	for x := x0; x <= x1; x++ {
		e.clearCell(y, x)
	}
}

func (e *rtuiANSIEmulator) eraseDisplay(mode int) {
	switch mode {
	case 0:
		e.eraseRow(e.cy, e.cx, e.width-1)
		if e.height > 0 {
			for y := e.cy + 1; y < e.height; y++ {
				e.eraseRow(y, 0, e.width-1)
			}
		} else {
			for y := e.cy + 1; y < len(e.rows); y++ {
				e.eraseRow(y, 0, e.width-1)
			}
		}
	case 1:
		if e.height > 0 {
			for y := 0; y < e.cy; y++ {
				e.eraseRow(y, 0, e.width-1)
			}
		} else {
			limit := e.cy
			if limit > len(e.rows) {
				limit = len(e.rows)
			}
			for y := 0; y < limit; y++ {
				e.eraseRow(y, 0, e.width-1)
			}
		}
		e.eraseRow(e.cy, 0, e.cx)
	default:
		limitH := e.height
		if limitH <= 0 {
			limitH = len(e.rows)
		}
		if e.width > 0 {
			rows := make([][]any, limitH)
			for y := 0; y < limitH; y++ {
				row := make([]any, e.width)
				for x := range row {
					row[x] = e.st.cell(" ")
				}
				rows[y] = row
			}
			e.rows = rows
			e.cells = limitH * e.width
		} else {
			e.rows = nil
			e.cells = 0
		}
	}
}

func (e *rtuiANSIEmulator) eraseLine(mode int) {
	rowLen := 0
	if e.cy >= 0 && e.cy < len(e.rows) {
		rowLen = len(e.rows[e.cy])
	}
	if e.width > 0 {
		rowLen = e.width
	}
	switch mode {
	case 0:
		e.eraseRow(e.cy, e.cx, rowLen-1)
	case 1:
		e.eraseRow(e.cy, 0, e.cx)
	default:
		e.eraseRow(e.cy, 0, rowLen-1)
	}
}

func (e *rtuiANSIEmulator) deleteChars(n int) {
	if e.err != nil || n < 1 || !e.inYBounds(e.cy) || e.cy >= len(e.rows) {
		return
	}
	limit := e.widthLimit()
	if n > limit {
		n = limit
	}
	row := e.rows[e.cy]
	if e.cx < 0 || e.cx >= len(row) {
		return
	}
	if rtuiANSICellIsContinuation(row[e.cx]) {
		if e.cx > 0 {
			row[e.cx-1] = rtuiANSIBlankCell()
		}
		row[e.cx] = rtuiANSIBlankCell()
	}
	end := e.cx + n
	if end < e.cx {
		end = e.cx
	}
	if end < len(row) && rtuiANSICellIsContinuation(row[end]) {
		row[end] = rtuiANSIBlankCell()
	}
	if end < len(row) {
		moved := copy(row[e.cx:], row[end:])
		for x := e.cx + moved; x < len(row); x++ {
			row[x] = rtuiANSIBlankCell()
		}
	} else {
		for x := e.cx; x < len(row); x++ {
			row[x] = rtuiANSIBlankCell()
		}
	}
	if e.width > 0 {
		if len(row) < e.width {
			oldLen := len(row)
			var ok bool
			row, ok = e.ensureRowLen(e.cy, e.width)
			if !ok {
				return
			}
			for x := oldLen; x < e.width; x++ {
				row[x] = rtuiANSIBlankCell()
			}
		}
		if len(row) > e.width {
			row = row[:e.width]
		}
		e.rows[e.cy] = row
	}
	rtuiANSIRepairWideRow(e.rows[e.cy])
}

func (e *rtuiANSIEmulator) insertChars(n int) {
	if e.err != nil || n < 1 || !e.inYBounds(e.cy) {
		return
	}
	row, ok := e.ensureRow(e.cy)
	if !ok {
		return
	}
	limit := e.widthLimit()
	if e.cx < 0 {
		e.cx = 0
	}
	if e.cx > limit {
		if e.width == 0 {
			e.setLimitError("column")
		}
		return
	}
	if len(row) < e.cx {
		oldLen := len(row)
		row, ok = e.ensureRowLen(e.cy, e.cx)
		if !ok {
			return
		}
		for x := oldLen; x < e.cx; x++ {
			row[x] = rtuiANSIBlankCell()
		}
	}
	if n > limit {
		n = limit
	}
	if e.width > 0 {
		maxInsert := e.width - e.cx
		if maxInsert <= 0 {
			return
		}
		if n > maxInsert {
			n = maxInsert
		}
	} else {
		if e.cx+n > limit {
			n = limit - e.cx
			if n <= 0 {
				return
			}
		}
	}
	if n <= 0 {
		return
	}
	if e.cx > 0 && e.cx < len(row) && rtuiANSICellIsContinuation(row[e.cx]) {
		row[e.cx-1] = rtuiANSIBlankCell()
		row[e.cx] = rtuiANSIBlankCell()
	}
	newLen := len(row) + n
	if newLen > limit {
		newLen = limit
	}
	delta := newLen - len(row)
	if delta > 0 && e.cells+delta > rtuiMaxANSIArtCells {
		e.setLimitError("cell count")
		return
	}
	newRow := make([]any, 0, newLen)
	newRow = append(newRow, row[:e.cx]...)
	for k := 0; k < n && len(newRow) < newLen; k++ {
		newRow = append(newRow, rtuiANSIBlankCell())
	}
	if e.cx < len(row) && len(newRow) < newLen {
		rem := newLen - len(newRow)
		end := e.cx + rem
		if end > len(row) {
			end = len(row)
		}
		newRow = append(newRow, row[e.cx:end]...)
	}
	for len(newRow) < newLen {
		newRow = append(newRow, rtuiANSIBlankCell())
	}
	e.cells += delta
	e.rows[e.cy] = newRow
	rtuiANSIRepairWideRow(newRow)
}

func (e *rtuiANSIEmulator) moveForward(cur, n, limit int, dynamic bool) (int, bool) {
	if n < 1 {
		n = 1
	}
	if n > limit {
		if dynamic {
			e.setLimitError("cursor position")
			return 0, false
		}
		n = limit
	}
	if cur+n > limit {
		if dynamic {
			e.setLimitError("cursor position")
			return 0, false
		}
		return limit, true
	}
	return cur + n, true
}

func (e *rtuiANSIEmulator) absolutePosition(n, limit int, dynamic bool) (int, bool) {
	if n < 1 {
		n = 1
	}
	idx := n - 1
	if idx > limit {
		if dynamic {
			e.setLimitError("cursor position")
			return 0, false
		}
		return limit, true
	}
	return idx, true
}

func (e *rtuiANSIEmulator) handleCSI(body string, final rune) {
	if e.err != nil {
		return
	}
	private := strings.HasPrefix(body, "?")
	if private {
		body = body[1:]
	}
	params := rtuiANSIParams(body)
	switch final {
	case 'm':
		if !private {
			rtuiANSIParseSGR(&e.st, body)
		}
	case 'A':
		n := rtuiANSIParam(params, 0, 1)
		if n < 1 {
			n = 1
		}
		if limit := e.heightLimit(); n > limit {
			n = limit
		}
		e.cy -= n
		if e.cy < 0 {
			e.cy = 0
		}
	case 'B':
		if next, ok := e.moveForward(e.cy, rtuiANSIParam(params, 0, 1), e.heightLimit()-1, e.height == 0); ok {
			e.cy = next
		}
	case 'C':
		if next, ok := e.moveForward(e.cx, rtuiANSIParam(params, 0, 1), e.widthLimit()-1, e.width == 0); ok {
			e.cx = next
		}
	case 'D':
		n := rtuiANSIParam(params, 0, 1)
		if n < 1 {
			n = 1
		}
		if limit := e.widthLimit(); n > limit {
			n = limit
		}
		e.cx -= n
		if e.cx < 0 {
			e.cx = 0
		}
	case 'E':
		if next, ok := e.moveForward(e.cy, rtuiANSIParam(params, 0, 1), e.heightLimit()-1, e.height == 0); ok {
			e.cy = next
			e.cx = 0
		}
	case 'F':
		n := rtuiANSIParam(params, 0, 1)
		if n < 1 {
			n = 1
		}
		if limit := e.heightLimit(); n > limit {
			n = limit
		}
		e.cy -= n
		if e.cy < 0 {
			e.cy = 0
		}
		e.cx = 0
	case 'G', '`':
		if idx, ok := e.absolutePosition(rtuiANSIParam(params, 0, 1), e.widthLimit()-1, e.width == 0); ok {
			e.cx = idx
		}
	case 'd':
		if idx, ok := e.absolutePosition(rtuiANSIParam(params, 0, 1), e.heightLimit()-1, e.height == 0); ok {
			e.cy = idx
		}
	case 'H', 'f':
		row, okRow := e.absolutePosition(rtuiANSIParam(params, 0, 1), e.heightLimit()-1, e.height == 0)
		col, okCol := e.absolutePosition(rtuiANSIParam(params, 1, 1), e.widthLimit()-1, e.width == 0)
		if okRow && okCol {
			e.cy = row
			e.cx = col
		}
	case 'J':
		e.eraseDisplay(rtuiANSIParam(params, 0, 0))
	case 'K':
		e.eraseLine(rtuiANSIParam(params, 0, 0))
	case 'P':
		n := rtuiANSIParam(params, 0, 1)
		if n < 1 {
			n = 1
		}
		if limit := e.widthLimit(); n > limit {
			n = limit
		}
		e.deleteChars(n)
	case '@':
		n := rtuiANSIParam(params, 0, 1)
		if n < 1 {
			n = 1
		}
		if limit := e.widthLimit(); n > limit {
			n = limit
		}
		e.insertChars(n)
	case 'X':
		n := rtuiANSIParam(params, 0, 1)
		if n < 1 {
			n = 1
		}
		if limit := e.widthLimit(); n > limit {
			n = limit
		}
		e.eraseRow(e.cy, e.cx, e.cx+n-1)
	case 's':
		e.savedX, e.savedY = e.cx, e.cy
	case 'u':
		e.cx, e.cy = e.savedX, e.savedY
	case 'h', 'l':
		if private && len(params) > 0 && params[0] == 7 {
			e.autowrap = final == 'h'
		}
	}
}

func (e *rtuiANSIEmulator) attachCluster(cluster string) {
	if e.cy < 0 || e.cy >= len(e.rows) {
		return
	}
	row := e.rows[e.cy]
	px := e.cx - 1
	if px < 0 || px >= len(row) {
		return
	}
	if rtuiANSICellIsContinuation(row[px]) {
		px--
	}
	if px < 0 || px >= len(row) || rtuiANSICellIsContinuation(row[px]) {
		return
	}
	if m, ok := row[px].(map[string]any); ok {
		m["glyph"] = fmt.Sprint(m["glyph"]) + cluster
	}
}

func (e *rtuiANSIEmulator) export() []any {
	height := e.height
	if height <= 0 {
		height = len(e.rows)
	}
	width := e.width
	out := make([]any, 0, height)
	for y := 0; y < height; y++ {
		rowLen := 0
		if y < len(e.rows) {
			if e.rows[y] != nil {
				rtuiANSIRepairWideRow(e.rows[y])
			}
			rowLen = len(e.rows[y])
		}
		if width > 0 {
			rowLen = width
		}
		cells := make([]any, 0, rowLen)
		for x := 0; x < rowLen; x++ {
			var cell any
			if y < len(e.rows) && x < len(e.rows[y]) {
				cell = e.rows[y][x]
			}
			if rtuiANSICellIsContinuation(cell) {
				continue
			}
			if cell == nil {
				cell = rtuiANSIBlankCell()
			}
			cells = append(cells, cell)
		}
		out = append(out, cells)
	}
	if e.height <= 0 {
		for len(out) > 1 {
			last, _ := out[len(out)-1].([]any)
			empty := true
			for _, raw := range last {
				m, _ := raw.(map[string]any)
				if m == nil || fmt.Sprint(m["glyph"]) != " " || len(m) > 1 {
					empty = false
					break
				}
			}
			if !empty {
				break
			}
			out = out[:len(out)-1]
		}
	}
	return out
}

func rtuiParseANSIArtDecodedChecked(text string, width, height int) ([]any, error) {
	e := newRTUIANSIEmulator(width, height)
	if e.err != nil {
		return nil, e.err
	}
	runes := []rune(text)
	for i := 0; i < len(runes); {
		if e.err != nil {
			break
		}
		r := runes[i]
		if r == 0x1b {
			if i+1 < len(runes) && runes[i+1] == '[' {
				j := i + 2
				for j < len(runes) && !(runes[j] >= 0x40 && runes[j] <= 0x7e) {
					j++
				}
				if j < len(runes) {
					e.handleCSI(string(runes[i+2:j]), runes[j])
					i = j + 1
					continue
				}
				i = len(runes)
				continue
			}
			if i+1 < len(runes) && runes[i+1] == ']' {
				j := i + 2
				for j < len(runes) && runes[j] != '\a' {
					if runes[j] == 0x1b && j+1 < len(runes) && runes[j+1] == '\\' {
						j += 2
						break
					}
					j++
				}
				if j < len(runes) && runes[j] == '\a' {
					j++
				}
				i = j
				continue
			}
			if i+1 < len(runes) {
				switch runes[i+1] {
				case '7':
					e.savedX, e.savedY = e.cx, e.cy
				case '8':
					e.cx, e.cy = e.savedX, e.savedY
					e.clampCursor()
				case 'D':
					e.cy++
					e.clampCursor()
				case 'E':
					e.cy++
					e.cx = 0
					e.clampCursor()
				case 'M':
					e.cy--
					e.clampCursor()
				case '(':
					if i+2 < len(runes) {
						i += 3
						continue
					}
				}
			}
			i += 2
			continue
		}
		if r == '\x1a' {
			break
		}
		if r == '\r' {
			e.cx = 0
			i++
			continue
		}
		if r == '\n' {
			e.cy++
			e.cx = 0
			i++
			continue
		}
		if r == '\b' {
			if e.cx > 0 {
				e.cx--
			}
			i++
			continue
		}
		if r == '\t' {
			if e.width > 0 {
				next := ((e.cx / 8) + 1) * 8
				if next >= e.width {
					next = e.width - 1
				}
				e.cx = next
			} else if next := ((e.cx / 8) + 1) * 8; next < rtuiMaxANSIArtWidth {
				e.cx = next
			} else {
				e.setLimitError("cursor position")
			}
			i++
			continue
		}
		if r == '\a' {
			i++
			continue
		}
		if r < 0x20 || r == 0x7f {
			i++
			continue
		}
		next, width := rtuiNextGraphemeCluster(runes, i)
		if next <= i {
			next = i + 1
			width = rtuiRuneWidth(r)
		}
		cluster := string(runes[i:next])
		if width <= 0 {
			e.attachCluster(cluster)
			i = next
			continue
		}
		e.writePrintable(cluster, width)
		i = next
	}
	if e.err != nil {
		return nil, e.err
	}
	return e.export(), nil
}

func rtuiParseANSIArtDecoded(text string, width, height int) []any {
	rows, _ := rtuiParseANSIArtDecodedChecked(text, width, height)
	return rows
}

func rtuiParseArtRows(value any, key string) ([]any, error) {
	arr, err := rtuiParseAnyArray(value, key)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(arr))
	for i, raw := range arr {
		switch r := raw.(type) {
		case string:
			out = append(out, r)
		case []string:
			cells := make([]any, len(r))
			for j, cell := range r {
				cells[j] = cell
			}
			out = append(out, cells)
		case []any:
			out = append(out, r)
		default:
			return nil, fmt.Errorf("option %s[%d] must be a string, string array, or cell array", key, i)
		}
	}
	return out, nil
}

type rtuiArtCell struct {
	glyph string
	raw   any
	width int
	col   int
}

type rtuiArtRow struct {
	cells []rtuiArtCell
	width int
}

type rtuiArtGrid struct {
	rows          []rtuiArtRow
	width, height int
}

func rtuiArtRowFromString(s string) rtuiArtRow {
	row := rtuiArtRow{}
	col := 0
	for _, c := range rtuiLineClusters(s) {
		if c.width <= 0 {
			continue
		}
		row.cells = append(row.cells, rtuiArtCell{glyph: c.text, raw: c.text, width: c.width, col: col})
		col += c.width
	}
	row.width = col
	return row
}

func rtuiArtRowFromRaw(raw any) rtuiArtRow {
	if s, ok := raw.(string); ok {
		return rtuiArtRowFromString(s)
	}
	var cells []any
	switch r := raw.(type) {
	case []any:
		cells = r
	case []string:
		cells = make([]any, len(r))
		for i, s := range r {
			cells[i] = s
		}
	default:
		return rtuiArtRow{}
	}
	row := rtuiArtRow{}
	col := 0
	for _, cell := range cells {
		var glyph string
		var rawCell any = cell
		if m, ok := cell.(map[string]any); ok {
			glyph = rtuiCanvasCellGlyph(m)
			rawCell = m
		} else if s, ok := cell.(string); ok {
			for _, c := range rtuiLineClusters(s) {
				if c.width <= 0 {
					continue
				}
				row.cells = append(row.cells, rtuiArtCell{glyph: c.text, raw: c.text, width: c.width, col: col})
				col += c.width
			}
			continue
		} else {
			glyph = fmt.Sprint(cell)
		}
		width := rtuiLineDisplayWidth(glyph)
		if width < 1 {
			width = 1
		}
		row.cells = append(row.cells, rtuiArtCell{glyph: glyph, raw: rawCell, width: width, col: col})
		col += width
	}
	row.width = col
	return row
}

func rtuiNormalizeArt(rows []any) rtuiArtGrid {
	grid := rtuiArtGrid{rows: make([]rtuiArtRow, 0, len(rows))}
	for _, raw := range rows {
		row := rtuiArtRowFromRaw(raw)
		grid.rows = append(grid.rows, row)
		if row.width > grid.width {
			grid.width = row.width
		}
	}
	grid.height = len(grid.rows)
	return grid
}

func rtuiArtGridFromText(text string) rtuiArtGrid {
	lines := rtuiSplitLines(text)
	rows := make([]any, len(lines))
	for i, line := range lines {
		rows[i] = line.text
	}
	return rtuiNormalizeArt(rows)
}

func rtuiArtCellAtColumn(row rtuiArtRow, col int) (rtuiArtCell, int, bool) {
	for _, cell := range row.cells {
		if col >= cell.col && col < cell.col+cell.width {
			return cell, cell.col, true
		}
	}
	return rtuiArtCell{}, 0, false
}

func rtuiArtCellStyle(w *rtuiWidget, cell rtuiArtCell, base rtuiStyle, theme *rtuiTheme) rtuiStyle {
	m, ok := cell.raw.(map[string]any)
	if !ok {
		return base
	}
	overrides := make(map[string]any, len(m))
	for k, v := range m {
		if k == "glyph" || k == "char" || k == "text" {
			continue
		}
		overrides[k] = v
	}
	if len(overrides) == 0 {
		return base
	}
	if st, err := rtuiStyleFromMap(overrides, base, theme); err == nil {
		return rtuiQuantizeStyle(st, theme.colorMode)
	}
	return base
}

func (r *rtuiRenderer) drawArtGrid(w *rtuiWidget, grid rtuiArtGrid, area rtuiRect, fit, align, valign string, offsetX, offsetY int, baseStyle rtuiStyle, theme *rtuiTheme) {
	if area.w <= 0 || area.h <= 0 || grid.width <= 0 || grid.height <= 0 {
		return
	}
	if fit == "tile" {
		for y := 0; y < area.h; y++ {
			row := grid.rows[y%grid.height]
			wRow := row.width
			if wRow <= 0 {
				continue
			}
			for baseX := 0; baseX < area.w; baseX += wRow {
				for _, cell := range row.cells {
					if baseX+cell.col >= area.w {
						break
					}
					style := rtuiArtCellStyle(w, cell, baseStyle, theme)
					r.putStyledTextClip(area.y+y, area.x+baseX+cell.col, cell.glyph, style, area.x, area.y+y, area.w, 1)
				}
			}
		}
		return
	}
	targetW, targetH := grid.width, grid.height
	switch fit {
	case "contain":
		scale := math.Min(float64(area.w)/float64(grid.width), float64(area.h)/float64(grid.height))
		if scale <= 0 {
			return
		}
		targetW = int(math.Round(float64(grid.width) * scale))
		targetH = int(math.Round(float64(grid.height) * scale))
		if targetW < 1 {
			targetW = 1
		}
		if targetH < 1 {
			targetH = 1
		}
		if targetW > area.w {
			targetW = area.w
		}
		if targetH > area.h {
			targetH = area.h
		}
	case "stretch":
		targetW, targetH = area.w, area.h
	case "cover":
		scale := math.Max(float64(area.w)/float64(grid.width), float64(area.h)/float64(grid.height))
		if scale <= 0 {
			return
		}
		targetW = int(math.Round(float64(grid.width) * scale))
		targetH = int(math.Round(float64(grid.height) * scale))
		if targetW < area.w {
			targetW = area.w
		}
		if targetH < area.h {
			targetH = area.h
		}
	}
	startX := area.x
	switch align {
	case "center":
		startX += (area.w - targetW) / 2
	case "right":
		startX += area.w - targetW
	}
	startY := area.y
	switch valign {
	case "middle":
		startY += (area.h - targetH) / 2
	case "bottom":
		startY += area.h - targetH
	}
	startX -= offsetX
	startY -= offsetY
	if targetW == grid.width && targetH == grid.height {
		for y, row := range grid.rows {
			for _, cell := range row.cells {
				style := rtuiArtCellStyle(w, cell, baseStyle, theme)
				r.putStyledTextClip(startY+y, startX+cell.col, cell.glyph, style, area.x, area.y, area.w, area.h)
			}
		}
		return
	}
	for ty := 0; ty < targetH; ty++ {
		sy := int((float64(ty) + 0.5) * float64(grid.height) / float64(targetH))
		if sy < 0 {
			sy = 0
		}
		if sy >= grid.height {
			sy = grid.height - 1
		}
		row := grid.rows[sy]
		tx := 0
		for tx < targetW {
			sx := int((float64(tx) + 0.5) * float64(grid.width) / float64(targetW))
			if sx < 0 {
				sx = 0
			}
			if sx >= grid.width {
				sx = grid.width - 1
			}
			cell, startCol, ok := rtuiArtCellAtColumn(row, sx)
			if !ok {
				tx++
				continue
			}
			endTarget := tx + 1
			for endTarget < targetW {
				sx2 := int((float64(endTarget) + 0.5) * float64(grid.width) / float64(targetW))
				if sx2 >= startCol+cell.width {
					break
				}
				endTarget++
			}
			runLen := endTarget - tx
			style := rtuiArtCellStyle(w, cell, baseStyle, theme)
			if runLen >= cell.width {
				px := tx
				for px+cell.width <= tx+runLen {
					r.putStyledTextClip(startY+ty, startX+px, cell.glyph, style, area.x, area.y, area.w, area.h)
					px += cell.width
				}
				if px < tx+runLen {
					fallback := "…"
					if rtuiLineDisplayWidth(fallback) != 1 {
						fallback = "?"
					}
					r.putStyledTextClip(startY+ty, startX+px, fallback, style, area.x, area.y, area.w, area.h)
				}
			} else {
				fallback := cell.glyph
				if cell.width > 1 {
					fallback = "…"
					if rtuiLineDisplayWidth(fallback) != 1 {
						fallback = "?"
					}
				}
				r.putStyledTextClip(startY+ty, startX+tx, fallback, style, area.x, area.y, area.w, area.h)
			}
			tx = endTarget
		}
	}
}

func (r *rtuiRenderer) drawWidgetBackground(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	if w == nil || theme == nil || (w.backgroundText == "" && len(w.backgroundArt) == 0) {
		return
	}
	rect := rtuiIntersectRect(w.rect, clip)
	if rect.w <= 0 || rect.h <= 0 {
		return
	}
	var grid rtuiArtGrid
	if len(w.backgroundArt) > 0 {
		grid = rtuiNormalizeArt(w.backgroundArt)
	} else {
		grid = rtuiArtGridFromText(w.backgroundText)
	}
	if grid.width <= 0 || grid.height <= 0 {
		return
	}
	role := w.backgroundRole
	if role == "" {
		role = "muted"
	}
	style := theme.widgetStyle(w, role)
	fit := w.backgroundFit
	if fit == "" {
		fit = "tile"
	}
	align := w.backgroundAlign
	if align == "" {
		align = "left"
	}
	valign := w.backgroundValign
	if valign == "" {
		valign = "top"
	}
	r.drawArtGrid(w, grid, rect, fit, align, valign, 0, 0, style, theme)
}

func rtuiCanvasCellGlyph(cell any) string {
	if m, ok := cell.(map[string]any); ok {
		for _, k := range []string{"glyph", "char", "text"} {
			if raw, ok := m[k]; ok {
				return fmt.Sprint(raw)
			}
		}
		return " "
	}
	return fmt.Sprint(cell)
}

func rtuiCanvasCellStyle(w *rtuiWidget, cell any, theme *rtuiTheme) rtuiStyle {
	baseRole := w.styleRole
	if !w.enabled {
		baseRole = "disabled"
	}
	base := theme.widgetStyle(w, baseRole)
	m, ok := cell.(map[string]any)
	if !ok {
		return base
	}
	overrides := make(map[string]any, len(m))
	for k, v := range m {
		if k == "glyph" || k == "char" || k == "text" {
			continue
		}
		overrides[k] = v
	}
	if len(overrides) == 0 {
		return base
	}
	if st, err := rtuiStyleFromMap(overrides, base, theme); err == nil {
		return rtuiQuantizeStyle(st, theme.colorMode)
	}
	return base
}

func (r *rtuiRenderer) drawCanvasWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 || len(w.items) == 0 {
		return
	}
	grid := rtuiNormalizeArt(w.items)
	if grid.width <= 0 || grid.height <= 0 {
		return
	}
	role := w.styleRole
	if !w.enabled {
		role = "disabled"
	}
	baseStyle := theme.widgetStyle(w, role)
	fit := w.artFit
	if fit == "" {
		fit = "none"
	}
	align := w.artAlign
	if align == "" {
		align = "left"
	}
	valign := w.artValign
	if valign == "" {
		valign = "top"
	}
	r.drawArtGrid(w, grid, content, fit, align, valign, w.artOffsetX, w.artOffsetY, baseStyle, theme)
}

func (r *rtuiRenderer) drawWidgetTree(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	if w == nil || w.hidden {
		return
	}
	nodeClip := rtuiIntersectRect(w.rect, clip)
	if nodeClip.w <= 0 || nodeClip.h <= 0 {
		return
	}
	oldEffect := r.activeEffect
	oldTX, oldTY := r.translateX, r.translateY
	if w.effectActive && w.effect != "" && w.effectMs > 0 && !r.effectNow.IsZero() {
		rawProgress := r.effectNow.Sub(w.effectStart).Seconds() * 1000.0 / float64(w.effectMs)
		if rawProgress < 0 {
			rawProgress = 0
		}
		if w.effectLoop && rawProgress > 1 {
			rawProgress = math.Mod(rawProgress, 1)
		} else if rawProgress > 1 {
			rawProgress = 1
		}
		progress := rtuiEffectEase(rawProgress, w.effectEasing)
		if w.effect == "wipe" || w.effect == "clear" {
			reveal := w.rect
			switch w.effectDir {
			case "right":
				reveal.x = w.rect.x + w.rect.w - int(math.Ceil(float64(w.rect.w)*progress))
				reveal.w = w.rect.x + w.rect.w - reveal.x
			case "up":
				reveal.y = w.rect.y + w.rect.h - int(math.Ceil(float64(w.rect.h)*progress))
				reveal.h = w.rect.y + w.rect.h - reveal.y
			case "down":
				reveal.h = int(math.Ceil(float64(w.rect.h) * progress))
			default:
				reveal.w = int(math.Ceil(float64(w.rect.w) * progress))
			}
			nodeClip = rtuiIntersectRect(nodeClip, reveal)
			if nodeClip.w <= 0 || nodeClip.h <= 0 {
				return
			}
		} else if w.effect == "slide" {
			remaining := 1 - progress
			switch w.effectDir {
			case "right":
				r.translateX += -int(math.Round(float64(w.rect.w) * remaining))
			case "up":
				r.translateY += int(math.Round(float64(w.rect.h) * remaining))
			case "down":
				r.translateY += -int(math.Round(float64(w.rect.h) * remaining))
			default:
				r.translateX += int(math.Round(float64(w.rect.w) * remaining))
			}
			r.activeEffect = &rtuiRenderWidgetEffect{kind: "slide", dir: w.effectDir, rect: w.rect, progress: progress, colorMode: theme.colorMode}
			defer func() { r.activeEffect = oldEffect; r.translateX, r.translateY = oldTX, oldTY }()
		} else {
			baseBg := theme.widgetStyle(w, w.styleRole).bg
			r.activeEffect = &rtuiRenderWidgetEffect{kind: w.effect, dir: w.effectDir, rect: w.rect, progress: progress, fadeBg: baseBg, colorMode: theme.colorMode}
			defer func() { r.activeEffect = oldEffect }()
		}
	}
	isBox := w.kind == "root" || w.kind == "container" || w.kind == "panel" || w.kind == "modal" || w.kind == "grid" || w.kind == "dock"
	if !isBox {
		r.drawWidgetBackground(w, theme, nodeClip)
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
		r.drawWidgetBackground(w, theme, nodeClip)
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
	case "switch":
		r.drawSwitchWidget(w, theme, nodeClip)
	case "checkbox_group":
		r.drawCheckboxGroupWidget(w, theme, nodeClip)
	case "calendar":
		r.drawCalendarWidget(w, theme, nodeClip)
	case "datetime_picker":
		r.drawDateTimePickerWidget(w, theme, nodeClip)
	case "time_picker":
		r.drawTimePickerWidget(w, theme, nodeClip)
	case "color_picker":
		r.drawColorPickerWidget(w, theme, nodeClip)
	case "canvas":
		r.drawCanvasWidget(w, theme, nodeClip)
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
		"x":               w.x,
		"y":               w.y,
		"width":           w.width,
		"height":          w.height,
		"min_width":       w.minWidth,
		"min_height":      w.minHeight,
		"layout":          w.layout,
		"spacing":         w.spacing,
		"row_spacing":     w.rowSpacing,
		"tile_break":      w.tileBreak,
		"tile_row_height": w.tileRowHeight,
		"tile_row_weight": w.tileRowWeight,
		"tile_row_span":   w.tileRowSpan,
		"floating":        w.floating,
		"float_x":         w.floatX,
		"float_y":         w.floatY,
		"float_width":     w.floatWidth,
		"float_height":    w.floatHeight,
		"float_z":         w.floatZ,
		"dock_modifier":   w.dockModifier,
		"date":            w.dateValue,
		"min_date":        w.minDate,
		"max_date":        w.maxDate,
		"datetime":        w.dateValue + "T" + w.timeValue,
		"time_focused":    w.dateTimeTime,
		"range_end":       w.rangeEnd,
		"range_select":    w.rangeSelect,
		"disabled_dates": func() []any {
			out := make([]any, len(w.disabledDates))
			for i, v := range w.disabledDates {
				out[i] = v
			}
			return out
		}(),
		"marked_dates": func() []any {
			out := make([]any, len(w.markedDates))
			for i, v := range w.markedDates {
				out[i] = v
			}
			return out
		}(),
		"marked_role": w.markedRole,
		"month_names": func() []any {
			out := make([]any, len(w.monthNames))
			for i, v := range w.monthNames {
				out[i] = v
			}
			return out
		}(),
		"weekday_names": func() []any {
			out := make([]any, len(w.weekdayNames))
			for i, v := range w.weekdayNames {
				out[i] = v
			}
			return out
		}(),
		"week_start":      w.weekStart,
		"time":            w.timeValue,
		"show_seconds":    w.showSeconds,
		"hour12":          w.hour12,
		"timezone":        w.timezone,
		"timezone_offset": w.timezoneOffset,
		"time_part":       w.timePart,
		"color":           int(w.colorValue),
		"hex":             rtuiColorHex(w.colorValue),
		"picker_mode":     w.pickerMode,
		"color_channel":   w.colorChannel,
		"indeterminate":   w.indeterminate,
		"tristate":        w.tristate,
		"axes":            w.chartAxes,
		"legend":          w.chartLegend,
		"grid":            w.chartGrid,
		"x_labels": func() []any {
			out := make([]any, len(w.chartXLabels))
			for i, v := range w.chartXLabels {
				out[i] = v
			}
			return out
		}(),
		"x_label":             w.chartXLabel,
		"y_label":             w.chartYLabel,
		"x_min":               w.xMin,
		"x_max":               w.xMax,
		"background":          w.backgroundText,
		"background_role":     w.backgroundRole,
		"background_art":      w.backgroundArt,
		"background_fit":      w.backgroundFit,
		"background_align":    w.backgroundAlign,
		"background_valign":   w.backgroundValign,
		"art_fit":             w.artFit,
		"art_align":           w.artAlign,
		"art_valign":          w.artValign,
		"art_offset_x":        w.artOffsetX,
		"art_offset_y":        w.artOffsetY,
		"effect":              w.effect,
		"effect_ms":           w.effectMs,
		"effect_direction":    w.effectDir,
		"effect_loop":         w.effectLoop,
		"effect_easing":       w.effectEasing,
		"effect_fps":          w.effectFps,
		"reduced_motion":      w.reducedMotion,
		"tooltip":             w.tooltip,
		"tooltip_role":        w.tooltipRole,
		"tooltip_border_role": w.tooltipBorderRole,
		"tooltip_delay_ms":    w.tooltipDelayMs,
		"effect_active":       w.effectActive,
		"draggable":           w.draggable,
		"droppable":           w.droppable,
		"drag_type":           w.dragType,
		"drag_data":           w.dragData,
		"drag_threshold":      w.dragThreshold,
		"drag_ghost":          w.dragGhost,
		"drop_filter":         w.dropFilter,
		"padding":             map[string]any{"top": w.padding.top, "right": w.padding.right, "bottom": w.padding.bottom, "left": w.padding.left},
		"align":               w.align,
		"valign":              w.valign,
		"expand":              w.expand,
		"hidden":              w.hidden,
		"enabled":             w.enabled,
		"focusable":           w.focusable,
		"border":              w.border,
		"title":               w.title,
		"text":                w.text,
		"value":               w.value,
		"min":                 w.min,
		"max":                 w.max,
		"orientation":         w.orientation,
		"direction":           w.direction,
		"format":              w.format,
		"checked":             w.checked,
		"selected":            w.selected,
		"syntax_enabled":      w.syntax != nil,
		"syntax_filetype": func() string {
			if w.syntax != nil {
				return w.syntax.filetype
			}
			return ""
		}(),
		"syntax_rule_count": func() int {
			if w.syntax != nil {
				return len(w.syntax.rules)
			}
			return 0
		}(),
		"filterable":         rtuiMenuFilterable(w),
		"filter_text":        w.menuFilterText,
		"filter_mode":        rtuiMenuFilterModeName(w),
		"filter_placeholder": w.menuFilterPlaceholder,
		"placeholder":        w.placeholder,
		"detail":             w.detail,
		"max_length":         w.maxLength,
		"cursor":             w.inputCursor,
		"selection_start":    w.inputSelect,
		"selection_text": func() string {
			if w.masked || (w.kind != "input" && w.kind != "text_area") {
				return ""
			}
			return rtuiInputSelectedText(w)
		}(),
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
	if rtuiMenuFilterable(w) {
		out["filtered_count"] = len(rtuiMenuFilteredIndices(w))
	}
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
	out["read_only"] = w.readOnly
	out["hscroll"] = w.hscroll
	out["resizable_columns"] = w.resizableColumns
	out["multi_select"] = w.multiSelect
	out["resizable"] = w.resizable
	out["linked"] = w.linked
	out["reorderable"] = w.reorderable
	out["move_modifier"] = w.moveModifier
	out["movable"] = w.movable
	out["drop_types"] = func() []any {
		arr := make([]any, len(w.dropTypes))
		for i, v := range w.dropTypes {
			arr[i] = v
		}
		return arr
	}()
	out["thresholds"] = func() []any {
		arr := make([]any, len(w.chartThresholds))
		for i, th := range w.chartThresholds {
			m := map[string]any{"value": th.value, "style_role": th.role}
			if th.label != "" {
				m["label"] = th.label
			}
			arr[i] = m
		}
		return arr
	}()
	if w.kind == "checkbox_group" {
		idx := []any{}
		for i := 0; i < len(w.items); i++ {
			if w.groupChecked != nil && w.groupChecked[i] {
				idx = append(idx, i)
			}
		}
		out["checked_indices"] = idx
		for k, v := range rtuiCheckboxGroupStates(w) {
			if k != "checked_indices" && k != "checked_items" {
				out[k] = v
			}
		}
	} else {
		out["checked_indices"] = []any{}
	}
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
		item := make(map[string]any, len(s.styleOverrides)+3)
		itemValues := make([]any, len(s.values))
		for i, v := range s.values {
			itemValues[i] = v
		}
		item["values"] = itemValues
		if len(s.points) > 0 {
			pointArr := make([]any, len(s.points))
			for pi, pt := range s.points {
				pointArr[pi] = map[string]any{"x": pt.x, "y": pt.y}
			}
			item["points"] = pointArr
		}
		item["gradient"] = s.gradient
		if s.label != "" {
			item["label"] = s.label
		}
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
	case "label", "panel", "container", "spacer", "progress", "button", "checkbox", "checkbox_group", "switch", "calendar", "datetime_picker", "time_picker", "color_picker", "canvas", "radio_group", "select_list",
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
		if widths[i] > 0 && rtuiLineDisplayWidth(cell) > widths[i] {
			cell = rtuiEllipsisText(cell, widths[i])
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

func rtuiTableGeometry(w *rtuiWidget, height int) (available, total, maxOffset int) {
	available = height - rtuiTableHeaderRows(w)
	if available < 1 {
		available = 1
	}
	total = rtuiTableVisibleRowCount(w)
	maxOffset = total - available
	if maxOffset < 0 {
		maxOffset = 0
	}
	return available, total, maxOffset
}

func rtuiTableOffset(w *rtuiWidget, height int) int {
	_, _, maxOffset := rtuiTableGeometry(w, height)
	offset := w.scroll
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	return offset
}

func rtuiTableEnsureSelectedVisible(w *rtuiWidget, height int) {
	available, total, maxOffset := rtuiTableGeometry(w, height)
	if total <= 0 {
		w.selected = 0
		w.scroll = 0
		return
	}
	idx := w.selected
	if idx < 0 {
		idx = 0
	}
	if idx >= total {
		idx = total - 1
	}
	w.selected = idx
	offset := w.scroll
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	if idx < offset {
		offset = idx
	}
	if idx >= offset+available {
		offset = idx - available + 1
	}
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	w.scroll = offset
}

func rtuiTableSetSelected(w *rtuiWidget, height int, idx int) {
	available, total, _ := rtuiTableGeometry(w, height)
	_ = available
	if total <= 0 {
		w.selected = 0
		w.scroll = 0
		return
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= total {
		idx = total - 1
	}
	w.selected = idx
	rtuiTableEnsureSelectedVisible(w, height)
}

func rtuiTableVisible(w *rtuiWidget, height int) (offset, visibleRows, visibleHeight int) {
	available, total, maxOffset := rtuiTableGeometry(w, height)
	offset = w.scroll
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	w.scroll = offset
	visibleRows = total
	if visibleRows > available {
		visibleRows = available
	}
	return offset, visibleRows, available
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

func rtuiTreeGeometry(w *rtuiWidget, height int) (available, total, maxOffset int) {
	available = height
	if available < 1 {
		available = 1
	}
	total = len(rtuiTreeVisibleNodes(w.items))
	maxOffset = total - available
	if maxOffset < 0 {
		maxOffset = 0
	}
	return available, total, maxOffset
}

func rtuiTreeOffset(w *rtuiWidget, height int) int {
	if height <= 0 {
		return 0
	}
	_, _, maxOffset := rtuiTreeGeometry(w, height)
	offset := w.scroll
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	w.scroll = offset
	return offset
}

func rtuiTreeEnsureSelectedVisible(w *rtuiWidget, height int) {
	available, total, maxOffset := rtuiTreeGeometry(w, height)
	if total <= 0 {
		w.selected = 0
		w.scroll = 0
		return
	}
	idx := w.selected
	if idx < 0 {
		idx = 0
	}
	if idx >= total {
		idx = total - 1
	}
	w.selected = idx
	offset := w.scroll
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	if idx < offset {
		offset = idx
	}
	if idx >= offset+available {
		offset = idx - available + 1
	}
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	w.scroll = offset
}

func rtuiTreeSetSelected(w *rtuiWidget, height int, idx int) {
	_, total, _ := rtuiTreeGeometry(w, height)
	if total <= 0 {
		w.selected = 0
		w.scroll = 0
		return
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= total {
		idx = total - 1
	}
	w.selected = idx
	rtuiTreeEnsureSelectedVisible(w, height)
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
	if rtuiMenuFilterable(w) {
		if y <= content.y || content.h <= 1 {
			return -1
		}
		indices := rtuiMenuFilteredIndices(w)
		if len(indices) == 0 {
			return -1
		}
		listH := content.h - 1
		offset := rtuiMenuListOffset(w, indices, listH)
		pos := offset + (y - (content.y + 1))
		if pos < 0 || pos >= len(indices) {
			return -1
		}
		return indices[pos]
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

func rtuiMenuFilterable(w *rtuiWidget) bool {
	return w != nil && w.kind == "menu" && w.filterable
}

func rtuiMenuFilterModeName(w *rtuiWidget) string {
	if w == nil {
		return "prefix"
	}
	m := strings.ToLower(strings.TrimSpace(w.menuFilterMode))
	if m != "prefix" && m != "contains" && m != "fuzzy" {
		return "prefix"
	}
	return m
}

func rtuiMenuFilterMatch(query, label, mode string) bool {
	q := strings.ToLower(query)
	if q == "" {
		return true
	}
	text := strings.ToLower(label)
	switch mode {
	case "contains":
		return strings.Contains(text, q)
	case "fuzzy":
		return rtuiFuzzyMatch(query, label)
	default:
		return strings.HasPrefix(text, q)
	}
}

func rtuiMenuFilteredIndices(w *rtuiWidget) []int {
	if w == nil {
		return nil
	}
	if !rtuiMenuFilterable(w) || w.menuFilterText == "" {
		out := make([]int, len(w.items))
		for i := range w.items {
			out[i] = i
		}
		return out
	}
	mode := rtuiMenuFilterModeName(w)
	out := make([]int, 0, len(w.items))
	for i, item := range w.items {
		if rtuiMenuItemSeparator(item) {
			continue
		}
		if rtuiMenuFilterMatch(w.menuFilterText, rtuiMenuItemLabel(item), mode) {
			out = append(out, i)
		}
	}
	return out
}

func rtuiMenuFilterPosition(indices []int, selected int) int {
	for pos, idx := range indices {
		if idx == selected {
			return pos
		}
	}
	return -1
}

func rtuiMenuEnsureFilterSelection(w *rtuiWidget) {
	if !rtuiMenuFilterable(w) {
		return
	}
	indices := rtuiMenuFilteredIndices(w)
	if len(indices) == 0 {
		w.selected = 0
		return
	}
	if rtuiMenuFilterPosition(indices, w.selected) < 0 {
		w.selected = indices[0]
	}
}

func rtuiMenuListOffset(w *rtuiWidget, indices []int, height int) int {
	if height <= 0 || len(indices) <= height {
		return 0
	}
	pos := rtuiMenuFilterPosition(indices, w.selected)
	if pos < 0 {
		pos = 0
	}
	offset := 0
	if pos >= height {
		offset = pos - height + 1
	}
	maxOffset := len(indices) - height
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}
	return offset
}

func rtuiMenuFilterChangeEvent(w *rtuiWidget) map[string]any {
	rtuiMenuEnsureFilterSelection(w)
	indices := rtuiMenuFilteredIndices(w)
	return map[string]any{
		"type": "change", "widget": w.id, "value": w.menuFilterText,
		"text": w.menuFilterText, "query": w.menuFilterText,
		"selected": w.selected, "count": len(indices),
	}
}

func rtuiMenuSelectedValue(w *rtuiWidget) (int, any) {
	if rtuiMenuFilterable(w) {
		rtuiMenuEnsureFilterSelection(w)
		if w.selected >= 0 && w.selected < len(w.items) {
			return w.selected, w.items[w.selected]
		}
		return w.selected, nil
	}
	if w.selected >= 0 && w.selected < len(w.items) {
		return w.selected, w.items[w.selected]
	}
	return w.selected, nil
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
		if !w.hscroll && x+cellWidth > right {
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
			if !w.hscroll {
				cellText = rtuiEllipsisText(cellText, cellWidth)
			} else if rtuiLineDisplayWidth(cellText) > cellWidth {
				cellText = rtuiEllipsisText(cellText, cellWidth)
			}
		}
		cellStyle := rowStyle
		if !selected && i < len(cellStyles) {
			if role, ok := cellStyles[i].(string); ok && role != "" && theme.hasStyleRole(role) {
				cellStyle = theme.widgetStyle(w, role)
			}
		}
		clipLeft := x
		if clipLeft < content.x {
			clipLeft = content.x
		}
		clipRight := x + cellWidth
		if clipRight > right {
			clipRight = right
		}
		if clipRight > clipLeft {
			clipW := clipRight - clipLeft
			if w.tree && i == w.treeColumn {
				prefix := tr.prefix
				prefixStyle := cellStyle
				if !selected && w.treeRole != "" && theme.hasStyleRole(w.treeRole) {
					prefixStyle = theme.widgetStyle(w, w.treeRole)
				}
				r.putStyledTextClip(y, x, prefix, prefixStyle, clipLeft, y, clipW, 1)
				prefixW := rtuiLineDisplayWidth(prefix)
				if prefixW < cellWidth {
					textCol := x + prefixW
					textLeft := textCol
					if textLeft < content.x {
						textLeft = content.x
					}
					textRight := x + cellWidth
					if textRight > right {
						textRight = right
					}
					if textRight > textLeft {
						r.putStyledTextClip(y, textCol, cellText, cellStyle, textLeft, y, textRight-textLeft, 1)
					}
				}
			} else {
				r.putStyledTextClip(y, x, cellText, cellStyle, clipLeft, y, clipW, 1)
			}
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
	var syntaxSpans [][]rtuiSyntaxSpan
	if w.syntax != nil {
		rtuiSyntaxEnsureLogCache(w)
		syntaxSpans = w.syntaxCache.spans
	}
	for row := 0; row < content.h && start+row < len(w.items); row++ {
		line := fmt.Sprint(w.items[start+row])
		idx := start + row
		if w.syntax == nil || idx >= len(syntaxSpans) || len(syntaxSpans[idx]) == 0 {
			r.putStyledTextClip(content.y+row, content.x, line, style, content.x, content.y+row, content.w, 1)
			continue
		}
		x := content.x
		for _, c := range rtuiLineClusters(line) {
			if x >= content.x+content.w {
				break
			}
			cellStyle := style
			if synRole := rtuiSyntaxRoleAt(syntaxSpans[idx], c.start); synRole != "" && theme.hasStyleRole(synRole) {
				cellStyle = theme.syntaxStyle(w, style, synRole)
			}
			if c.text == "\t" {
				nextX := content.x + ((x-content.x)/rtuiTabWidth+1)*rtuiTabWidth
				for x < nextX && x < content.x+content.w {
					r.putStyledTextClip(content.y+row, x, " ", cellStyle, content.x, content.y+row, content.w, 1)
					x++
				}
				continue
			}
			r.putStyledTextClip(content.y+row, x, c.text, cellStyle, content.x, content.y+row, content.w, 1)
			x += c.width
		}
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

func rtuiSyntaxStringMap(v any) (map[string]any, bool) {
	switch m := v.(type) {
	case map[string]any:
		return m, true
	case map[any]any:
		out := make(map[string]any, len(m))
		for key, val := range m {
			s, ok := key.(string)
			if !ok {
				return nil, false
			}
			out[s] = val
		}
		return out, true
	default:
		return nil, false
	}
}

func rtuiSyntaxResolveRole(spec *rtuiSyntaxSpec, group string) string {
	if spec != nil && spec.roleMap != nil {
		if role, ok := spec.roleMap[group]; ok {
			return role
		}
	}
	switch {
	case group == "statement":
		return "accent"
	case strings.HasPrefix(group, "type"):
		return "success"
	case group == "comment":
		return "muted"
	case group == "preproc":
		return "success"
	case strings.HasPrefix(group, "constant.string"):
		return "warning"
	case strings.HasPrefix(group, "constant.number"):
		return "success"
	case strings.HasPrefix(group, "constant.bool"):
		return "marked"
	case group == "constant":
		return "marked"
	case strings.HasPrefix(group, "constant.specialChar"):
		return "accent"
	case strings.HasPrefix(group, "constant"):
		return "warning"
	case strings.HasPrefix(group, "symbol.operator"):
		return "accent"
	case strings.HasPrefix(group, "symbol"):
		return "accent"
	case strings.HasPrefix(group, "special"):
		return "accent"
	case strings.HasPrefix(group, "identifier"):
		return "success"
	case group == "todo":
		return "warning"
	case group == "error":
		return "error"
	case strings.HasPrefix(group, "indent-char"):
		return "muted"
	default:
		return ""
	}
}

func rtuiSyntaxFileTypeName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for i, r := range name {
		if i == 0 {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				return false
			}
			continue
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' && r != '+' && r != '.' {
			return false
		}
	}
	return true
}

func rtuiStandardSyntaxDirs() []string {
	if rtuiSyntaxSystemDir != "" {
		return []string{rtuiSyntaxSystemDir}
	}
	dirs := []string{}
	for _, part := range filepath.SplitList(os.Getenv("ZA_SYNTAX_DIR")) {
		part = strings.TrimSpace(part)
		if part != "" {
			dirs = append(dirs, filepath.Clean(part))
		}
	}
	if filepath.Separator == '\\' {
		if pd := os.Getenv("ProgramData"); pd != "" {
			dirs = append(dirs, filepath.Join(pd, "za", "syntax"))
		} else {
			dirs = append(dirs, `C:\ProgramData\za\syntax`)
		}
		return dirs
	}
	return append(dirs, "/usr/local/share/za/syntax", "/usr/share/za/syntax")
}

func rtuiLoadSyntaxFile(name string) *rtuiSyntaxSpec {
	if !rtuiSyntaxFileTypeName(name) {
		return nil
	}
	filename := strings.ToLower(name) + ".yaml"
	for _, dir := range rtuiStandardSyntaxDirs() {
		data, err := os.ReadFile(filepath.Join(dir, filename))
		if err != nil {
			continue
		}
		var raw any
		if err := yaml.Unmarshal(data, &raw); err != nil {
			continue
		}
		spec, err := rtuiCompileSyntaxSpec(raw)
		if err != nil {
			continue
		}
		if spec.filetype == "" {
			spec.filetype = strings.ToLower(name)
		}
		return spec
	}
	return nil
}

func rtuiCompileSyntaxRegionRegex(pattern string) (*regexp.Regexp, error) {
	// Region scanning runs over a whole document; enable multiline anchors so
	// existing Micro definitions using ^ and $ behave per line.
	return regexp.Compile("(?m)" + pattern)
}

func rtuiParseSyntaxRules(spec *rtuiSyntaxSpec, raw any) ([]rtuiSyntaxRule, bool, error) {
	entries, ok := raw.([]any)
	if !ok {
		return nil, false, errors.New("syntax rules must be an array")
	}
	rules := make([]rtuiSyntaxRule, 0, len(entries))
	hasRegions := false
	for _, entryRaw := range entries {
		entry, ok := rtuiSyntaxStringMap(entryRaw)
		if !ok {
			return nil, false, errors.New("syntax rule entry must be a map")
		}
		keys := make([]string, 0, len(entry))
		for k := range entry {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, group := range keys {
			val := entry[group]
			switch tv := val.(type) {
			case string:
				re, err := regexp.Compile(tv)
				if err != nil {
					return nil, false, fmt.Errorf("syntax rule %q: %v", group, err)
				}
				rules = append(rules, rtuiSyntaxRule{
					group: group,
					role:  rtuiSyntaxResolveRole(spec, group),
					regex: re,
				})
			default:
				regionMap, ok := rtuiSyntaxStringMap(val)
				if !ok {
					return nil, false, fmt.Errorf("syntax rule %q must be a regex string or region map", group)
				}
				startStr, _ := regionMap["start"].(string)
				if startStr == "" {
					return nil, false, fmt.Errorf("syntax region %q requires start", group)
				}
				startRE, err := rtuiCompileSyntaxRegionRegex(startStr)
				if err != nil {
					return nil, false, fmt.Errorf("syntax region %q start: %v", group, err)
				}
				var endRE, skipRE *regexp.Regexp
				if endStr, ok := regionMap["end"].(string); ok && endStr != "" {
					endRE, err = rtuiCompileSyntaxRegionRegex(endStr)
					if err != nil {
						return nil, false, fmt.Errorf("syntax region %q end: %v", group, err)
					}
				}
				if skipStr, ok := regionMap["skip"].(string); ok && skipStr != "" {
					skipRE, err = rtuiCompileSyntaxRegionRegex(skipStr)
					if err != nil {
						return nil, false, fmt.Errorf("syntax region %q skip: %v", group, err)
					}
				}
				region := &rtuiSyntaxRegion{
					start: startRE,
					end:   endRE,
					skip:  skipRE,
					role:  rtuiSyntaxResolveRole(spec, group),
				}
				if nestedRaw, ok := regionMap["rules"]; ok && nestedRaw != nil {
					nested, nestedRegions, err := rtuiParseSyntaxRules(spec, nestedRaw)
					if err != nil {
						return nil, false, err
					}
					region.rules = nested
					if nestedRegions {
						hasRegions = true
					}
				}
				hasRegions = true
				rules = append(rules, rtuiSyntaxRule{
					group:  group,
					role:   rtuiSyntaxResolveRole(spec, group),
					region: region,
				})
			}
		}
	}
	return rules, hasRegions, nil
}

func rtuiCompileSyntaxSpec(raw any) (*rtuiSyntaxSpec, error) {
	root, ok := rtuiSyntaxStringMap(raw)
	if !ok {
		return nil, errors.New("option \"syntax\": definition must be a map")
	}
	spec := &rtuiSyntaxSpec{roleMap: map[string]string{}}
	if ft, ok := root["filetype"].(string); ok {
		spec.filetype = ft
	}
	for _, roleKey := range []string{"roles", "role_map"} {
		if rolesRaw, ok := root[roleKey]; ok && rolesRaw != nil {
			rolesMap, ok := rtuiSyntaxStringMap(rolesRaw)
			if !ok {
				return nil, errors.New("option \"syntax\": roles must be a map")
			}
			for group, roleRaw := range rolesMap {
				role, ok := roleRaw.(string)
				if !ok {
					return nil, fmt.Errorf("option \"syntax\": role for %q must be a string", group)
				}
				spec.roleMap[group] = role
			}
		}
	}
	rulesRaw, ok := root["rules"]
	if !ok {
		return nil, errors.New("option \"syntax\": definition requires rules")
	}
	rules, hasRegions, err := rtuiParseSyntaxRules(spec, rulesRaw)
	if err != nil {
		return nil, fmt.Errorf("option \"syntax\": %v", err)
	}
	if len(rules) == 0 {
		return nil, errors.New("option \"syntax\": definition has no rules")
	}
	spec.rules = rules
	spec.hasRegions = hasRegions
	return spec, nil
}

func rtuiSyntaxCompressRoles(roles []string) []rtuiSyntaxSpan {
	out := make([]rtuiSyntaxSpan, 0)
	start := 0
	current := ""
	for i := 0; i <= len(roles); i++ {
		next := ""
		if i < len(roles) {
			next = roles[i]
		}
		if i == 0 {
			current = next
			continue
		}
		if next != current || i == len(roles) {
			if current != "" && i > start {
				out = append(out, rtuiSyntaxSpan{start: start, end: i, role: current})
			}
			start = i
			current = next
		}
	}
	return out
}

func rtuiSyntaxTokenizeFlatLine(spec *rtuiSyntaxSpec, line string) []rtuiSyntaxSpan {
	if spec == nil || line == "" {
		return nil
	}
	runes := []rune(line)
	roles := make([]string, len(runes))
	for _, rule := range spec.rules {
		if rule.regex == nil || rule.regex.String() == "" {
			continue
		}
		for _, m := range rule.regex.FindAllStringIndex(line, -1) {
			if m[0] == m[1] {
				continue
			}
			startRune := utf8.RuneCountInString(line[:m[0]])
			endRune := startRune + utf8.RuneCountInString(line[m[0]:m[1]])
			if startRune < 0 {
				startRune = 0
			}
			if endRune > len(roles) {
				endRune = len(roles)
			}
			for i := startRune; i < endRune; i++ {
				roles[i] = rule.role
			}
		}
	}
	return rtuiSyntaxCompressRoles(roles)
}

func rtuiSyntaxByteToRuneMap(text string) []int {
	out := make([]int, len(text)+1)
	runeIdx := 0
	for i := 0; i < len(text); {
		_, size := utf8.DecodeRuneInString(text[i:])
		if size <= 0 {
			size = 1
		}
		for k := 0; k < size && i+k < len(out); k++ {
			out[i+k] = runeIdx
		}
		i += size
		runeIdx++
	}
	out[len(text)] = runeIdx
	return out
}

func rtuiSyntaxApplyFlatRule(text string, byteStart, byteEnd int, rule rtuiSyntaxRule, roles []string, byteRune []int) {
	if rule.regex == nil || byteEnd <= byteStart {
		return
	}
	lineStart := 0
	for lineStart < byteEnd && lineStart <= len(text) {
		lineEnd := strings.IndexByte(text[lineStart:], '\n')
		if lineEnd < 0 {
			lineEnd = len(text)
		} else {
			lineEnd += lineStart
		}
		if lineEnd > byteStart {
			segStart := byteStart
			if segStart < lineStart {
				segStart = lineStart
			}
			segEnd := byteEnd
			if segEnd > lineEnd {
				segEnd = lineEnd
			}
			if segStart < segEnd {
				seg := text[segStart:segEnd]
				for _, m := range rule.regex.FindAllStringIndex(seg, -1) {
					if m[0] == m[1] {
						continue
					}
					startRune := byteRune[segStart+m[0]]
					endRune := byteRune[segStart+m[1]]
					if startRune < 0 {
						startRune = 0
					}
					if endRune > len(roles) {
						endRune = len(roles)
					}
					for i := startRune; i < endRune; i++ {
						roles[i] = rule.role
					}
				}
			}
		}
		if lineEnd >= len(text) || lineEnd >= byteEnd {
			break
		}
		lineStart = lineEnd + 1
	}
}

func rtuiSyntaxRegexMatches(re *regexp.Regexp, text string, byteStart, byteEnd int, requireNonEmpty bool) [][2]int {
	if re == nil || byteStart < 0 {
		byteStart = 0
	}
	if byteEnd > len(text) {
		byteEnd = len(text)
	}
	if re == nil || byteStart >= byteEnd {
		return nil
	}
	ctxStart := byteStart
	if ctxStart > 0 {
		// Include one preceding byte so multiline ^/$ anchors see whether the
		// range starts at a line boundary.
		ctxStart--
	}
	locs := re.FindAllStringIndex(text[ctxStart:byteEnd], -1)
	out := make([][2]int, 0, len(locs))
	for _, loc := range locs {
		s := ctxStart + loc[0]
		e := ctxStart + loc[1]
		if s < byteStart || s > byteEnd {
			continue
		}
		if requireNonEmpty && e <= s {
			continue
		}
		out = append(out, [2]int{s, e})
	}
	return out
}

func rtuiSyntaxFirstMatchAtOrAfter(matches [][2]int, pos int) int {
	return sort.Search(len(matches), func(i int) bool {
		return matches[i][0] >= pos
	})
}

type rtuiSyntaxRuleRuntime struct {
	rule   *rtuiSyntaxRule
	flat   [][2]int
	starts [][2]int
	ends   [][2]int
	skips  [][2]int
}

type rtuiSyntaxTokenizer struct {
	text     string
	byteRune []int
	roles    []string
	cache    map[*rtuiSyntaxRule]*rtuiSyntaxRuleRuntime
}

func rtuiSyntaxFlatMatches(re *regexp.Regexp, text string) [][2]int {
	if re == nil || len(text) == 0 {
		return nil
	}
	out := make([][2]int, 0)
	for lineStart := 0; lineStart <= len(text); {
		lineEndRel := strings.IndexByte(text[lineStart:], '\n')
		lineEnd := len(text)
		if lineEndRel >= 0 {
			lineEnd = lineStart + lineEndRel
		}
		if lineEnd > lineStart {
			for _, m := range re.FindAllStringIndex(text[lineStart:lineEnd], -1) {
				if m[1] > m[0] {
					out = append(out, [2]int{lineStart + m[0], lineStart + m[1]})
				}
			}
		}
		if lineEnd >= len(text) {
			break
		}
		lineStart = lineEnd + 1
	}
	return out
}

func (tk *rtuiSyntaxTokenizer) runtimeRule(r *rtuiSyntaxRule) *rtuiSyntaxRuleRuntime {
	if rt, ok := tk.cache[r]; ok {
		return rt
	}
	rt := &rtuiSyntaxRuleRuntime{rule: r}
	if r != nil {
		if r.regex != nil {
			rt.flat = rtuiSyntaxFlatMatches(r.regex, tk.text)
		} else if r.region != nil {
			if r.region.start != nil {
				rt.starts = rtuiSyntaxRegexMatches(r.region.start, tk.text, 0, len(tk.text), true)
			}
			if r.region.end != nil {
				rt.ends = rtuiSyntaxRegexMatches(r.region.end, tk.text, 0, len(tk.text), false)
			}
			if r.region.skip != nil {
				rt.skips = rtuiSyntaxRegexMatches(r.region.skip, tk.text, 0, len(tk.text), false)
			}
		}
	}
	tk.cache[r] = rt
	return rt
}

func (tk *rtuiSyntaxTokenizer) setRole(byteStart, byteEnd int, role string) {
	if byteStart < 0 {
		byteStart = 0
	}
	if byteEnd > len(tk.text) {
		byteEnd = len(tk.text)
	}
	if byteEnd <= byteStart {
		return
	}
	startRune := tk.byteRune[byteStart]
	endRune := tk.byteRune[byteEnd]
	if startRune < 0 {
		startRune = 0
	}
	if endRune > len(tk.roles) {
		endRune = len(tk.roles)
	}
	for i := startRune; i < endRune; i++ {
		tk.roles[i] = role
	}
}

func (tk *rtuiSyntaxTokenizer) applyRules(rules []rtuiSyntaxRule, rangeStart, rangeEnd int) {
	if rangeStart < 0 {
		rangeStart = 0
	}
	if rangeEnd > len(tk.text) {
		rangeEnd = len(tk.text)
	}
	pos := rangeStart
	for pos < rangeEnd {
		bestRule := -1
		bestRT := (*rtuiSyntaxRuleRuntime)(nil)
		bestStart, bestEnd := rangeEnd, rangeEnd
		bestLen := -1
		for i := range rules {
			rt := tk.runtimeRule(&rules[i])
			var matches [][2]int
			if rt.rule.regex != nil {
				matches = rt.flat
			} else if rt.rule.region != nil && rt.rule.region.start != nil {
				matches = rt.starts
			} else {
				continue
			}
			mi := rtuiSyntaxFirstMatchAtOrAfter(matches, pos)
			if mi >= len(matches) {
				continue
			}
			ms, me := matches[mi][0], matches[mi][1]
			if ms < pos || ms >= rangeEnd {
				continue
			}
			mlen := me - ms
			if ms < bestStart || (ms == bestStart && mlen > bestLen) {
				bestStart, bestEnd = ms, me
				bestLen = mlen
				bestRule = i
				bestRT = rt
			}
		}
		if bestRule < 0 || bestRT == nil {
			break
		}
		r := bestRT.rule
		if r.regex != nil {
			end := bestEnd
			if end > rangeEnd {
				end = rangeEnd
			}
			tk.setRole(bestStart, end, r.role)
			if end <= bestStart {
				pos = bestStart + 1
			} else {
				pos = end
			}
			continue
		}
		region := r.region
		startPos := bestStart
		contentStart := bestEnd
		if contentStart < startPos {
			contentStart = startPos
		}
		if contentStart > rangeEnd {
			contentStart = rangeEnd
		}
		endPos := rangeEnd
		nextPos := rangeEnd
		endMarkerStart := rangeEnd
		if region.end != nil {
			searchPos := contentStart
			for searchPos <= rangeEnd {
				ei := rtuiSyntaxFirstMatchAtOrAfter(bestRT.ends, searchPos)
				if ei >= len(bestRT.ends) || bestRT.ends[ei][0] > rangeEnd {
					break
				}
				es, ee := bestRT.ends[ei][0], bestRT.ends[ei][1]
				si := rtuiSyntaxFirstMatchAtOrAfter(bestRT.skips, searchPos)
				if si < len(bestRT.skips) && bestRT.skips[si][1] > bestRT.skips[si][0] && bestRT.skips[si][0] <= es && bestRT.skips[si][0] < rangeEnd {
					next := bestRT.skips[si][1]
					if next <= searchPos {
						next = searchPos + 1
					}
					searchPos = next
					continue
				}
				endMarkerStart = es
				endPos = ee
				if endPos > rangeEnd {
					endPos = rangeEnd
				}
				nextPos = endPos
				break
			}
		}
		if endPos > startPos {
			tk.setRole(startPos, endPos, r.role)
		}
		if len(region.rules) > 0 {
			contentEnd := endMarkerStart
			if contentEnd > endPos {
				contentEnd = endPos
			}
			if contentEnd > contentStart {
				tk.applyRules(region.rules, contentStart, contentEnd)
			}
		}
		if nextPos <= pos {
			pos = startPos + 1
		} else {
			pos = nextPos
		}
		if pos <= startPos {
			pos = startPos + 1
		}
	}
}

func rtuiSyntaxApplyRules(text string, byteStart, byteEnd int, rules []rtuiSyntaxRule, roles []string, byteRune []int) {
	tk := &rtuiSyntaxTokenizer{
		text:     text,
		byteRune: byteRune,
		roles:    roles,
		cache:    make(map[*rtuiSyntaxRule]*rtuiSyntaxRuleRuntime),
	}
	tk.applyRules(rules, byteStart, byteEnd)
}

func rtuiSyntaxTokenizeDocument(spec *rtuiSyntaxSpec, text string, lines []string) [][]rtuiSyntaxSpan {
	spans := make([][]rtuiSyntaxSpan, len(lines))
	if spec == nil || len(lines) == 0 {
		return spans
	}
	roles := make([]string, utf8.RuneCountInString(text))
	byteRune := rtuiSyntaxByteToRuneMap(text)
	rtuiSyntaxApplyRules(text, 0, len(text), spec.rules, roles, byteRune)
	baseRune := 0
	for i, line := range lines {
		n := utf8.RuneCountInString(line)
		if baseRune > len(roles) {
			baseRune = len(roles)
		}
		end := baseRune + n
		if end > len(roles) {
			end = len(roles)
		}
		lineRoles := roles[baseRune:end]
		spans[i] = rtuiSyntaxCompressRoles(lineRoles)
		baseRune = end + 1
	}
	return spans
}

func rtuiSyntaxEnsureCache(w *rtuiWidget) {
	if w == nil || w.syntax == nil {
		if w != nil {
			w.syntaxCache = rtuiSyntaxCache{}
		}
		return
	}
	if w.syntaxCache.valid && w.syntaxCache.text == w.text {
		return
	}
	spec := w.syntax
	lines := strings.Split(w.text, "\n")
	var spans [][]rtuiSyntaxSpan
	if spec.hasRegions {
		spans = rtuiSyntaxTokenizeDocument(spec, w.text, lines)
	} else {
		spans = make([][]rtuiSyntaxSpan, len(lines))
		for i, line := range lines {
			if w.syntaxCache.valid && i < len(w.syntaxCache.lines) && w.syntaxCache.lines[i] == line && i < len(w.syntaxCache.spans) {
				spans[i] = w.syntaxCache.spans[i]
			} else {
				spans[i] = rtuiSyntaxTokenizeFlatLine(spec, line)
			}
		}
	}
	w.syntaxCache = rtuiSyntaxCache{
		valid: true,
		text:  w.text,
		lines: lines,
		spans: spans,
	}
}

func rtuiSyntaxEnsureLogCache(w *rtuiWidget) {
	if w == nil || w.syntax == nil {
		if w != nil {
			w.syntaxCache = rtuiSyntaxCache{}
		}
		return
	}
	lines := make([]string, len(w.items))
	for i, item := range w.items {
		lines[i] = fmt.Sprint(item)
	}
	joined := strings.Join(lines, "\n")
	if w.syntaxCache.valid && w.syntaxCache.text == joined && len(w.syntaxCache.lines) == len(lines) {
		return
	}
	spec := w.syntax
	var spans [][]rtuiSyntaxSpan
	if spec.hasRegions {
		spans = rtuiSyntaxTokenizeDocument(spec, joined, lines)
	} else {
		spans = make([][]rtuiSyntaxSpan, len(lines))
		for i, line := range lines {
			if w.syntaxCache.valid && i < len(w.syntaxCache.lines) && w.syntaxCache.lines[i] == line && i < len(w.syntaxCache.spans) {
				spans[i] = w.syntaxCache.spans[i]
			} else {
				spans[i] = rtuiSyntaxTokenizeFlatLine(spec, line)
			}
		}
	}
	w.syntaxCache = rtuiSyntaxCache{
		valid: true,
		text:  joined,
		lines: lines,
		spans: spans,
	}
}

func rtuiSyntaxRoleAt(spans []rtuiSyntaxSpan, runePos int) string {
	lo, hi := 0, len(spans)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		sp := spans[mid]
		if runePos < sp.start {
			hi = mid - 1
		} else if runePos >= sp.end {
			lo = mid + 1
		} else {
			return sp.role
		}
	}
	return ""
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
	var syntaxSpans [][]rtuiSyntaxSpan
	if w.syntax != nil && !w.masked {
		rtuiSyntaxEnsureCache(w)
		syntaxSpans = w.syntaxCache.spans
	}
	cursorLine, cursorCol := rtuiTextAreaCursorPos(w.text, cursor)
	if cursorLine < 0 {
		cursorLine = 0
	}
	if cursorLine >= len(lines) {
		cursorLine = len(lines) - 1
	}
	cursorDisplayCol := rtuiTextDisplayCol(displayLines[cursorLine], cursorCol)
	if !w.scrollManual {
		if cursorLine < w.scroll {
			w.scroll = cursorLine
		}
		if cursorLine >= w.scroll+content.h {
			w.scroll = cursorLine - content.h + 1
		}
	}
	if w.scroll < 0 {
		w.scroll = 0
	}
	if maxScroll := len(lines) - content.h; maxScroll < 0 {
		w.scroll = 0
	} else if w.scroll > maxScroll {
		w.scroll = maxScroll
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
				if li < len(syntaxSpans) {
					if role := rtuiSyntaxRoleAt(syntaxSpans[li], c.start); role != "" {
						style = theme.syntaxStyle(w, baseStyle, role)
					}
				}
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

func rtuiFileSelectorOffset(w *rtuiWidget, content rtuiRect) int {
	if w == nil {
		return 0
	}
	offset := w.scroll
	if offset < 0 {
		offset = 0
	}
	maxOffset := len(w.items) - content.h
	if maxOffset < 0 {
		maxOffset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	return offset
}

func rtuiFileSelectorSetSelected(w *rtuiWidget, content rtuiRect, idx int) {
	if w == nil {
		return
	}
	rtuiStage7ClampSelected(w, len(w.items))
	if len(w.items) == 0 {
		w.selected = 0
		w.scroll = 0
		return
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= len(w.items) {
		idx = len(w.items) - 1
	}
	w.selected = idx
	if w.scroll < 0 {
		w.scroll = 0
	}
	maxOffset := len(w.items) - content.h
	if maxOffset < 0 {
		maxOffset = 0
	}
	if w.scroll > maxOffset {
		w.scroll = maxOffset
	}
	if w.selected < w.scroll {
		w.scroll = w.selected
	}
	if w.selected >= w.scroll+content.h {
		w.scroll = w.selected - content.h + 1
	}
	if w.scroll < 0 {
		w.scroll = 0
	}
	if w.scroll > maxOffset {
		w.scroll = maxOffset
	}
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
		w.scroll = 0
	}
	if w.scroll < 0 {
		w.scroll = 0
	}
	if len(items) == 0 {
		w.scroll = 0
	} else if w.scroll >= len(items) {
		w.scroll = len(items) - 1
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

func rtuiFuzzyListHeight(content rtuiRect) int {
	listH := content.h - 1
	if listH < 1 {
		listH = 1
	}
	return listH
}

func rtuiFuzzyListGeometry(w *rtuiWidget, listH int) (available, total, maxOffset int) {
	available = listH
	if available < 1 {
		available = 1
	}
	total = len(rtuiFuzzyFiltered(w))
	maxOffset = total - available
	if maxOffset < 0 {
		maxOffset = 0
	}
	return available, total, maxOffset
}

func rtuiFuzzyListOffset(w *rtuiWidget, listH int) int {
	_, _, maxOffset := rtuiFuzzyListGeometry(w, listH)
	offset := w.scroll
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	w.scroll = offset
	return offset
}

func rtuiFuzzyEnsureSelectedVisible(w *rtuiWidget, listH int) {
	available, total, maxOffset := rtuiFuzzyListGeometry(w, listH)
	if total <= 0 {
		w.selected = 0
		w.scroll = 0
		return
	}
	idx := w.selected
	if idx < 0 {
		idx = 0
	}
	if idx >= total {
		idx = total - 1
	}
	w.selected = idx
	offset := w.scroll
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	if idx < offset {
		offset = idx
	}
	if idx >= offset+available {
		offset = idx - available + 1
	}
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	w.scroll = offset
}

func rtuiFuzzySetSelected(w *rtuiWidget, listH int, idx int) {
	_, total, _ := rtuiFuzzyListGeometry(w, listH)
	if total <= 0 {
		w.selected = 0
		w.scroll = 0
		return
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= total {
		idx = total - 1
	}
	w.selected = idx
	rtuiFuzzyEnsureSelectedVisible(w, listH)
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
			w.scroll = 0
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
		rtuiFileSelectorSetSelected(w, w.contentRect(s.theme), idx)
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
		listH := rtuiFuzzyListHeight(w.contentRect(s.theme))
		rtuiStage7ClampSelected(w, len(filtered))
		rtuiFuzzyEnsureSelectedVisible(w, listH)
		switch key {
		case "char":
			if ch == "" {
				return ev, true
			}
			w.text += rtuiSanitizeSingleLine(ch)
			w.selected = 0
			w.scroll = 0
			s.renderDirty = true
			return rtuiStage7FuzzyEventChange(w), true
		case "backspace":
			runes := []rune(w.text)
			if len(runes) > 0 {
				w.text = string(runes[:len(runes)-1])
				w.selected = 0
				w.scroll = 0
				s.renderDirty = true
				return rtuiStage7FuzzyEventChange(w), true
			}
			return ev, true
		case "ctrl_u":
			if w.text != "" {
				w.text = ""
				w.selected = 0
				w.scroll = 0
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
					rtuiFuzzySetSelected(w, listH, idx)
					s.renderDirty = true
					return map[string]any{"type": "select", "widget": w.id, "index": idx, "selected": idx, "value": filtered[idx]}, true
				}
			}
			return ev, true
		case "down":
			if len(filtered) > 0 {
				idx := (w.selected + 1) % len(filtered)
				if idx != w.selected {
					rtuiFuzzySetSelected(w, listH, idx)
					s.renderDirty = true
					return map[string]any{"type": "select", "widget": w.id, "index": idx, "selected": idx, "value": filtered[idx]}, true
				}
			}
			return ev, true
		case "home":
			rtuiFuzzySetSelected(w, listH, 0)
			s.renderDirty = true
			return ev, true
		case "end":
			if len(filtered) > 0 {
				rtuiFuzzySetSelected(w, listH, len(filtered)-1)
				s.renderDirty = true
			}
			return ev, true
		case "enter":
			s.renderDirty = true
			return rtuiStage7FuzzyActivateEvent(w), true
		case "escape":
			if w.text != "" {
				w.text = ""
				w.selected = 0
				w.scroll = 0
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
		w.scroll = 0
		s.renderDirty = true
		return rtuiStage7FuzzyEventChange(w)
	}
	return nil
}

func rtuiStage7FileRowAt(w *rtuiWidget, content rtuiRect, y int) int {
	if len(w.items) == 0 {
		return -1
	}
	offset := rtuiFileSelectorOffset(w, content)
	idx := offset + (y - content.y)
	if idx < 0 || idx >= len(w.items) {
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
		if w.fileNavClickSet {
			if time.Since(w.fileNavClickTime) <= 450*time.Millisecond && x == w.fileNavClickX && y == w.fileNavClickY {
				w.fileNavClickSet = false
				return ev, true
			}
			if time.Since(w.fileNavClickTime) > 450*time.Millisecond || x != w.fileNavClickX || y != w.fileNavClickY {
				w.fileNavClickSet = false
			}
		}
		if idx := rtuiStage7FileRowAt(w, content, y); idx >= 0 {
			w.selected = idx
			s.renderDirty = true
			name := fmt.Sprint(w.items[idx])
			isDir := name == ".." || strings.HasSuffix(name, "/")
			if isDir {
				if out, handled := s.handleFileSelectorKeyLocked(w, ev, "enter"); handled {
					if out["type"] == "navigate" {
						w.fileNavClickTime = time.Now()
						w.fileNavClickX = x
						w.fileNavClickY = y
						w.fileNavClickSet = true
					}
					return out, true
				}
			}
			if rtuiMouseClickCount(ev) >= 2 {
				if out, handled := s.handleFileSelectorKeyLocked(w, ev, "enter"); handled {
					return out, true
				}
			}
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
		listH := rtuiFuzzyListHeight(content)
		offset := rtuiFuzzyListOffset(w, listH)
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
	offset := rtuiFileSelectorOffset(w, content)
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
	listH := rtuiFuzzyListHeight(content)
	offset := rtuiFuzzyListOffset(w, listH)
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
	points   []rtuiChartPoint
	label    string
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
		return []rtuiChartDrawSeries{{values: w.series, label: w.title, style: baseStyle}}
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
		out = append(out, rtuiChartDrawSeries{values: s.values, points: s.points, label: s.label, style: st, gradient: s.gradient})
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
	stacked := w.chartMode == "stacked"
	if stacked {
		maxLen := 0
		for _, s := range sets {
			if len(s.values) > maxLen {
				maxLen = len(s.values)
			}
		}
		max = min
		for i := 0; i < maxLen; i++ {
			total := 0.0
			for _, s := range sets {
				if i < len(s.values) {
					total += s.values[i]
				}
			}
			if total > max {
				max = total
			}
		}
	} else {
		for _, s := range sets {
			for _, v := range s.values {
				if v > max {
					max = v
				}
				if v < min && !w.minSet {
					min = v
				}
			}
			for _, pt := range s.points {
				if pt.y > max {
					max = pt.y
				}
				if pt.y < min && !w.minSet {
					min = pt.y
				}
			}
		}
	}
	for _, th := range w.chartThresholds {
		if th.value > max {
			max = th.value
		}
		if th.value < min && !w.minSet {
			min = th.value
		}
	}
	if max <= min {
		max = min + 1
	}
	return min, max
}

func rtuiChartXBounds(w *rtuiWidget, sets []rtuiChartDrawSeries) (float64, float64) {
	if w.xMinSet && w.xMaxSet && w.xMax > w.xMin {
		return w.xMin, w.xMax
	}
	min, max := 0.0, 1.0
	found := false
	for _, s := range sets {
		if len(s.points) > 0 {
			for _, pt := range s.points {
				if !found {
					min, max = pt.x, pt.x
					found = true
				} else {
					if pt.x < min {
						min = pt.x
					}
					if pt.x > max {
						max = pt.x
					}
				}
			}
		} else if len(s.values) > 1 {
			if !found {
				min, max = 0, float64(len(s.values)-1)
				found = true
			} else if float64(len(s.values)-1) > max {
				max = float64(len(s.values) - 1)
			}
		}
	}
	if w.xMinSet {
		min = w.xMin
	}
	if w.xMaxSet {
		max = w.xMax
	}
	if max <= min {
		max = min + 1
	}
	return min, max
}

func rtuiChartSeriesValueCount(sets []rtuiChartDrawSeries) int {
	n := 0
	for _, s := range sets {
		if len(s.values) > n {
			n = len(s.values)
		}
	}
	return n
}

func (r *rtuiRenderer) drawStackedChart(theme *rtuiTheme, content rtuiRect, sets []rtuiChartDrawSeries, min, max float64, down bool) {
	n := rtuiChartSeriesValueCount(sets)
	if n <= 0 || content.w <= 0 || content.h <= 0 {
		return
	}
	barW := content.w / n
	if barW < 1 {
		barW = 1
	}
	cells := make([][]int, content.h)
	for i := range cells {
		cells[i] = make([]int, content.w)
		for j := range cells[i] {
			cells[i][j] = -1
		}
	}
	for x := 0; x < content.w; x++ {
		i := x / barW
		if i >= n {
			continue
		}
		cumulative := 0.0
		for si, ds := range sets {
			v := 0.0
			if i < len(ds.values) {
				v = ds.values[i]
			}
			startRatio := rtuiChartRatio(cumulative, min, max)
			cumulative += v
			endRatio := rtuiChartRatio(cumulative, min, max)
			startCell := int(math.Round(startRatio * float64(content.h)))
			endCell := int(math.Round(endRatio * float64(content.h)))
			if endCell <= startCell {
				continue
			}
			for k := startCell; k < endCell && k < content.h; k++ {
				row := content.h - 1 - k
				if down {
					row = k
				}
				if row >= 0 && row < content.h {
					cells[row][x] = si
				}
			}
		}
	}
	for row := 0; row < content.h; row++ {
		for x := 0; x < content.w; x++ {
			si := cells[row][x]
			if si < 0 || si >= len(sets) {
				continue
			}
			style := rtuiChartGradientStyle(sets[si], row, content.h, theme.colorMode, down)
			r.putStyledTextClip(content.y+row, content.x+x, "█", style, content.x, content.y, content.w, content.h)
		}
	}
}

func (r *rtuiRenderer) drawPieChart(w *rtuiWidget, theme *rtuiTheme, content rtuiRect, sets []rtuiChartDrawSeries) {
	if content.w <= 0 || content.h <= 0 {
		return
	}
	type slice struct {
		value float64
		style rtuiStyle
		label string
	}
	slices := []slice{}
	if len(sets) > 1 {
		for _, ds := range sets {
			sum := 0.0
			for _, v := range ds.values {
				if v > 0 {
					sum += v
				}
			}
			for _, pt := range ds.points {
				if pt.y > 0 {
					sum += pt.y
				}
			}
			if sum > 0 {
				slices = append(slices, slice{value: sum, style: ds.style, label: ds.label})
			}
		}
	} else if len(sets) == 1 {
		ds := sets[0]
		roles := []string{"accent", "success", "warning", "error", "marked", "focused", "selected"}
		for i, v := range ds.values {
			if v <= 0 {
				continue
			}
			st := ds.style
			if len(sets) == 1 && len(ds.values) > 1 {
				st = theme.widgetStyle(w, roles[i%len(roles)])
			}
			slices = append(slices, slice{value: v, style: st, label: fmt.Sprintf("%d", i)})
		}
	}
	total := 0.0
	for _, s := range slices {
		total += s.value
	}
	if total <= 0 {
		return
	}
	cx := float64(content.x) + float64(content.w-1)/2
	cy := float64(content.y) + float64(content.h-1)/2
	rx := math.Min(float64(content.w)/2, float64(content.h))
	ry := rx / 2
	if ry < 0.5 {
		ry = 0.5
	}
	if rx < 0.5 {
		rx = 0.5
	}
	cumulative := make([]float64, len(slices))
	c := 0.0
	for i, s := range slices {
		cumulative[i] = c
		c += s.value
	}
	donut := w.chartMode == "donut"
	for y := content.y; y < content.y+content.h; y++ {
		for x := content.x; x < content.x+content.w; x++ {
			nx := (float64(x) - cx) / (rx + 0.25)
			ny := (float64(y) - cy) / (ry + 0.25)
			r2 := nx*nx + ny*ny
			if r2 > 1 {
				continue
			}
			if donut && r2 < 0.12 {
				continue
			}
			angle := math.Atan2(-ny, nx)
			if angle < 0 {
				angle += 2 * math.Pi
			}
			pos := angle / (2 * math.Pi) * total
			si := len(slices) - 1
			for i := range slices {
				next := total
				if i+1 < len(cumulative) {
					next = cumulative[i+1]
				} else {
					next = total
				}
				if pos >= cumulative[i] && pos < next {
					si = i
					break
				}
			}
			if si < 0 || si >= len(slices) {
				si = len(slices) - 1
			}
			r.putStyledTextClip(y, x, "█", slices[si].style, content.x, content.y, content.w, content.h)
		}
	}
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

func rtuiChartLabelText(v float64) string {
	av := math.Abs(v)
	if av >= 1000 {
		return fmt.Sprintf("%.0f", v)
	}
	if av >= 100 {
		return fmt.Sprintf("%.0f", v)
	}
	if av >= 10 {
		return fmt.Sprintf("%.1f", v)
	}
	return fmt.Sprintf("%.2f", v)
}

func (r *rtuiRenderer) drawChartWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	sets := w.chartDrawSeries(theme)
	if content.w <= 0 || content.h <= 0 || len(sets) == 0 {
		return
	}
	min, max := rtuiChartBounds(w, sets)
	if w.chartLegend && content.h > 1 {
		x := content.x
		for i, ds := range sets {
			label := ds.label
			if label == "" {
				label = fmt.Sprintf("Series %d", i+1)
			}
			if x+2 >= content.x+content.w {
				break
			}
			marker := r.putStyledTextClip(content.y, x, "● ", ds.style, content.x, content.y, content.w, 1)
			_ = marker
			x += 2
			labelStyle := theme.widgetStyle(w, w.styleRole)
			if !w.enabled {
				labelStyle = theme.widgetStyle(w, "disabled")
			}
			r.putStyledTextClip(content.y, x, label, labelStyle, content.x, content.y, content.w, 1)
			x += rtuiLineDisplayWidth(label) + 2
			if x >= content.x+content.w {
				break
			}
		}
		content.y++
		content.h--
	}
	if content.w <= 0 || content.h <= 0 {
		return
	}
	if w.chartMode == "pie" || w.chartMode == "donut" {
		r.drawPieChart(w, theme, content, sets)
		return
	}
	axisStyle := theme.widgetStyle(w, "muted")
	if w.chartAxes && w.chartYLabel != "" && content.h > 1 {
		r.putStyledTextClip(content.y, content.x, w.chartYLabel, axisStyle, content.x, content.y, content.w, 1)
		content.y++
		content.h--
	}
	var xLabelsRect, xTitleRect rtuiRect
	if w.chartAxes && content.h > 1 {
		needLabels := len(w.chartXLabels) > 0
		needTitle := w.chartXLabel != ""
		if needLabels && needTitle && content.h > 2 {
			xTitleRect = rtuiRect{x: content.x, y: content.y + content.h - 1, w: content.w, h: 1}
			content.h--
			xLabelsRect = rtuiRect{x: content.x, y: content.y + content.h - 1, w: content.w, h: 1}
			content.h--
		} else if needLabels || needTitle {
			rect := rtuiRect{x: content.x, y: content.y + content.h - 1, w: content.w, h: 1}
			if needLabels {
				xLabelsRect = rect
			} else {
				xTitleRect = rect
			}
			content.h--
		}
	}
	plot := content
	if w.chartAxes && plot.h > 1 {
		labels := []string{rtuiChartLabelText(min), rtuiChartLabelText(max)}
		labelW := 0
		for _, s := range labels {
			if lw := rtuiLineDisplayWidth(s); lw > labelW {
				labelW = lw
			}
		}
		if labelW < 2 {
			labelW = 2
		}
		if labelW > 6 {
			labelW = 6
		}
		if labelW+2 < plot.w {
			axisX := plot.x + labelW
			axisStyle := theme.widgetStyle(w, "muted")
			for yy := plot.y; yy < plot.y+plot.h; yy++ {
				r.putStyledTextClip(yy, axisX, "│", axisStyle, content.x, content.y, content.w, content.h)
			}
			ticks := 3
			if plot.h >= 9 {
				ticks = 5
			}
			for t := 0; t < ticks; t++ {
				val := max - (max-min)*float64(t)/float64(ticks-1)
				row := plot.y
				if ticks > 1 {
					row += (plot.h - 1) * t / (ticks - 1)
				}
				label := rtuiChartLabelText(val)
				if rtuiLineDisplayWidth(label) > labelW {
					label = rtuiEllipsisText(label, labelW)
				}
				if lw := rtuiLineDisplayWidth(label); lw < labelW {
					label = strings.Repeat(" ", labelW-lw) + label
				}
				r.putStyledTextClip(row, content.x, label, axisStyle, content.x, content.y, content.w, content.h)
			}
			plot.x += labelW + 1
			plot.w -= labelW + 1
		}
	}
	if plot.w <= 0 || plot.h <= 0 {
		return
	}
	if xLabelsRect.w > 0 || xTitleRect.w > 0 {
		capX := plot.x
		capW := plot.w
		if capW <= 0 {
			if xLabelsRect.w > 0 {
				capX, capW = xLabelsRect.x, xLabelsRect.w
			} else {
				capX, capW = xTitleRect.x, xTitleRect.w
			}
		}
		if xLabelsRect.w > 0 && len(w.chartXLabels) > 0 {
			n := len(w.chartXLabels)
			for i, label := range w.chartXLabels {
				if label == "" {
					continue
				}
				lw := rtuiLineDisplayWidth(label)
				if lw > capW {
					label = rtuiEllipsisText(label, capW)
					lw = rtuiLineDisplayWidth(label)
				}
				lx := capX
				switch {
				case n == 1:
					lx = capX + (capW-lw)/2
				case i == 0:
					lx = capX
				case i == n-1:
					lx = capX + capW - lw
				default:
					lx = capX + i*(capW-1)/(n-1) - lw/2
				}
				if lx < capX {
					lx = capX
				}
				if lx+lw > capX+capW {
					lx = capX + capW - lw
				}
				r.putStyledTextClip(xLabelsRect.y, lx, label, axisStyle, capX, xLabelsRect.y, capW, 1)
			}
		}
		if xTitleRect.w > 0 && w.chartXLabel != "" {
			title := rtuiEllipsisText(w.chartXLabel, capW)
			tw := rtuiLineDisplayWidth(title)
			tx := capX + (capW-tw)/2
			r.putStyledTextClip(xTitleRect.y, tx, title, axisStyle, capX, xTitleRect.y, capW, 1)
		}
	}
	if w.chartGrid {
		gridStyle := theme.widgetStyle(w, "muted")
		for t := 1; t < 4; t++ {
			row := plot.y + (plot.h-1)*t/4
			if row < plot.y || row >= plot.y+plot.h {
				continue
			}
			for x := plot.x; x < plot.x+plot.w; x++ {
				r.putStyledTextClip(row, x, "·", gridStyle, plot.x, plot.y, plot.w, plot.h)
			}
		}
	}
	down := w.direction == "ttb" || w.direction == "down"
	switch w.chartMode {
	case "braille":
		placeholderStyle := theme.widgetStyle(w, w.emptyRole)
		r.drawBrailleChart(theme, plot, sets, min, max, down, w.graphBackground, placeholderStyle, w.chartResample)
	case "blocks", "area":
		r.drawBlocksChart(theme, plot, sets, min, max, down, w.chartResample)
	case "stacked":
		r.drawStackedChart(theme, plot, sets, min, max, down)
	case "scatter":
		xMin, xMax := rtuiChartXBounds(w, sets)
		for _, ds := range sets {
			drawPoint := func(px, py float64) {
				row := plot.y + plot.h - 1
				if plot.h > 1 {
					row -= int(math.Round(rtuiChartRatio(py, min, max) * float64(plot.h-1)))
				}
				xr := rtuiChartRatio(px, xMin, xMax)
				x := plot.x + int(math.Round(xr*float64(plot.w-1)))
				style := ds.style
				if ds.gradient {
					style = rtuiChartGradientStyle(ds, row-plot.y, plot.h, theme.colorMode, down)
				}
				r.putStyledTextClip(row, x, "●", style, plot.x, plot.y, plot.w, plot.h)
			}
			if len(ds.points) > 0 {
				for _, pt := range ds.points {
					drawPoint(pt.x, pt.y)
				}
				continue
			}
			n := len(ds.values)
			for i, v := range ds.values {
				px := float64(i)
				if n > 1 && !w.xMinSet && !w.xMaxSet {
					px = float64(i)
				}
				drawPoint(px, v)
			}
		}
	case "histogram":
		for _, ds := range sets {
			if len(ds.values) == 0 {
				continue
			}
			bins := make([]int, plot.w)
			maxCount := 0
			for _, v := range ds.values {
				idx := int(rtuiChartRatio(v, min, max)*float64(plot.w-1) + 0.5)
				if idx < 0 {
					idx = 0
				}
				if idx >= len(bins) {
					idx = len(bins) - 1
				}
				bins[idx]++
				if bins[idx] > maxCount {
					maxCount = bins[idx]
				}
			}
			if maxCount <= 0 {
				continue
			}
			for x, count := range bins {
				if count == 0 {
					continue
				}
				filled := int(math.Round(float64(count) / float64(maxCount) * float64(plot.h)))
				if filled < 1 {
					filled = 1
				}
				if filled > plot.h {
					filled = plot.h
				}
				for k := 0; k < filled; k++ {
					row := plot.y + plot.h - 1 - k
					style := ds.style
					if ds.gradient {
						style = rtuiChartGradientStyle(ds, row-plot.y, plot.h, theme.colorMode, down)
					}
					r.putStyledTextClip(row, plot.x+x, "█", style, plot.x, plot.y, plot.w, plot.h)
				}
			}
		}
	case "sparkline":
		blocks := []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
		maxN := 0
		for _, ds := range sets {
			if len(ds.values) > maxN {
				maxN = len(ds.values)
			}
		}
		for i := 0; i < maxN && i < plot.w; i++ {
			bestRatio := -1.0
			bestStyle := sets[0].style
			for _, ds := range sets {
				if i >= len(ds.values) {
					continue
				}
				ratio := rtuiChartRatio(ds.values[i], min, max)
				if ratio > bestRatio {
					bestRatio = ratio
					bestStyle = ds.style
				}
			}
			if bestRatio < 0 {
				continue
			}
			level := int(math.Round(bestRatio * 7))
			if level < 0 {
				level = 0
			}
			if level > 7 {
				level = 7
			}
			r.putStyledTextClip(plot.y, plot.x+i, string(blocks[level]), bestStyle, plot.x, plot.y, plot.w, plot.h)
		}
	case "line":
		for _, ds := range sets {
			n := len(ds.values)
			if n > plot.w {
				n = plot.w
			}
			if n <= 0 {
				continue
			}
			for i := 0; i < n; i++ {
				level := rtuiChartRatio(ds.values[i], min, max)
				row := plot.y + plot.h - 1
				if plot.h > 1 {
					row -= int(math.Round(level * float64(plot.h-1)))
				}
				col := plot.x
				if n > 1 {
					col = plot.x + i*(plot.w-1)/(n-1)
				}
				r.putStyledTextClip(row, col, "•", ds.style, plot.x, plot.y, plot.w, plot.h)
			}
		}
	default:
		for _, ds := range sets {
			n := len(ds.values)
			if n > plot.w {
				n = plot.w
			}
			if n <= 0 {
				continue
			}
			barW := plot.w / n
			if barW < 1 {
				barW = 1
			}
			for i := 0; i < n; i++ {
				v := ds.values[i]
				if v < min {
					v = min
				}
				filled := int(math.Round(rtuiChartRatio(v, min, max) * float64(plot.h)))
				if filled < 0 {
					filled = 0
				}
				if filled > plot.h {
					filled = plot.h
				}
				x := plot.x + i*barW
				for k := 0; k < barW && x+k < plot.x+plot.w; k++ {
					if down {
						for row := 0; row < filled; row++ {
							r.putStyledTextClip(plot.y+row, x+k, "█", ds.style, x+k, plot.y+row, 1, 1)
						}
					} else {
						for row := plot.h - filled; row < plot.h; row++ {
							r.putStyledTextClip(plot.y+row, x+k, "█", ds.style, x+k, plot.y+row, 1, 1)
						}
					}
				}
			}
		}
	}
	for _, th := range w.chartThresholds {
		ratio := rtuiChartRatio(th.value, min, max)
		row := plot.y + plot.h - 1
		if plot.h > 1 {
			row -= int(math.Round(ratio * float64(plot.h-1)))
		}
		style := theme.widgetStyle(w, th.role)
		for x := plot.x; x < plot.x+plot.w; x++ {
			r.putStyledTextClip(row, x, "─", style, plot.x, plot.y, plot.w, plot.h)
		}
		if th.label != "" {
			label := rtuiEllipsisText(th.label, plot.w)
			lw := rtuiLineDisplayWidth(label)
			lx := plot.x + plot.w - lw
			if lx < plot.x {
				lx = plot.x
			}
			r.putStyledTextClip(row, lx, label, style, plot.x, plot.y, plot.w, plot.h)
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
