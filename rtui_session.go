package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

type rtuiTerminal interface {
	size() (int, int, error)
	write([]byte) error
	enterRaw() error
	leaveRaw() error
	enterAlt() error
	leaveAlt() error
	enableMouse() error
	disableMouse() error
	hideCursor() error
	showCursor() error
}

type rtuiRealTerminal struct {
	raw          bool
	alt          bool
	mouse        bool
	cursorHidden bool
	platform     rtuiTerminalPlatformState
}

func newRTUIRealTerminal() *rtuiRealTerminal {
	return &rtuiRealTerminal{}
}

func (t *rtuiRealTerminal) size() (int, int, error) {
	w, h, err := GetSize(1)
	if err != nil {
		return 0, 0, fmt.Errorf("rtui: cannot determine terminal size: %w", err)
	}
	if w <= 0 || h <= 0 {
		return 0, 0, fmt.Errorf("rtui: invalid terminal size %dx%d", w, h)
	}
	return w, h, nil
}

func (t *rtuiRealTerminal) write(p []byte) error {
	for len(p) > 0 {
		n, err := os.Stdout.Write(p)
		if err != nil {
			return err
		}
		if n <= 0 {
			return errors.New("rtui: short terminal write")
		}
		p = p[n:]
	}
	return nil
}

type rtuiLayoutSnapshot struct {
	parentID    int
	childIDs    []int
	floating    bool
	floatX      int
	floatY      int
	floatW      int
	floatH      int
	floatZ      int
	tileBreak   bool
	tileH       int
	tileW       float64
	tileSpan    int
	flex        float64
	width       int
	height      int
	splitRatios []float64
}

type rtuiSession struct {
	mu                  sync.Mutex
	term                rtuiTerminal
	renderer            *rtuiRenderer
	theme               *rtuiTheme
	root                *rtuiWidget
	widgets             map[int]*rtuiWidget
	nextWidgetID        int
	widgetMode          bool
	renderDirty         bool
	focusID             int
	modalPrevFocus      map[int]int
	inputBuf            []byte
	partialSince        time.Time
	queueMu             sync.Mutex
	updates             []rtuiWidgetUpdate
	events              []map[string]any
	notifyCh            chan struct{}
	closedCh            chan struct{}
	queueClosed         bool
	pollGate            chan struct{}
	raw                 bool
	alt                 bool
	mouse               bool
	cursorHidden        bool
	suspended           bool
	closed              bool
	clipboard           string
	dragWidgetID        int
	hoverID             int
	pressedID           int
	syncOutput          bool
	keyBindings         map[string]string
	lastClickID         int
	lastClickSig        string
	lastClickTime       time.Time
	itemDragArmed       bool
	itemDragActive      bool
	itemDragSourceID    int
	itemDragSourceIndex int
	itemDragStartX      int
	itemDragStartY      int
	itemDragType        string
	itemDragBase        map[string]any
	itemDragTargetID    int
	itemDragTargetIdx   int
	itemDragTargetItem  any
	itemDragZone        string
	itemDragSourceRect  rtuiRect
	itemDragTargetRect  rtuiRect
	mouseX              int
	mouseY              int
	tooltipHoverID      int
	tooltipHoverText    string
	tooltipSince        time.Time
	tooltipWidgetID     int
	tooltipText         string
	scrollDragWidgetID  int
	scrollDragStartY    int
	scrollDragStartOff  int
	scrollDragThumbTop  int
	scrollDragThumbLen  int
	scrollDragTrackH    int
	scrollDragActive    bool
	layoutSnapshot      map[int]rtuiLayoutSnapshot
	snapshotOp          string
	clearEffects        []rtuiRenderClearEffect
	lastAnimFrame       time.Time
	resizeWidgetID      int
	resizeDivider       int
	resizeStartX        int
	resizeStartY        int
	resizeBase          []int
	resizeTileAxis      string
	resizeTileRow       int
	resizeFloatPanelID  int
	resizeFloatEdge     string
	moveWidgetID        int
	moveChildID         int
	moveChildIndex      int
	moveTargetWidgetID  int
	moveTargetIdx       int
	moveTargetChildID   int
	moveDropEdge        int
	moveStartX          int
	moveStartY          int
	moveStartRect       rtuiRect
	moveFloatPending    bool
	tableResizeWidgetID int
	tableResizeColumn   int
	tableResizeStartX   int
	tableResizeBase     []int
}

var (
	rtuiGlobalMu    sync.Mutex
	rtuiActive      *rtuiSession
	rtuiLifecycleMu sync.Mutex
)

var errRTUINotOpen = errors.New("rtui session is not open")
var errRTUIAlreadyOpen = errors.New("rtui session is already open")

func rtuiOpenWithTerminal(term rtuiTerminal) error {
	if term == nil {
		return errors.New("rtui: nil terminal")
	}
	rtuiLifecycleMu.Lock()
	defer rtuiLifecycleMu.Unlock()
	rtuiGlobalMu.Lock()
	active := rtuiActive
	rtuiGlobalMu.Unlock()
	if active != nil {
		return errRTUIAlreadyOpen
	}
	w, h, err := term.size()
	if err != nil {
		return err
	}
	if w <= 0 || h <= 0 {
		return fmt.Errorf("rtui: invalid terminal size %dx%d", w, h)
	}
	s := &rtuiSession{
		term: term, renderer: newRTUIRenderer(w, h), theme: defaultRTUITheme(),
		focusID: -1, modalPrevFocus: make(map[int]int),
		notifyCh: make(chan struct{}), closedCh: make(chan struct{}),
		pollGate: make(chan struct{}, 1),
	}
	s.pollGate <- struct{}{}
	s.ensureRootLocked()
	if err := term.enterRaw(); err != nil {
		return fmt.Errorf("rtui: enter raw mode: %w", err)
	}
	s.raw = true
	if err := term.enterAlt(); err != nil {
		_ = s.closeLocked()
		return fmt.Errorf("rtui: enter alternate screen: %w", err)
	}
	s.alt = true
	if err := term.hideCursor(); err != nil {
		_ = s.closeLocked()
		return fmt.Errorf("rtui: hide cursor: %w", err)
	}
	s.cursorHidden = true
	if err := term.enableMouse(); err != nil {
		_ = s.closeLocked()
		return fmt.Errorf("rtui: enable mouse reporting: %w", err)
	}
	s.mouse = true
	rtuiGlobalMu.Lock()
	rtuiActive = s
	rtuiGlobalMu.Unlock()
	return nil
}

func rtuiOpen() error {
	return rtuiOpenWithTerminal(newRTUIRealTerminal())
}

func (s *rtuiSession) closeLocked() error {
	if s == nil || s.closed {
		return nil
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
	atlock.Lock()
	row = 1
	col = 1
	atlock.Unlock()
	s.closed = true
	s.closeQueues()
	s.renderer = nil
	s.root = nil
	s.widgets = nil
	s.theme = nil
	s.widgetMode = false
	s.modalPrevFocus = nil
	s.suspended = false
	return firstErr
}

func rtuiCloseSession() error {
	rtuiLifecycleMu.Lock()
	defer rtuiLifecycleMu.Unlock()
	rtuiGlobalMu.Lock()
	s := rtuiActive
	rtuiGlobalMu.Unlock()
	if s == nil {
		return nil
	}
	s.mu.Lock()
	err := s.closeLocked()
	s.mu.Unlock()
	rtuiGlobalMu.Lock()
	if rtuiActive == s {
		rtuiActive = nil
	}
	rtuiGlobalMu.Unlock()
	return err
}

func rtuiRestoreAtExit() {
	rtuiLifecycleMu.Lock()
	defer rtuiLifecycleMu.Unlock()
	rtuiGlobalMu.Lock()
	s := rtuiActive
	rtuiGlobalMu.Unlock()
	if s == nil {
		return
	}
	s.mu.Lock()
	_ = s.closeLocked()
	s.mu.Unlock()
	rtuiGlobalMu.Lock()
	if rtuiActive == s {
		rtuiActive = nil
	}
	rtuiGlobalMu.Unlock()
}

func rtuiWithSession(fn func(*rtuiSession) error) error {
	rtuiGlobalMu.Lock()
	s := rtuiActive
	rtuiGlobalMu.Unlock()
	if s == nil {
		return errRTUINotOpen
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errRTUINotOpen
	}
	return fn(s)
}

func (s *rtuiSession) refreshSizeLocked() error {
	w, h, err := s.term.size()
	if err != nil {
		return err
	}
	if w <= 0 || h <= 0 {
		return fmt.Errorf("rtui: invalid terminal size %dx%d", w, h)
	}
	if w != s.renderer.width || h != s.renderer.height {
		s.renderer.resize(w, h)
	}
	return nil
}

func rtuiSessionSize() (int, int, error) {
	var w, h int
	err := rtuiWithSession(func(s *rtuiSession) error {
		if err := s.refreshSizeLocked(); err != nil {
			return err
		}
		w, h = s.renderer.width, s.renderer.height
		return nil
	})
	return w, h, err
}

func rtuiSessionClear() error {
	return rtuiWithSession(func(s *rtuiSession) error {
		if err := s.refreshSizeLocked(); err != nil {
			return err
		}
		s.renderer.clear()
		s.renderDirty = true
		return nil
	})
}

func rtuiSessionInvalidate() error {
	return rtuiWithSession(func(s *rtuiSession) error {
		s.renderer.invalidate()
		s.renderDirty = true
		return nil
	})
}

func rtuiSessionPut(row, col int, text string) (int, error) {
	var placed int
	err := rtuiWithSession(func(s *rtuiSession) error {
		if err := s.refreshSizeLocked(); err != nil {
			return err
		}
		placed = s.renderer.putText(row-1, col-1, text)
		s.renderDirty = true
		return nil
	})
	return placed, err
}

func (s *rtuiSession) clearMoveStateLocked() {
	s.moveWidgetID = 0
	s.moveChildID = 0
	s.moveChildIndex = -1
	s.moveTargetWidgetID = 0
	s.moveTargetIdx = 0
	s.moveTargetChildID = 0
	s.moveDropEdge = 0
	s.moveStartX = 0
	s.moveStartY = 0
	s.moveStartRect = rtuiRect{}
	s.moveFloatPending = false
}

func (s *rtuiSession) clearTableResizeLocked() {
	s.tableResizeWidgetID = 0
	s.tableResizeColumn = -1
	s.tableResizeStartX = 0
	s.tableResizeBase = nil
}

func (s *rtuiSession) hideTooltipLocked() {
	if s.tooltipText != "" || s.tooltipHoverID != 0 || s.tooltipHoverText != "" || !s.tooltipSince.IsZero() {
		s.tooltipHoverID = 0
		s.tooltipHoverText = ""
		s.tooltipSince = time.Time{}
		s.tooltipWidgetID = 0
		s.tooltipText = ""
		s.renderDirty = true
	}
}

func (s *rtuiSession) rootReducedMotionLocked() bool {
	return s.root != nil && s.root.reducedMotion
}

func (s *rtuiSession) effectFrameIntervalLocked() time.Duration {
	fps := 30
	if s.root != nil && s.root.effectFps > 0 {
		fps = s.root.effectFps
	}
	for _, w := range s.widgets {
		if w != nil && w.effectActive && w.effectFps > 0 && w.effectFps < fps {
			fps = w.effectFps
		}
	}
	if fps < 1 {
		fps = 1
	}
	if fps > 120 {
		fps = 120
	}
	return time.Second / time.Duration(fps)
}

func (s *rtuiSession) tickTooltipLocked(now time.Time) bool {
	w := s.widgets[s.hoverID]
	if w == nil || w == s.root || !w.enabled || w.hidden || s.activeMenubarLocked() != nil || s.itemDragActive || s.itemDragArmed || s.moveWidgetID != 0 || s.resizeWidgetID != 0 || s.tableResizeWidgetID != 0 || s.scrollDragActive {
		if s.tooltipText != "" || s.tooltipHoverID != 0 || s.tooltipHoverText != "" || !s.tooltipSince.IsZero() {
			s.hideTooltipLocked()
			return true
		}
		return false
	}
	text := s.tooltipForWidgetAtLocked(w, s.mouseX, s.mouseY)
	if text == "" {
		if s.tooltipText != "" || s.tooltipHoverID != 0 || s.tooltipHoverText != "" || !s.tooltipSince.IsZero() {
			s.hideTooltipLocked()
			return true
		}
		return false
	}
	if s.tooltipHoverID != w.id || s.tooltipHoverText != text {
		s.tooltipHoverID = w.id
		s.tooltipHoverText = text
		s.tooltipSince = now
		if s.tooltipText != "" {
			s.tooltipText = ""
			s.tooltipWidgetID = 0
			s.renderDirty = true
		}
	}
	delay := 500
	if s.root != nil && s.root.tooltipDelayMs >= 0 {
		delay = s.root.tooltipDelayMs
	}
	if s.tooltipText == "" && (delay == 0 || now.Sub(s.tooltipSince) >= time.Duration(delay)*time.Millisecond) {
		s.tooltipText = text
		s.tooltipWidgetID = w.id
		s.renderDirty = true
		return true
	}
	return false
}

func (s *rtuiSession) saveLayoutSnapshotLocked(op string) {
	snapshot := make(map[int]rtuiLayoutSnapshot, len(s.widgets))
	for _, w := range s.widgets {
		if w == nil {
			continue
		}
		parentID := -1
		if w.parent != nil {
			parentID = w.parent.id
		}
		ids := make([]int, len(w.children))
		for i, ch := range w.children {
			if ch != nil {
				ids[i] = ch.id
			}
		}
		snapshot[w.id] = rtuiLayoutSnapshot{
			parentID: parentID, childIDs: ids,
			floating: w.floating, floatX: w.floatX, floatY: w.floatY,
			floatW: w.floatWidth, floatH: w.floatHeight, floatZ: w.floatZ,
			tileBreak: w.tileBreak, tileH: w.tileRowHeight, tileW: w.tileRowWeight,
			tileSpan: w.tileRowSpan, flex: w.flex, width: w.width, height: w.height,
			splitRatios: append([]float64(nil), w.splitRatios...),
		}
	}
	s.layoutSnapshot = snapshot
	s.snapshotOp = op
}

func (s *rtuiSession) restoreLayoutSnapshotLocked() bool {
	if len(s.layoutSnapshot) == 0 {
		return false
	}
	for id, snap := range s.layoutSnapshot {
		w := s.widgets[id]
		if w == nil {
			continue
		}
		w.floating = snap.floating
		w.floatX, w.floatY = snap.floatX, snap.floatY
		w.floatWidth, w.floatHeight, w.floatZ = snap.floatW, snap.floatH, snap.floatZ
		w.tileBreak, w.tileRowHeight, w.tileRowWeight = snap.tileBreak, snap.tileH, snap.tileW
		w.tileRowSpan = snap.tileSpan
		w.flex, w.width, w.height = snap.flex, snap.width, snap.height
		w.splitRatios = append([]float64(nil), snap.splitRatios...)
		if snap.parentID >= 0 {
			if parent := s.widgets[snap.parentID]; parent != nil {
				w.parent = parent
			}
		}
	}
	for id, snap := range s.layoutSnapshot {
		w := s.widgets[id]
		if w == nil {
			continue
		}
		children := make([]*rtuiWidget, 0, len(snap.childIDs))
		for _, cid := range snap.childIDs {
			if ch := s.widgets[cid]; ch != nil {
				children = append(children, ch)
			}
		}
		w.children = children
	}
	s.layoutSnapshot = nil
	s.snapshotOp = ""
	s.renderDirty = true
	return true
}

func (s *rtuiSession) tickEffectsLocked(now time.Time) bool {
	dirty := false
	active := false
	reduced := s.rootReducedMotionLocked()
	for _, w := range s.widgets {
		if w == nil || !w.effectActive {
			continue
		}
		dur := w.effectMs
		if dur <= 0 {
			dur = 300
		}
		elapsed := now.Sub(w.effectStart).Milliseconds()
		if reduced || (!w.effectLoop && elapsed >= int64(dur)) {
			w.effectActive = false
			dirty = true
			s.enqueueEventLocked(map[string]any{
				"type": "effect_end", "widget": w.id, "effect": w.effect,
				"reduced_motion": reduced,
			})
			continue
		}
		active = true
	}
	kept := s.clearEffects[:0]
	for _, eff := range s.clearEffects {
		dur := eff.durationMs
		if dur <= 0 {
			dur = 300
		}
		if reduced || now.Sub(eff.start).Milliseconds() >= int64(dur) {
			dirty = true
			s.enqueueEventLocked(map[string]any{
				"type": "effect_end", "widget": eff.widgetID, "effect": eff.kind, "clear": true,
			})
			continue
		}
		active = true
		kept = append(kept, eff)
	}
	s.clearEffects = kept
	if active {
		interval := s.effectFrameIntervalLocked()
		if s.lastAnimFrame.IsZero() || now.Sub(s.lastAnimFrame) >= interval {
			s.lastAnimFrame = now
			dirty = true
		}
	} else {
		s.lastAnimFrame = time.Time{}
	}
	return dirty
}

func (s *rtuiSession) renderLocked() error {
	if s.suspended {
		return errors.New("rtui session is suspended")
	}
	if err := s.refreshSizeLocked(); err != nil {
		return err
	}
	s.drainPendingUpdatesLocked()
	if s.widgetMode {
		s.ensureFocusLocked()
		now := time.Now()
		s.tickTooltipLocked(now)
		s.renderer.focusID = s.focusID
		s.renderer.hoverID = s.hoverID
		s.renderer.pressedID = s.pressedID
		s.renderer.moveChildID = 0
		s.renderer.moveTargetChildID = 0
		s.renderer.moveDropEdge = 0
		s.renderer.tableResizeID = s.tableResizeWidgetID
		s.renderer.tableResizeCol = s.tableResizeColumn
		s.renderer.dragSourceRect = rtuiRect{}
		s.renderer.dragTargetRect = rtuiRect{}
		s.renderer.dragGhostText = ""
		s.renderer.dragGhostX = s.mouseX
		s.renderer.dragGhostY = s.mouseY
		s.renderer.tooltipText = s.tooltipText
		s.renderer.tooltipX = s.mouseX
		s.renderer.tooltipY = s.mouseY
		s.renderer.tooltipRole = "tooltip"
		s.renderer.tooltipBorderRole = "tooltip_border"
		if s.tooltipWidgetID != 0 {
			if tw := s.widgets[s.tooltipWidgetID]; tw != nil {
				s.renderer.tooltipRole = tw.tooltipRole
				s.renderer.tooltipBorderRole = tw.tooltipBorderRole
			}
		}
		if s.itemDragActive {
			s.renderer.dragSourceRect = s.itemDragSourceRect
			s.renderer.dragTargetRect = s.itemDragTargetRect
			if src := s.widgets[s.itemDragSourceID]; src != nil && src.dragGhost {
				s.renderer.dragGhostText = rtuiDragGhostText(s.itemDragBase)
			}
		}
		s.renderer.translateX = 0
		s.renderer.translateY = 0
		s.renderer.effectNow = now
		s.renderer.clearEffects = append([]rtuiRenderClearEffect(nil), s.clearEffects...)
		if s.moveWidgetID != 0 && s.moveChildID != 0 {
			if moved, ok := s.widgets[s.moveChildID]; ok && moved != nil {
				s.renderer.moveChildID = moved.id
				if s.moveTargetChildID != 0 && s.moveTargetChildID != moved.id {
					s.renderer.moveTargetChildID = s.moveTargetChildID
					s.renderer.moveDropEdge = s.moveDropEdge
				}
			}
		}
		s.renderer.clear()
		s.root.rect = rtuiRect{x: 0, y: 0, w: s.renderer.width, h: s.renderer.height}
		rtuiLayoutWidget(s.root, s.theme)
		s.renderer.drawWidgetTree(s.root, s.theme, rtuiRect{x: 0, y: 0, w: s.renderer.width, h: s.renderer.height})
		s.renderer.drawClearEffects(s.theme)
		s.renderer.drawDragOverlays(s.theme)
		if mb := s.activeMenubarLocked(); mb != nil {
			s.renderer.drawMenubarOverlay(mb, s.theme, rtuiRect{x: 0, y: 0, w: s.renderer.width, h: s.renderer.height})
		}
		s.renderer.drawTooltip(s.theme)
	}
	writeFrame := func(p []byte) error {
		if !s.syncOutput {
			return s.term.write(p)
		}
		if err := s.term.write([]byte("\x1b[?2026h")); err != nil {
			return err
		}
		if err := s.term.write(p); err != nil {
			return err
		}
		return s.term.write([]byte("\x1b[?2026l"))
	}
	if err := s.renderer.renderFrame(writeFrame); err != nil {
		return err
	}
	s.renderDirty = false
	return nil
}

func (s *rtuiSession) renderIfDirtyLocked() error {
	if !s.renderDirty {
		return nil
	}
	return s.renderLocked()
}

func rtuiSessionRender() error {
	return rtuiWithSession(func(s *rtuiSession) error {
		return s.renderLocked()
	})
}

func rtuiSessionThemeDefault() error {
	return rtuiWithSession(func(s *rtuiSession) error {
		s.theme = defaultRTUITheme()
		s.renderDirty = true
		s.renderer.invalidate()
		return nil
	})
}

func rtuiSessionThemeSet(m map[string]any) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		theme, err := rtuiBuildTheme(m)
		if err != nil {
			return err
		}
		s.theme = theme
		s.renderDirty = true
		s.renderer.invalidate()
		return nil
	})
}

func rtuiSessionThemeGet() (map[string]any, error) {
	var out map[string]any
	err := rtuiWithSession(func(s *rtuiSession) error {
		out = s.theme.toMap()
		return nil
	})
	return out, err
}

func rtuiSessionCreateWidget(kind string) (int, error) {
	var id int
	err := rtuiWithSession(func(s *rtuiSession) error {
		var err error
		id, err = s.createWidgetLocked(kind)
		return err
	})
	return id, err
}

// applyWidgetUpdateLocked applies one widget option update and performs the
// shared post-update processing used by both rt::set and asynchronous updates.
// The caller must hold s.mu.
func (s *rtuiSession) applyWidgetUpdateLocked(w *rtuiWidget, opts map[string]any) error {
	beforeTop := s.activeModalLocked()
	wasFileSelector := w.kind == "file_selector"
	oldPath := w.path
	oldSelected := w.selected
	wasResizable := w.resizable
	wasFloating := w.floating
	wasHidden := w.hidden
	if err := w.applyOptions(opts, s.theme); err != nil {
		return err
	}
	if rtuiMenuFilterable(w) {
		rtuiMenuEnsureFilterSelection(w)
	}
	if _, ok := opts["effect"]; ok {
		if w.effect != "" && w.effect != "none" && !s.rootReducedMotionLocked() {
			w.effectActive = true
			w.effectStart = time.Now()
		} else {
			w.effectActive = false
		}
	}
	if !wasHidden && w.hidden && w.effect != "" && w.effect != "none" && w.rect.w > 0 && w.rect.h > 0 && !s.rootReducedMotionLocked() {
		dur := w.effectMs
		if dur <= 0 {
			dur = 300
		}
		s.clearEffects = append(s.clearEffects, rtuiRenderClearEffect{
			widgetID: w.id, rect: w.rect, kind: w.effect, dir: w.effectDir, easing: w.effectEasing,
			styleRole: w.styleRole, start: time.Now(), durationMs: dur,
		})
	}
	if wasHidden && !w.hidden && w.effect != "" && w.effect != "none" && !s.rootReducedMotionLocked() {
		w.effectActive = true
		w.effectStart = time.Now()
	}
	if !wasFloating && w.floating {
		if _, ok := opts["float_z"]; !ok {
			w.floatZ = rtuiPanelNextFloatZ(w.parent)
		}
		if w.parent != nil && w.parent.kind == "panel_area" && w.rect.w > 0 && w.rect.h > 0 {
			content := w.parent.contentRect(s.theme)
			if _, ok := opts["float_x"]; !ok {
				w.floatX = w.rect.x - content.x + 1
			}
			if _, ok := opts["float_y"]; !ok {
				w.floatY = w.rect.y - content.y + 1
			}
			if _, ok := opts["float_width"]; !ok {
				w.floatWidth = w.rect.w
			}
			if _, ok := opts["float_height"]; !ok {
				w.floatHeight = w.rect.h
			}
		}
	} else if wasFloating && !w.floating {
		w.tileBreak = true
	}
	if w.kind == "splitter" {
		if !wasResizable && w.resizable {
			if _, hasRatios := opts["ratios"]; !hasRatios {
				rtuiSplitSyncRatiosFromGeometry(w, s.theme)
			}
		}
	}
	if !w.resizable && s.resizeWidgetID == w.id {
		s.resizeWidgetID = 0
		s.resizeBase = nil
	}
	if !w.reorderable && (s.moveWidgetID == w.id || s.moveTargetWidgetID == w.id) {
		s.clearMoveStateLocked()
	}
	if s.resizeFloatPanelID == w.id && (!w.floating || w.hidden) {
		s.resizeWidgetID = 0
		s.resizeBase = nil
		s.resizeTileAxis = ""
		s.resizeTileRow = 0
		s.resizeFloatPanelID = 0
		s.resizeFloatEdge = ""
	}
	if s.tableResizeWidgetID == w.id && (!w.resizableColumns || w.hidden) {
		if len(s.tableResizeBase) > 0 {
			w.columnWidths = append([]int(nil), s.tableResizeBase...)
			w.cachedColumnWidths = nil
		}
		s.clearTableResizeLocked()
	}
	if wasFileSelector {
		if oldPath != w.path {
			w.selected = 0
			w.scroll = 0
		}
		rtuiFileSelectorRefresh(w)
	}
	if w.kind == "table" && w.selected != oldSelected {
		rtuiTableEnsureSelectedVisible(w, w.contentRect(s.theme).h)
	}
	if w.kind == "tree" {
		_, hasItems := opts["items"]
		if w.selected != oldSelected || hasItems {
			rtuiTreeEnsureSelectedVisible(w, w.contentRect(s.theme).h)
		}
	}
	if (w.kind == "radio_group" || w.kind == "select_list" || w.kind == "checkbox_group") && w.selected != oldSelected {
		rtuiListEnsureSelectedVisible(w, w.contentRect(s.theme).h)
	}
	if w.kind == "fuzzy_selector" || w.kind == "command_palette" {
		_, hasText := opts["text"]
		_, hasItems := opts["items"]
		if w.selected != oldSelected || hasText || hasItems {
			rtuiFuzzyEnsureSelectedVisible(w, rtuiFuzzyListHeight(w.contentRect(s.theme)))
		}
	}
	if w.kind == "menubar" {
		if w.hidden || !w.enabled {
			w.open = false
			w.menuPath = nil
		} else if w.open {
			rtuiMenuEnsureState(w)
		}
	}
	s.afterModalChangeLocked(beforeTop)
	s.widgetMode = true
	s.renderDirty = true
	return nil
}

func rtuiSessionSetWidget(handle int, opts map[string]any) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		w, err := s.findWidgetLocked(handle)
		if err != nil {
			return err
		}
		return s.applyWidgetUpdateLocked(w, opts)
	})
}

func rtuiSessionGetWidget(handle int) (map[string]any, error) {
	var out map[string]any
	err := rtuiWithSession(func(s *rtuiSession) error {
		if err := s.refreshSizeLocked(); err != nil {
			return err
		}
		s.drainPendingUpdatesLocked()
		w, err := s.findWidgetLocked(handle)
		if err != nil {
			return err
		}
		s.ensureFocusLocked()
		s.root.rect = rtuiRect{x: 0, y: 0, w: s.renderer.width, h: s.renderer.height}
		rtuiLayoutWidget(s.root, s.theme)
		out = w.optionsMap()
		out["focused"] = s.focusID == w.id
		return nil
	})
	return out, err
}

func rtuiSessionAddWidget(parent, child int) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		return s.addWidgetLocked(parent, child)
	})
}

func rtuiSessionRemoveWidget(handle int) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		return s.removeWidgetLocked(handle)
	})
}

func rtuiClipboardOSC52(text string) []byte {
	if text == "" {
		return nil
	}
	enc := base64.StdEncoding.EncodeToString([]byte(text))
	return []byte("\x1b]52;c;" + enc + "\x07")
}

func (s *rtuiSession) setClipboardLocked(text string) {
	s.clipboard = text
	if s.term != nil {
		if seq := rtuiClipboardOSC52(text); len(seq) > 0 {
			_ = s.term.write(seq)
		}
	}
}

func rtuiSessionClipboardSet(text string) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		s.setClipboardLocked(text)
		return nil
	})
}

func rtuiSessionClipboardGet() (string, error) {
	var out string
	err := rtuiWithSession(func(s *rtuiSession) error {
		out = s.clipboard
		return nil
	})
	return out, err
}

func rtuiSessionBindKey(spec, action string) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		spec = strings.TrimSpace(spec)
		action = strings.TrimSpace(action)
		if spec == "" || action == "" {
			return errors.New("bind_key requires non-empty key and action")
		}
		if s.keyBindings == nil {
			s.keyBindings = make(map[string]string)
		}
		s.keyBindings[spec] = action
		return nil
	})
}

func rtuiSessionUnbindKey(spec string) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		if s.keyBindings != nil {
			delete(s.keyBindings, spec)
		}
		return nil
	})
}

func rtuiSessionSetSynchronizedOutput(enabled bool) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		s.syncOutput = enabled
		return nil
	})
}

func rtuiSessionSetTitle(title string) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		if s.term == nil {
			return nil
		}
		safe := rtuiSanitizeSingleLine(title)
		return s.term.write([]byte("\x1b]0;" + safe + "\x07"))
	})
}

func rtuiSessionNotify(title, body string) error {
	return rtuiWithSession(func(s *rtuiSession) error {
		if s.term == nil {
			return nil
		}
		safeTitle := rtuiSanitizeSingleLine(title)
		safeBody := rtuiSanitizeSingleLine(body)
		msg := safeTitle
		if safeBody != "" {
			if msg != "" {
				msg += ": "
			}
			msg += safeBody
		}
		return s.term.write([]byte("\x1b]9;" + msg + "\x07"))
	})
}

func rtuiSessionActive() bool {
	rtuiGlobalMu.Lock()
	active := rtuiActive != nil
	rtuiGlobalMu.Unlock()
	return active
}

const (
	rtuiMaxQueuedUpdates = 256
	rtuiMaxQueuedEvents  = 256
)

type rtuiWidgetUpdate struct {
	handle int
	opts   map[string]any
}

func rtuiActiveSession() *rtuiSession {
	rtuiGlobalMu.Lock()
	s := rtuiActive
	rtuiGlobalMu.Unlock()
	return s
}

func (s *rtuiSession) queueNotifyLocked() {
	if s.notifyCh == nil || s.queueClosed {
		return
	}
	close(s.notifyCh)
	s.notifyCh = make(chan struct{})
}

func (s *rtuiSession) closeQueues() {
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	if s.queueClosed {
		return
	}
	s.queueClosed = true
	s.updates = nil
	s.events = nil
	if s.notifyCh != nil {
		close(s.notifyCh)
	}
	if s.closedCh != nil {
		close(s.closedCh)
	}
}

func rtuiCloneValue(v any) (any, error) {
	switch x := v.(type) {
	case nil, string, bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return x, nil
	case map[string]any:
		return rtuiCloneOptionsMap(x)
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			cloned, err := rtuiCloneValue(item)
			if err != nil {
				return nil, err
			}
			out[i] = cloned
		}
		return out, nil
	case []string:
		out := make([]string, len(x))
		copy(out, x)
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported queued value type %T", v)
	}
}

func rtuiCloneOptionsMap(m map[string]any) (map[string]any, error) {
	if m == nil {
		return nil, errors.New("options map cannot be nil")
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		cloned, err := rtuiCloneValue(v)
		if err != nil {
			return nil, fmt.Errorf("option %q: %w", k, err)
		}
		out[k] = cloned
	}
	return out, nil
}

// drainPendingUpdatesLocked applies queued asynchronous widget updates while
// the caller holds s.mu. Stale updates for destroyed widgets are ignored;
// application failures for live widgets are reported as update_error events.
func (s *rtuiSession) drainPendingUpdatesLocked() bool {
	s.queueMu.Lock()
	if len(s.updates) == 0 {
		s.queueMu.Unlock()
		return false
	}
	updates := s.updates
	s.updates = nil
	s.queueNotifyLocked()
	s.queueMu.Unlock()

	changed := false
	for _, update := range updates {
		w, err := s.findWidgetLocked(update.handle)
		if err != nil {
			continue
		}
		if err := s.applyWidgetUpdateLocked(w, update.opts); err != nil {
			s.enqueueEventLocked(map[string]any{
				"type":   "update_error",
				"widget": update.handle,
				"error":  err.Error(),
			})
			continue
		}
		changed = true
	}
	return changed
}

func (s *rtuiSession) queueWaitChan() <-chan struct{} {
	s.queueMu.Lock()
	ch := s.notifyCh
	s.queueMu.Unlock()
	return ch
}

func (s *rtuiSession) enqueueEventLocked(ev map[string]any) bool {
	if ev == nil {
		return false
	}
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	if s.queueClosed {
		return false
	}
	if len(s.events) >= rtuiMaxQueuedEvents {
		// Keep the newest event (especially update_error/focus events) by
		// evicting the oldest queued event rather than silently dropping it.
		copy(s.events, s.events[1:])
		s.events[len(s.events)-1] = ev
		s.queueNotifyLocked()
		return true
	}
	s.events = append(s.events, ev)
	s.queueNotifyLocked()
	return true
}

func (s *rtuiSession) popQueuedEvent() (map[string]any, bool) {
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	if len(s.events) == 0 {
		return nil, false
	}
	ev := s.events[0]
	s.events[0] = nil
	s.events = s.events[1:]
	if len(s.events) == 0 {
		s.events = nil
	}
	s.queueNotifyLocked()
	return ev, true
}

func (s *rtuiSession) submitUpdate(handle int, opts map[string]any, timeoutMs int) error {
	if s == nil {
		return errRTUINotOpen
	}
	cloned, err := rtuiCloneOptionsMap(opts)
	if err != nil {
		return err
	}
	// Validate against the live widget/theme without mutating state.
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return errRTUINotOpen
	}
	w, err := s.findWidgetLocked(handle)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	check := *w
	if err := check.applyOptions(cloned, s.theme); err != nil {
		s.mu.Unlock()
		return err
	}
	s.mu.Unlock()

	ctx := currentTaskContext()
	var deadline time.Time
	if timeoutMs > 0 {
		deadline = time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	}
	for {
		s.queueMu.Lock()
		if s.queueClosed {
			s.queueMu.Unlock()
			return errors.New("rtui session is closed")
		}
		// Coalesce replaceable state updates for the same widget.
		for i := range s.updates {
			if s.updates[i].handle == handle {
				if s.updates[i].opts == nil {
					s.updates[i].opts = make(map[string]any)
				}
				for k, v := range cloned {
					s.updates[i].opts[k] = v
				}
				s.queueNotifyLocked()
				s.queueMu.Unlock()
				return nil
			}
		}
		if len(s.updates) < rtuiMaxQueuedUpdates {
			s.updates = append(s.updates, rtuiWidgetUpdate{handle: handle, opts: cloned})
			s.queueNotifyLocked()
			s.queueMu.Unlock()
			return nil
		}
		waitCh := s.notifyCh
		s.queueMu.Unlock()

		if timeoutMs == 0 {
			return errors.New("rtui update queue is full")
		}
		var timerCh <-chan time.Time
		if timeoutMs > 0 {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return errors.New("rtui update queue is full")
			}
			// The shared initial timer may already have fired; use a fresh wait.
			t := time.NewTimer(remaining)
			timerCh = t.C
			select {
			case <-waitCh:
				t.Stop()
				continue
			case <-s.closedCh:
				t.Stop()
				return errors.New("rtui session is closed")
			case <-ctx.Done():
				t.Stop()
				return errors.New("rtui update submission cancelled")
			case <-timerCh:
				t.Stop()
				return errors.New("rtui update queue is full")
			}
		}
		select {
		case <-waitCh:
			continue
		case <-s.closedCh:
			return errors.New("rtui session is closed")
		case <-ctx.Done():
			return errors.New("rtui update submission cancelled")
		}
	}
}

func rtuiSessionSubmit(handle int, opts map[string]any, timeoutMs int) error {
	return rtuiActiveSession().submitUpdate(handle, opts, timeoutMs)
}

func (s *rtuiSession) postEvent(ev map[string]any, timeoutMs int) error {
	if s == nil {
		return errRTUINotOpen
	}
	cloned, err := rtuiCloneOptionsMap(ev)
	if err != nil {
		return err
	}
	typ, ok := cloned["type"].(string)
	if !ok || typ == "" {
		return errors.New("event map requires a non-empty string \"type\"")
	}
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return errRTUINotOpen
	}

	ctx := currentTaskContext()
	var deadline time.Time
	if timeoutMs > 0 {
		deadline = time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	}
	for {
		s.queueMu.Lock()
		if s.queueClosed {
			s.queueMu.Unlock()
			return errors.New("rtui session is closed")
		}
		if len(s.events) < rtuiMaxQueuedEvents {
			s.events = append(s.events, cloned)
			s.queueNotifyLocked()
			s.queueMu.Unlock()
			return nil
		}
		waitCh := s.notifyCh
		s.queueMu.Unlock()

		if timeoutMs == 0 {
			return errors.New("rtui event queue is full")
		}
		if timeoutMs > 0 {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return errors.New("rtui event queue is full")
			}
			t := time.NewTimer(remaining)
			select {
			case <-waitCh:
				t.Stop()
				continue
			case <-s.closedCh:
				t.Stop()
				return errors.New("rtui session is closed")
			case <-ctx.Done():
				t.Stop()
				return errors.New("rtui event submission cancelled")
			case <-t.C:
				t.Stop()
				return errors.New("rtui event queue is full")
			}
		}
		select {
		case <-waitCh:
			continue
		case <-s.closedCh:
			return errors.New("rtui session is closed")
		case <-ctx.Done():
			return errors.New("rtui event submission cancelled")
		}
	}
}

func rtuiSessionPostEvent(ev map[string]any, timeoutMs int) error {
	return rtuiActiveSession().postEvent(ev, timeoutMs)
}
