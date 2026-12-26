package main

import (
	"bytes"
	"errors"
	"fmt"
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
	role := w.styleRole
	if !w.enabled {
		role = "disabled"
	} else if w.kind == "button" {
		if focused {
			role = "button_focus"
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
	hit := s.widgetAtLocked(x, y)
	if hit == nil || hit == s.root || !hit.enabled || hit.hidden {
		return ev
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
	newRunes := append(runes[:lo], runes[hi:]...)
	w.text = string(newRunes)
	w.inputCursor = lo
	w.inputSelect = -1
	return true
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
	if text == "" && w.inputSelect < 0 {
		return false
	}
	changed := rtuiInputDeleteSelection(w)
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
	case "ctrl_s":
		s.renderDirty = true
		return map[string]any{"type": "submit", "widget": w.id, "value": w.text, "text": w.text}, true
	case "escape":
		return map[string]any{"type": "cancel", "widget": w.id, "value": w.text, "text": w.text}, true
	}
	return ev, false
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
	if sv == nil || sv.kind != "scroll_view" {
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
		if p.kind == "scroll_view" {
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
	case "scroll_view":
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
		return rtuiInputCursorEvent(hit), true
	case "text_area":
		content := hit.contentRect(s.theme)
		lines := strings.Split(hit.text, "\n")
		line := hit.scroll + (y - content.y)
		if line < 0 {
			line = 0
		}
		if line >= len(lines) {
			line = len(lines) - 1
		}
		displayCol := hit.scrollX + (x - content.x)
		runeCol := rtuiTextDisplayColToRune(lines[line], displayCol)
		pos := rtuiTextAreaCursorLineCol(hit.text, line, runeCol)
		if rtuiInputMoveCursor(hit, pos, false) {
			s.renderDirty = true
		}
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
	case "scroll_view":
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
