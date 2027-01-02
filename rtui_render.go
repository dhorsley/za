package main

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	rtuiColorIndexedFlag uint32 = 0x01000000
	rtuiColorRGBFlag     uint32 = 0x02000000

	rtuiTabWidth          = 8
	rtuiMaxGlyphRunes     = 32
	rtuiMaxGlyphBytes     = 128
	rtuiRenderInitBufSize = 4096
)

const (
	rtuiAttrBold uint16 = 1 << iota
	rtuiAttrDim
	rtuiAttrItalic
	rtuiAttrUnderline
	rtuiAttrBlink
	rtuiAttrReverse
	rtuiAttrHidden
	rtuiAttrCrossed
)

type rtuiCell struct {
	glyph string
	fg    uint32
	bg    uint32
	attr  uint16
	width uint8 // 0 continuation, 1 narrow, 2 wide
}

type rtuiStyle struct {
	fg   uint32
	bg   uint32
	attr uint16
}

func rtuiColorIndexed(index uint8) uint32 {
	return rtuiColorIndexedFlag | uint32(index)
}

func rtuiColorRGB(r, g, b uint8) uint32 {
	return rtuiColorRGBFlag | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
}

func rtuiDefaultCell() rtuiCell {
	return rtuiCell{glyph: " ", width: 1}
}

func rtuiIsWideRune(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F:
		return true
	case r == 0x2329 || r == 0x232A:
		return true
	case r >= 0x2E80 && r <= 0xA4CF && r != 0x303F:
		return true
	case r >= 0xAC00 && r <= 0xD7A3:
		return true
	case r >= 0xF900 && r <= 0xFAFF:
		return true
	case r >= 0xFE10 && r <= 0xFE19:
		return true
	case r >= 0xFE30 && r <= 0xFE6F:
		return true
	case r >= 0xFF00 && r <= 0xFF60:
		return true
	case r >= 0xFFE0 && r <= 0xFFE6:
		return true
	case r >= 0x1F000 && r <= 0x1F0FF:
		return true
	case r >= 0x1F100 && r <= 0x1F1E5:
		return true
	case r >= 0x1F200 && r <= 0x1F2FF:
		return true
	case r >= 0x1F300 && r <= 0x1FAFF:
		return true
	case r >= 0x20000 && r <= 0x3FFFD:
		return true
	}
	switch {
	case r == 0x231A || r == 0x231B:
		return true
	case r >= 0x23E9 && r <= 0x23EC:
		return true
	case r == 0x23F0 || r == 0x23F3:
		return true
	case r >= 0x25FD && r <= 0x25FE:
		return true
	case r >= 0x2614 && r <= 0x2615:
		return true
	case r >= 0x2648 && r <= 0x2653:
		return true
	case r == 0x267F || r == 0x2693 || r == 0x26A1:
		return true
	case r >= 0x26AA && r <= 0x26AB:
		return true
	case r >= 0x26BD && r <= 0x26BE:
		return true
	case r >= 0x26C4 && r <= 0x26C5:
		return true
	case r == 0x26CE || r == 0x26D4 || r == 0x26EA:
		return true
	case r >= 0x26F2 && r <= 0x26F3:
		return true
	case r == 0x26F5 || r == 0x26FA || r == 0x26FD:
		return true
	case r == 0x2705 || (r >= 0x270A && r <= 0x270B) || r == 0x2728:
		return true
	case r == 0x274C || r == 0x274E || (r >= 0x2753 && r <= 0x2755) || r == 0x2757:
		return true
	case r >= 0x2795 && r <= 0x2797:
		return true
	case r == 0x27B0 || r == 0x27BF:
		return true
	case r >= 0x2B1B && r <= 0x2B1C:
		return true
	case r == 0x2B50 || r == 0x2B55:
		return true
	}
	return false
}

func rtuiIsRegionalIndicator(r rune) bool {
	return r >= 0x1F1E6 && r <= 0x1F1FF
}

func rtuiIsVariationSelector(r rune) bool {
	return (r >= 0xFE00 && r <= 0xFE0F) || (r >= 0xE0100 && r <= 0xE01EF)
}

func rtuiIsEmojiModifier(r rune) bool {
	return r >= 0x1F3FB && r <= 0x1F3FF
}

func rtuiIsTagChar(r rune) bool {
	return r >= 0xE0020 && r <= 0xE007F
}

func rtuiIsGraphemeExtend(r rune) bool {
	if r == 0x200B || r == 0x200C || r == 0x200D || r == 0x20E3 {
		return true
	}
	if rtuiIsVariationSelector(r) || rtuiIsEmojiModifier(r) || rtuiIsTagChar(r) {
		return true
	}
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r)
}

func rtuiIsEmojiBaseRune(r rune) bool {
	if rtuiIsWideRune(r) {
		return true
	}
	if r >= 0x2000 && r <= 0x2BFF {
		return true
	}
	switch r {
	case 0x00A9, 0x00AE, 0x203C, 0x2049, 0x2122, 0x2139:
		return true
	}
	return false
}

func rtuiRuneWidth(r rune) int {
	if r == 0 {
		return 0
	}
	if r == 0x200B || r == 0x200C || r == 0x200D {
		return 0
	}
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) {
		return 0
	}
	if rtuiIsWideRune(r) {
		return 2
	}
	return 1
}

func rtuiGraphemeClusterWidth(runes []rune) int {
	if len(runes) == 0 {
		return 0
	}
	hasFE0F := false
	hasKeycap := false
	hasZWJ := false
	hasModifier := false
	riCount := 0
	maxWidth := 0
	hasEmojiBase := false
	for _, r := range runes {
		switch {
		case r == 0x200D:
			hasZWJ = true
			continue
		case rtuiIsVariationSelector(r):
			if r == 0xFE0F {
				hasFE0F = true
			}
			continue
		case rtuiIsEmojiModifier(r):
			hasModifier = true
			continue
		case rtuiIsTagChar(r):
			continue
		case r == 0x20E3:
			hasKeycap = true
			continue
		case rtuiIsRegionalIndicator(r):
			riCount++
			if maxWidth < 1 {
				maxWidth = 1
			}
			continue
		case rtuiIsGraphemeExtend(r):
			continue
		}
		w := rtuiRuneWidth(r)
		if w > maxWidth {
			maxWidth = w
		}
		if rtuiIsEmojiBaseRune(r) {
			hasEmojiBase = true
		}
	}
	if riCount >= 2 {
		return 2
	}
	if hasKeycap {
		return 2
	}
	if hasModifier && maxWidth < 2 {
		maxWidth = 2
	}
	if hasZWJ && (hasEmojiBase || hasFE0F || hasModifier || maxWidth >= 2) {
		return 2
	}
	if hasFE0F && maxWidth > 0 && maxWidth < 2 {
		maxWidth = 2
	}
	return maxWidth
}

func rtuiNextGraphemeCluster(runes []rune, start int) (int, int) {
	if start < 0 {
		start = 0
	}
	if start >= len(runes) {
		return start, 0
	}
	r := runes[start]
	if r == '\r' {
		if start+1 < len(runes) && runes[start+1] == '\n' {
			return start + 2, 0
		}
		return start + 1, 0
	}
	if r == '\n' {
		return start + 1, 0
	}
	if rtuiIsGraphemeExtend(r) {
		i := start + 1
		for i < len(runes) && runes[i] != '\n' && runes[i] != '\r' && rtuiIsGraphemeExtend(runes[i]) {
			i++
		}
		return i, rtuiGraphemeClusterWidth(runes[start:i])
	}
	i := start + 1
	if rtuiIsRegionalIndicator(r) && i < len(runes) && rtuiIsRegionalIndicator(runes[i]) {
		i++
	}
	zwj := false
	for i < len(runes) {
		c := runes[i]
		if c == '\n' || c == '\r' {
			break
		}
		if c == 0x200D {
			zwj = true
			i++
			continue
		}
		if rtuiIsGraphemeExtend(c) {
			i++
			continue
		}
		if zwj {
			i++
			zwj = false
			continue
		}
		break
	}
	return i, rtuiGraphemeClusterWidth(runes[start:i])
}

type rtuiTextTokenKind uint8

const (
	rtuiTextGlyph rtuiTextTokenKind = iota
	rtuiTextNewline
	rtuiTextTab
)

type rtuiTextToken struct {
	kind  rtuiTextTokenKind
	text  string
	width int
}

// rtuiTokenizeText converts untrusted text into safe glyph clusters. Control
// sequences, control characters and invalid UTF-8 are never passed through.
func rtuiTokenizeText(s string) []rtuiTextToken {
	tokens := make([]rtuiTextToken, 0, len(s))
	var glyphRunes []rune
	flushGlyphs := func() {
		if len(glyphRunes) == 0 {
			return
		}
		for i := 0; i < len(glyphRunes); {
			end, width := rtuiNextGraphemeCluster(glyphRunes, i)
			if end <= i {
				end = i + 1
			}
			if width > 0 && end-i <= rtuiMaxGlyphRunes && len(string(glyphRunes[i:end])) <= rtuiMaxGlyphBytes {
				tokens = append(tokens, rtuiTextToken{kind: rtuiTextGlyph, text: string(glyphRunes[i:end]), width: width})
			}
			i = end
		}
		glyphRunes = glyphRunes[:0]
	}
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			flushGlyphs()
			tokens = append(tokens, rtuiTextToken{kind: rtuiTextGlyph, text: string(utf8.RuneError), width: 1})
			i++
			continue
		}
		i += size
		switch r {
		case '\n':
			flushGlyphs()
			tokens = append(tokens, rtuiTextToken{kind: rtuiTextNewline})
			continue
		case '\r':
			flushGlyphs()
			if i < len(s) && s[i] == '\n' {
				i++
			}
			tokens = append(tokens, rtuiTextToken{kind: rtuiTextNewline})
			continue
		case '\t':
			flushGlyphs()
			tokens = append(tokens, rtuiTextToken{kind: rtuiTextTab})
			continue
		case 0x1b:
			flushGlyphs()
			if i >= len(s) {
				continue
			}
			switch s[i] {
			case '[':
				i++
				for i < len(s) {
					b := s[i]
					i++
					if b >= 0x40 && b <= 0x7E {
						break
					}
				}
			case ']':
				i++
				for i < len(s) {
					if s[i] == 0x07 {
						i++
						break
					}
					if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '\\' {
						i += 2
						break
					}
					i++
				}
			case 'P', '^', '_':
				i++
				for i < len(s) {
					if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '\\' {
						i += 2
						break
					}
					i++
				}
			default:
				if i < len(s) {
					_, sz := utf8.DecodeRuneInString(s[i:])
					if sz > 0 {
						i += sz
					}
				}
			}
			continue
		}
		if unicode.IsControl(r) {
			flushGlyphs()
			continue
		}
		glyphRunes = append(glyphRunes, r)
	}
	flushGlyphs()
	return tokens
}

type rtuiBuffer struct {
	width  int
	height int
	cells  []rtuiCell
}

func newRTUIBuffer(width, height int) *rtuiBuffer {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	b := &rtuiBuffer{width: width, height: height, cells: make([]rtuiCell, width*height)}
	b.clear()
	return b
}

func (b *rtuiBuffer) clear() {
	if b == nil {
		return
	}
	blank := rtuiDefaultCell()
	for i := range b.cells {
		b.cells[i] = blank
	}
}

func (b *rtuiBuffer) inBounds(x, y int) bool {
	return b != nil && x >= 0 && y >= 0 && x < b.width && y < b.height
}

func (b *rtuiBuffer) cellAt(x, y int) rtuiCell {
	if !b.inBounds(x, y) {
		return rtuiDefaultCell()
	}
	return b.cells[y*b.width+x]
}

func (b *rtuiBuffer) clearCellOverlap(x, y int) {
	if !b.inBounds(x, y) {
		return
	}
	idx := y*b.width + x
	blank := rtuiDefaultCell()
	c := b.cells[idx]
	if c.width == 0 && x > 0 {
		b.cells[y*b.width+x-1] = blank
		b.cells[idx] = blank
		return
	}
	if c.width == 2 && x+1 < b.width {
		b.cells[idx] = blank
		b.cells[idx+1] = blank
		return
	}
	b.cells[idx] = blank
}

func (b *rtuiBuffer) setCell(x, y int, glyph string, width int, fg, bg uint32, attr uint16) {
	if !b.inBounds(x, y) {
		return
	}
	if width == 2 && x+1 >= b.width {
		return
	}
	b.clearCellOverlap(x, y)
	if width == 2 {
		b.clearCellOverlap(x+1, y)
	}
	idx := y*b.width + x
	b.cells[idx] = rtuiCell{glyph: glyph, fg: fg, bg: bg, attr: attr, width: uint8(width)}
	if width == 2 {
		b.cells[idx+1] = rtuiCell{fg: fg, bg: bg, attr: attr, width: 0}
	}
}

func rtuiCellsEqual(a, b rtuiCell) bool {
	return a.glyph == b.glyph && a.fg == b.fg && a.bg == b.bg && a.attr == b.attr && a.width == b.width
}

type rtuiRenderer struct {
	width             int
	height            int
	desired           *rtuiBuffer
	displayed         *rtuiBuffer
	invalid           bool
	out               []byte
	changed           []bool
	focusID           int
	hoverID           int
	pressedID         int
	moveChildID       int
	moveTargetChildID int
	moveDropEdge      int
	tableResizeID     int
	tableResizeCol    int
	dragSourceRect    rtuiRect
	dragTargetRect    rtuiRect
	dragGhostText     string
	dragGhostX        int
	dragGhostY        int
	tooltipText       string
	tooltipX          int
	tooltipY          int
	tooltipRole       string
	tooltipBorderRole string
	translateX        int
	translateY        int
	effectNow         time.Time
	activeEffect      *rtuiRenderWidgetEffect
	clearEffects      []rtuiRenderClearEffect
}

type rtuiRenderWidgetEffect struct {
	kind      string
	dir       string
	rect      rtuiRect
	progress  float64
	fadeBg    uint32
	colorMode string
}

type rtuiRenderClearEffect struct {
	widgetID   int
	rect       rtuiRect
	kind       string
	dir        string
	easing     string
	styleRole  string
	start      time.Time
	durationMs int
}

func newRTUIRenderer(width, height int) *rtuiRenderer {
	r := &rtuiRenderer{out: make([]byte, 0, rtuiRenderInitBufSize), focusID: -1}
	r.resize(width, height)
	return r
}

func (r *rtuiRenderer) resize(width, height int) {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	if r.desired != nil && r.width == width && r.height == height {
		return
	}
	r.width = width
	r.height = height
	r.desired = newRTUIBuffer(width, height)
	r.displayed = newRTUIBuffer(width, height)
	r.changed = make([]bool, width)
	r.invalid = true
}

func (r *rtuiRenderer) clear() {
	if r.desired != nil {
		r.desired.clear()
	}
}

func (r *rtuiRenderer) invalidate() {
	r.invalid = true
}

func rtuiEffectCellRevealed(kind, dir string, rect rtuiRect, x, y int, progress float64) bool {
	if progress < 0 {
		progress = 0
	}
	if progress >= 1 {
		return true
	}
	switch kind {
	case "wipe", "slide", "clear":
		switch dir {
		case "right":
			start := rect.x + rect.w - int(math.Ceil(float64(rect.w)*progress))
			return x >= start
		case "up":
			start := rect.y + rect.h - int(math.Ceil(float64(rect.h)*progress))
			return y >= start
		case "down":
			end := rect.y + int(math.Ceil(float64(rect.h)*progress))
			return y < end
		default:
			end := rect.x + int(math.Ceil(float64(rect.w)*progress))
			return x < end
		}
	default:
		h := uint32(x*73856093) ^ uint32(y*19349663)
		h = (h ^ (h >> 13)) * 1274126177
		threshold := uint32(progress * 255)
		return (h & 255) <= threshold
	}
}

func (r *rtuiRenderer) drawClearEffects(theme *rtuiTheme) {
	if r == nil || theme == nil || len(r.clearEffects) == 0 || r.effectNow.IsZero() {
		return
	}
	for _, eff := range r.clearEffects {
		if eff.durationMs <= 0 || eff.rect.w <= 0 || eff.rect.h <= 0 {
			continue
		}
		progress := r.effectNow.Sub(eff.start).Seconds() * 1000.0 / float64(eff.durationMs)
		if progress < 0 {
			progress = 0
		}
		if progress >= 1 {
			continue
		}
		progress = rtuiEffectEase(progress, eff.easing)
		role := eff.styleRole
		if role == "" {
			role = "base"
		}
		style := theme.styles[role]
		if style.bg == 0 && style.fg == 0 && style.attr == 0 {
			style = theme.styles["base"]
		}
		rect := rtuiIntersectRect(eff.rect, rtuiRect{x: 0, y: 0, w: r.width, h: r.height})
		for yy := rect.y; yy < rect.y+rect.h; yy++ {
			for xx := rect.x; xx < rect.x+rect.w; xx++ {
				if rtuiEffectCellRevealed(eff.kind, eff.dir, eff.rect, xx, yy, progress) {
					continue
				}
				if xx >= 0 && yy >= 0 && xx < r.width && yy < r.height {
					r.desired.setCell(xx, yy, " ", 1, style.fg, style.bg, style.attr)
				}
			}
		}
	}
}

func (r *rtuiRenderer) drawDragOverlays(theme *rtuiTheme) {
	if r == nil || theme == nil {
		return
	}
	fillOverlay := func(rect rtuiRect, role string) {
		rect = rtuiIntersectRect(rect, rtuiRect{x: 0, y: 0, w: r.width, h: r.height})
		if rect.w <= 0 || rect.h <= 0 {
			return
		}
		style := theme.styles[role]
		if style.bg == 0 {
			style.attr |= rtuiAttrReverse
		}
		for yy := rect.y; yy < rect.y+rect.h; yy++ {
			for xx := rect.x; xx < rect.x+rect.w; xx++ {
				if xx < 0 || yy < 0 || xx >= r.width || yy >= r.height {
					continue
				}
				cell := &r.desired.cells[yy*r.desired.width+xx]
				cell.fg = style.fg
				cell.bg = style.bg
				cell.attr = style.attr
			}
		}
	}
	if r.dragSourceRect.w > 0 && r.dragSourceRect.h > 0 {
		fillOverlay(r.dragSourceRect, "dragging")
	}
	if r.dragTargetRect.w > 0 && r.dragTargetRect.h > 0 {
		fillOverlay(r.dragTargetRect, "drop_target")
	}
	if r.dragGhostText != "" {
		text := rtuiSanitizeSingleLine(r.dragGhostText)
		style := theme.styles["dragging"]
		if style.bg == 0 {
			style.attr |= rtuiAttrReverse
		}
		ghost := " " + rtuiEllipsisText(text, 24) + " "
		w := rtuiLineDisplayWidth(ghost)
		x := r.dragGhostX + 2
		y := r.dragGhostY + 1
		if x+w > r.width {
			x = r.width - w
		}
		if x < 0 {
			x = 0
		}
		if y >= r.height {
			y = r.height - 1
		}
		if y < 0 {
			y = 0
		}
		r.fillRect(x, y, w, 1, style)
		r.putStyledTextClip(y, x, ghost, style, x, y, w, 1)
	}
}

func rtuiBlendPackedColors(from, to uint32, amount float64, mode string) uint32 {
	if amount <= 0 {
		return rtuiQuantizeColor(from, mode)
	}
	if amount >= 1 {
		return rtuiQuantizeColor(to, mode)
	}
	fr, fg, fb, fok := rtuiColorRGBParts(from)
	tr, tg, tb, tok := rtuiColorRGBParts(to)
	if !fok || !tok {
		return rtuiQuantizeColor(to, mode)
	}
	blend := func(a, b int) uint8 {
		v := int(math.Round(float64(a)*(1-amount) + float64(b)*amount))
		if v < 0 {
			v = 0
		} else if v > 255 {
			v = 255
		}
		return uint8(v)
	}
	return rtuiQuantizeColor(rtuiColorRGB(blend(fr, tr), blend(fg, tg), blend(fb, tb)), mode)
}

func (r *rtuiRenderer) effectStyle(style rtuiStyle) rtuiStyle {
	eff := r.activeEffect
	if eff == nil || eff.kind != "fade" {
		return style
	}
	progress := eff.progress
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	bgFrom := eff.fadeBg
	if bgFrom == 0 {
		bgFrom = style.bg
	}
	if style.fg != 0 {
		style.fg = rtuiBlendPackedColors(bgFrom, style.fg, progress, eff.colorMode)
	}
	if style.bg != 0 && eff.fadeBg != 0 {
		style.bg = rtuiBlendPackedColors(eff.fadeBg, style.bg, progress, eff.colorMode)
	}
	return style
}

func (r *rtuiRenderer) drawTooltip(theme *rtuiTheme) {
	if r == nil || theme == nil || r.tooltipText == "" || r.width <= 0 || r.height <= 0 {
		return
	}
	marginX, marginY := 0, 0
	if r.width >= 6 {
		marginX = 1
	}
	if r.height >= 4 {
		marginY = 1
	}
	maxBoxW := r.width - 2*marginX
	if maxBoxW < 2 {
		maxBoxW = r.width
	}
	maxBoxH := r.height - 2*marginY
	if maxBoxH < 2 {
		maxBoxH = r.height
	}
	if maxBoxW < 4 || maxBoxH < 3 {
		return
	}
	maxContentW := maxBoxW - 2
	wrapped := rtuiWrapLabelLines(rtuiSanitizeMultiline(r.tooltipText), maxContentW)
	if len(wrapped) == 0 {
		return
	}
	maxLines := maxBoxH - 2
	if maxLines < 1 {
		return
	}
	if len(wrapped) > maxLines {
		wrapped = wrapped[:maxLines]
		last := wrapped[len(wrapped)-1]
		if maxContentW > 1 {
			if last.width+1 <= maxContentW {
				last.text += "…"
			} else {
				last.text = rtuiEllipsisText(last.text, maxContentW)
			}
		} else {
			last.text = "…"
		}
		last.width = rtuiLineDisplayWidth(last.text)
		wrapped[len(wrapped)-1] = last
	}
	textW := 0
	for _, line := range wrapped {
		if line.width > textW {
			textW = line.width
		}
	}
	boxW := textW + 2
	if boxW > maxBoxW {
		boxW = maxBoxW
	}
	if boxW < 2 {
		boxW = 2
	}
	boxH := len(wrapped) + 2
	if boxH > maxBoxH {
		boxH = maxBoxH
	}
	if boxW < 2 || boxH < 2 {
		return
	}
	minX := marginX
	maxX := r.width - marginX - boxW
	if maxX < minX {
		maxX = minX
	}
	x := r.tooltipX + 2
	if x < minX {
		x = minX
	} else if x > maxX {
		x = maxX
	}
	minY := marginY
	maxY := r.height - marginY - boxH
	if maxY < minY {
		maxY = minY
	}
	y := r.tooltipY + 1
	if y > maxY {
		y = r.tooltipY - boxH
	}
	if y < minY {
		y = minY
	} else if y > maxY {
		y = maxY
	}
	bodyRole := r.tooltipRole
	if bodyRole == "" {
		bodyRole = "tooltip"
	}
	borderRole := r.tooltipBorderRole
	if borderRole == "" {
		borderRole = "tooltip_border"
	}
	bodyStyle := theme.styles[bodyRole]
	if bodyStyle.bg == 0 && bodyStyle.fg == 0 && bodyStyle.attr == 0 {
		bodyStyle = theme.styles["tooltip"]
	}
	if bodyStyle.bg == 0 {
		bodyStyle.attr |= rtuiAttrReverse
	}
	borderStyle := theme.styles[borderRole]
	if borderStyle.bg == 0 && bodyStyle.bg != 0 {
		borderStyle.bg = bodyStyle.bg
	}
	if borderStyle.fg == 0 && bodyStyle.fg != 0 {
		borderStyle.fg = bodyStyle.fg
	}
	chars := theme.borderStyle("tooltip")
	if chars.TL == "" {
		chars = rtuiSingleBorder()
	}
	r.fillRect(x, y, boxW, boxH, bodyStyle)
	if boxW >= 2 && boxH >= 2 {
		top := chars.TL + strings.Repeat(chars.TM, boxW-2) + chars.TR
		bottom := chars.BL + strings.Repeat(chars.BM, boxW-2) + chars.BR
		r.putStyledTextClip(y, x, top, borderStyle, x, y, boxW, 1)
		r.putStyledTextClip(y+boxH-1, x, bottom, borderStyle, x, y+boxH-1, boxW, 1)
		for yy := y + 1; yy < y+boxH-1; yy++ {
			r.putStyledTextClip(yy, x, chars.LM, borderStyle, x, yy, 1, 1)
			r.putStyledTextClip(yy, x+boxW-1, chars.RM, borderStyle, x+boxW-1, yy, 1, 1)
		}
	}
	for i, line := range wrapped {
		if i+1 >= boxH-1 {
			break
		}
		r.putStyledTextClip(y+1+i, x+1, line.text, bodyStyle, x+1, y+1+i, boxW-2, 1)
	}
}

func (r *rtuiRenderer) putText(row, col int, text string) int {
	return r.putStyledText(row, col, text, rtuiStyle{})
}

func (r *rtuiRenderer) putStyledText(row, col int, text string, style rtuiStyle) int {
	return r.putStyledTextClip(row, col, text, style, 0, 0, r.width, r.height)
}

func (r *rtuiRenderer) putStyledTextClip(row, col int, text string, style rtuiStyle, clipX, clipY, clipW, clipH int) int {
	if r.desired == nil || r.width <= 0 || r.height <= 0 || clipW <= 0 || clipH <= 0 {
		return 0
	}
	if clipX < 0 {
		clipW += clipX
		clipX = 0
	}
	if clipY < 0 {
		clipH += clipY
		clipY = 0
	}
	if clipX+clipW > r.width {
		clipW = r.width - clipX
	}
	if clipY+clipH > r.height {
		clipH = r.height - clipY
	}
	clipRight := clipX + clipW
	clipBottom := clipY + clipH
	if clipW <= 0 || clipH <= 0 {
		return 0
	}
	style = r.effectStyle(style)
	tx, ty := r.translateX, r.translateY
	startX := col
	x := col
	y := row
	placed := 0
	for _, tok := range rtuiTokenizeText(text) {
		switch tok.kind {
		case rtuiTextNewline:
			y++
			x = startX
		case rtuiTextTab:
			if x < startX {
				x = startX
			}
			nextTab := startX + ((x-startX)/rtuiTabWidth+1)*rtuiTabWidth
			for x < nextTab {
				dx, dy := x+tx, y+ty
				if dy >= clipY && dy < clipBottom && dx >= clipX && dx < clipRight && r.effectCellVisible(dx, dy) {
					r.desired.setCell(dx, dy, " ", 1, style.fg, style.bg, style.attr)
					placed++
				}
				x++
			}
		default:
			if tok.width <= 0 {
				continue
			}
			dx, dy := x+tx, y+ty
			if dy >= clipBottom {
				return placed
			}
			if dy < clipY || dx >= clipRight || dx+tok.width > clipRight {
				x += tok.width
				continue
			}
			if dx < clipX {
				x += tok.width
				continue
			}
			if r.effectCellVisible(dx, dy) {
				r.desired.setCell(dx, dy, tok.text, tok.width, style.fg, style.bg, style.attr)
				placed++
			}
			x += tok.width
		}
	}
	return placed
}

func (r *rtuiRenderer) effectCellVisible(x, y int) bool {
	eff := r.activeEffect
	if eff == nil {
		return true
	}
	if eff.kind == "slide" || eff.kind == "fade" {
		return true
	}
	if x < eff.rect.x || x >= eff.rect.x+eff.rect.w || y < eff.rect.y || y >= eff.rect.y+eff.rect.h {
		return true
	}
	if eff.kind == "wipe" {
		switch eff.dir {
		case "right":
			return x >= eff.rect.x+eff.rect.w-int(math.Ceil(float64(eff.rect.w)*eff.progress))
		case "up":
			return y >= eff.rect.y+eff.rect.h-int(math.Ceil(float64(eff.rect.h)*eff.progress))
		case "down":
			return y < eff.rect.y+int(math.Ceil(float64(eff.rect.h)*eff.progress))
		default:
			return x < eff.rect.x+int(math.Ceil(float64(eff.rect.w)*eff.progress))
		}
	}
	if eff.progress >= 1 {
		return true
	}
	h := uint32(x*73856093) ^ uint32(y*19349663)
	h = (h ^ (h >> 13)) * 1274126177
	threshold := uint32(eff.progress * 255)
	return (h & 255) <= threshold
}

func (r *rtuiRenderer) fillRect(x, y, w, h int, style rtuiStyle) {
	if r.desired == nil {
		return
	}
	x += r.translateX
	y += r.translateY
	if eff := r.activeEffect; eff != nil && eff.kind == "slide" {
		if eff.rect.w <= 0 || eff.rect.h <= 0 {
			return
		}
		rect := rtuiIntersectRect(rtuiRect{x: x, y: y, w: w, h: h}, eff.rect)
		x, y, w, h = rect.x, rect.y, rect.w, rect.h
	}
	style = r.effectStyle(style)
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			if xx < 0 || yy < 0 || xx >= r.width || yy >= r.height {
				continue
			}
			if !r.effectCellVisible(xx, yy) {
				continue
			}
			r.desired.setCell(xx, yy, " ", 1, style.fg, style.bg, style.attr)
		}
	}
}

type rtuiTextLine struct {
	text  string
	width int
}

func rtuiSplitLines(text string) []rtuiTextLine {
	tokens := rtuiTokenizeText(text)
	lines := make([]rtuiTextLine, 0, 1)
	var b []rune
	col := 0
	flush := func() {
		lines = append(lines, rtuiTextLine{text: string(b), width: col})
		b = b[:0]
		col = 0
	}
	for _, tok := range tokens {
		switch tok.kind {
		case rtuiTextNewline:
			flush()
		case rtuiTextTab:
			next := ((col / rtuiTabWidth) + 1) * rtuiTabWidth
			for col < next {
				b = append(b, ' ')
				col++
			}
		default:
			if tok.width > 0 {
				b = append(b, []rune(tok.text)...)
				col += tok.width
			}
		}
	}
	flush()
	return lines
}

func appendDecimal(out []byte, n int) []byte {
	return strconv.AppendInt(out, int64(n), 10)
}

func appendCursorPosition(out []byte, row, col int) []byte {
	out = append(out, 0x1b, '[')
	out = appendDecimal(out, row+1)
	out = append(out, ';')
	out = appendDecimal(out, col+1)
	out = append(out, 'H')
	return out
}

func appendColorSGR(out []byte, color uint32, background bool) []byte {
	if color == 0 {
		return out
	}
	if color&rtuiColorRGBFlag != 0 {
		if background {
			out = append(out, '4', '8', ';', '2', ';')
		} else {
			out = append(out, '3', '8', ';', '2', ';')
		}
		out = appendDecimal(out, int((color>>16)&0xff))
		out = append(out, ';')
		out = appendDecimal(out, int((color>>8)&0xff))
		out = append(out, ';')
		out = appendDecimal(out, int(color&0xff))
		return out
	}
	if color&rtuiColorIndexedFlag != 0 {
		idx := int(color & 0xff)
		if idx < 8 {
			base := 30
			if background {
				base = 40
			}
			out = appendDecimal(out, base+idx)
			return out
		}
		if idx < 16 {
			base := 90
			if background {
				base = 100
			}
			out = appendDecimal(out, base+idx-8)
			return out
		}
		if background {
			out = append(out, '4', '8', ';', '5', ';')
		} else {
			out = append(out, '3', '8', ';', '5', ';')
		}
		out = appendDecimal(out, idx)
		return out
	}
	return out
}

func appendStyleTransition(out []byte, from, to rtuiStyle) []byte {
	if from == to {
		return out
	}
	switch {
	case from == (rtuiStyle{}):
		// No reset needed from default.
	case to == (rtuiStyle{}):
		out = append(out, 0x1b, '[', '0', 'm')
		return out
	default:
		out = append(out, 0x1b, '[', '0', 'm')
	}
	if to == (rtuiStyle{}) {
		return out
	}
	out = append(out, 0x1b, '[')
	first := true
	addParam := func(b []byte) []byte {
		if !first {
			out = append(out, ';')
		}
		first = false
		return append(out, b...)
	}
	if to.attr&rtuiAttrBold != 0 {
		out = addParam([]byte("1"))
	}
	if to.attr&rtuiAttrDim != 0 {
		out = addParam([]byte("2"))
	}
	if to.attr&rtuiAttrItalic != 0 {
		out = addParam([]byte("3"))
	}
	if to.attr&rtuiAttrUnderline != 0 {
		out = addParam([]byte("4"))
	}
	if to.attr&rtuiAttrBlink != 0 {
		out = addParam([]byte("5"))
	}
	if to.attr&rtuiAttrReverse != 0 {
		out = addParam([]byte("7"))
	}
	if to.attr&rtuiAttrHidden != 0 {
		out = addParam([]byte("8"))
	}
	if to.attr&rtuiAttrCrossed != 0 {
		out = addParam([]byte("9"))
	}
	if to.fg != 0 {
		b := appendColorSGR(nil, to.fg, false)
		if len(b) > 0 {
			out = addParam(b)
		}
	}
	if to.bg != 0 {
		b := appendColorSGR(nil, to.bg, true)
		if len(b) > 0 {
			out = addParam(b)
		}
	}
	if first {
		// Attributes/colors were packed into an empty style; normalize.
		out = out[:len(out)-1]
		out = append(out, 0x1b, '[', '0', 'm')
		return out
	}
	out = append(out, 'm')
	return out
}

func (r *rtuiRenderer) copyDesiredToDisplayed() {
	if r.displayed == nil || r.desired == nil || len(r.displayed.cells) != len(r.desired.cells) {
		return
	}
	copy(r.displayed.cells, r.desired.cells)
}

func (r *rtuiRenderer) renderFull(write func([]byte) error) error {
	out := r.out[:0]
	if r.width > 0 && r.height > 0 {
		out = append(out, 0x1b, '[', '2', 'J', 0x1b, '[', 'H')
		curStyle := rtuiStyle{}
		for y := 0; y < r.height; y++ {
			out = appendCursorPosition(out, y, 0)
			for x := 0; x < r.width; x++ {
				c := r.desired.cells[y*r.width+x]
				if c.width == 0 {
					continue
				}
				st := rtuiStyle{fg: c.fg, bg: c.bg, attr: c.attr}
				out = appendStyleTransition(out, curStyle, st)
				curStyle = st
				if c.glyph == "" {
					out = append(out, ' ')
				} else {
					out = append(out, c.glyph...)
				}
				if c.width == 2 {
					x++
				}
			}
		}
		if curStyle != (rtuiStyle{}) {
			out = append(out, 0x1b, '[', '0', 'm')
		}
	}
	r.out = out
	if len(out) == 0 {
		r.invalid = false
		r.copyDesiredToDisplayed()
		return nil
	}
	if err := write(out); err != nil {
		r.invalid = true
		return err
	}
	r.invalid = false
	r.copyDesiredToDisplayed()
	return nil
}

func (r *rtuiRenderer) renderDiff(write func([]byte) error) error {
	out := r.out[:0]
	curStyle := rtuiStyle{}
	for y := 0; y < r.height; y++ {
		rowStart := y * r.width
		anyChanged := false
		for x := 0; x < r.width; x++ {
			changed := !rtuiCellsEqual(r.desired.cells[rowStart+x], r.displayed.cells[rowStart+x])
			r.changed[x] = changed
			if changed {
				anyChanged = true
			}
		}
		if !anyChanged {
			continue
		}
		// Include both halves of wide characters when either half changed.
		for x := 0; x < r.width; x++ {
			if !r.changed[x] {
				continue
			}
			des := r.desired.cells[rowStart+x]
			old := r.displayed.cells[rowStart+x]
			if (des.width == 2 || old.width == 2) && x+1 < r.width {
				r.changed[x+1] = true
			}
			if (des.width == 0 || old.width == 0) && x > 0 {
				r.changed[x-1] = true
			}
		}
		x := 0
		for x < r.width {
			if !r.changed[x] {
				x++
				continue
			}
			start := x
			for x < r.width && r.changed[x] {
				x++
			}
			end := x
			out = appendCursorPosition(out, y, start)
			for cx := start; cx < end; cx++ {
				c := r.desired.cells[rowStart+cx]
				if c.width == 0 {
					continue
				}
				st := rtuiStyle{fg: c.fg, bg: c.bg, attr: c.attr}
				out = appendStyleTransition(out, curStyle, st)
				curStyle = st
				if c.glyph == "" {
					out = append(out, ' ')
				} else {
					out = append(out, c.glyph...)
				}
			}
		}
	}
	if curStyle != (rtuiStyle{}) {
		out = append(out, 0x1b, '[', '0', 'm')
	}
	r.out = out
	if len(out) == 0 {
		return nil
	}
	if err := write(out); err != nil {
		r.invalid = true
		return err
	}
	r.copyDesiredToDisplayed()
	return nil
}

func (r *rtuiRenderer) renderFrame(write func([]byte) error) error {
	if write == nil {
		return errors.New("nil rtui write callback")
	}
	if r.desired == nil || r.displayed == nil {
		return nil
	}
	if r.invalid {
		return r.renderFull(write)
	}
	return r.renderDiff(write)
}
