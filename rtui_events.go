package main

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const rtuiInputEscapeGrace = 35 * time.Millisecond

type rtuiInputTerminal interface {
	readInput(timeoutMs int) (data []byte, ready bool, err error)
}

func rtuiFocusEvent(oldID, newID int) map[string]any {
	return map[string]any{
		"type":       "focus",
		"widget":     newID,
		"old_widget": oldID,
	}
}

func rtuiSelectEvent(w *rtuiWidget) map[string]any {
	var value any
	if w.selected >= 0 && w.selected < len(w.items) {
		value = w.items[w.selected]
	}
	return map[string]any{
		"type":     "select",
		"widget":   w.id,
		"index":    w.selected,
		"selected": w.selected,
		"value":    value,
	}
}

func rtuiActivateEvent(w *rtuiWidget) map[string]any {
	ev := map[string]any{
		"type":   "activate",
		"widget": w.id,
	}
	if w.kind == "radio_group" || w.kind == "select_list" || w.kind == "menu" || w.kind == "dropdown" {
		ev["index"] = w.selected
		ev["selected"] = w.selected
		if w.selected >= 0 && w.selected < len(w.items) {
			ev["value"] = w.items[w.selected]
		}
	}
	return ev
}

func rtuiChangeEvent(w *rtuiWidget) map[string]any {
	if w.kind == "checkbox" {
		return map[string]any{
			"type":    "change",
			"widget":  w.id,
			"checked": w.checked,
			"value":   w.checked,
		}
	}
	return map[string]any{"type": "change", "widget": w.id}
}

func (s *rtuiSession) widgetFocusableLocked(w *rtuiWidget) bool {
	if w == nil || w == s.root || !w.focusable || !w.enabled || w.hidden {
		return false
	}
	if modal := s.activeModalLocked(); modal != nil && !rtuiWidgetDescendantOf(w, modal) {
		return false
	}
	for p := w; p != nil; p = p.parent {
		if p.hidden {
			return false
		}
		if p != w && p != s.root && !p.enabled {
			return false
		}
		if p.parent != nil && p.parent.kind == "tabs" {
			idx := -1
			for i, child := range p.parent.children {
				if child == p {
					idx = i
					break
				}
			}
			if idx != p.parent.selected {
				return false
			}
		}
	}
	return true
}

func (s *rtuiSession) focusableWidgetsLocked() []*rtuiWidget {
	var out []*rtuiWidget
	if s.root == nil {
		return out
	}
	var walk func(*rtuiWidget)
	walk = func(w *rtuiWidget) {
		for i, child := range w.children {
			if child.hidden || !child.enabled {
				continue
			}
			if w.kind == "tabs" && i != w.selected {
				continue
			}
			if child.focusable {
				out = append(out, child)
			}
			walk(child)
		}
	}
	if modal := s.activeModalLocked(); modal != nil {
		walk(modal)
	} else {
		walk(s.root)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].tabIndex < out[j].tabIndex
	})
	return out
}

func (s *rtuiSession) ensureFocusLocked() {
	if s.focusID >= 0 {
		if w, ok := s.widgets[s.focusID]; ok && s.widgetFocusableLocked(w) {
			return
		}
	}
	s.focusID = -1
	focusables := s.focusableWidgetsLocked()
	if len(focusables) > 0 {
		s.focusID = focusables[0].id
	}
}

func (s *rtuiSession) focusNextLocked(dir int) (oldID, newID int, changed bool) {
	oldID = s.focusID
	focusables := s.focusableWidgetsLocked()
	if len(focusables) == 0 {
		s.focusID = -1
		return oldID, -1, oldID != -1
	}
	idx := -1
	for i, w := range focusables {
		if w.id == s.focusID {
			idx = i
			break
		}
	}
	if idx < 0 {
		if dir < 0 {
			idx = len(focusables) - 1
		} else {
			idx = 0
		}
	} else {
		idx = (idx + dir) % len(focusables)
		if idx < 0 {
			idx += len(focusables)
		}
	}
	s.focusID = focusables[idx].id
	if s.focusID != oldID {
		s.renderDirty = true
		changed = true
	}
	return oldID, s.focusID, changed
}

func (s *rtuiSession) applyFocusLocked(handle int) (ok bool, changed bool, oldID int, err error) {
	oldID = s.focusID
	if handle < 0 {
		if s.focusID != -1 {
			s.focusID = -1
			s.renderDirty = true
			return true, true, oldID, nil
		}
		return true, false, oldID, nil
	}
	w, err := s.findWidgetLocked(handle)
	if err != nil {
		return false, false, oldID, err
	}
	if !s.widgetFocusableLocked(w) {
		return false, false, oldID, nil
	}
	if s.focusID == w.id {
		return true, false, oldID, nil
	}
	s.focusID = w.id
	for _, other := range s.widgets {
		if other.kind == "menubar" && other.id != w.id && other.open {
			other.open = false
			other.menuPath = nil
		}
	}
	s.renderDirty = true
	return true, true, oldID, nil
}

func rtuiSessionFocus(handle int) (bool, error) {
	var ok bool
	err := rtuiWithSession(func(s *rtuiSession) error {
		s.drainPendingUpdatesLocked()
		var changed bool
		var oldID int
		var err error
		ok, changed, oldID, err = s.applyFocusLocked(handle)
		if err != nil {
			return err
		}
		if changed {
			s.enqueueEventLocked(rtuiFocusEvent(oldID, s.focusID))
		}
		return nil
	})
	return ok, err
}

func rtuiSessionFocused() (int, error) {
	var id int
	err := rtuiWithSession(func(s *rtuiSession) error {
		s.drainPendingUpdatesLocked()
		s.ensureFocusLocked()
		id = s.focusID
		return nil
	})
	return id, err
}

func (t *rtuiTheme) widgetInteractiveStyle(r *rtuiRenderer, w *rtuiWidget) rtuiStyle {
	focused := r != nil && r.focusID == w.id
	hovered := r != nil && r.hoverID == w.id
	pressed := r != nil && r.pressedID == w.id
	role := w.styleRole
	if !w.enabled {
		role = "disabled"
	} else if w.kind == "button" {
		if pressed {
			role = "pressed"
		} else if focused {
			role = "button_focus"
		} else if hovered {
			role = "hover"
		} else if role == "" {
			role = "button"
		}
	} else if focused {
		role = "focused"
	}
	return t.widgetStyle(w, role)
}

func (r *rtuiRenderer) drawButtonWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	style := theme.widgetInteractiveStyle(r, w)
	text := w.text
	line := text
	if rtuiLineDisplayWidth(text)+2 <= content.w {
		line = "[" + text + "]"
	}
	lineWidth := rtuiLineDisplayWidth(line)
	x := content.x
	if lineWidth < content.w {
		x += (content.w - lineWidth) / 2
	}
	y := content.y
	if content.h > 1 {
		y += (content.h - 1) / 2
	}
	r.putStyledTextClip(y, x, line, style, content.x, content.y, content.w, content.h)
}

func (r *rtuiRenderer) drawCheckboxWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 {
		return
	}
	style := theme.widgetInteractiveStyle(r, w)
	glyph := theme.glyphs["checkbox_unchecked"]
	if w.checked {
		glyph = theme.glyphs["checkbox_checked"]
	}
	if glyph == "" {
		if w.checked {
			glyph = "[x]"
		} else {
			glyph = "[ ]"
		}
	}
	line := glyph
	if w.text != "" {
		line += " " + w.text
	}
	x := content.x
	if w.align == "center" {
		if lw := rtuiLineDisplayWidth(line); lw < content.w {
			x += (content.w - lw) / 2
		}
	} else if w.align == "right" {
		if lw := rtuiLineDisplayWidth(line); lw < content.w {
			x += content.w - lw
		}
	}
	y := content.y
	if content.h > 1 {
		y += (content.h - 1) / 2
	}
	r.putStyledTextClip(y, x, line, style, content.x, content.y, content.w, content.h)
}

func rtuiListOffset(w *rtuiWidget, height int) int {
	if height <= 0 || len(w.items) <= height {
		return 0
	}
	offset := 0
	selected := w.selected
	if selected < 0 {
		selected = 0
	}
	if selected >= len(w.items) {
		selected = len(w.items) - 1
	}
	if selected >= height {
		offset = selected - height + 1
	}
	maxOffset := len(w.items) - height
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}
	return offset
}

func (r *rtuiRenderer) drawListChoiceWidget(w *rtuiWidget, theme *rtuiTheme, clip rtuiRect) {
	content := rtuiIntersectRect(w.contentRect(theme), clip)
	if content.w <= 0 || content.h <= 0 || len(w.items) == 0 {
		return
	}
	offset := rtuiListOffset(w, content.h)
	selectionGlyph := theme.glyphs["selection"]
	if selectionGlyph == "" {
		selectionGlyph = ">"
	}
	radioOn := theme.glyphs["radio_on"]
	if radioOn == "" {
		radioOn = "(o)"
	}
	radioOff := theme.glyphs["radio_off"]
	if radioOff == "" {
		radioOff = "( )"
	}
	for row := 0; row < content.h && offset+row < len(w.items); row++ {
		idx := offset + row
		itemText := fmt.Sprint(w.items[idx])
		prefix := ""
		selected := idx == w.selected
		if w.kind == "radio_group" {
			if selected {
				prefix = radioOn
			} else {
				prefix = radioOff
			}
		} else {
			if selected {
				prefix = selectionGlyph
			} else {
				prefix = " "
			}
		}
		line := prefix + " " + itemText
		role := w.styleRole
		if !w.enabled {
			role = "disabled"
		} else if selected {
			role = r.selectionStyleRole(w)
		}
		style := theme.widgetStyle(w, role)
		r.putStyledTextClip(content.y+row, content.x, line, style, content.x, content.y, content.w, content.h)
	}
}

func (s *rtuiSession) atPointLocked(w *rtuiWidget, x, y int) *rtuiWidget {
	if w == nil || w.hidden {
		return nil
	}
	if x < w.rect.x || x >= w.rect.x+w.rect.w || y < w.rect.y || y >= w.rect.y+w.rect.h {
		return nil
	}
	content := w.contentRect(s.theme)
	if x >= content.x && x < content.x+content.w && y >= content.y && y < content.y+content.h {
		if w.kind == "panel_area" {
			floats := rtuiPanelFloatingChildren(w)
			for i := len(floats) - 1; i >= 0; i-- {
				if hit := s.atPointLocked(floats[i], x, y); hit != nil {
					return hit
				}
			}
			for i := len(w.children) - 1; i >= 0; i-- {
				if w.children[i].floating {
					continue
				}
				if hit := s.atPointLocked(w.children[i], x, y); hit != nil {
					return hit
				}
			}
			return w
		}
		for i := len(w.children) - 1; i >= 0; i-- {
			if hit := s.atPointLocked(w.children[i], x, y); hit != nil {
				return hit
			}
		}
	}
	return w
}

func (s *rtuiSession) widgetAtLocked(x, y int) *rtuiWidget {
	if s.root == nil {
		return nil
	}
	return s.atPointLocked(s.root, x, y)
}

func (s *rtuiSession) itemAtLocked(w *rtuiWidget, x, y int) int {
	if w == nil || w.kind != "radio_group" && w.kind != "select_list" || len(w.items) == 0 {
		return -1
	}
	content := w.contentRect(s.theme)
	if x < content.x || x >= content.x+content.w || y < content.y || y >= content.y+content.h {
		return -1
	}
	offset := rtuiListOffset(w, content.h)
	idx := offset + (y - content.y)
	if idx < 0 || idx >= len(w.items) {
		return -1
	}
	return idx
}

func rtuiSelectionMove(w *rtuiWidget, key string, page int) (int, bool) {
	n := len(w.items)
	if n == 0 {
		return w.selected, false
	}
	idx := w.selected
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	switch key {
	case "up", "left":
		idx--
		if idx < 0 {
			idx = n - 1
		}
	case "down", "right":
		idx++
		if idx >= n {
			idx = 0
		}
	case "home":
		idx = 0
	case "end":
		idx = n - 1
	case "page_up":
		if page < 1 {
			page = 1
		}
		idx -= page
		if idx < 0 {
			idx = 0
		}
	case "page_down":
		if page < 1 {
			page = 1
		}
		idx += page
		if idx >= n {
			idx = n - 1
		}
	default:
		return w.selected, false
	}
	return idx, true
}

func (s *rtuiSession) handleKeyEventLocked(ev map[string]any) map[string]any {
	if alt, _ := ev["alt"].(bool); alt {
		if ch, _ := ev["ch"].(string); ch != "" {
			runes := []rune(ch)
			if len(runes) > 0 {
				if mb, topIndex := s.menubarMnemonicTargetLocked(runes[0]); mb != nil {
					return s.activateMenubarMnemonicLocked(mb, topIndex)
				}
			}
		}
	}
	if key, _ := ev["key"].(string); key == "f10" {
		if active := s.activeMenubarLocked(); active != nil {
			if closed := s.closeMenubarLocked(active, "f10", true); closed != nil {
				return closed
			}
			return ev
		}
		if mb, idx := s.menubarFocusTargetLocked(); mb != nil {
			if opened := s.activateMenubarMnemonicLocked(mb, idx); opened != nil {
				return opened
			}
		}
		return ev
	}
	if active := s.activeMenubarLocked(); active != nil {
		return s.handleMenubarKeyLocked(active, ev)
	}
	key, _ := ev["key"].(string)
	if key == "escape" && s.tableResizeWidgetID != 0 {
		w, ok := s.widgets[s.tableResizeWidgetID]
		col := s.tableResizeColumn
		widths := append([]int(nil), s.tableResizeBase...)
		if ok && w != nil {
			w.columnWidths = append([]int(nil), widths...)
			w.cachedColumnWidths = nil
			if col >= 0 && col < len(widths) {
				s.clearTableResizeLocked()
				s.renderDirty = true
				return map[string]any{
					"type": "column_resize_end", "widget": w.id, "column": col,
					"width": widths[col], "widths": rtuiIntSliceAny(widths), "cancelled": true,
				}
			}
		}
		s.clearTableResizeLocked()
		s.renderDirty = true
		return ev
	}
	if len(s.keyBindings) > 0 {
		spec := key
		if key == "char" {
			if ch, _ := ev["ch"].(string); ch != "" {
				spec = "char:" + ch
			}
		}
		if action, ok := s.keyBindings[spec]; ok {
			return map[string]any{"type": "action", "binding": spec, "action": action}
		}
	}
	if key == "tab" || key == "shift_tab" {
		dir := 1
		if key == "shift_tab" {
			dir = -1
		}
		oldID, newID, changed := s.focusNextLocked(dir)
		if changed {
			return rtuiFocusEvent(oldID, newID)
		}
		return ev
	}
	s.ensureFocusLocked()
	w := s.widgets[s.focusID]
	if w == nil || !s.widgetFocusableLocked(w) {
		return ev
	}
	if w.kind == "menubar" {
		return s.handleMenubarKeyLocked(w, ev)
	}
	ch, _ := ev["ch"].(string)
	space := key == "space" || (key == "char" && ch == " ")
	if result, handled := s.handleAdvancedKeyLocked(w, ev, key, ch, space); handled {
		return result
	}
	switch w.kind {
	case "button":
		if key == "enter" || space {
			s.renderDirty = true
			return rtuiActivateEvent(w)
		}
	case "checkbox":
		if key == "enter" || space {
			w.checked = !w.checked
			s.renderDirty = true
			return rtuiChangeEvent(w)
		}
	case "radio_group", "select_list":
		content := w.contentRect(s.theme)
		page := content.h
		if page < 1 {
			page = 1
		}
		if idx, moved := rtuiSelectionMove(w, key, page); moved {
			if idx != w.selected {
				w.selected = idx
				s.renderDirty = true
				return rtuiSelectEvent(w)
			}
			return ev
		}
		if key == "enter" || space {
			s.renderDirty = true
			return rtuiActivateEvent(w)
		}
	}
	return ev
}

func rtuiFloatSliceAny(values []float64) []any {
	out := make([]any, len(values))
	for i, v := range values {
		out[i] = v
	}
	return out
}

func rtuiIntSliceAny(values []int) []any {
	out := make([]any, len(values))
	for i, v := range values {
		out[i] = v
	}
	return out
}

func rtuiIntSlicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func rtuiPointInRect(x, y int, r rtuiRect) bool {
	return x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h
}

func rtuiContainerRatiosFromSizes(w *rtuiWidget, visible []*rtuiWidget, sizes []int) []float64 {
	total := 0
	for _, sz := range sizes {
		if sz > 0 {
			total += sz
		}
	}
	if total <= 0 {
		return make([]float64, len(w.children))
	}
	ratios := make([]float64, len(w.children))
	for ci := range w.children {
		ratios[ci] = 1
	}
	for vi, child := range visible {
		for ci, c := range w.children {
			if c == child {
				if vi < len(sizes) && sizes[vi] > 0 {
					ratios[ci] = float64(sizes[vi]) / float64(total)
				} else {
					ratios[ci] = 0.0001
				}
				break
			}
		}
	}
	return ratios
}

func rtuiContainerStoreFlexSizes(visible []*rtuiWidget, sizes []int) {
	for i, child := range visible {
		if i >= len(sizes) {
			break
		}
		if sizes[i] < 1 {
			child.flex = 0.0001
		} else {
			child.flex = float64(sizes[i])
		}
	}
}

func rtuiFindEdgeResizeTarget(w *rtuiWidget, x, y int) (*rtuiWidget, int, bool) {
	if w == nil || w.hidden {
		return nil, 0, false
	}
	for _, child := range w.children {
		if child.hidden || !rtuiPointInRect(x, y, child.rect) {
			continue
		}
		if c, idx, ok := rtuiFindEdgeResizeTarget(child, x, y); ok {
			return c, idx, true
		}
	}
	if !w.resizable || w.kind == "splitter" || (w.layout != "horizontal" && w.layout != "vertical") {
		return nil, 0, false
	}
	visible := rtuiSplitVisibleChildren(w)
	for i := 0; i < len(visible)-1; i++ {
		left := visible[i]
		right := visible[i+1]
		if w.layout == "horizontal" {
			if x != left.rect.x+left.rect.w-1 && x != right.rect.x {
				continue
			}
			yStart := left.rect.y
			if right.rect.y > yStart {
				yStart = right.rect.y
			}
			yEnd := left.rect.y + left.rect.h
			if right.rect.y+right.rect.h < yEnd {
				yEnd = right.rect.y + right.rect.h
			}
			if y >= yStart && y < yEnd {
				return w, i, true
			}
		} else {
			if y != left.rect.y+left.rect.h-1 && y != right.rect.y {
				continue
			}
			xStart := left.rect.x
			if right.rect.x > xStart {
				xStart = right.rect.x
			}
			xEnd := left.rect.x + left.rect.w
			if right.rect.x+right.rect.w < xEnd {
				xEnd = right.rect.x + right.rect.w
			}
			if x >= xStart && x < xEnd {
				return w, i, true
			}
		}
	}
	return nil, 0, false
}

func rtuiFindPanelAreaResizeTarget(w *rtuiWidget, x, y int) (*rtuiWidget, string, int, int, bool) {
	if w == nil || w.hidden || !rtuiPointInRect(x, y, w.rect) {
		return nil, "", 0, 0, false
	}
	for _, child := range w.children {
		if child.hidden || !rtuiPointInRect(x, y, child.rect) {
			continue
		}
		if area, axis, row, boundary, ok := rtuiFindPanelAreaResizeTarget(child, x, y); ok {
			return area, axis, row, boundary, true
		}
	}
	if w.kind != "panel_area" || !w.resizable {
		return nil, "", 0, 0, false
	}
	floats := rtuiPanelFloatingChildren(w)
	for i := len(floats) - 1; i >= 0; i-- {
		if rtuiPointInRect(x, y, floats[i].rect) {
			return nil, "", 0, 0, false
		}
	}
	rows := rtuiPanelRows(w)
	spanned := rtuiPanelLayoutHasSpan(w)
	for ri, row := range rows {
		for ci := 0; ci < len(row.children)-1; ci++ {
			left := row.children[ci]
			right := row.children[ci+1]
			if x != left.rect.x+left.rect.w-1 && x != right.rect.x {
				continue
			}
			yStart := left.rect.y
			if right.rect.y > yStart {
				yStart = right.rect.y
			}
			yEnd := left.rect.y + left.rect.h
			if right.rect.y+right.rect.h < yEnd {
				yEnd = right.rect.y + right.rect.h
			}
			if y >= yStart && y < yEnd {
				return w, "h", ri, ci, true
			}
		}
	}
	if spanned {
		// Also detect horizontal boundaries formed by a spanning panel and a
		// neighbor that starts in a lower row (e.g. a side column beside a
		// row-spanning panel).
		gap := w.spacing
		if gap < 0 {
			gap = 0
		}
		for ri, row := range rows {
			for ci, left := range row.children {
				for rj, rrow := range rows {
					if rj < ri || rj >= ri+rtuiPanelRowSpan(left) {
						continue
					}
					for _, right := range rrow.children {
						if right == left {
							continue
						}
						if right.rect.x != left.rect.x+left.rect.w+gap {
							continue
						}
						if x != left.rect.x+left.rect.w-1 && x != right.rect.x {
							continue
						}
						yStart := left.rect.y
						if right.rect.y > yStart {
							yStart = right.rect.y
						}
						yEnd := left.rect.y + left.rect.h
						if right.rect.y+right.rect.h < yEnd {
							yEnd = right.rect.y + right.rect.h
						}
						if y >= yStart && y < yEnd {
							return w, "h", ri, ci, true
						}
					}
				}
			}
		}
	}
	for ri := 0; ri < len(rows)-1; ri++ {
		a := rows[ri]
		b := rows[ri+1]
		if len(a.children) == 0 || len(b.children) == 0 {
			continue
		}
		if spanned {
			bottom := 0
			for _, ch := range a.children {
				cb := ch.rect.y + ch.rect.h
				if bottom == 0 || cb < bottom {
					bottom = cb
				}
			}
			top := 0
			xStart := 0
			xEnd := 0
			for _, ch := range b.children {
				if top == 0 || ch.rect.y < top {
					top = ch.rect.y
				}
				if xStart == 0 || ch.rect.x < xStart {
					xStart = ch.rect.x
				}
				if ch.rect.x+ch.rect.w > xEnd {
					xEnd = ch.rect.x + ch.rect.w
				}
			}
			if y != bottom-1 && !(top > bottom && y >= bottom && y <= top) {
				continue
			}
			if x >= xStart && x < xEnd {
				return w, "v", ri, ri, true
			}
			continue
		}
		aFirst, aLast := a.children[0], a.children[len(a.children)-1]
		bFirst, bLast := b.children[0], b.children[len(b.children)-1]
		bottom := aFirst.rect.y + aFirst.rect.h
		top := bFirst.rect.y
		if y != bottom-1 && !(top > bottom && y >= bottom && y <= top) {
			continue
		}
		xStart := aFirst.rect.x
		if bFirst.rect.x > xStart {
			xStart = bFirst.rect.x
		}
		xEnd := aLast.rect.x + aLast.rect.w
		if bLast.rect.x+bLast.rect.w < xEnd {
			xEnd = bLast.rect.x + bLast.rect.w
		}
		if x >= xStart && x < xEnd {
			return w, "v", ri, ri, true
		}
	}
	return nil, "", 0, 0, false
}

func rtuiPanelAreaSizes(rows []rtuiTileRow, axis string) []int {
	if axis == "v" {
		sizes := make([]int, len(rows))
		for i, row := range rows {
			best := 0
			for _, ch := range row.children {
				if rtuiPanelRowSpan(ch) == 1 && ch.rect.h > 0 {
					best = ch.rect.h
					break
				}
			}
			if best <= 0 {
				for _, ch := range row.children {
					if ch.rect.h > 0 && (best <= 0 || ch.rect.h < best) {
						best = ch.rect.h
					}
				}
			}
			if best <= 0 {
				best = rtuiPanelRowHeight(row, 1)
			}
			sizes[i] = best
		}
		return sizes
	}
	return nil
}

func rtuiPanelNormalized(values []int) []float64 {
	out := make([]float64, len(values))
	total := 0
	for _, v := range values {
		if v > 0 {
			total += v
		}
	}
	if total <= 0 {
		return out
	}
	for i, v := range values {
		if v > 0 {
			out[i] = float64(v) / float64(total)
		} else {
			out[i] = 0.0001
		}
	}
	return out
}

func rtuiPanelApplyResizeDelta(base []int, divider, delta int, mins, maxs []int, linked bool) []int {
	n := len(base)
	sizes := append([]int(nil), base...)
	if divider < 0 || divider >= n-1 || len(sizes) != n {
		return sizes
	}
	left := sizes[divider]
	right := sizes[divider+1]
	leftNew := left + delta
	rightNew := right - delta
	if leftNew < mins[divider] {
		leftNew = mins[divider]
	}
	if maxs[divider] > 0 && leftNew > maxs[divider] {
		leftNew = maxs[divider]
	}
	if rightNew < mins[divider+1] {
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

func rtuiMoveModifierMatches(ev map[string]any, modifier string) bool {
	switch strings.ToLower(strings.TrimSpace(modifier)) {
	case "none":
		return true
	case "ctrl":
		v, _ := ev["ctrl"].(bool)
		return v
	case "shift":
		v, _ := ev["shift"].(bool)
		return v
	default:
		v, _ := ev["alt"].(bool)
		return v
	}
}

const (
	rtuiDropEdgeNone = iota
	rtuiDropEdgeLeft
	rtuiDropEdgeRight
	rtuiDropEdgeTop
	rtuiDropEdgeBottom
)

func rtuiDropEdgeFor(w *rtuiWidget, after bool) int {
	if w != nil && w.layout == "vertical" {
		if after {
			return rtuiDropEdgeBottom
		}
		return rtuiDropEdgeTop
	}
	if after {
		return rtuiDropEdgeRight
	}
	return rtuiDropEdgeLeft
}

func rtuiFloatingEdgeAt(r rtuiRect, x, y int) string {
	if x < r.x || x >= r.x+r.w || y < r.y || y >= r.y+r.h {
		return ""
	}
	edge := ""
	if x == r.x {
		edge += "l"
	} else if x == r.x+r.w-1 {
		edge += "r"
	}
	if y == r.y+r.h-1 {
		edge += "b"
	}
	return edge
}

func rtuiFindFloatingResizeTarget(w *rtuiWidget, x, y int) (*rtuiWidget, *rtuiWidget, string, bool) {
	if w == nil || w.hidden || !rtuiPointInRect(x, y, w.rect) {
		return nil, nil, "", false
	}
	if w.kind == "panel_area" {
		floats := rtuiPanelFloatingChildren(w)
		for i := len(floats) - 1; i >= 0; i-- {
			child := floats[i]
			if child.hidden || !rtuiPointInRect(x, y, child.rect) {
				continue
			}
			if edge := rtuiFloatingEdgeAt(child.rect, x, y); edge != "" {
				return w, child, edge, true
			}
			return nil, nil, "", false
		}
	}
	children := w.children
	for i := len(children) - 1; i >= 0; i-- {
		child := children[i]
		if child.hidden || !rtuiPointInRect(x, y, child.rect) {
			continue
		}
		if area, panel, edge, ok := rtuiFindFloatingResizeTarget(child, x, y); ok {
			return area, panel, edge, true
		}
	}
	return nil, nil, "", false
}

func rtuiFloatingAncestor(w *rtuiWidget) *rtuiWidget {
	for p := w; p != nil; p = p.parent {
		if p.floating && p.parent != nil && p.parent.kind == "panel_area" {
			return p
		}
	}
	return nil
}

func (s *rtuiSession) raiseFloatingPanelLocked(panel *rtuiWidget) bool {
	if panel == nil || !panel.floating || panel.parent == nil || panel.parent.kind != "panel_area" {
		return false
	}
	maxZ := 0
	for _, child := range panel.parent.children {
		if child.floating && !child.hidden && child != panel && child.floatZ > maxZ {
			maxZ = child.floatZ
		}
	}
	if panel.floatZ <= maxZ {
		panel.floatZ = maxZ + 1
		s.renderDirty = true
		return true
	}
	return false
}

func rtuiFindPanelMoveTarget(w *rtuiWidget, x, y int, ev map[string]any) (*rtuiWidget, int, *rtuiWidget, bool) {
	if w == nil || w.hidden {
		return nil, 0, nil, false
	}
	if w.kind == "panel_area" {
		var direct *rtuiWidget
		floats := rtuiPanelFloatingChildren(w)
		for i := len(floats) - 1; i >= 0; i-- {
			if rtuiPointInRect(x, y, floats[i].rect) {
				direct = floats[i]
				break
			}
		}
		if direct == nil {
			for i := len(w.children) - 1; i >= 0; i-- {
				child := w.children[i]
				if child.hidden || child.floating || !rtuiPointInRect(x, y, child.rect) {
					continue
				}
				direct = child
				break
			}
		}
		if direct == nil {
			return nil, 0, nil, false
		}
		if c, idx, target, ok := rtuiFindPanelMoveTarget(direct, x, y, ev); ok {
			return c, idx, target, true
		}
		if w.reorderable && direct.movable {
			modifierOK := rtuiMoveModifierMatches(ev, w.moveModifier)
			titleHit := direct.kind == "panel" && direct.title != "" && y == direct.rect.y
			if modifierOK || titleHit {
				for idx, child := range w.children {
					if child == direct {
						return w, idx, direct, true
					}
				}
			}
		}
		return nil, 0, nil, false
	}
	for _, child := range w.children {
		if child.hidden || !rtuiPointInRect(x, y, child.rect) {
			continue
		}
		if c, idx, target, ok := rtuiFindPanelMoveTarget(child, x, y, ev); ok {
			return c, idx, target, true
		}
	}
	if !w.reorderable || (w.layout != "horizontal" && w.layout != "vertical" && w.kind != "panel_area") {
		return nil, 0, nil, false
	}
	modifierOK := rtuiMoveModifierMatches(ev, w.moveModifier)
	for idx, child := range w.children {
		if child.hidden || !child.movable || !rtuiPointInRect(x, y, child.rect) {
			continue
		}
		titleHit := child.kind == "panel" && child.title != "" && y == child.rect.y
		if modifierOK || titleHit {
			return w, idx, child, true
		}
	}
	return nil, 0, nil, false
}

func rtuiMoveEdgeStrip(extent int) int {
	strip := extent / 4
	if strip < 2 {
		strip = 2
	}
	if strip > 16 {
		strip = 16
	}
	if extent > 0 && strip > extent/2 {
		strip = extent / 2
	}
	if strip < 1 {
		strip = 1
	}
	return strip
}

func rtuiPointInRectMargin(x, y int, r rtuiRect, margin int) bool {
	return x >= r.x-margin && x < r.x+r.w+margin && y >= r.y && y < r.y+r.h
}

func rtuiMoveDropPosition(w *rtuiWidget, moved *rtuiWidget, x, y int) (int, int, int) {
	if w == nil {
		return 0, 0, 0
	}
	visible := rtuiSplitVisibleChildren(w)
	if len(visible) == 0 {
		return 0, 0, 0
	}
	movedIdx := -1
	for i, child := range visible {
		if child == moved {
			movedIdx = i
			break
		}
	}
	var hover *rtuiWidget
	hoverIdx := -1
	for i, child := range visible {
		if child == moved || child.hidden {
			continue
		}
		if rtuiPointInRect(x, y, child.rect) {
			hover = child
			hoverIdx = i
			break
		}
	}
	if hover == nil {
		for i, child := range visible {
			if child == moved || child.hidden {
				continue
			}
			if w.layout == "vertical" {
				if y >= child.rect.y && y < child.rect.y+child.rect.h {
					hover = child
					hoverIdx = i
					break
				}
			} else if x >= child.rect.x && x < child.rect.x+child.rect.w {
				hover = child
				hoverIdx = i
				break
			}
		}
	}
	if hover != nil {
		idx := hoverIdx
		strip := rtuiMoveEdgeStrip(hover.rect.w)
		after := x >= hover.rect.x+hover.rect.w-strip
		if after {
			idx++
		}
		if movedIdx >= 0 && movedIdx < idx {
			idx--
		}
		return idx, hover.id, rtuiDropEdgeFor(w, after)
	}
	if movedIdx >= 0 && rtuiPointInRect(x, y, moved.rect) {
		return movedIdx, 0, rtuiDropEdgeNone
	}
	remaining := make([]*rtuiWidget, 0, len(visible))
	for _, child := range visible {
		if child != moved {
			remaining = append(remaining, child)
		}
	}
	target := 0
	for _, child := range remaining {
		if w.layout == "vertical" {
			center := child.rect.y + child.rect.h/2
			if y > center {
				target++
			}
		} else {
			center := child.rect.x + child.rect.w/2
			if x > center {
				target++
			}
		}
	}
	targetID := 0
	edge := rtuiDropEdgeNone
	if len(remaining) > 0 {
		if target >= len(remaining) {
			targetID = remaining[len(remaining)-1].id
			edge = rtuiDropEdgeFor(w, true)
		} else {
			targetID = remaining[target].id
			edge = rtuiDropEdgeFor(w, false)
		}
	}
	return target, targetID, edge
}

func rtuiMoveMinimumWidth(child *rtuiWidget) int {
	if child == nil {
		return 1
	}
	if child.minWidth > 0 {
		return child.minWidth
	}
	switch child.kind {
	case "panel", "container", "scroll_view", "splitter", "modal", "grid", "dock":
		return 12
	}
	return 4
}

func rtuiMoveInsertFits(w *rtuiWidget, moved *rtuiWidget, insertIdx int, theme *rtuiTheme) bool {
	if w == nil || moved == nil || theme == nil || w.layout != "horizontal" {
		return true
	}
	visible := rtuiSplitVisibleChildren(w)
	total := 0
	inserted := false
	count := 0
	for _, child := range visible {
		if child == moved {
			continue
		}
		if !inserted && count == insertIdx {
			total += rtuiMoveMinimumWidth(moved)
			count++
			inserted = true
		}
		total += rtuiMoveMinimumWidth(child)
		count++
	}
	if !inserted {
		total += rtuiMoveMinimumWidth(moved)
		count++
	}
	if count > 1 {
		spacing := w.spacing
		if spacing < 0 {
			spacing = 0
		}
		total += spacing * (count - 1)
	}
	content := w.contentRect(theme)
	return total <= content.w
}

func rtuiMoveInsertIdxForTarget(target, moved *rtuiWidget, fullIdx int) int {
	if target == nil || moved == nil || moved.parent != target {
		return fullIdx
	}
	visible := rtuiSplitVisibleChildren(target)
	movedIdx := -1
	for i, child := range visible {
		if child == moved {
			movedIdx = i
			break
		}
	}
	if movedIdx >= 0 && movedIdx < fullIdx {
		return fullIdx - 1
	}
	return fullIdx
}

func rtuiMoveWrapDestination(row, moved *rtuiWidget, theme *rtuiTheme) (*rtuiWidget, int, int, int, bool) {
	if row == nil || moved == nil || theme == nil {
		return nil, 0, 0, 0, false
	}
	parent := row.parent
	if parent == nil || !parent.reorderable || parent.layout != "vertical" {
		return nil, 0, 0, 0, false
	}
	visible := rtuiSplitVisibleChildren(parent)
	rowPos := -1
	for i, child := range visible {
		if child == row {
			rowPos = i
			break
		}
	}
	if rowPos < 0 {
		return nil, 0, 0, 0, false
	}
	for j := rowPos + 1; j < len(visible); j++ {
		sib := visible[j]
		if sib == moved || sib.hidden {
			continue
		}
		if sib.reorderable && sib.layout == "horizontal" {
			if rtuiMoveInsertFits(sib, moved, 0, theme) {
				targetID := 0
				for _, child := range rtuiSplitVisibleChildren(sib) {
					if child != moved {
						targetID = child.id
						break
					}
				}
				if targetID == 0 {
					targetID = sib.id
				}
				return sib, 0, targetID, rtuiDropEdgeFor(sib, false), true
			}
			continue
		}
		idx := rtuiMoveInsertIdxForTarget(parent, moved, j)
		return parent, idx, sib.id, rtuiDropEdgeFor(parent, false), true
	}
	idx := rtuiMoveInsertIdxForTarget(parent, moved, len(visible))
	return parent, idx, row.id, rtuiDropEdgeFor(parent, true), true
}

func rtuiFindMoveDestination(w *rtuiWidget, moved *rtuiWidget, x, y int, theme *rtuiTheme, margin int) (*rtuiWidget, int, int, int, bool) {
	if w == nil || w.hidden || !rtuiPointInRectMargin(x, y, w.rect, margin) {
		return nil, 0, 0, 0, false
	}
	for _, child := range w.children {
		if child.hidden || child == moved || child.floating || !rtuiPointInRectMargin(x, y, child.rect, margin) {
			continue
		}
		if c, idx, targetID, edge, ok := rtuiFindMoveDestination(child, moved, x, y, theme, margin); ok {
			return c, idx, targetID, edge, true
		}
	}
	if w.kind == "panel_area" {
		if w.reorderable {
			if idx, targetID, edge, ok := rtuiPanelDropPlan(w, moved, x, y, theme, margin); ok {
				return w, idx, targetID, edge, true
			}
		}
		return nil, 0, 0, 0, false
	}
	if w.reorderable && (w.layout == "horizontal" || w.layout == "vertical") {
		idx, targetID, edge := rtuiMoveDropPosition(w, moved, x, y)
		if w.layout == "horizontal" && theme != nil && !rtuiMoveInsertFits(w, moved, idx, theme) {
			if fallback, fallbackIdx, fallbackTarget, fallbackEdge, ok := rtuiMoveWrapDestination(w, moved, theme); ok {
				return fallback, fallbackIdx, fallbackTarget, fallbackEdge, true
			}
		}
		return w, idx, targetID, edge, true
	}
	return nil, 0, 0, 0, false
}

func rtuiPanelChildFlatIndex(rows []rtuiTileRow, target *rtuiWidget, after bool, moved *rtuiWidget) int {
	idx := 0
	for _, row := range rows {
		for _, child := range row.children {
			if child == moved {
				continue
			}
			if child == target {
				if after {
					return idx + 1
				}
				return idx
			}
			idx++
		}
	}
	return idx
}

func rtuiPanelRowFits(row rtuiTileRow, moved *rtuiWidget, contentW, spacing int) bool {
	if moved == nil {
		return false
	}
	count := 0
	total := 0
	for _, child := range row.children {
		if child == moved {
			continue
		}
		total += rtuiMoveMinimumWidth(child)
		count++
	}
	total += rtuiMoveMinimumWidth(moved)
	count++
	if count > 1 {
		if spacing < 0 {
			spacing = 0
		}
		total += spacing * (count - 1)
	}
	return total <= contentW
}

func rtuiPanelDropPlan(w *rtuiWidget, moved *rtuiWidget, x, y int, theme *rtuiTheme, margin int) (int, int, int, bool) {
	if w == nil || moved == nil || theme == nil {
		return 0, 0, 0, false
	}
	rows := rtuiPanelRows(w)
	if len(rows) == 0 {
		return 0, w.id, rtuiDropEdgeBottom, true
	}
	content := w.contentRect(theme)
	spacing := w.spacing
	if spacing < 0 {
		spacing = 0
	}
	if rtuiPointInRect(x, y, moved.rect) {
		idx := 0
		for _, child := range rtuiSplitVisibleChildren(w) {
			if child == moved {
				return idx, 0, 0, true
			}
			idx++
		}
		return 0, 0, 0, true
	}
	targetRow := -1
	target := (*rtuiWidget)(nil)
	for ri := range rows {
		for _, child := range rows[ri].children {
			if child == moved {
				continue
			}
			if rtuiPointInRect(x, y, child.rect) || (margin > 0 && rtuiPointInRectMargin(x, y, child.rect, margin)) {
				targetRow = ri
				target = child
				break
			}
		}
		if target != nil {
			break
		}
	}
	if target != nil {
		strip := rtuiMoveEdgeStrip(target.rect.w)
		after := x >= target.rect.x+target.rect.w-strip
		if rtuiPanelRowFits(rows[targetRow], moved, content.w, spacing) {
			edge := rtuiDropEdgeLeft
			if after {
				edge = rtuiDropEdgeRight
			}
			return rtuiPanelChildFlatIndex(rows, target, after, moved), target.id, edge, true
		}
		for j := targetRow + 1; j < len(rows); j++ {
			if !rtuiPanelRowFits(rows[j], moved, content.w, spacing) {
				continue
			}
			first := (*rtuiWidget)(nil)
			for _, child := range rows[j].children {
				if child != moved {
					first = child
					break
				}
			}
			if first == nil {
				continue
			}
			return rtuiPanelChildFlatIndex(rows, first, false, moved), first.id, rtuiDropEdgeLeft, true
		}
		last := target
		for _, child := range rows[targetRow].children {
			if child != moved {
				last = child
			}
		}
		return rtuiPanelChildFlatIndex(rows, last, true, moved), last.id, rtuiDropEdgeBottom, true
	}
	// Empty area inside a row band: append to that row if it fits, otherwise
	// create a new row after it.
	for _, row := range rows {
		if len(row.children) == 0 {
			continue
		}
		ry := row.children[0].rect.y
		rh := row.children[0].rect.h
		if y < ry || y >= ry+rh {
			continue
		}
		last := (*rtuiWidget)(nil)
		for _, child := range row.children {
			if child != moved {
				last = child
			}
		}
		if last == nil {
			continue
		}
		if rtuiPanelRowFits(row, moved, content.w, spacing) && x >= last.rect.x {
			return rtuiPanelChildFlatIndex(rows, last, true, moved), last.id, rtuiDropEdgeRight, true
		}
		return rtuiPanelChildFlatIndex(rows, last, true, moved), last.id, rtuiDropEdgeBottom, true
	}
	// Pointer is above, between, or below rows: insert as a new row at the
	// nearest row boundary.
	insertRow := len(rows)
	for ri, row := range rows {
		if len(row.children) == 0 {
			continue
		}
		first := row.children[0]
		center := first.rect.y + first.rect.h/2
		if y < center {
			insertRow = ri
			break
		}
	}
	if insertRow <= 0 {
		firstRow := 0
		for firstRow < len(rows) && len(rows[firstRow].children) == 0 {
			firstRow++
		}
		if firstRow >= len(rows) {
			return 0, w.id, rtuiDropEdgeTop, true
		}
		first := rows[firstRow].children[0]
		if first == moved && len(rows[firstRow].children) > 1 {
			first = rows[firstRow].children[1]
		}
		if first == moved {
			return 0, w.id, rtuiDropEdgeTop, true
		}
		return rtuiPanelChildFlatIndex(rows, first, false, moved), first.id, rtuiDropEdgeTop, true
	}
	if insertRow >= len(rows) {
		lastRow := len(rows) - 1
		for lastRow >= 0 && len(rows[lastRow].children) == 0 {
			lastRow--
		}
		if lastRow < 0 {
			return 0, w.id, rtuiDropEdgeBottom, true
		}
		last := rows[lastRow].children[len(rows[lastRow].children)-1]
		if last == moved && len(rows[lastRow].children) > 1 {
			last = rows[lastRow].children[len(rows[lastRow].children)-2]
		}
		if last == moved {
			return 0, w.id, rtuiDropEdgeBottom, true
		}
		return rtuiPanelChildFlatIndex(rows, last, true, moved), last.id, rtuiDropEdgeBottom, true
	}
	first := rows[insertRow].children[0]
	if first == moved && len(rows[insertRow].children) > 1 {
		first = rows[insertRow].children[1]
	}
	if first == moved {
		return 0, w.id, rtuiDropEdgeTop, true
	}
	return rtuiPanelChildFlatIndex(rows, first, false, moved), first.id, rtuiDropEdgeTop, true
}

func rtuiPanelMoveChild(area, moved *rtuiWidget, targetID int, edge, fallbackIdx int) bool {
	if area == nil || moved == nil || area.kind != "panel_area" {
		return false
	}
	wasFloating := moved.floating
	if wasFloating {
		moved.floating = false
	}
	oldOrder := make([]int, 0, len(area.children))
	oldBreaks := make([]bool, 0, len(area.children))
	for _, child := range area.children {
		if child.hidden || child.floating {
			continue
		}
		oldOrder = append(oldOrder, child.id)
		oldBreaks = append(oldBreaks, child.tileBreak)
	}
	rows := rtuiPanelRows(area)
	srcHeight := moved.tileRowHeight
	srcWeight := moved.tileRowWeight
	if srcWeight <= 0 {
		srcWeight = 1
	}
	removed := false
	srcRow := -1
	sourceRowRemains := false
	for ri := range rows {
		for ci, child := range rows[ri].children {
			if child != moved {
				continue
			}
			srcRow = ri
			if srcHeight == 0 {
				srcHeight = rows[ri].height
			}
			rows[ri].children = append(rows[ri].children[:ci], rows[ri].children[ci+1:]...)
			if len(rows[ri].children) == 0 {
				rows = append(rows[:ri], rows[ri+1:]...)
			} else {
				sourceRowRemains = true
			}
			removed = true
			break
		}
		if removed {
			break
		}
	}
	if !removed && moved.parent != area {
		removed = true
	}
	targetRow, targetCol := -1, -1
	if targetID != 0 {
		for ri := range rows {
			for ci, child := range rows[ri].children {
				if child.id == targetID && child != moved {
					targetRow, targetCol = ri, ci
					break
				}
			}
			if targetRow >= 0 {
				break
			}
		}
	}
	if moved.tileRowSpan > 1 && wasFloating {
		moved.tileRowSpan = 1
	}
	if moved.tileRowSpan > 1 && (!sourceRowRemains || srcRow < 0 || targetRow != srcRow) {
		moved.tileRowSpan = 1
	}
	newRow := func(children []*rtuiWidget, height int, weight float64) rtuiTileRow {
		if weight <= 0 {
			weight = 1
		}
		return rtuiTileRow{children: children, height: height, weight: weight}
	}
	if targetRow < 0 {
		// No surviving target: insert at the flat fallback position as a new row.
		row := newRow([]*rtuiWidget{moved}, srcHeight, srcWeight)
		flat := 0
		placed := false
		for ri := range rows {
			next := flat + len(rows[ri].children)
			if !placed && fallbackIdx <= next {
				rows = append(rows[:ri], append([]rtuiTileRow{row}, rows[ri:]...)...)
				placed = true
				break
			}
			flat = next
		}
		if !placed {
			rows = append(rows, row)
		}
	} else {
		rowHeight := rows[targetRow].height
		rowWeight := rows[targetRow].weight
		switch edge {
		case rtuiDropEdgeLeft:
			rows[targetRow].children = append(rows[targetRow].children, nil)
			copy(rows[targetRow].children[targetCol+1:], rows[targetRow].children[targetCol:])
			rows[targetRow].children[targetCol] = moved
			moved.tileRowHeight = rowHeight
			moved.tileRowWeight = rowWeight
		case rtuiDropEdgeRight:
			rows[targetRow].children = append(rows[targetRow].children, nil)
			copy(rows[targetRow].children[targetCol+2:], rows[targetRow].children[targetCol+1:])
			rows[targetRow].children[targetCol+1] = moved
			moved.tileRowHeight = rowHeight
			moved.tileRowWeight = rowWeight
		case rtuiDropEdgeTop:
			row := newRow([]*rtuiWidget{moved}, srcHeight, srcWeight)
			rows = append(rows[:targetRow], append([]rtuiTileRow{row}, rows[targetRow:]...)...)
		default:
			row := newRow([]*rtuiWidget{moved}, srcHeight, srcWeight)
			idx := targetRow + 1
			rows = append(rows[:idx], append([]rtuiTileRow{row}, rows[idx:]...)...)
		}
	}
	moved.parent = area
	rtuiPanelApplyRows(area, rows)
	newOrder := make([]int, 0, len(area.children))
	newBreaks := make([]bool, 0, len(area.children))
	for _, child := range area.children {
		if child.hidden || child.floating {
			continue
		}
		newOrder = append(newOrder, child.id)
		newBreaks = append(newBreaks, child.tileBreak)
	}
	if wasFloating {
		return true
	}
	if len(oldOrder) != len(newOrder) {
		return true
	}
	for i := range oldOrder {
		if oldOrder[i] != newOrder[i] || oldBreaks[i] != newBreaks[i] {
			return true
		}
	}
	return moved.tileRowHeight != srcHeight || moved.tileRowWeight != srcWeight
}

func rtuiMoveChildToContainer(moved *rtuiWidget, target *rtuiWidget, targetVisible int) bool {
	if moved == nil || target == nil || moved.parent == nil {
		return false
	}
	source := moved.parent
	if source == target {
		return rtuiReorderVisibleChild(target, moved, targetVisible)
	}
	insertAt := len(target.children)
	visIdx := 0
	for i, child := range target.children {
		if child.hidden {
			continue
		}
		if visIdx == targetVisible {
			insertAt = i
			break
		}
		visIdx++
	}
	removed := false
	for i, child := range source.children {
		if child == moved {
			source.children = append(source.children[:i], source.children[i+1:]...)
			removed = true
			break
		}
	}
	if !removed {
		return false
	}
	moved.parent = target
	if insertAt > len(target.children) {
		insertAt = len(target.children)
	}
	target.children = append(target.children, nil)
	copy(target.children[insertAt+1:], target.children[insertAt:])
	target.children[insertAt] = moved
	return true
}

func rtuiReorderVisibleChild(w *rtuiWidget, moved *rtuiWidget, targetVisible int) bool {
	if w == nil || moved == nil {
		return false
	}
	from := -1
	for i, child := range w.children {
		if child == moved {
			from = i
			break
		}
	}
	if from < 0 {
		return false
	}
	remaining := make([]*rtuiWidget, 0, len(w.children)-1)
	remaining = append(remaining, w.children[:from]...)
	remaining = append(remaining, w.children[from+1:]...)
	insertAt := len(remaining)
	visIdx := 0
	for i, child := range remaining {
		if child.hidden {
			continue
		}
		if visIdx == targetVisible {
			insertAt = i
			break
		}
		visIdx++
	}
	out := make([]*rtuiWidget, 0, len(w.children))
	out = append(out, remaining[:insertAt]...)
	out = append(out, moved)
	out = append(out, remaining[insertAt:]...)
	// Verify visible order changed before mutating.
	same := len(out) == len(w.children)
	if same {
		for i := range out {
			if out[i] != w.children[i] {
				same = false
				break
			}
		}
	}
	if same {
		return false
	}
	w.children = out
	return true
}

func (s *rtuiSession) handleMouseEventLocked(ev map[string]any) map[string]any {
	action, _ := ev["action"].(string)
	row, _ := rtuiIntFromAny(ev["row"])
	col, _ := rtuiIntFromAny(ev["col"])
	button, _ := rtuiIntFromAny(ev["button"])
	if row <= 0 || col <= 0 {
		return ev
	}
	x, y := col-1, row-1
	if active := s.activeMenubarLocked(); active != nil {
		if result, handled := s.handleMenubarMouseLocked(active, ev, action, button, x, y); handled {
			return result
		}
	}
	if s.tableResizeWidgetID != 0 && (action == "move" || action == "release") {
		w, ok := s.widgets[s.tableResizeWidgetID]
		col := s.tableResizeColumn
		if ok && w != nil && w.kind == "table" && w.resizableColumns {
			if action == "move" {
				widths := rtuiTableResizeWidths(w, s.theme, col, x-s.tableResizeStartX, s.tableResizeBase)
				if widths != nil && !rtuiIntSlicesEqual(w.columnWidths, widths) {
					w.columnWidths = widths
					w.cachedColumnWidths = nil
					s.renderDirty = true
					return map[string]any{
						"type": "column_resize", "widget": w.id, "column": col,
						"width": widths[col], "widths": rtuiIntSliceAny(widths),
					}
				}
				return ev
			}
			widths := append([]int(nil), w.columnWidths...)
			width := 0
			if col >= 0 && col < len(widths) {
				width = widths[col]
			}
			s.clearTableResizeLocked()
			s.renderDirty = true
			return map[string]any{
				"type": "column_resize_end", "widget": w.id, "column": col,
				"width": width, "widths": rtuiIntSliceAny(widths),
			}
		}
		s.clearTableResizeLocked()
		s.renderDirty = true
	}
	if s.moveWidgetID != 0 && s.moveChildID != 0 && (action == "move" || action == "release") {
		source, sourceOK := s.widgets[s.moveWidgetID]
		movedChild, childOK := s.widgets[s.moveChildID]
		if sourceOK && childOK && source != nil && movedChild != nil && source.reorderable {
			if movedChild.floating {
				if action == "move" {
					if rtuiMoveModifierMatches(ev, source.dockModifier) {
						dest, to, targetID, edge, ok := rtuiFindMoveDestination(s.root, movedChild, x, y, s.theme, 0)
						if !ok {
							dest, to, targetID, edge, ok = rtuiFindMoveDestination(s.root, movedChild, x, y, s.theme, 2)
						}
						if ok && dest != nil && dest.kind == "panel_area" && dest == source && targetID != 0 {
							containerChanged := dest.id != s.moveTargetWidgetID || to != s.moveTargetIdx
							targetChanged := targetID != s.moveTargetChildID || edge != s.moveDropEdge
							s.moveTargetWidgetID = dest.id
							s.moveTargetIdx = to
							s.moveTargetChildID = targetID
							s.moveDropEdge = edge
							if containerChanged || targetChanged {
								s.renderDirty = true
								return map[string]any{
									"type": "move", "widget": dest.id, "from_widget": source.id,
									"child": movedChild.id, "index": to, "to": to, "from": s.moveChildIndex,
									"drop_edge": edge, "floating": true, "docking": true,
								}
							}
							return ev
						}
					}
					if s.moveTargetChildID != 0 || s.moveDropEdge != 0 {
						s.moveTargetChildID = 0
						s.moveDropEdge = 0
						s.renderDirty = true
					}
					dx := x - s.moveStartX
					dy := y - s.moveStartY
					if dx != 0 || dy != 0 {
						content := source.contentRect(s.theme)
						nx := s.moveStartRect.x + dx - content.x + 1
						ny := s.moveStartRect.y + dy - content.y + 1
						fx, fy, fw, fh := rtuiClampFloatRect(source, movedChild, s.theme, nx, ny, s.moveStartRect.w, s.moveStartRect.h)
						if movedChild.floatX != fx || movedChild.floatY != fy || movedChild.floatWidth != fw || movedChild.floatHeight != fh {
							movedChild.floatX = fx
							movedChild.floatY = fy
							movedChild.floatWidth = fw
							movedChild.floatHeight = fh
							s.renderDirty = true
							return map[string]any{
								"type": "move", "widget": source.id, "from_widget": source.id,
								"child": movedChild.id, "index": s.moveChildIndex, "to": s.moveChildIndex,
								"from": s.moveChildIndex, "floating": true,
								"x": fx, "y": fy, "width": fw, "height": fh, "z": movedChild.floatZ,
							}
						}
					}
					return ev
				}
				from := s.moveChildIndex
				to := s.moveTargetIdx
				docked := false
				if s.moveTargetWidgetID == source.id && s.moveTargetChildID != 0 && source.kind == "panel_area" {
					docked = rtuiPanelMoveChild(source, movedChild, s.moveTargetChildID, s.moveDropEdge, to)
				}
				moved := docked
				if !docked {
					moved = movedChild.rect.x != s.moveStartRect.x || movedChild.rect.y != s.moveStartRect.y ||
						movedChild.rect.w != s.moveStartRect.w || movedChild.rect.h != s.moveStartRect.h
				}
				sourceID := source.id
				childID := movedChild.id
				x := movedChild.floatX
				y := movedChild.floatY
				w := movedChild.floatWidth
				h := movedChild.floatHeight
				s.clearMoveStateLocked()
				s.renderDirty = true
				evMap := map[string]any{
					"type": "move_end", "widget": sourceID, "from_widget": sourceID,
					"child": childID, "from": from, "to": to, "moved": moved, "index": to,
					"floating": !docked, "docked": docked,
					"x": x, "y": y, "width": w, "height": h,
				}
				return evMap
			}
			if action == "move" {
				dest, to, targetID, edge, ok := rtuiFindMoveDestination(s.root, movedChild, x, y, s.theme, 0)
				if !ok {
					dest, to, targetID, edge, ok = rtuiFindMoveDestination(s.root, movedChild, x, y, s.theme, 2)
				}
				if !ok {
					if source.kind == "panel_area" && !rtuiPointInRect(x, y, source.rect) {
						if s.moveTargetWidgetID != 0 || s.moveTargetChildID != 0 || s.moveDropEdge != 0 {
							s.moveTargetWidgetID = 0
							s.moveTargetChildID = 0
							s.moveDropEdge = 0
							s.renderDirty = true
						}
						s.moveFloatPending = true
						return map[string]any{
							"type": "move", "widget": source.id, "from_widget": source.id,
							"child": movedChild.id, "index": s.moveChildIndex, "to": s.moveChildIndex,
							"from": s.moveChildIndex, "floating": false, "undock": true,
						}
					}
					if s.moveTargetWidgetID != 0 || s.moveTargetChildID != 0 || s.moveDropEdge != 0 {
						s.moveTargetWidgetID = 0
						s.moveTargetChildID = 0
						s.moveDropEdge = 0
						s.renderDirty = true
						return map[string]any{"type": "move", "widget": source.id, "from_widget": source.id, "child": movedChild.id, "index": s.moveTargetIdx, "to": s.moveTargetIdx, "from": s.moveChildIndex}
					}
					return ev
				}
				s.moveFloatPending = false
				containerChanged := dest.id != s.moveTargetWidgetID || to != s.moveTargetIdx
				targetChanged := targetID != s.moveTargetChildID || edge != s.moveDropEdge
				s.moveTargetWidgetID = dest.id
				s.moveTargetIdx = to
				s.moveTargetChildID = targetID
				s.moveDropEdge = edge
				if containerChanged || targetChanged {
					s.renderDirty = true
					return map[string]any{"type": "move", "widget": dest.id, "from_widget": source.id, "child": movedChild.id, "index": to, "to": to, "from": s.moveChildIndex, "drop_edge": edge}
				}
				return ev
			}
			if s.moveFloatPending && source.kind == "panel_area" && !movedChild.floating {
				content := source.contentRect(s.theme)
				grabDX := s.moveStartX - s.moveStartRect.x
				grabDY := s.moveStartY - s.moveStartRect.y
				fx := x - grabDX - content.x + 1
				fy := y - grabDY - content.y + 1
				fx, fy, fw, fh := rtuiClampFloatRect(source, movedChild, s.theme, fx, fy, s.moveStartRect.w, s.moveStartRect.h)
				movedChild.floating = true
				movedChild.floatX = fx
				movedChild.floatY = fy
				movedChild.floatWidth = fw
				movedChild.floatHeight = fh
				movedChild.floatZ = rtuiPanelNextFloatZ(source)
				from := s.moveChildIndex
				childID := movedChild.id
				s.clearMoveStateLocked()
				s.renderDirty = true
				return map[string]any{
					"type": "move_end", "widget": source.id, "from_widget": source.id,
					"child": childID, "from": from, "to": from, "moved": true, "index": from,
					"floating": true, "docked": false,
					"x": fx, "y": fy, "width": fw, "height": fh, "z": movedChild.floatZ,
				}
			}
			from := s.moveChildIndex
			to := s.moveTargetIdx
			target := source
			if s.moveTargetWidgetID != 0 {
				if t, ok := s.widgets[s.moveTargetWidgetID]; ok && t != nil {
					target = t
				} else {
					to = -1
				}
			}
			moved := false
			if to >= 0 && s.moveTargetWidgetID != 0 && target != nil && target.reorderable {
				if target.kind == "panel_area" {
					if s.moveTargetChildID != 0 {
						moved = rtuiPanelMoveChild(target, movedChild, s.moveTargetChildID, s.moveDropEdge, to)
					}
				} else {
					moved = rtuiMoveChildToContainer(movedChild, target, to)
				}
			} else if to < 0 {
				to = from
			}
			sourceID := source.id
			targetID := target.id
			childID := movedChild.id
			s.clearMoveStateLocked()
			s.renderDirty = true
			return map[string]any{"type": "move_end", "widget": targetID, "from_widget": sourceID, "child": childID, "from": from, "to": to, "moved": moved, "index": to}
		}
		s.clearMoveStateLocked()
		s.renderDirty = true
	}
	if s.resizeWidgetID != 0 && s.resizeTileAxis != "" && (action == "move" || action == "release") {
		area, ok := s.widgets[s.resizeWidgetID]
		if ok && area != nil && area.kind == "panel_area" && area.resizable {
			if s.resizeTileAxis == "float" && s.resizeFloatPanelID != 0 && len(s.resizeBase) == 4 {
				panel, pok := s.widgets[s.resizeFloatPanelID]
				if pok && panel != nil && panel.floating {
					if action == "move" {
						baseX, baseY, baseW, baseH := s.resizeBase[0], s.resizeBase[1], s.resizeBase[2], s.resizeBase[3]
						dx := x - s.resizeStartX
						dy := y - s.resizeStartY
						nx, ny, nw, nh := baseX, baseY, baseW, baseH
						content := area.contentRect(s.theme)
						minW := panel.minWidth
						if minW < 4 {
							minW = 4
						}
						minH := panel.minHeight
						if minH < 3 {
							minH = 3
						}
						if strings.Contains(s.resizeFloatEdge, "l") {
							rightEdge := baseX + baseW - 1
							nx = baseX + dx
							nw = baseW - dx
							if nw < minW {
								nw = minW
								nx = rightEdge - nw + 1
							}
							if nx < 1 {
								nx = 1
								nw = rightEdge
							}
						}
						if strings.Contains(s.resizeFloatEdge, "r") {
							maxW := content.w - (baseX - 1)
							if maxW < minW {
								maxW = minW
							}
							nw = baseW + dx
							if nw < minW {
								nw = minW
							}
							if nw > maxW {
								nw = maxW
							}
							nx = baseX
						}
						if strings.Contains(s.resizeFloatEdge, "b") {
							maxH := content.h - (baseY - 1)
							if maxH < minH {
								maxH = minH
							}
							nh = baseH + dy
							if nh < minH {
								nh = minH
							}
							if nh > maxH {
								nh = maxH
							}
							ny = baseY
						}
						if nw > content.w {
							nw = content.w
							nx = 1
						}
						if nh > content.h {
							nh = content.h
							ny = 1
						}
						if nx < 1 {
							nx = 1
						}
						if ny < 1 {
							ny = 1
						}
						if nx+nw-1 > content.w {
							nx = content.w - nw + 1
							if nx < 1 {
								nx = 1
							}
						}
						if ny+nh-1 > content.h {
							ny = content.h - nh + 1
							if ny < 1 {
								ny = 1
							}
						}
						panel.floatX = nx
						panel.floatY = ny
						panel.floatWidth = nw
						panel.floatHeight = nh
						s.renderDirty = true
						return map[string]any{
							"type": "resize", "widget": panel.id, "floating": true,
							"edge": s.resizeFloatEdge, "x": nx, "y": ny, "width": nw, "height": nh,
						}
					}
					edge := s.resizeFloatEdge
					panelID := panel.id
					fx, fy, fw, fh := panel.floatX, panel.floatY, panel.floatWidth, panel.floatHeight
					s.resizeWidgetID = 0
					s.resizeBase = nil
					s.resizeTileAxis = ""
					s.resizeTileRow = 0
					s.resizeFloatPanelID = 0
					s.resizeFloatEdge = ""
					s.renderDirty = true
					return map[string]any{
						"type": "resize_end", "widget": panelID, "floating": true,
						"edge": edge, "x": fx, "y": fy, "width": fw, "height": fh,
					}
				}
				s.resizeWidgetID = 0
				s.resizeBase = nil
				s.resizeTileAxis = ""
				s.resizeTileRow = 0
				s.resizeFloatPanelID = 0
				s.resizeFloatEdge = ""
				s.renderDirty = true
				return ev
			}
			rows := rtuiPanelRows(area)
			if s.resizeTileAxis == "h" && s.resizeTileRow >= 0 && s.resizeTileRow < len(rows) {
				row := rows[s.resizeTileRow]
				if len(row.children) > 1 && s.resizeDivider >= 0 && s.resizeDivider < len(row.children)-1 && len(s.resizeBase) == len(row.children) {
					if action == "move" {
						delta := x - s.resizeStartX
						mins := make([]int, len(row.children))
						maxs := make([]int, len(row.children))
						for i, ch := range row.children {
							mins[i] = ch.minWidth
							if mins[i] < 3 {
								mins[i] = 3
							}
							maxs[i] = ch.maxWidth
						}
						newSizes := rtuiPanelApplyResizeDelta(s.resizeBase, s.resizeDivider, delta, mins, maxs, area.linked)
						rtuiContainerStoreFlexSizes(row.children, newSizes)
						s.renderDirty = true
						return map[string]any{
							"type": "resize", "widget": area.id, "index": s.resizeDivider,
							"axis": "horizontal", "row": s.resizeTileRow,
							"ratios": rtuiFloatSliceAny(rtuiPanelNormalized(newSizes)),
							"sizes":  rtuiIntSliceAny(newSizes),
						}
					}
					current := make([]int, len(row.children))
					for i, ch := range row.children {
						current[i] = ch.rect.w
					}
					s.resizeWidgetID = 0
					s.resizeBase = nil
					s.resizeTileAxis = ""
					s.resizeTileRow = 0
					s.renderDirty = true
					return map[string]any{
						"type": "resize_end", "widget": area.id, "index": s.resizeDivider,
						"axis": "horizontal", "ratios": rtuiFloatSliceAny(rtuiPanelNormalized(current)),
						"sizes": rtuiIntSliceAny(current),
					}
				}
			} else if s.resizeTileAxis == "v" && s.resizeDivider >= 0 && s.resizeDivider < len(rows)-1 && len(s.resizeBase) == len(rows) {
				if action == "move" {
					delta := y - s.resizeStartY
					mins := make([]int, len(rows))
					maxs := make([]int, len(rows))
					for i, row := range rows {
						mins[i] = rtuiPanelRowMinHeight(row)
					}
					newSizes := rtuiPanelApplyResizeDelta(s.resizeBase, s.resizeDivider, delta, mins, maxs, false)
					if area.scrollable {
						for i := range rows {
							rows[i].height = newSizes[i]
						}
					} else {
						for i := range rows {
							rows[i].weight = float64(newSizes[i])
						}
					}
					rtuiPanelApplyRows(area, rows)
					s.renderDirty = true
					return map[string]any{
						"type": "resize", "widget": area.id, "index": s.resizeDivider,
						"axis": "vertical", "ratios": rtuiFloatSliceAny(rtuiPanelNormalized(newSizes)),
						"sizes": rtuiIntSliceAny(newSizes),
					}
				}
				current := rtuiPanelAreaSizes(rows, "v")
				s.resizeWidgetID = 0
				s.resizeBase = nil
				s.resizeTileAxis = ""
				s.resizeTileRow = 0
				s.renderDirty = true
				return map[string]any{
					"type": "resize_end", "widget": area.id, "index": s.resizeDivider,
					"axis": "vertical", "ratios": rtuiFloatSliceAny(rtuiPanelNormalized(current)),
					"sizes": rtuiIntSliceAny(current),
				}
			}
		}
		s.resizeWidgetID = 0
		s.resizeBase = nil
		s.resizeTileAxis = ""
		s.resizeTileRow = 0
		s.renderDirty = true
	}
	if s.resizeWidgetID != 0 && (action == "move" || action == "release") {
		if w, ok := s.widgets[s.resizeWidgetID]; ok && w.resizable && (w.kind == "splitter" || w.layout == "horizontal" || w.layout == "vertical") {
			visible := rtuiSplitVisibleChildren(w)
			isSplitter := w.kind == "splitter"
			vertical := w.orientation == "vertical"
			if !isSplitter {
				vertical = w.layout == "vertical"
			}
			if action == "move" {
				delta := x - s.resizeStartX
				if vertical {
					delta = y - s.resizeStartY
				}
				newSizes := rtuiSplitApplyDelta(w, s.resizeBase, s.resizeDivider, delta, w.linked)
				var ratios []float64
				if isSplitter {
					rtuiSplitStoreSizes(w, visible, newSizes)
					ratios = w.splitRatios
				} else {
					rtuiContainerStoreFlexSizes(visible, newSizes)
					ratios = rtuiContainerRatiosFromSizes(w, visible, newSizes)
				}
				s.renderDirty = true
				return map[string]any{
					"type": "resize", "widget": w.id, "index": s.resizeDivider,
					"ratios": rtuiFloatSliceAny(ratios),
					"sizes":  rtuiIntSliceAny(newSizes),
				}
			}
			var ratios []float64
			var sizes []int
			if isSplitter {
				ratios = w.splitRatios
				sizes = rtuiSplitCurrentSizes(w, visible)
			} else {
				sizes = rtuiSplitCurrentSizes(w, visible)
				ratios = rtuiContainerRatiosFromSizes(w, visible, sizes)
			}
			s.resizeWidgetID = 0
			s.resizeBase = nil
			s.renderDirty = true
			return map[string]any{
				"type": "resize_end", "widget": w.id, "index": s.resizeDivider,
				"ratios": rtuiFloatSliceAny(ratios), "sizes": rtuiIntSliceAny(sizes),
			}
		}
		s.resizeWidgetID = 0
		s.resizeBase = nil
		s.resizeTileAxis = ""
		s.resizeTileRow = 0
	}
	if action == "move" && s.dragWidgetID != 0 {
		if w, ok := s.widgets[s.dragWidgetID]; ok && w.enabled && !w.hidden {
			pos := s.inputPositionAtPointLocked(w, x, y)
			if rtuiInputMoveCursor(w, pos, true) {
				s.renderDirty = true
				return rtuiInputCursorEvent(w)
			}
			return ev
		}
	}
	if action == "release" {
		if s.dragWidgetID != 0 {
			s.dragWidgetID = 0
			return ev
		}
		if s.pressedID != 0 {
			s.pressedID = 0
			s.renderDirty = true
		}
		if hit := s.widgetAtLocked(x, y); hit != nil && hit != s.root && hit.enabled && !hit.hidden {
			if s.hoverID != hit.id {
				s.hoverID = hit.id
				s.renderDirty = true
			}
		} else if s.hoverID != 0 {
			s.hoverID = 0
			s.renderDirty = true
		}
		return ev
	}
	if action == "move" {
		if s.dragWidgetID == 0 {
			newHover := 0
			if hit := s.widgetAtLocked(x, y); hit != nil && hit != s.root && hit.enabled && !hit.hidden {
				newHover = hit.id
			}
			if newHover != s.hoverID {
				s.hoverID = newHover
				s.renderDirty = true
			}
		}
		return ev
	}
	if action == "press" && button == 1 {
		if pressed := s.widgetAtLocked(x, y); pressed != nil {
			if fp := rtuiFloatingAncestor(pressed); fp != nil {
				s.raiseFloatingPanelLocked(fp)
			}
		}
		if area, panel, edge, ok := rtuiFindFloatingResizeTarget(s.root, x, y); ok && area != nil && panel != nil {
			panelID := panel.id
			s.resizeWidgetID = area.id
			s.resizeBase = []int{panel.floatX, panel.floatY, panel.floatWidth, panel.floatHeight}
			s.resizeStartX = x
			s.resizeStartY = y
			s.resizeTileAxis = "float"
			s.resizeTileRow = 0
			s.resizeFloatPanelID = panelID
			s.resizeFloatEdge = edge
			s.renderDirty = true
			return map[string]any{
				"type": "resize_start", "widget": panelID, "floating": true, "edge": edge,
				"x": panel.floatX, "y": panel.floatY, "width": panel.floatWidth, "height": panel.floatHeight,
			}
		}
		if area, axis, rowIdx, boundary, ok := rtuiFindPanelAreaResizeTarget(s.root, x, y); ok && area != nil {
			rows := rtuiPanelRows(area)
			var sizes []int
			if axis == "h" && rowIdx >= 0 && rowIdx < len(rows) {
				row := rows[rowIdx]
				sizes = make([]int, len(row.children))
				for i, ch := range row.children {
					sizes[i] = ch.rect.w
				}
			} else if axis == "v" {
				sizes = rtuiPanelAreaSizes(rows, "v")
			}
			if len(sizes) > 0 {
				s.resizeWidgetID = area.id
				s.resizeDivider = boundary
				s.resizeStartX = x
				s.resizeStartY = y
				s.resizeBase = sizes
				s.resizeTileAxis = axis
				s.resizeTileRow = rowIdx
				s.resizeFloatPanelID = 0
				s.resizeFloatEdge = ""
				s.renderDirty = true
				axisName := "vertical"
				if axis == "h" {
					axisName = "horizontal"
				}
				return map[string]any{
					"type": "resize_start", "widget": area.id, "index": boundary,
					"axis": axisName, "ratios": rtuiFloatSliceAny(rtuiPanelNormalized(sizes)),
					"sizes": rtuiIntSliceAny(sizes),
				}
			}
		}
		if container, childIdx, child, ok := rtuiFindPanelMoveTarget(s.root, x, y, ev); ok && container != nil && child != nil {
			s.moveWidgetID = container.id
			s.moveChildID = child.id
			s.moveChildIndex = childIdx
			s.moveTargetWidgetID = container.id
			s.moveTargetChildID = 0
			s.moveDropEdge = 0
			visIdx := 0
			for i, c := range container.children {
				if c.hidden {
					continue
				}
				if i == childIdx {
					break
				}
				visIdx++
			}
			s.moveTargetIdx = visIdx
			s.moveStartX = x
			s.moveStartY = y
			s.moveStartRect = child.rect
			s.moveFloatPending = false
			if child.floating {
				s.raiseFloatingPanelLocked(child)
			}
			s.renderDirty = true
			return map[string]any{"type": "move_start", "widget": container.id, "from_widget": container.id, "child": child.id, "index": childIdx, "from": childIdx, "to": visIdx, "floating": child.floating}
		}
		if container, idx, ok := rtuiFindEdgeResizeTarget(s.root, x, y); ok && container != nil {
			visible := rtuiSplitVisibleChildren(container)
			sizes := rtuiSplitCurrentSizes(container, visible)
			ratios := rtuiContainerRatiosFromSizes(container, visible, sizes)
			s.resizeWidgetID = container.id
			s.resizeDivider = idx
			s.resizeStartX = x
			s.resizeStartY = y
			s.resizeBase = sizes
			s.renderDirty = true
			return map[string]any{
				"type": "resize_start", "widget": container.id, "index": idx,
				"ratios": rtuiFloatSliceAny(ratios), "sizes": rtuiIntSliceAny(sizes),
			}
		}
		if hit := s.widgetAtLocked(x, y); hit != nil && hit.kind == "table" && hit.enabled && !hit.hidden && hit.resizableColumns {
			if col := rtuiTableResizeColumnAt(hit, s.theme, x, y); col >= 0 {
				base := append([]int(nil), rtuiTableColumnWidths(hit)...)
				if col >= 0 && col < len(base) {
					hit.columnWidths = append([]int(nil), base...)
					hit.cachedColumnWidths = nil
					s.tableResizeWidgetID = hit.id
					s.tableResizeColumn = col
					s.tableResizeStartX = x
					s.tableResizeBase = append([]int(nil), base...)
					s.renderDirty = true
					return map[string]any{
						"type": "column_resize_start", "widget": hit.id, "column": col,
						"width": base[col], "widths": rtuiIntSliceAny(base),
					}
				}
			}
		}
	}
	hit := s.widgetAtLocked(x, y)
	if hit == nil || hit == s.root || !hit.enabled || hit.hidden {
		if s.hoverID != 0 {
			s.hoverID = 0
			s.renderDirty = true
		}
		return ev
	}
	clickCount := 1
	if action == "press" && button == 1 {
		now := time.Now()
		if s.lastClickID == hit.id && now.Sub(s.lastClickTime) <= 450*time.Millisecond {
			clickCount = 2
		} else {
			clickCount = 1
		}
		s.lastClickID = hit.id
		s.lastClickTime = now
		s.pressedID = hit.id
		s.hoverID = hit.id
		s.renderDirty = true
		ev["click_count"] = clickCount
	}
	var focusEv map[string]any
	if hit.focusable {
		ok, changed, oldID, err := s.applyFocusLocked(hit.id)
		if err == nil && ok && changed {
			focusEv = rtuiFocusEvent(oldID, hit.id)
		}
	}
	var actionEv map[string]any
	if advEv, handled := s.handleAdvancedMouseLocked(hit, ev, action, button, x, y); handled {
		actionEv = advEv
	} else {
		switch action {
		case "press":
			if button == 1 {
				switch hit.kind {
				case "button":
					s.renderDirty = true
					actionEv = rtuiActivateEvent(hit)
				case "checkbox":
					hit.checked = !hit.checked
					s.renderDirty = true
					actionEv = rtuiChangeEvent(hit)
				case "radio_group", "select_list":
					if idx := s.itemAtLocked(hit, x, y); idx >= 0 {
						hit.selected = idx
						s.renderDirty = true
						actionEv = rtuiSelectEvent(hit)
					}
				}
			}
		case "wheel_up", "wheel_down":
			if hit.kind == "radio_group" || hit.kind == "select_list" {
				delta := -1
				if action == "wheel_down" {
					delta = 1
				}
				n := len(hit.items)
				if n > 0 {
					idx := hit.selected + delta
					if idx < 0 {
						idx = 0
					}
					if idx >= n {
						idx = n - 1
					}
					if idx != hit.selected {
						hit.selected = idx
						s.renderDirty = true
						actionEv = rtuiSelectEvent(hit)
					}
				}
			}
		}
	}
	if actionEv != nil {
		if cc, ok := ev["click_count"]; ok {
			actionEv["click_count"] = cc
		}
		if focusEv != nil {
			s.enqueueEventLocked(focusEv)
		}
		return actionEv
	}
	if focusEv != nil {
		return focusEv
	}
	return ev
}

func (s *rtuiSession) processInputEventLocked(ev map[string]any) (map[string]any, error) {
	if ev == nil {
		return nil, nil
	}
	switch ev["type"] {
	case "key":
		return s.handleKeyEventLocked(ev), nil
	case "mouse":
		return s.handleMouseEventLocked(ev), nil
	case "paste":
		return s.handleAdvancedPasteLocked(ev), nil
	}
	return ev, nil
}

// parseBufferedInputLocked parses and handles at most one buffered input
// sequence. progressed reports that bytes were consumed or a timeout flush
// occurred, allowing the caller to continue draining buffered input.
func (s *rtuiSession) parseBufferedInputLocked(flush bool) (result map[string]any, progressed bool, err error) {
	if len(s.inputBuf) == 0 {
		s.partialSince = time.Time{}
		return nil, false, nil
	}
	ev, consumed, needMore := rtuiParseOneInput(s.inputBuf, flush)
	if needMore {
		if s.partialSince.IsZero() {
			s.partialSince = time.Now()
		}
		return nil, false, nil
	}
	s.partialSince = time.Time{}
	if consumed > 0 {
		s.inputBuf = append(s.inputBuf[:0], s.inputBuf[consumed:]...)
		if len(s.inputBuf) == 0 {
			s.inputBuf = nil
		}
	}
	if ev == nil {
		return nil, consumed > 0, nil
	}
	result, err = s.processInputEventLocked(ev)
	return result, true, err
}

func (s *rtuiSession) termReadInput(timeoutMs int) ([]byte, bool, error) {
	if input, ok := s.term.(rtuiInputTerminal); ok {
		return input.readInput(timeoutMs)
	}
	return nil, false, nil
}

var errRTUIPollInProgress = errors.New("rtui: another poll is already in progress")

func rtuiSessionPoll(timeoutMs int) (map[string]any, error) {
	s := rtuiActiveSession()
	if s == nil {
		return nil, errRTUINotOpen
	}
	ctx := currentTaskContext()
	cancelCh := ctx.Done()
	select {
	case <-cancelCh:
		return nil, nil
	case <-s.closedCh:
		return nil, nil
	default:
	}
	select {
	case <-s.pollGate:
	default:
		return nil, errRTUIPollInProgress
	}
	defer func() { s.pollGate <- struct{}{} }()

	var deadline time.Time
	if timeoutMs > 0 {
		deadline = time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	}

	for {
		select {
		case <-cancelCh:
			return nil, nil
		case <-s.closedCh:
			return nil, nil
		default:
		}

		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return nil, nil
		}
		if s.suspended {
			s.mu.Unlock()
			return nil, errors.New("rtui session is suspended")
		}
		oldW, oldH := s.renderer.width, s.renderer.height
		if err := s.refreshSizeLocked(); err != nil {
			s.mu.Unlock()
			return nil, err
		}
		if s.renderer.width != oldW || s.renderer.height != oldH {
			s.renderDirty = true
			if err := s.renderIfDirtyLocked(); err != nil {
				s.mu.Unlock()
				return nil, err
			}
			ev := map[string]any{"type": "resize", "width": s.renderer.width, "height": s.renderer.height}
			s.mu.Unlock()
			return ev, nil
		}
		s.drainPendingUpdatesLocked()
		if s.renderDirty {
			if err := s.renderIfDirtyLocked(); err != nil {
				s.mu.Unlock()
				return nil, err
			}
		}
		if ev, ok := s.popQueuedEvent(); ok {
			s.mu.Unlock()
			return ev, nil
		}
		for {
			ev, progressed, err := s.parseBufferedInputLocked(false)
			if err != nil {
				s.mu.Unlock()
				return nil, err
			}
			if ev != nil {
				if s.renderDirty {
					if rerr := s.renderIfDirtyLocked(); rerr != nil {
						s.mu.Unlock()
						return nil, rerr
					}
				}
				s.mu.Unlock()
				return ev, nil
			}
			if !progressed {
				break
			}
		}
		if len(s.inputBuf) > 0 && !s.partialSince.IsZero() && time.Since(s.partialSince) >= rtuiInputEscapeGrace {
			for {
				ev, progressed, err := s.parseBufferedInputLocked(true)
				if err != nil {
					s.mu.Unlock()
					return nil, err
				}
				if ev != nil {
					if s.renderDirty {
						if rerr := s.renderIfDirtyLocked(); rerr != nil {
							s.mu.Unlock()
							return nil, rerr
						}
					}
					s.mu.Unlock()
					return ev, nil
				}
				if !progressed {
					break
				}
			}
		}
		s.mu.Unlock()

		if timeoutMs == 0 {
			select {
			case <-cancelCh:
				return nil, nil
			case <-s.closedCh:
				return nil, nil
			default:
			}
			data, ready, err := s.termReadInput(0)
			if err != nil {
				return nil, err
			}
			if !ready || len(data) == 0 {
				return nil, nil
			}
			s.mu.Lock()
			if s.closed {
				s.mu.Unlock()
				return nil, nil
			}
			s.inputBuf = append(s.inputBuf, data...)
			s.partialSince = time.Time{}
			s.mu.Unlock()
			continue
		}

		if timeoutMs > 0 {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return nil, nil
			}
		}
		waitMs := 10
		if timeoutMs > 0 {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return nil, nil
			}
			if ms := int(remaining / time.Millisecond); ms < waitMs {
				waitMs = ms
			}
			if waitMs < 1 {
				waitMs = 1
			}
		}
		if _, ok := s.term.(rtuiInputTerminal); ok {
			data, ready, err := s.termReadInput(waitMs)
			if err != nil {
				return nil, err
			}
			if ready && len(data) > 0 {
				s.mu.Lock()
				if s.closed {
					s.mu.Unlock()
					return nil, nil
				}
				s.inputBuf = append(s.inputBuf, data...)
				s.partialSince = time.Time{}
				s.mu.Unlock()
			}
		} else {
			notifyCh := s.queueWaitChan()
			timer := time.NewTimer(time.Duration(waitMs) * time.Millisecond)
			select {
			case <-notifyCh:
			case <-s.closedCh:
			case <-cancelCh:
			case <-timer.C:
			}
			timer.Stop()
		}
	}
}

func rtuiInputClampCursor(w *rtuiWidget) {
	runes := []rune(w.text)
	if w.inputCursor < 0 {
		w.inputCursor = 0
	}
	if w.inputCursor > len(runes) {
		w.inputCursor = len(runes)
	}
	if w.inputSelect >= 0 && w.inputSelect > len(runes) {
		w.inputSelect = len(runes)
	}
}

func rtuiInputSelectionRange(w *rtuiWidget) (int, int, bool) {
	runes := []rune(w.text)
	if w.inputSelect < 0 {
		return 0, 0, false
	}
	a, b := w.inputSelect, w.inputCursor
	if a < 0 {
		a = 0
	}
	if a > len(runes) {
		a = len(runes)
	}
	if b < 0 {
		b = 0
	}
	if b > len(runes) {
		b = len(runes)
	}
	if a > b {
		a, b = b, a
	}
	if a == b {
		return a, b, false
	}
	return a, b, true
}

func rtuiInputSetSelection(w *rtuiWidget, selected bool) {
	if selected && w.inputSelect < 0 {
		w.inputSelect = w.inputCursor
	} else if !selected {
		w.inputSelect = -1
	}
}

func rtuiEditSnapshotOf(w *rtuiWidget) rtuiEditSnapshot {
	return rtuiEditSnapshot{text: w.text, cursor: w.inputCursor, selectStart: w.inputSelect}
}

func rtuiInputPushUndo(w *rtuiWidget) {
	if len(w.undoStack) >= 100 {
		copy(w.undoStack, w.undoStack[1:])
		w.undoStack = w.undoStack[:len(w.undoStack)-1]
	}
	w.undoStack = append(w.undoStack, rtuiEditSnapshotOf(w))
	w.redoStack = nil
}

func rtuiInputRestoreSnapshot(w *rtuiWidget, snap rtuiEditSnapshot) {
	w.text = snap.text
	w.inputCursor = snap.cursor
	w.inputSelect = snap.selectStart
}

func rtuiInputUndo(w *rtuiWidget, redo bool) bool {
	if redo {
		if len(w.redoStack) == 0 {
			return false
		}
		current := rtuiEditSnapshotOf(w)
		snap := w.redoStack[len(w.redoStack)-1]
		w.redoStack = w.redoStack[:len(w.redoStack)-1]
		w.undoStack = append(w.undoStack, current)
		rtuiInputRestoreSnapshot(w, snap)
		return true
	}
	if len(w.undoStack) == 0 {
		return false
	}
	current := rtuiEditSnapshotOf(w)
	snap := w.undoStack[len(w.undoStack)-1]
	w.undoStack = w.undoStack[:len(w.undoStack)-1]
	w.redoStack = append(w.redoStack, current)
	rtuiInputRestoreSnapshot(w, snap)
	return true
}

func rtuiInputSelectedText(w *rtuiWidget) string {
	lo, hi, ok := rtuiInputSelectionRange(w)
	if !ok {
		return ""
	}
	runes := []rune(w.text)
	if lo < 0 {
		lo = 0
	}
	if hi > len(runes) {
		hi = len(runes)
	}
	if lo >= hi {
		return ""
	}
	return string(runes[lo:hi])
}

func rtuiInputDeleteRangeRaw(w *rtuiWidget, lo, hi int) bool {
	runes := []rune(w.text)
	if lo < 0 {
		lo = 0
	}
	if hi > len(runes) {
		hi = len(runes)
	}
	if lo >= hi {
		w.inputSelect = -1
		return false
	}
	newRunes := append(runes[:lo], runes[hi:]...)
	w.text = string(newRunes)
	w.inputCursor = lo
	w.inputSelect = -1
	return true
}

func rtuiInputDeleteRange(w *rtuiWidget, lo, hi int) bool {
	runes := []rune(w.text)
	if lo < 0 {
		lo = 0
	}
	if hi > len(runes) {
		hi = len(runes)
	}
	if lo >= hi {
		w.inputSelect = -1
		return false
	}
	rtuiInputPushUndo(w)
	return rtuiInputDeleteRangeRaw(w, lo, hi)
}

func rtuiInputDeleteSelection(w *rtuiWidget) bool {
	lo, hi, ok := rtuiInputSelectionRange(w)
	if !ok {
		return false
	}
	return rtuiInputDeleteRange(w, lo, hi)
}

func rtuiInputInsertText(w *rtuiWidget, text string, multiline bool) bool {
	if multiline {
		text = rtuiSanitizeMultiline(text)
	} else {
		text = rtuiSanitizeSingleLine(text)
	}
	lo, hi, hasSel := rtuiInputSelectionRange(w)
	if text == "" && !hasSel {
		return false
	}
	rtuiInputPushUndo(w)
	changed := false
	if hasSel {
		changed = rtuiInputDeleteRangeRaw(w, lo, hi)
	}
	if text == "" {
		return changed
	}
	runes := []rune(w.text)
	insert := []rune(text)
	if w.maxLength > 0 {
		room := w.maxLength - len(runes)
		if room < 0 {
			room = 0
		}
		if len(insert) > room {
			insert = insert[:room]
		}
	}
	if len(insert) == 0 {
		return changed
	}
	cursor := w.inputCursor
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(runes) {
		cursor = len(runes)
	}
	out := make([]rune, 0, len(runes)+len(insert))
	out = append(out, runes[:cursor]...)
	out = append(out, insert...)
	out = append(out, runes[cursor:]...)
	w.text = string(out)
	w.inputCursor = cursor + len(insert)
	w.inputSelect = -1
	return true
}

func rtuiInputMoveCursor(w *rtuiWidget, pos int, shift bool) bool {
	runes := []rune(w.text)
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	pos = rtuiGraphemeSnap(w.text, pos)
	oldPos := w.inputCursor
	oldSel := w.inputSelect
	if shift {
		if w.inputSelect < 0 {
			w.inputSelect = w.inputCursor
		}
	} else {
		w.inputSelect = -1
	}
	w.inputCursor = pos
	return oldPos != w.inputCursor || oldSel != w.inputSelect
}

func rtuiInputChangeEvent(w *rtuiWidget) map[string]any {
	ev := map[string]any{
		"type": "change", "widget": w.id, "value": w.text, "cursor": w.inputCursor, "text": w.text,
	}
	if w.kind == "text_area" {
		row, col := rtuiTextAreaCursorPos(w.text, w.inputCursor)
		ev["row"] = row
		ev["col"] = col
	}
	return ev
}

func rtuiInputCursorEvent(w *rtuiWidget) map[string]any {
	ev := map[string]any{
		"type": "cursor", "widget": w.id, "cursor": w.inputCursor,
	}
	if w.inputSelect >= 0 {
		ev["selection_start"] = w.inputSelect
	}
	if w.kind == "text_area" {
		row, col := rtuiTextAreaCursorPos(w.text, w.inputCursor)
		ev["row"] = row
		ev["col"] = col
	}
	return ev
}

func rtuiInputSubmitEvent(w *rtuiWidget) map[string]any {
	return map[string]any{"type": "submit", "widget": w.id, "value": w.text, "text": w.text}
}

func (s *rtuiSession) handleInputKeyLocked(w *rtuiWidget, ev map[string]any, key, ch string, space bool) (map[string]any, bool) {
	shift, _ := ev["shift"].(bool)
	switch key {
	case "char":
		if rtuiInputInsertText(w, ch, false) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "enter":
		return rtuiInputSubmitEvent(w), true
	case "backspace":
		if rtuiInputDeleteSelection(w) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		prev := rtuiGraphemePrev(w.text, w.inputCursor)
		if prev < w.inputCursor {
			rtuiInputDeleteRange(w, prev, w.inputCursor)
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "delete":
		if rtuiInputDeleteSelection(w) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		next := rtuiGraphemeNext(w.text, w.inputCursor)
		if next > w.inputCursor {
			rtuiInputDeleteRange(w, w.inputCursor, next)
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "left":
		if rtuiInputMoveCursor(w, rtuiGraphemePrev(w.text, w.inputCursor), shift) {
			s.renderDirty = true
			return rtuiInputCursorEvent(w), true
		}
		return ev, true
	case "right":
		if rtuiInputMoveCursor(w, rtuiGraphemeNext(w.text, w.inputCursor), shift) {
			s.renderDirty = true
			return rtuiInputCursorEvent(w), true
		}
		return ev, true
	case "home":
		if rtuiInputMoveCursor(w, 0, shift) {
			s.renderDirty = true
			return rtuiInputCursorEvent(w), true
		}
		return ev, true
	case "end":
		if rtuiInputMoveCursor(w, len([]rune(w.text)), shift) {
			s.renderDirty = true
			return rtuiInputCursorEvent(w), true
		}
		return ev, true
	case "ctrl_a":
		lenRunes := len([]rune(w.text))
		w.inputSelect = 0
		w.inputCursor = lenRunes
		s.renderDirty = true
		return rtuiInputCursorEvent(w), true
	case "ctrl_z":
		if rtuiInputUndo(w, false) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "ctrl_y":
		if rtuiInputUndo(w, true) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "ctrl_c":
		if txt := rtuiInputSelectedText(w); txt != "" {
			s.setClipboardLocked(txt)
			return rtuiInputCursorEvent(w), true
		}
		return ev, true
	case "ctrl_x":
		if txt := rtuiInputSelectedText(w); txt != "" {
			s.setClipboardLocked(txt)
			rtuiInputDeleteSelection(w)
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "ctrl_v":
		if s.clipboard != "" && rtuiInputInsertText(w, s.clipboard, false) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "ctrl_u":
		if w.inputCursor > 0 {
			rtuiInputDeleteRange(w, 0, w.inputCursor)
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	}
	_ = space
	return ev, false
}

func (s *rtuiSession) handleTextAreaKeyLocked(w *rtuiWidget, ev map[string]any, key, ch string) (map[string]any, bool) {
	shift, _ := ev["shift"].(bool)
	line, col := rtuiTextAreaCursorPos(w.text, w.inputCursor)
	lines := strings.Split(w.text, "\n")
	lineText := ""
	if line >= 0 && line < len(lines) {
		lineText = lines[line]
	}
	displayCol := rtuiTextDisplayCol(lineText, col)
	moveToLine := func(targetLine int) (int, bool) {
		if targetLine < 0 {
			targetLine = 0
		}
		if targetLine >= len(lines) {
			targetLine = len(lines) - 1
		}
		targetLineText := ""
		if targetLine >= 0 && targetLine < len(lines) {
			targetLineText = lines[targetLine]
		}
		targetCol := rtuiTextDisplayColToRune(targetLineText, displayCol)
		target := rtuiTextAreaCursorLineCol(w.text, targetLine, targetCol)
		return target, target != w.inputCursor
	}
	switch key {
	case "char":
		if rtuiInputInsertText(w, ch, false) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "enter":
		if rtuiInputInsertText(w, "\n", true) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "backspace":
		if rtuiInputDeleteSelection(w) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		prev := rtuiGraphemePrev(w.text, w.inputCursor)
		if prev < w.inputCursor {
			rtuiInputDeleteRange(w, prev, w.inputCursor)
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "delete":
		if rtuiInputDeleteSelection(w) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		next := rtuiGraphemeNext(w.text, w.inputCursor)
		if next > w.inputCursor {
			rtuiInputDeleteRange(w, w.inputCursor, next)
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "left":
		if rtuiInputMoveCursor(w, rtuiGraphemePrev(w.text, w.inputCursor), shift) {
			s.renderDirty = true
			return rtuiInputCursorEvent(w), true
		}
		return ev, true
	case "right":
		if rtuiInputMoveCursor(w, rtuiGraphemeNext(w.text, w.inputCursor), shift) {
			s.renderDirty = true
			return rtuiInputCursorEvent(w), true
		}
		return ev, true
	case "up":
		if line > 0 {
			if target, moved := moveToLine(line - 1); moved {
				if rtuiInputMoveCursor(w, target, shift) {
					s.renderDirty = true
					return rtuiInputCursorEvent(w), true
				}
			}
		}
		return ev, true
	case "down":
		if line+1 < len(lines) {
			if target, moved := moveToLine(line + 1); moved {
				if rtuiInputMoveCursor(w, target, shift) {
					s.renderDirty = true
					return rtuiInputCursorEvent(w), true
				}
			}
		}
		return ev, true
	case "home":
		target := rtuiTextAreaCursorLineCol(w.text, line, 0)
		if rtuiInputMoveCursor(w, target, shift) {
			s.renderDirty = true
			return rtuiInputCursorEvent(w), true
		}
		return ev, true
	case "end":
		target := rtuiTextAreaCursorLineCol(w.text, line, len([]rune(lineText)))
		if rtuiInputMoveCursor(w, target, shift) {
			s.renderDirty = true
			return rtuiInputCursorEvent(w), true
		}
		return ev, true
	case "page_up", "page_down":
		content := w.contentRect(s.theme)
		step := content.h - 1
		if step < 1 {
			step = 1
		}
		targetLine := line - step
		if key == "page_down" {
			targetLine = line + step
		}
		if target, moved := moveToLine(targetLine); moved {
			if rtuiInputMoveCursor(w, target, shift) {
				s.renderDirty = true
				return rtuiInputCursorEvent(w), true
			}
		}
		return ev, true
	case "ctrl_a":
		w.inputSelect = 0
		w.inputCursor = len([]rune(w.text))
		s.renderDirty = true
		return rtuiInputCursorEvent(w), true
	case "ctrl_z":
		if rtuiInputUndo(w, false) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "ctrl_y":
		if rtuiInputUndo(w, true) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "ctrl_c":
		if txt := rtuiInputSelectedText(w); txt != "" {
			s.setClipboardLocked(txt)
			return rtuiInputCursorEvent(w), true
		}
		return ev, true
	case "ctrl_x":
		if txt := rtuiInputSelectedText(w); txt != "" {
			s.setClipboardLocked(txt)
			rtuiInputDeleteSelection(w)
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "ctrl_v":
		if s.clipboard != "" && rtuiInputInsertText(w, s.clipboard, true) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w), true
		}
		return ev, true
	case "ctrl_s":
		s.renderDirty = true
		return map[string]any{"type": "submit", "widget": w.id, "value": w.text, "text": w.text}, true
	case "escape":
		return map[string]any{"type": "cancel", "widget": w.id, "value": w.text, "text": w.text}, true
	}
	return ev, false
}

func rtuiTableSelectedRowIndices(w *rtuiWidget) []int {
	if w == nil || len(w.selectedRows) == 0 {
		return nil
	}
	out := make([]int, 0, len(w.selectedRows))
	for idx, on := range w.selectedRows {
		if on {
			out = append(out, idx)
		}
	}
	sort.Ints(out)
	return out
}

func rtuiTableSelectEvent(w *rtuiWidget) map[string]any {
	var values []any
	var row any
	depth := 0
	expanded := true
	treeRow := false
	if w.tree {
		rows := rtuiTableVisibleRows(w)
		if w.selected >= 0 && w.selected < len(rows) {
			tr := rows[w.selected]
			values = tr.cells
			row = tr.row
			depth = tr.depth
			expanded = tr.expanded
			treeRow = true
		}
	} else if w.selected >= 0 && w.selected < len(w.rows) {
		row = w.rows[w.selected]
		values = rtuiRowValues(row)
	}
	cp := make([]any, len(values))
	copy(cp, values)
	ev := map[string]any{
		"type": "select", "widget": w.id, "index": w.selected, "selected": w.selected, "row": w.selected, "values": cp, "value": cp,
	}
	if treeRow {
		ev["depth"] = depth
		ev["expanded"] = expanded
	}
	if w.multiSelect {
		ev["selected_rows"] = rtuiTableSelectedRowIndices(w)
	}
	if id, ok := rtuiTableRowID(row); ok {
		ev["id"] = id
	}
	return ev
}

func rtuiTableToggleEvent(w *rtuiWidget, index int, tr rtuiTableTreeRow, expanded bool) map[string]any {
	cp := make([]any, len(tr.cells))
	copy(cp, tr.cells)
	ev := map[string]any{
		"type": "toggle", "widget": w.id, "index": index, "selected": index,
		"expanded": expanded, "depth": tr.depth, "values": cp, "value": cp,
	}
	if id, ok := rtuiTableRowID(tr.row); ok {
		ev["id"] = id
	}
	return ev
}

func (s *rtuiSession) handleTableKeyLocked(w *rtuiWidget, ev map[string]any, key string) (map[string]any, bool) {
	rows := rtuiTableVisibleRows(w)
	n := len(rows)
	if n == 0 {
		return ev, false
	}
	idx := w.selected
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	old := idx
	content := w.contentRect(s.theme)
	page := content.h - rtuiTableHeaderRows(w)
	if page < 1 {
		page = 1
	}
	if key == "ctrl_c" {
		idxs := rtuiTableSelectedRowIndices(w)
		if len(idxs) == 0 && w.selected >= 0 && w.selected < n {
			idxs = []int{w.selected}
		}
		if len(idxs) == 0 {
			return ev, true
		}
		lines := make([]string, 0, len(idxs))
		for _, ri := range idxs {
			if ri < 0 || ri >= n {
				continue
			}
			cells := rows[ri].cells
			parts := make([]string, len(cells))
			for ci, cell := range cells {
				parts[ci] = fmt.Sprint(cell)
			}
			lines = append(lines, strings.Join(parts, "\t"))
		}
		text := strings.Join(lines, "\n")
		s.setClipboardLocked(text)
		return map[string]any{"type": "copy", "widget": w.id, "text": text, "rows": idxs}, true
	}
	if w.hscroll && !w.tree && (key == "left" || key == "right") {
		widths := rtuiTableColumnWidths(w)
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
		oldX := w.scrollX
		if key == "left" {
			w.scrollX -= 2
		} else {
			w.scrollX += 2
		}
		if w.scrollX < 0 {
			w.scrollX = 0
		}
		if w.scrollX > maxX {
			w.scrollX = maxX
		}
		if w.scrollX != oldX {
			s.renderDirty = true
		}
		return map[string]any{"type": "scroll", "widget": w.id, "scroll_x": w.scrollX}, true
	}
	switch key {
	case "up":
		idx--
		if idx < 0 {
			idx = n - 1
		}
	case "down":
		idx++
		if idx >= n {
			idx = 0
		}
	case "home":
		idx = 0
	case "end":
		idx = n - 1
	case "page_up":
		idx -= page
		if idx < 0 {
			idx = 0
		}
	case "page_down":
		idx += page
		if idx >= n {
			idx = n - 1
		}
	case "left":
		if !w.tree {
			return ev, false
		}
		tr := rows[idx]
		if tr.branch && tr.expanded {
			expanded, ok := rtuiTableToggleRow(tr.row)
			if ok {
				w.selected = idx
				s.renderDirty = true
				return rtuiTableToggleEvent(w, idx, tr, expanded), true
			}
			return ev, true
		}
		parent := -1
		for i := idx - 1; i >= 0; i-- {
			if rows[i].depth < tr.depth {
				parent = i
				break
			}
		}
		if parent < 0 {
			return ev, true
		}
		idx = parent
	case "right":
		if !w.tree {
			return ev, false
		}
		tr := rows[idx]
		if tr.branch {
			if !tr.expanded {
				expanded, ok := rtuiTableToggleRow(tr.row)
				if ok {
					w.selected = idx
					s.renderDirty = true
					return rtuiTableToggleEvent(w, idx, tr, expanded), true
				}
				return ev, true
			}
			if idx+1 < n && rows[idx+1].depth > tr.depth {
				idx++
			}
		}
		if idx == old {
			return ev, true
		}
	case "enter", "space":
		if key == "space" && !w.tree {
			return ev, false
		}
		if w.tree {
			tr := rows[idx]
			if tr.branch {
				expanded, ok := rtuiTableToggleRow(tr.row)
				if ok {
					w.selected = idx
					s.renderDirty = true
					return rtuiTableToggleEvent(w, idx, tr, expanded), true
				}
			}
		}
		w.selected = idx
		s.renderDirty = true
		out := rtuiTableSelectEvent(w)
		out["type"] = "activate"
		return out, true
	default:
		return ev, false
	}
	if idx != old {
		w.selected = idx
		if w.multiSelect {
			w.selectedRows = map[int]bool{idx: true}
		}
		s.renderDirty = true
		return rtuiTableSelectEvent(w), true
	}
	return ev, true
}

func (s *rtuiSession) handleTabsKeyLocked(w *rtuiWidget, ev map[string]any, key string) (map[string]any, bool) {
	n := rtuiTabsCount(w)
	if n == 0 {
		return ev, false
	}
	rtuiTabsClampSelected(w)
	idx := w.selected
	old := idx
	switch key {
	case "left", "up":
		idx = (idx - 1 + n) % n
	case "right", "down":
		idx = (idx + 1) % n
	case "home":
		idx = 0
	case "end":
		idx = n - 1
	default:
		return ev, false
	}
	if idx == old {
		return ev, true
	}
	w.selected = idx
	s.renderDirty = true
	labels := w.tabsLabels()
	var value any
	if idx >= 0 && idx < len(labels) {
		value = labels[idx]
	}
	return map[string]any{"type": "select", "widget": w.id, "index": idx, "selected": idx, "value": value}, true
}

func rtuiTreeParentIndex(nodes []rtuiTreeNode, index int) int {
	if index < 0 || index >= len(nodes) {
		return -1
	}
	depth := nodes[index].depth
	for i := index - 1; i >= 0; i-- {
		if nodes[i].depth < depth {
			return i
		}
	}
	return -1
}

func (s *rtuiSession) handleTreeKeyLocked(w *rtuiWidget, ev map[string]any, key string) (map[string]any, bool) {
	nodes := rtuiTreeVisibleNodes(w.items)
	n := len(nodes)
	if n == 0 {
		return ev, false
	}
	idx := w.selected
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	old := idx
	switch key {
	case "up":
		idx--
		if idx < 0 {
			idx = n - 1
		}
	case "down":
		idx++
		if idx >= n {
			idx = 0
		}
	case "home":
		idx = 0
	case "end":
		idx = n - 1
	case "left":
		if nodes[idx].branch && nodes[idx].expanded {
			expanded, ok, text := rtuiTreeToggleNode(w.items, idx)
			if ok {
				w.selected = idx
				s.renderDirty = true
				return rtuiTreeToggleEvent(w, idx, expanded, text), true
			}
			return ev, true
		}
		parent := rtuiTreeParentIndex(nodes, idx)
		if parent >= 0 {
			idx = parent
		}
	case "right":
		if nodes[idx].branch {
			if nodes[idx].expanded {
				if idx+1 < n && nodes[idx+1].depth > nodes[idx].depth {
					idx++
				}
			} else {
				expanded, ok, text := rtuiTreeToggleNode(w.items, idx)
				if ok {
					w.selected = idx
					s.renderDirty = true
					return rtuiTreeToggleEvent(w, idx, expanded, text), true
				}
			}
		}
	case "enter", "space", "char":
		if key == "char" {
			ch, _ := ev["ch"].(string)
			if ch != " " {
				return ev, false
			}
		}
		if nodes[idx].branch {
			expanded, ok, text := rtuiTreeToggleNode(w.items, idx)
			if ok {
				w.selected = idx
				s.renderDirty = true
				return rtuiTreeToggleEvent(w, idx, expanded, text), true
			}
		}
		s.renderDirty = true
		return map[string]any{"type": "activate", "widget": w.id, "index": idx, "selected": idx, "value": nodes[idx].text, "text": nodes[idx].text}, true
	default:
		return ev, false
	}
	if idx != old {
		w.selected = idx
		s.renderDirty = true
		return rtuiTreeSelectEvent(w, idx), true
	}
	return ev, true
}

func (s *rtuiSession) adjustScrollViewLocked(sv *rtuiWidget, delta int) bool {
	if sv == nil || (sv.kind != "scroll_view" && !(sv.kind == "panel_area" && sv.scrollable)) {
		return false
	}
	old := sv.scroll
	sv.scroll += delta
	if sv.scroll < 0 {
		sv.scroll = 0
	}
	if sv.scroll > sv.scrollMax {
		sv.scroll = sv.scrollMax
	}
	if sv.scroll != old {
		s.renderDirty = true
		return true
	}
	return false
}

func (s *rtuiSession) scrollAncestorLocked(w *rtuiWidget) *rtuiWidget {
	for p := w; p != nil; p = p.parent {
		if p.kind == "scroll_view" || (p.kind == "panel_area" && p.scrollable) {
			return p
		}
	}
	return nil
}

func (s *rtuiSession) handleLogScrollLocked(w *rtuiWidget, delta int, absolute bool) (map[string]any, bool) {
	content := w.contentRect(s.theme)
	maxScroll := len(w.items) - content.h
	if maxScroll < 0 {
		maxScroll = 0
	}
	if absolute {
		w.scroll = delta
		w.follow = false
	} else {
		if w.follow {
			start := len(w.items) - content.h
			if start < 0 {
				start = 0
			}
			w.scroll = start
			w.follow = false
		}
		w.scroll += delta
	}
	if w.scroll < 0 {
		w.scroll = 0
	}
	if w.scroll > maxScroll {
		w.scroll = maxScroll
	}
	if !absolute && w.scroll == maxScroll {
		w.follow = true
	}
	s.renderDirty = true
	return map[string]any{"type": "scroll", "widget": w.id, "scroll": w.scroll, "follow": w.follow}, true
}

func (s *rtuiSession) handleMarkdownScrollLocked(w *rtuiWidget, delta int, absolute bool) (map[string]any, bool) {
	content := w.contentRect(s.theme)
	maxScroll := 0
	if content.w > 0 && content.h > 0 {
		lines := rtuiMarkdownLines(w.text, content.w)
		maxScroll = len(lines) - content.h
		if maxScroll < 0 {
			maxScroll = 0
		}
	}
	old := w.scroll
	if absolute {
		w.scroll = delta
	} else {
		w.scroll += delta
	}
	if w.scroll < 0 {
		w.scroll = 0
	}
	if w.scroll > maxScroll {
		w.scroll = maxScroll
	}
	if w.scroll != old {
		s.renderDirty = true
	}
	return map[string]any{"type": "scroll", "widget": w.id, "scroll": w.scroll}, true
}

func rtuiSliderClamp(w *rtuiWidget) {
	if w.max <= w.min {
		w.value = w.min
		return
	}
	if w.value < w.min {
		w.value = w.min
	}
	if w.value > w.max {
		w.value = w.max
	}
}

func rtuiSliderSetValue(w *rtuiWidget, v float64) bool {
	old := w.value
	w.value = v
	rtuiSliderClamp(w)
	return w.value != old
}

func (s *rtuiSession) handleSliderKeyLocked(w *rtuiWidget, ev map[string]any, key string) (map[string]any, bool) {
	step := w.step
	if step <= 0 {
		step = 1
	}
	page := (w.max - w.min) / 10.0
	if page <= 0 {
		page = step
	}
	changed := false
	switch key {
	case "left", "down":
		changed = rtuiSliderSetValue(w, w.value-step)
	case "right", "up":
		changed = rtuiSliderSetValue(w, w.value+step)
	case "page_up":
		changed = rtuiSliderSetValue(w, w.value+page)
	case "page_down":
		changed = rtuiSliderSetValue(w, w.value-page)
	case "home":
		changed = rtuiSliderSetValue(w, w.min)
	case "end":
		changed = rtuiSliderSetValue(w, w.max)
	default:
		return ev, false
	}
	if changed {
		s.renderDirty = true
		return map[string]any{"type": "change", "widget": w.id, "value": w.value}, true
	}
	return ev, true
}

func (s *rtuiSession) handleAdvancedKeyLocked(w *rtuiWidget, ev map[string]any, key, ch string, space bool) (map[string]any, bool) {
	switch w.kind {
	case "file_selector", "fuzzy_selector", "command_palette":
		return s.handleStage7KeyLocked(w, ev, key, ch, space)
	case "input":
		return s.handleInputKeyLocked(w, ev, key, ch, space)
	case "text_area":
		return s.handleTextAreaKeyLocked(w, ev, key, ch)
	case "table":
		return s.handleTableKeyLocked(w, ev, key)
	case "slider":
		return s.handleSliderKeyLocked(w, ev, key)
	case "menu":
		content := w.contentRect(s.theme)
		page := content.h
		if page < 1 {
			page = 1
		}
		if idx, moved := rtuiSelectionMove(w, key, page); moved {
			if idx != w.selected {
				w.selected = idx
				s.renderDirty = true
				return rtuiSelectEvent(w), true
			}
			return ev, true
		}
		if key == "enter" || space || (key == "char" && ch == " ") {
			s.renderDirty = true
			return rtuiActivateEvent(w), true
		}
	case "dropdown":
		content := w.contentRect(s.theme)
		page := content.h
		if page < 1 {
			page = 1
		}
		if key == "enter" || space || (key == "char" && ch == " ") {
			if !w.open {
				w.open = true
				s.renderDirty = true
				return map[string]any{"type": "open", "widget": w.id, "open": true}, true
			}
			w.open = false
			s.renderDirty = true
			ev := rtuiActivateEvent(w)
			ev["open"] = false
			return ev, true
		}
		if key == "escape" && w.open {
			w.open = false
			s.renderDirty = true
			return map[string]any{"type": "close", "widget": w.id, "open": false}, true
		}
		if idx, moved := rtuiSelectionMove(w, key, page); moved {
			if idx != w.selected {
				w.selected = idx
				s.renderDirty = true
				return rtuiSelectEvent(w), true
			}
			return ev, true
		}
	case "tabs":
		return s.handleTabsKeyLocked(w, ev, key)
	case "tree":
		return s.handleTreeKeyLocked(w, ev, key)
	case "log_view":
		content := w.contentRect(s.theme)
		page := content.h
		if page < 1 {
			page = 1
		}
		switch key {
		case "up":
			return s.handleLogScrollLocked(w, -1, false)
		case "down":
			return s.handleLogScrollLocked(w, 1, false)
		case "page_up":
			return s.handleLogScrollLocked(w, -page, false)
		case "page_down":
			return s.handleLogScrollLocked(w, page, false)
		case "home":
			return s.handleLogScrollLocked(w, 0, true)
		case "end":
			w.follow = true
			s.renderDirty = true
			content := w.contentRect(s.theme)
			start := len(w.items) - content.h
			if start < 0 {
				start = 0
			}
			w.scroll = start
			return map[string]any{"type": "scroll", "widget": w.id, "scroll": w.scroll, "follow": true}, true
		}
	case "scroll_view", "panel_area":
		if w.kind == "panel_area" && !w.scrollable {
			break
		}
		content := w.contentRect(s.theme)
		page := content.h
		if page < 1 {
			page = 1
		}
		delta, ok := 0, true
		switch key {
		case "up":
			delta = -1
		case "down":
			delta = 1
		case "page_up":
			delta = -page
		case "page_down":
			delta = page
		case "home":
			delta = -w.scrollMax
		case "end":
			delta = w.scrollMax
		default:
			ok = false
		}
		if ok {
			if s.adjustScrollViewLocked(w, delta) {
				return map[string]any{"type": "scroll", "widget": w.id, "scroll": w.scroll}, true
			}
			return ev, true
		}
	case "markdown":
		content := w.contentRect(s.theme)
		page := content.h
		if page < 1 {
			page = 1
		}
		switch key {
		case "up":
			return s.handleMarkdownScrollLocked(w, -1, false)
		case "down":
			return s.handleMarkdownScrollLocked(w, 1, false)
		case "page_up":
			return s.handleMarkdownScrollLocked(w, -page, false)
		case "page_down":
			return s.handleMarkdownScrollLocked(w, page, false)
		case "home":
			return s.handleMarkdownScrollLocked(w, 0, true)
		case "end":
			return s.handleMarkdownScrollLocked(w, 1<<30, false)
		case "ctrl_c":
			s.setClipboardLocked(w.text)
			return map[string]any{"type": "copy", "widget": w.id, "text": w.text}, true
		}
	}
	if (key == "page_up" || key == "page_down") && w.kind != "tabs" && w.kind != "table" && w.kind != "log_view" {
		if sv := s.scrollAncestorLocked(w.parent); sv != nil {
			content := sv.contentRect(s.theme)
			page := content.h
			if page < 1 {
				page = 1
			}
			delta := page
			if key == "page_up" {
				delta = -page
			}
			if s.adjustScrollViewLocked(sv, delta) {
				return map[string]any{"type": "scroll", "widget": sv.id, "scroll": sv.scroll}, true
			}
		}
	}
	return ev, false
}

func (s *rtuiSession) handleAdvancedPasteLocked(ev map[string]any) map[string]any {
	if s.activeMenubarLocked() != nil {
		return nil
	}
	s.ensureFocusLocked()
	w := s.widgets[s.focusID]
	if w == nil || !s.widgetFocusableLocked(w) {
		return ev
	}
	text, _ := ev["text"].(string)
	switch w.kind {
	case "fuzzy_selector", "command_palette":
		if ev := s.handleStage7PasteLocked(w, text); ev != nil {
			return ev
		}
		return ev
	case "input":
		if rtuiInputInsertText(w, text, false) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w)
		}
		return ev
	case "text_area":
		if rtuiInputInsertText(w, text, true) {
			s.renderDirty = true
			return rtuiInputChangeEvent(w)
		}
		return ev
	}
	return ev
}

func (s *rtuiSession) inputCursorFromPointLocked(w *rtuiWidget, x int) int {
	content := w.contentRect(s.theme)
	runes := []rune(w.text)
	cursor := w.inputCursor
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(runes) {
		cursor = len(runes)
	}
	cursorDisplay := rtuiTextDisplayCol(w.text, cursor)
	totalDisplay := rtuiTextDisplayCol(w.text, len(runes))
	startDisplay := 0
	if totalDisplay > content.w && cursorDisplay >= content.w {
		startDisplay = cursorDisplay - content.w + 1
	}
	displayCol := startDisplay + (x - content.x)
	if displayCol < 0 {
		displayCol = 0
	}
	return rtuiTextDisplayColToRune(w.text, displayCol)
}

func (s *rtuiSession) inputPositionAtPointLocked(w *rtuiWidget, x, y int) int {
	if w == nil {
		return 0
	}
	switch w.kind {
	case "input":
		return s.inputCursorFromPointLocked(w, x)
	case "text_area":
		content := w.contentRect(s.theme)
		lines := strings.Split(w.text, "\n")
		line := w.scroll + (y - content.y)
		if line < 0 {
			line = 0
		}
		if line >= len(lines) {
			line = len(lines) - 1
		}
		displayCol := w.scrollX + (x - content.x)
		runeCol := rtuiTextDisplayColToRune(lines[line], displayCol)
		return rtuiTextAreaCursorLineCol(w.text, line, runeCol)
	}
	return w.inputCursor
}

func (s *rtuiSession) handleAdvancedMouseLocked(hit *rtuiWidget, ev map[string]any, action string, button, x, y int) (map[string]any, bool) {
	if action == "wheel_up" || action == "wheel_down" {
		delta := -3
		if action == "wheel_down" {
			delta = 3
		}
		if hit.kind == "log_view" {
			return s.handleLogScrollLocked(hit, delta, false)
		}
		if hit.kind == "markdown" {
			return s.handleMarkdownScrollLocked(hit, delta, false)
		}
		if hit.kind == "table" {
			n := rtuiTableVisibleRowCount(hit)
			if n > 0 {
				idx := hit.selected
				if idx < 0 {
					idx = 0
				}
				if idx >= n {
					idx = n - 1
				}
				next := idx + delta
				if next < 0 {
					next = 0
				}
				if next >= n {
					next = n - 1
				}
				if next != idx {
					hit.selected = next
					s.renderDirty = true
					return rtuiTableSelectEvent(hit), true
				}
				return ev, true
			}
		}
		if sv := s.scrollAncestorLocked(hit); sv != nil {
			if s.adjustScrollViewLocked(sv, delta) {
				return map[string]any{"type": "scroll", "widget": sv.id, "scroll": sv.scroll}, true
			}
			return ev, true
		}
		if hit.kind == "radio_group" || hit.kind == "select_list" {
			// Let the generic wheel logic handle plain choice lists.
			return nil, false
		}
		return ev, false
	}
	if action != "press" || button != 1 {
		return nil, false
	}
	switch hit.kind {
	case "splitter":
		if !hit.resizable {
			return nil, false
		}
		idx := rtuiSplitDividerAtPoint(hit, x, y)
		if idx < 0 {
			return nil, false
		}
		visible := rtuiSplitVisibleChildren(hit)
		s.resizeWidgetID = hit.id
		s.resizeDivider = idx
		s.resizeStartX = x
		s.resizeStartY = y
		s.resizeBase = rtuiSplitCurrentSizes(hit, visible)
		s.renderDirty = true
		return map[string]any{
			"type": "resize_start", "widget": hit.id, "index": idx,
			"ratios": rtuiFloatSliceAny(hit.splitRatios),
			"sizes":  rtuiIntSliceAny(s.resizeBase),
		}, true
	case "slider":
		content := hit.contentRect(s.theme)
		ratio := 0.0
		if hit.orientation == "vertical" {
			if content.h > 1 {
				ratio = float64(content.y+content.h-1-y) / float64(content.h-1)
			}
		} else if content.w > 1 {
			ratio = float64(x-content.x) / float64(content.w-1)
		}
		if ratio < 0 {
			ratio = 0
		}
		if ratio > 1 {
			ratio = 1
		}
		v := hit.min + ratio*(hit.max-hit.min)
		if hit.step > 0 {
			v = hit.min + math.Round((v-hit.min)/hit.step)*hit.step
		}
		if rtuiSliderSetValue(hit, v) {
			s.renderDirty = true
		}
		return map[string]any{"type": "change", "widget": hit.id, "value": hit.value}, true
	case "file_selector", "fuzzy_selector", "command_palette":
		if ev, handled := s.handleStage7MouseLocked(hit, ev, action, button, x, y); handled {
			return ev, true
		}
		return nil, false
	case "input":
		pos := s.inputCursorFromPointLocked(hit, x)
		if rtuiInputMoveCursor(hit, pos, false) {
			s.renderDirty = true
		}
		hit.inputSelect = hit.inputCursor
		s.dragWidgetID = hit.id
		return rtuiInputCursorEvent(hit), true
	case "text_area":
		pos := s.inputPositionAtPointLocked(hit, x, y)
		if rtuiInputMoveCursor(hit, pos, false) {
			s.renderDirty = true
		}
		hit.inputSelect = hit.inputCursor
		s.dragWidgetID = hit.id
		return rtuiInputCursorEvent(hit), true
	case "table":
		content := hit.contentRect(s.theme)
		if hit.sortable && len(hit.headers) > 0 && y == content.y {
			if col := rtuiTableColumnAt(hit, content, x); col >= 0 && col < len(hit.headers) {
				if hit.sortColumn == col {
					hit.sortDesc = !hit.sortDesc
				} else {
					hit.sortColumn = col
					hit.sortDesc = true
				}
				s.renderDirty = true
				return map[string]any{
					"type":       "sort",
					"widget":     hit.id,
					"column":     col,
					"descending": hit.sortDesc,
					"label":      fmt.Sprint(hit.headers[col]),
				}, true
			}
		}
		if idx := rtuiTableRowAt(hit, content, y); idx >= 0 {
			if hit.tree {
				rows := rtuiTableVisibleRows(hit)
				if idx < len(rows) {
					tr := rows[idx]
					col := rtuiTableColumnAt(hit, content, x)
					if tr.branch && col >= 0 && col == hit.treeColumn {
						widths := rtuiTableColumnWidths(hit)
						colX := content.x
						for i := 0; i < col && i < len(widths); i++ {
							colX += widths[i] + 3
						}
						prefixW := rtuiLineDisplayWidth(tr.prefix)
						if x >= colX && x < colX+prefixW {
							hit.selected = idx
							if expanded, ok := rtuiTableToggleRow(tr.row); ok {
								s.renderDirty = true
								return rtuiTableToggleEvent(hit, idx, tr, expanded), true
							}
						}
					}
				}
			}
			hit.selected = idx
			if hit.multiSelect {
				if hit.selectedRows == nil {
					hit.selectedRows = map[int]bool{}
				}
				ctrl, _ := ev["ctrl"].(bool)
				if ctrl {
					if hit.selectedRows[idx] {
						delete(hit.selectedRows, idx)
					} else {
						hit.selectedRows[idx] = true
					}
				} else {
					hit.selectedRows = map[int]bool{idx: true}
				}
			}
			s.renderDirty = true
			return rtuiTableSelectEvent(hit), true
		}
		return ev, true
	case "menu":
		if idx := rtuiMenuItemAt(s, hit, x, y); idx >= 0 {
			hit.selected = idx
			s.renderDirty = true
			return rtuiSelectEvent(hit), true
		}
		return ev, true
	case "dropdown":
		if !hit.open {
			hit.open = true
			s.renderDirty = true
			return map[string]any{"type": "open", "widget": hit.id, "open": true}, true
		}
		if idx := rtuiMenuItemAt(s, hit, x, y); idx >= 0 {
			hit.selected = idx
			hit.open = false
			s.renderDirty = true
			ev := rtuiActivateEvent(hit)
			ev["open"] = false
			return ev, true
		}
		return ev, true
	case "menubar":
		if idx := rtuiMenuTopIndexAt(hit, s.theme, x, y); idx >= 0 && rtuiMenuTopOpenable(hit.items[idx]) {
			if evt := s.openMenubarLocked(hit, idx); evt != nil {
				return evt, true
			}
		}
		return ev, true
	case "tabs":
		content, _ := rtuiTabsContent(hit, s.theme)
		if y == content.y {
			if idx := rtuiTabsHeaderIndex(hit, x-content.x, y-content.y); idx >= 0 {
				hit.selected = idx
				s.renderDirty = true
				labels := hit.tabsLabels()
				var value any
				if idx < len(labels) {
					value = labels[idx]
				}
				return map[string]any{"type": "select", "widget": hit.id, "index": idx, "selected": idx, "value": value}, true
			}
		}
		return ev, true
	case "tree":
		content := hit.contentRect(s.theme)
		if idx := rtuiTreeRowAt(hit, content, y); idx >= 0 {
			hit.selected = idx
			s.renderDirty = true
			return rtuiTreeSelectEvent(hit, idx), true
		}
		return ev, true
	case "log_view":
		content := hit.contentRect(s.theme)
		page := content.h
		if page < 1 {
			page = 1
		}
		if y < content.y+content.h/2 {
			return s.handleLogScrollLocked(hit, -page, false)
		}
		return s.handleLogScrollLocked(hit, page, false)
	case "markdown":
		content := hit.contentRect(s.theme)
		page := content.h
		if page < 1 {
			page = 1
		}
		if y < content.y+content.h/2 {
			return s.handleMarkdownScrollLocked(hit, -page, false)
		}
		return s.handleMarkdownScrollLocked(hit, page, false)
	case "scroll_view", "panel_area":
		if hit.kind == "panel_area" && !hit.scrollable {
			return nil, false
		}
		content := hit.contentRect(s.theme)
		if y < content.y+content.h/2 {
			s.adjustScrollViewLocked(hit, -1)
		} else {
			s.adjustScrollViewLocked(hit, 1)
		}
		return map[string]any{"type": "scroll", "widget": hit.id, "scroll": hit.scroll}, true
	}
	return nil, false
}

func rtuiWidgetVisibleChain(w *rtuiWidget) bool {
	for p := w; p != nil; p = p.parent {
		if p.hidden {
			return false
		}
	}
	return true
}

func (s *rtuiSession) activeMenubarLocked() *rtuiWidget {
	var active *rtuiWidget
	for _, w := range s.widgets {
		if w.kind != "menubar" || !w.open {
			continue
		}
		if !w.enabled || !rtuiWidgetVisibleChain(w) || !rtuiMenuEnsureState(w) {
			w.open = false
			w.menuPath = nil
			s.renderDirty = true
			continue
		}
		if active == nil || w.id == s.focusID {
			active = w
		}
	}
	return active
}

func (s *rtuiSession) closeMenubarSilentlyLocked(w *rtuiWidget) {
	if w == nil {
		return
	}
	if w.open || len(w.menuPath) > 0 {
		w.open = false
		w.menuPath = nil
		s.renderDirty = true
	}
}

func (s *rtuiSession) openMenubarLocked(w *rtuiWidget, topIndex int) map[string]any {
	if w == nil || w.kind != "menubar" || !w.enabled || !rtuiWidgetVisibleChain(w) {
		return nil
	}
	if topIndex < 0 || topIndex >= len(w.items) || !rtuiMenuTopOpenable(w.items[topIndex]) {
		return nil
	}
	for _, other := range s.widgets {
		if other != w && other.kind == "menubar" && (other.open || len(other.menuPath) > 0) {
			other.open = false
			other.menuPath = nil
			s.renderDirty = true
		}
	}
	w.selected = topIndex
	w.open = true
	w.menuPath = nil
	if !rtuiMenuEnsureState(w) {
		w.open = false
		w.menuPath = nil
		return nil
	}
	s.renderDirty = true
	return rtuiMenuOpenEvent(w)
}

func (s *rtuiSession) closeMenubarLocked(w *rtuiWidget, reason string, emit bool) map[string]any {
	if w == nil || (!w.open && len(w.menuPath) == 0) {
		return nil
	}
	labels, indices := rtuiMenuEventPath(w)
	w.open = false
	w.menuPath = nil
	s.renderDirty = true
	if !emit {
		return nil
	}
	return rtuiMenuCloseEvent(w, reason, labels, indices)
}

func (s *rtuiSession) activateMenubarItemLocked(w *rtuiWidget, item any) map[string]any {
	labels, indices := rtuiMenuEventPath(w)
	ev := rtuiMenuActivateEvent(w, item, labels, indices)
	w.open = false
	w.menuPath = nil
	s.renderDirty = true
	return ev
}

func (s *rtuiSession) menubarActivateCurrentLocked(w *rtuiWidget) map[string]any {
	if w == nil || len(w.menuPath) == 0 {
		return nil
	}
	level := len(w.menuPath) - 1
	items := rtuiMenuLevelChildren(w, w.menuPath, level)
	idx := w.menuPath[level]
	if idx < 0 || idx >= len(items) {
		return nil
	}
	item := items[idx]
	sub := rtuiMenuItemChildren(item)
	if len(sub) > 0 {
		first := rtuiMenuFindSelectable(sub, 0, 1)
		if first >= 0 {
			w.menuPath = append(w.menuPath, first)
			s.renderDirty = true
			return rtuiMenuSelectEvent(w)
		}
	}
	if !rtuiMenuItemSelectable(item) {
		return nil
	}
	return s.activateMenubarItemLocked(w, item)
}

func (s *rtuiSession) menubarMnemonicTargetLocked(ch rune) (*rtuiWidget, int) {
	target := unicode.ToLower(ch)
	for _, w := range s.widgets {
		if w.kind != "menubar" || !s.widgetFocusableLocked(w) {
			continue
		}
		rtuiMenuEnsureState(w)
		for i, item := range w.items {
			if !rtuiMenuTopOpenable(item) {
				continue
			}
			mnemonic, ok := rtuiMenuItemMnemonic(item)
			if ok && unicode.ToLower(mnemonic) == target {
				return w, i
			}
		}
	}
	return nil, -1
}

func (s *rtuiSession) menubarFocusTargetLocked() (*rtuiWidget, int) {
	for _, w := range s.widgets {
		if w.kind != "menubar" || !s.widgetFocusableLocked(w) {
			continue
		}
		rtuiMenuEnsureState(w)
		idx := w.selected
		if idx < 0 || idx >= len(w.items) || !rtuiMenuTopOpenable(w.items[idx]) {
			idx = rtuiMenuMoveTop(w, idx, 1)
		}
		if idx >= 0 && idx < len(w.items) {
			return w, idx
		}
	}
	return nil, -1
}

func (s *rtuiSession) activateMenubarMnemonicLocked(w *rtuiWidget, topIndex int) map[string]any {
	if w == nil || topIndex < 0 || topIndex >= len(w.items) {
		return nil
	}
	if w.open && w.selected == topIndex {
		return s.closeMenubarLocked(w, "mnemonic", true)
	}
	if s.focusID != w.id {
		ok, changed, oldID, err := s.applyFocusLocked(w.id)
		if err != nil || !ok {
			return nil
		}
		if changed {
			s.enqueueEventLocked(rtuiFocusEvent(oldID, s.focusID))
		}
	}
	return s.openMenubarLocked(w, topIndex)
}

func (s *rtuiSession) handleMenubarKeyLocked(w *rtuiWidget, ev map[string]any) map[string]any {
	if w == nil {
		return ev
	}
	key, _ := ev["key"].(string)
	ch, _ := ev["ch"].(string)
	alt, _ := ev["alt"].(bool)
	if !w.open {
		rtuiMenuEnsureState(w)
		switch key {
		case "left", "right":
			dir := 1
			if key == "left" {
				dir = -1
			}
			next := rtuiMenuMoveTop(w, w.selected, dir)
			if next >= 0 && next != w.selected {
				w.selected = next
				s.renderDirty = true
				return rtuiMenuSelectEvent(w)
			}
			return nil
		case "down", "enter":
			return s.openMenubarLocked(w, w.selected)
		case "char":
			if ch == " " {
				return s.openMenubarLocked(w, w.selected)
			}
		}
		return ev
	}
	if !rtuiMenuEnsureState(w) {
		return nil
	}
	switch key {
	case "ctrl_c":
		return ev
	case "escape":
		if len(w.menuPath) > 1 {
			w.menuPath = w.menuPath[:len(w.menuPath)-1]
			s.renderDirty = true
			return rtuiMenuSelectEvent(w)
		}
		return s.closeMenubarLocked(w, "escape", true)
	case "tab", "shift_tab":
		return s.closeMenubarLocked(w, "tab", true)
	case "up", "down":
		level := len(w.menuPath) - 1
		items := rtuiMenuLevelChildren(w, w.menuPath, level)
		dir := 1
		if key == "up" {
			dir = -1
		}
		next := rtuiMenuMoveSelectable(items, w.menuPath[level], dir)
		if next >= 0 && next != w.menuPath[level] {
			w.menuPath[level] = next
			if level+1 < len(w.menuPath) {
				w.menuPath = w.menuPath[:level+1]
			}
			s.renderDirty = true
			return rtuiMenuSelectEvent(w)
		}
		return nil
	case "home", "end":
		level := len(w.menuPath) - 1
		items := rtuiMenuLevelChildren(w, w.menuPath, level)
		next := -1
		if key == "home" {
			next = rtuiMenuFindSelectable(items, 0, 1)
		} else {
			next = rtuiMenuFindSelectable(items, len(items)-1, -1)
		}
		if next >= 0 && next != w.menuPath[level] {
			w.menuPath[level] = next
			if level+1 < len(w.menuPath) {
				w.menuPath = w.menuPath[:level+1]
			}
			s.renderDirty = true
			return rtuiMenuSelectEvent(w)
		}
		return nil
	case "page_up", "page_down":
		level := len(w.menuPath) - 1
		items := rtuiMenuLevelChildren(w, w.menuPath, level)
		dir := 1
		if key == "page_up" {
			dir = -1
		}
		cur := w.menuPath[level]
		next := cur
		for i := 0; i < 5; i++ {
			candidate := rtuiMenuMoveSelectable(items, next, dir)
			if candidate < 0 || candidate == next {
				break
			}
			next = candidate
		}
		if next != cur {
			w.menuPath[level] = next
			if level+1 < len(w.menuPath) {
				w.menuPath = w.menuPath[:level+1]
			}
			s.renderDirty = true
			return rtuiMenuSelectEvent(w)
		}
		return nil
	case "right":
		level := len(w.menuPath) - 1
		items := rtuiMenuLevelChildren(w, w.menuPath, level)
		idx := w.menuPath[level]
		if idx >= 0 && idx < len(items) {
			sub := rtuiMenuItemChildren(items[idx])
			if len(sub) > 0 {
				first := rtuiMenuFindSelectable(sub, 0, 1)
				if first >= 0 {
					w.menuPath = append(w.menuPath, first)
					s.renderDirty = true
					return rtuiMenuSelectEvent(w)
				}
				return nil
			}
		}
		if len(w.menuPath) == 1 {
			next := rtuiMenuMoveTop(w, w.selected, 1)
			if next >= 0 && next != w.selected {
				return s.openMenubarLocked(w, next)
			}
		}
		return nil
	case "left":
		if len(w.menuPath) > 1 {
			w.menuPath = w.menuPath[:len(w.menuPath)-1]
			s.renderDirty = true
			return rtuiMenuSelectEvent(w)
		}
		prev := rtuiMenuMoveTop(w, w.selected, -1)
		if prev >= 0 && prev != w.selected {
			return s.openMenubarLocked(w, prev)
		}
		return nil
	case "enter":
		return s.menubarActivateCurrentLocked(w)
	case "char":
		if alt {
			return nil
		}
		if ch == " " {
			return s.menubarActivateCurrentLocked(w)
		}
		if ch == "" {
			return nil
		}
		level := len(w.menuPath) - 1
		items := rtuiMenuLevelChildren(w, w.menuPath, level)
		runes := []rune(ch)
		if len(runes) > 0 {
			if idx := rtuiMenuFindMnemonic(items, runes[0]); idx >= 0 {
				w.menuPath[level] = idx
				if level+1 < len(w.menuPath) {
					w.menuPath = w.menuPath[:level+1]
				}
				s.renderDirty = true
				item := items[idx]
				if sub := rtuiMenuItemChildren(item); len(sub) > 0 {
					first := rtuiMenuFindSelectable(sub, 0, 1)
					if first >= 0 {
						w.menuPath = append(w.menuPath, first)
						return rtuiMenuSelectEvent(w)
					}
				}
				return s.activateMenubarItemLocked(w, item)
			}
		}
		lower := strings.ToLower(ch)
		start := w.menuPath[level]
		for step := 1; step <= len(items); step++ {
			idx := (start + step) % len(items)
			if !rtuiMenuItemSelectable(items[idx]) {
				continue
			}
			if strings.HasPrefix(strings.ToLower(rtuiMenuItemLabel(items[idx])), lower) {
				w.menuPath[level] = idx
				if level+1 < len(w.menuPath) {
					w.menuPath = w.menuPath[:level+1]
				}
				s.renderDirty = true
				return rtuiMenuSelectEvent(w)
			}
		}
		return nil
	}
	return nil
}

func (s *rtuiSession) handleMenubarMouseLocked(w *rtuiWidget, ev map[string]any, action string, button, x, y int) (map[string]any, bool) {
	if w == nil || !w.open {
		return nil, false
	}
	if action != "press" || button != 1 {
		return nil, true
	}
	if !rtuiMenuEnsureState(w) || !w.open {
		return nil, true
	}
	if idx := rtuiMenuTopIndexAt(w, s.theme, x, y); idx >= 0 {
		if !rtuiMenuTopOpenable(w.items[idx]) {
			return nil, true
		}
		if idx == w.selected {
			return s.closeMenubarLocked(w, "toggle", true), true
		}
		return s.openMenubarLocked(w, idx), true
	}
	popups := rtuiMenuBuildPopups(w, s.theme, s.renderer.width, s.renderer.height)
	for i := len(popups) - 1; i >= 0; i-- {
		p := popups[i]
		if x < p.rect.x || x >= p.rect.x+p.rect.w || y < p.rect.y || y >= p.rect.y+p.rect.h {
			continue
		}
		if x >= p.content.x && x < p.content.x+p.content.w && y >= p.content.y && y < p.content.y+p.content.h {
			idx := p.scrollStart + (y - p.content.y)
			if idx >= 0 && idx < len(p.items) {
				item := p.items[idx]
				if !rtuiMenuItemSelectable(item) {
					return nil, true
				}
				if i+1 < len(w.menuPath) {
					w.menuPath = w.menuPath[:i+1]
				}
				w.menuPath[i] = idx
				sub := rtuiMenuItemChildren(item)
				if len(sub) > 0 {
					first := rtuiMenuFindSelectable(sub, 0, 1)
					if first >= 0 {
						w.menuPath = append(w.menuPath[:i+1], first)
						s.renderDirty = true
						return rtuiMenuSelectEvent(w), true
					}
					return nil, true
				}
				return s.activateMenubarItemLocked(w, item), true
			}
		}
		return nil, true
	}
	return s.closeMenubarLocked(w, "outside", true), true
}

func rtuiSessionAppend(handle int, value any) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		s.drainPendingUpdatesLocked()
		w, err := s.findWidgetLocked(handle)
		if err != nil {
			return err
		}
		switch w.kind {
		case "table":
			var row any
			switch v := value.(type) {
			case []any:
				row = append([]any(nil), v...)
			case []string:
				cells := make([]any, len(v))
				for i, cell := range v {
					cells[i] = cell
				}
				row = cells
			case map[string]any:
				normalized, err := rtuiNormalizeTableRow(v, "row")
				if err != nil {
					return err
				}
				row = normalized
			default:
				row = []any{value}
			}
			w.rows = append(w.rows, row)
			if len(w.rows) == 1 {
				w.selected = 0
			}
		case "input":
			rtuiInputClampCursor(w)
			w.text += rtuiSanitizeSingleLine(fmt.Sprint(value))
			w.inputCursor = len([]rune(w.text))
			w.inputSelect = -1
		case "text_area":
			rtuiInputClampCursor(w)
			w.text += rtuiSanitizeMultiline(fmt.Sprint(value))
			w.inputCursor = len([]rune(w.text))
			w.inputSelect = -1
		default:
			cloned := value
			if c, err := rtuiCloneValue(value); err == nil {
				cloned = c
			}
			w.items = append(w.items, cloned)
		}
		s.renderDirty = true
		s.renderer.invalidate()
		return nil
	})
}

var (
	rtuiPasteStart = []byte("\x1b[200~")
	rtuiPasteEnd   = []byte("\x1b[201~")
)

func rtuiKeyEvent(key string, code int, ch string, shift, alt, ctrl bool) map[string]any {
	ev := map[string]any{
		"type":  "key",
		"key":   key,
		"code":  code,
		"shift": shift,
		"alt":   alt,
		"ctrl":  ctrl,
	}
	if ch != "" {
		ev["ch"] = ch
	}
	return ev
}

func rtuiModifierBits(mod int) (shift, alt, ctrl bool) {
	if mod <= 1 {
		return false, false, false
	}
	m := mod - 1
	shift = m&1 != 0
	alt = m&2 != 0
	ctrl = m&4 != 0
	return
}

func rtuiArrowEvent(key string, code int, mod int) map[string]any {
	shift, alt, ctrl := rtuiModifierBits(mod)
	if shift && !alt && !ctrl {
		switch key {
		case "left":
			code = 208
		case "right":
			code = 209
		case "down":
			code = 210
		case "up":
			code = 211
		}
	}
	return rtuiKeyEvent(key, code, "", shift, alt, ctrl)
}

// rtuiCompleteEscEnd returns the index just past a complete escape sequence
// beginning at b[0] (ESC), or -1 when more bytes are required.
func rtuiCompleteEscEnd(b []byte) int {
	if len(b) == 0 || b[0] != 0x1b {
		return -1
	}
	i := 1
	if i < len(b) && (b[i] == '[' || b[i] == 'O') {
		i++
		for i < len(b) && ((b[i] >= 0x30 && b[i] <= 0x3f) || (b[i] >= 0x20 && b[i] <= 0x2f)) {
			i++
		}
	}
	if i < len(b) && b[i] >= 0x40 && b[i] <= 0x7e {
		return i + 1
	}
	return -1
}

func rtuiParseCSINumbers(body string) []int {
	if body == "" {
		return nil
	}
	parts := strings.Split(body, ";")
	nums := make([]int, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			nums = append(nums, 0)
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil
		}
		nums = append(nums, n)
	}
	return nums
}

func rtuiParseEscapeEvent(seq []byte) map[string]any {
	if len(seq) < 2 || seq[0] != 0x1b {
		return nil
	}
	switch seq[1] {
	case '[':
		if len(seq) < 3 {
			return nil
		}
		body := string(seq[2 : len(seq)-1])
		final := seq[len(seq)-1]
		if strings.HasPrefix(body, "<") && (final == 'M' || final == 'm') {
			nums := rtuiParseCSINumbers(body[1:])
			if len(nums) != 3 || nums[0] < 0 || nums[1] < 0 || nums[2] < 0 {
				return rtuiKeyEvent("unknown", 0, "", false, false, false)
			}
			b, x, y := nums[0], nums[1], nums[2]
			ev := map[string]any{
				"type":  "mouse",
				"row":   y,
				"col":   x,
				"shift": b&4 != 0,
				"alt":   b&8 != 0,
				"ctrl":  b&16 != 0,
			}
			if b&64 != 0 {
				if b&1 == 0 {
					ev["action"] = "wheel_up"
				} else {
					ev["action"] = "wheel_down"
				}
				ev["button"] = 0
			} else if b&32 != 0 {
				ev["action"] = "move"
				ev["button"] = (b & 3) + 1
			} else {
				if final == 'M' {
					ev["action"] = "press"
				} else {
					ev["action"] = "release"
				}
				ev["button"] = (b & 3) + 1
			}
			return ev
		}
		nums := rtuiParseCSINumbers(body)
		mod := 1
		if len(nums) >= 2 && nums[1] > 0 {
			mod = nums[1]
		}
		if final == 'Z' {
			return rtuiKeyEvent("shift_tab", 6, "", true, false, false)
		}
		switch final {
		case 'A', 'B', 'C', 'D', 'H', 'F':
			key, code := "", 0
			switch final {
			case 'A':
				key, code = "up", 11
			case 'B':
				key, code = "down", 10
			case 'C':
				key, code = "right", 9
			case 'D':
				key, code = "left", 8
			case 'H':
				key, code = "home", 16
			case 'F':
				key, code = "end", 17
			}
			if 0 < len(body) && len(nums) >= 1 && nums[0] != 1 && final != 'H' && final != 'F' {
				// CSI with an explicit first parameter that is not 1 is unexpected;
				// still map the final byte below.
			}
			if mod > 1 {
				return rtuiArrowEvent(key, code, mod)
			}
			return rtuiKeyEvent(key, code, "", false, false, false)
		case '~':
			if len(nums) == 0 {
				return rtuiKeyEvent("unknown", 0, "", false, false, false)
			}
			if nums[0] == 27 && len(nums) >= 3 {
				// xterm modifyOtherKeys: CSI 27 ; modifier ; codepoint ~
				code := nums[2]
				if code > 0 && code < 0x110000 && code >= 0x20 && code != 0x7f {
					shift, alt, ctrl := rtuiModifierBits(nums[1])
					return rtuiKeyEvent("char", code, string(rune(code)), shift, alt, ctrl)
				}
				return rtuiKeyEvent("unknown", 0, "", false, false, false)
			}
			key, code := "", 0
			switch nums[0] {
			case 1, 7:
				key, code = "home", 16
			case 2:
				key, code = "insert", 0
			case 3:
				key, code = "delete", 0
			case 4, 8:
				key, code = "end", 17
			case 5:
				key, code = "page_up", 15
			case 6:
				key, code = "page_down", 14
			case 11, 12, 13, 14, 15:
				key = fmt.Sprintf("f%d", nums[0]-10)
			case 17, 18, 19, 20, 21:
				key = fmt.Sprintf("f%d", nums[0]-11)
			default:
				return rtuiKeyEvent("unknown", 0, "", false, false, false)
			}
			shift, alt, ctrl := rtuiModifierBits(mod)
			return rtuiKeyEvent(key, code, "", shift, alt, ctrl)
		case 'P', 'Q', 'R', 'S':
			key := "f" + string(rune('1'+(final-'P')))
			shift, alt, ctrl := rtuiModifierBits(mod)
			return rtuiKeyEvent(key, 0, "", shift, alt, ctrl)
		case 'u':
			if len(nums) >= 1 && nums[0] > 0 && nums[0] < 0x110000 {
				shift, alt, ctrl := rtuiModifierBits(mod)
				ch := string(rune(nums[0]))
				return rtuiKeyEvent("char", nums[0], ch, shift, alt, ctrl)
			}
		}
		return rtuiKeyEvent("unknown", 0, "", false, false, false)
	case 'O':
		if len(seq) < 3 {
			return nil
		}
		final := seq[len(seq)-1]
		switch final {
		case 'A', 'B', 'C', 'D', 'H', 'F':
			key, code := "", 0
			switch final {
			case 'A':
				key, code = "up", 11
			case 'B':
				key, code = "down", 10
			case 'C':
				key, code = "right", 9
			case 'D':
				key, code = "left", 8
			case 'H':
				key, code = "home", 16
			case 'F':
				key, code = "end", 17
			}
			return rtuiKeyEvent(key, code, "", false, false, false)
		case 'P', 'Q', 'R', 'S':
			key := "f" + string(rune('1'+(final-'P')))
			return rtuiKeyEvent(key, 0, "", false, false, false)
		}
		return rtuiKeyEvent("unknown", 0, "", false, false, false)
	default:
		if seq[1] >= 0x20 && seq[1] < 0x7f {
			return rtuiKeyEvent("char", int(seq[1]), string(rune(seq[1])), false, true, false)
		}
		return rtuiKeyEvent("escape", 27, "", false, false, false)
	}
}

// rtuiParseOneInput parses at most one input event from buf.
// consumed=0, needMore=true means wait for more bytes unless flush is set.
// consumed>0 with ev=nil means an invalid byte was skipped.
func rtuiParseOneInput(buf []byte, flush bool) (ev map[string]any, consumed int, needMore bool) {
	if len(buf) == 0 {
		return nil, 0, false
	}
	if bytes.HasPrefix(buf, rtuiPasteStart) {
		rest := buf[len(rtuiPasteStart):]
		if idx := bytes.Index(rest, rtuiPasteEnd); idx >= 0 {
			text := string(rest[:idx])
			return map[string]any{"type": "paste", "text": text}, len(rtuiPasteStart) + idx + len(rtuiPasteEnd), false
		}
		if !flush {
			return nil, 0, true
		}
		return map[string]any{"type": "paste", "text": string(rest)}, len(buf), false
	}
	if len(buf) < len(rtuiPasteStart) && bytes.HasPrefix(rtuiPasteStart, buf) && !flush {
		return nil, 0, true
	}
	if buf[0] == 0x1b {
		if len(buf) == 1 {
			if !flush {
				return nil, 0, true
			}
			return rtuiKeyEvent("escape", 27, "", false, false, false), 1, false
		}
		// X10 mouse report: ESC [ M b x y
		if len(buf) >= 3 && buf[1] == '[' && buf[2] == 'M' {
			if len(buf) < 6 {
				if !flush {
					return nil, 0, true
				}
				return rtuiKeyEvent("escape", 27, "", false, false, false), 1, false
			}
			b, x, y := int(buf[3])-32, int(buf[4])-32, int(buf[5])-32
			ev := map[string]any{
				"type": "mouse", "row": y, "col": x, "button": (b & 3) + 1,
				"shift": b&4 != 0, "alt": b&8 != 0, "ctrl": b&16 != 0,
			}
			if b&64 != 0 {
				if b&1 == 0 {
					ev["action"] = "wheel_up"
				} else {
					ev["action"] = "wheel_down"
				}
				ev["button"] = 0
			} else if b&32 != 0 {
				ev["action"] = "move"
			} else if b&3 == 3 {
				ev["action"] = "release"
			} else {
				ev["action"] = "press"
			}
			return ev, 6, false
		}
		end := rtuiCompleteEscEnd(buf)
		if end < 0 {
			if !flush {
				return nil, 0, true
			}
			return rtuiKeyEvent("escape", 27, "", false, false, false), 1, false
		}
		return rtuiParseEscapeEvent(buf[:end]), end, false
	}
	b := buf[0]
	switch b {
	case 0x03:
		return rtuiKeyEvent("ctrl_c", 3, "", false, false, true), 1, false
	case 0x02:
		return rtuiKeyEvent("ctrl_b", 2, "", false, false, true), 1, false
	case 0x04:
		return rtuiKeyEvent("ctrl_d", 4, "", false, false, true), 1, false
	case 0x0c:
		return rtuiKeyEvent("ctrl_l", 12, "", false, false, true), 1, false
	case 0x09:
		return rtuiKeyEvent("tab", 7, "", false, false, false), 1, false
	case 0x0a, 0x0d:
		return rtuiKeyEvent("enter", 13, "", false, false, false), 1, false
	case 0x08, 0x7f:
		return rtuiKeyEvent("backspace", 127, "", false, false, false), 1, false
	}
	if b < 0x20 {
		name := "ctrl_" + string(rune('a'+int(b)-1))
		return rtuiKeyEvent(name, int(b), "", false, false, true), 1, false
	}
	if b < 0x7f {
		return rtuiKeyEvent("char", int(b), string(rune(b)), false, false, false), 1, false
	}
	if !utf8.FullRune(buf) && !flush {
		return nil, 0, true
	}
	r, size := utf8.DecodeRune(buf)
	if r == utf8.RuneError && size <= 1 {
		return nil, 1, false
	}
	return rtuiKeyEvent("char", int(r), string(r), false, false, false), size, false
}
