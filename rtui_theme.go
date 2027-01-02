package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type rtuiBorderChars struct {
	TL string
	TR string
	BL string
	BR string
	TM string
	BM string
	LM string
	RM string
	IV string
	IH string
}

type rtuiProgressGlyphs struct {
	Filled  string
	Partial string
	Empty   string
	Head    string
}

type rtuiTheme struct {
	styles       map[string]rtuiStyle
	bgExplicit   map[string]bool
	borderStyles map[string]rtuiBorderChars
	borderRoles  map[string]string
	glyphs       map[string]string
	progressH    rtuiProgressGlyphs
	progressV    rtuiProgressGlyphs
	formats      map[string]string
	colorMode    string
}

func rtuiSingleBorder() rtuiBorderChars {
	return rtuiBorderChars{TL: "┌", TR: "┐", BL: "└", BR: "┘", TM: "─", BM: "─", LM: "│", RM: "│", IV: "┼", IH: "┼"}
}

func defaultRTUITheme() *rtuiTheme {
	t := &rtuiTheme{
		styles:       make(map[string]rtuiStyle),
		bgExplicit:   make(map[string]bool),
		borderStyles: make(map[string]rtuiBorderChars),
		borderRoles:  make(map[string]string),
		glyphs:       make(map[string]string),
		progressH:    rtuiProgressGlyphs{Filled: "█", Partial: "▌", Empty: "░"},
		progressV:    rtuiProgressGlyphs{Filled: "█", Partial: "▁", Empty: "░"},
		formats: map[string]string{
			"progress_percent": "{percent}%",
			"progress_count":   "{value}/{max}",
			"progress_both":    "{percent}% ({value}/{max})",
			"progress_none":    "",
		},
		colorMode: "auto",
	}
	t.styles["base"] = rtuiStyle{}
	t.styles["muted"] = rtuiStyle{fg: rtuiColorIndexed(8)}
	t.styles["accent"] = rtuiStyle{fg: rtuiColorIndexed(6), attr: rtuiAttrBold}
	t.styles["success"] = rtuiStyle{fg: rtuiColorIndexed(2)}
	t.styles["warning"] = rtuiStyle{fg: rtuiColorIndexed(3)}
	t.styles["error"] = rtuiStyle{fg: rtuiColorIndexed(1)}
	t.styles["marked"] = rtuiStyle{fg: rtuiColorIndexed(5), attr: rtuiAttrBold}
	t.styles["tooltip"] = rtuiStyle{fg: rtuiColorIndexed(15), bg: rtuiColorIndexed(4)}
	t.styles["tooltip_border"] = rtuiStyle{fg: rtuiColorIndexed(6), bg: rtuiColorIndexed(4)}
	t.styles["panel"] = rtuiStyle{}
	t.styles["panel_border"] = rtuiStyle{fg: rtuiColorIndexed(8)}
	t.styles["panel_title"] = rtuiStyle{fg: rtuiColorIndexed(6), attr: rtuiAttrBold}
	// Focused/current-cursor and persistent selection are deliberately distinct.
	// focused/button_focus: bright current cursor; selected: quieter persistent
	// highlight; cursor: text insertion caret distinct from text selections.
	t.styles["focused"] = rtuiStyle{fg: rtuiColorIndexed(0), bg: rtuiColorIndexed(6), attr: rtuiAttrBold}
	t.styles["selected"] = rtuiStyle{fg: rtuiColorIndexed(15), bg: rtuiColorIndexed(4)}
	t.styles["input"] = rtuiStyle{}
	t.styles["cursor"] = rtuiStyle{fg: rtuiColorIndexed(0), bg: rtuiColorIndexed(3), attr: rtuiAttrBold}
	t.styles["button"] = rtuiStyle{}
	t.styles["hover"] = rtuiStyle{attr: rtuiAttrUnderline}
	t.styles["pressed"] = rtuiStyle{attr: rtuiAttrReverse | rtuiAttrBold}
	t.styles["dragging"] = rtuiStyle{fg: rtuiColorIndexed(0), bg: rtuiColorIndexed(5), attr: rtuiAttrBold}
	t.styles["drop_target"] = rtuiStyle{fg: rtuiColorIndexed(0), bg: rtuiColorIndexed(2), attr: rtuiAttrBold}
	t.styles["button_focus"] = rtuiStyle{fg: rtuiColorIndexed(0), bg: rtuiColorIndexed(6), attr: rtuiAttrBold}
	t.styles["status"] = rtuiStyle{attr: rtuiAttrReverse}
	t.styles["disabled"] = rtuiStyle{fg: rtuiColorIndexed(8), attr: rtuiAttrDim}
	t.styles["progress_fill"] = rtuiStyle{fg: rtuiColorIndexed(2)}
	t.styles["progress_empty"] = rtuiStyle{fg: rtuiColorIndexed(8)}
	t.styles["progress_label"] = rtuiStyle{}

	single := rtuiSingleBorder()
	rounded := rtuiBorderChars{TL: "╭", TR: "╮", BL: "╰", BR: "╯", TM: "─", BM: "─", LM: "│", RM: "│", IV: "┼", IH: "┼"}
	double := rtuiBorderChars{TL: "╔", TR: "╗", BL: "╚", BR: "╝", TM: "═", BM: "═", LM: "║", RM: "║", IV: "╬", IH: "╬"}
	heavy := rtuiBorderChars{TL: "┏", TR: "┓", BL: "┗", BR: "┛", TM: "━", BM: "━", LM: "┃", RM: "┃", IV: "╋", IH: "╋"}
	dashed := rtuiBorderChars{TL: "┌", TR: "┐", BL: "└", BR: "┘", TM: "┄", BM: "┄", LM: "┆", RM: "┆", IV: "┼", IH: "┼"}
	ascii := rtuiBorderChars{TL: "+", TR: "+", BL: "+", BR: "+", TM: "-", BM: "-", LM: "|", RM: "|", IV: "+", IH: "+"}
	none := rtuiBorderChars{TL: " ", TR: " ", BL: " ", BR: " ", TM: " ", BM: " ", LM: " ", RM: " ", IV: " ", IH: " "}
	t.borderStyles = map[string]rtuiBorderChars{
		"single": single, "rounded": rounded, "double": double, "heavy": heavy,
		"dashed": dashed, "ascii": ascii, "none": none,
	}
	t.borderRoles["default"] = "single"
	t.borderRoles["panel"] = "rounded"
	t.borderRoles["modal"] = "double"
	t.borderRoles["focused"] = "heavy"
	t.borderRoles["dragging"] = "heavy"
	t.borderRoles["drop_target"] = "double"
	t.borderRoles["tooltip"] = "rounded"
	t.glyphs["selection"] = "›"
	t.glyphs["cursor"] = "│"
	t.glyphs["checkbox_checked"] = "[x]"
	t.glyphs["checkbox_unchecked"] = "[ ]"
	t.glyphs["checkbox_mixed"] = "[-]"
	t.glyphs["switch_on"] = "●"
	t.glyphs["switch_off"] = "○"
	t.glyphs["color_swatch"] = "██"
	t.glyphs["color_selected"] = "›"
	t.glyphs["radio_on"] = "(o)"
	t.glyphs["radio_off"] = "( )"
	t.glyphs["arrow_up"] = "↑"
	t.glyphs["arrow_down"] = "↓"
	t.glyphs["arrow_left"] = "←"
	t.glyphs["arrow_right"] = "→"
	t.glyphs["divider_h"] = "─"
	t.glyphs["divider_v"] = "│"
	t.glyphs["tree_branch"] = "├─"
	t.glyphs["tree_last"] = "└─"
	t.glyphs["scrollbar_track"] = "░"
	t.glyphs["scrollbar_thumb"] = "█"
	t.glyphs["meter"] = "■"
	for role, st := range t.styles {
		if st.bg != 0 {
			t.bgExplicit[role] = true
		}
	}
	return t
}

func (t *rtuiTheme) clone() *rtuiTheme {
	c := &rtuiTheme{
		styles:       make(map[string]rtuiStyle, len(t.styles)),
		bgExplicit:   make(map[string]bool, len(t.bgExplicit)),
		borderStyles: make(map[string]rtuiBorderChars, len(t.borderStyles)),
		borderRoles:  make(map[string]string, len(t.borderRoles)),
		glyphs:       make(map[string]string, len(t.glyphs)),
		progressH:    t.progressH,
		progressV:    t.progressV,
		formats:      make(map[string]string, len(t.formats)),
		colorMode:    t.colorMode,
	}
	for k, v := range t.styles {
		c.styles[k] = v
	}
	for k, v := range t.bgExplicit {
		c.bgExplicit[k] = v
	}
	for k, v := range t.borderStyles {
		c.borderStyles[k] = v
	}
	for k, v := range t.borderRoles {
		c.borderRoles[k] = v
	}
	for k, v := range t.glyphs {
		c.glyphs[k] = v
	}
	for k, v := range t.formats {
		c.formats[k] = v
	}
	return c
}

func rtuiKnownColor(c uint32) bool {
	if c == 0 {
		return true
	}
	switch c & 0xff000000 {
	case rtuiColorIndexedFlag:
		return c&0x00ffff00 == 0
	case rtuiColorRGBFlag:
		return true
	default:
		return false
	}
}

func rtuiColorFromAny(v any) (uint32, error) {
	var n int64
	switch x := v.(type) {
	case int:
		n = int64(x)
	case int8:
		n = int64(x)
	case int16:
		n = int64(x)
	case int32:
		n = int64(x)
	case int64:
		n = x
	case uint:
		n = int64(x)
	case uint8:
		n = int64(x)
	case uint16:
		n = int64(x)
	case uint32:
		n = int64(x)
	case uint64:
		if x > uint64(^uint32(0)) {
			return 0, errors.New("color value out of range")
		}
		n = int64(x)
	case float64:
		if x != math.Trunc(x) || x < 0 || x > math.MaxUint32 {
			return 0, errors.New("color value must be an integer")
		}
		n = int64(x)
	case string:
		s := strings.ToLower(strings.TrimSpace(x))
		if s == "" || s == "default" || s == "none" || s == "transparent" {
			return 0, nil
		}
		named := map[string]uint32{
			"black": rtuiColorIndexed(0), "red": rtuiColorIndexed(1), "green": rtuiColorIndexed(2),
			"yellow": rtuiColorIndexed(3), "blue": rtuiColorIndexed(4), "magenta": rtuiColorIndexed(5),
			"cyan": rtuiColorIndexed(6), "white": rtuiColorIndexed(7), "gray": rtuiColorIndexed(8),
			"grey": rtuiColorIndexed(8), "bright_red": rtuiColorIndexed(9), "bright_green": rtuiColorIndexed(10),
			"bright_yellow": rtuiColorIndexed(11), "bright_blue": rtuiColorIndexed(12),
			"bright_magenta": rtuiColorIndexed(13), "bright_cyan": rtuiColorIndexed(14),
			"bright_white": rtuiColorIndexed(15),
		}
		if c, ok := named[s]; ok {
			return c, nil
		}
		hex := strings.TrimPrefix(s, "#")
		if len(hex) == 3 {
			hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
		}
		if len(hex) != 6 {
			return 0, fmt.Errorf("invalid color %q", x)
		}
		v, err := strconv.ParseUint(hex, 16, 24)
		if err != nil {
			return 0, fmt.Errorf("invalid color %q", x)
		}
		return rtuiColorRGB(uint8(v>>16), uint8(v>>8), uint8(v)), nil
	default:
		return 0, fmt.Errorf("color value must be an integer or color string, got %T", v)
	}
	if n < 0 || n > math.MaxUint32 {
		return 0, errors.New("color value out of range")
	}
	c := uint32(n)
	if !rtuiKnownColor(c) {
		return 0, errors.New("invalid packed color value")
	}
	return c, nil
}

func rtuiIntFromAny(v any) (int, bool) {
	switch x := v.(type) {
	case int:
		return x, true
	case int8:
		return int(x), true
	case int16:
		return int(x), true
	case int32:
		return int(x), true
	case int64:
		return int(x), true
	case uint:
		return int(x), true
	case uint8:
		return int(x), true
	case uint16:
		return int(x), true
	case uint32:
		return int(x), true
	case uint64:
		return int(x), true
	case float64:
		if x == math.Trunc(x) {
			return int(x), true
		}
	}
	return 0, false
}

func rtuiFloatFromAny(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case int8:
		return float64(x), true
	case int16:
		return float64(x), true
	case int32:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint:
		return float64(x), true
	case uint8:
		return float64(x), true
	case uint16:
		return float64(x), true
	case uint32:
		return float64(x), true
	case uint64:
		return float64(x), true
	case float32:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

func rtuiBoolFromAny(v any) (bool, bool) {
	b, ok := v.(bool)
	return b, ok
}

func rtuiValidateSingleCellGlyph(s string) error {
	if s == "" {
		return errors.New("glyph cannot be empty")
	}
	if strings.ContainsAny(s, "\x1b\r\n\t") {
		return errors.New("glyph cannot contain terminal control characters")
	}
	tokens := rtuiTokenizeText(s)
	if len(tokens) != 1 || tokens[0].kind != rtuiTextGlyph || tokens[0].width != 1 || tokens[0].text != s {
		return fmt.Errorf("glyph %q must be one single-cell printable glyph", s)
	}
	return nil
}

func rtuiValidateOptionalCellGlyph(s string) error {
	if s == "" {
		return nil
	}
	return rtuiValidateSingleCellGlyph(s)
}

func rtuiValidateGlyphText(s string) error {
	if s == "" {
		return errors.New("glyph cannot be empty")
	}
	for _, r := range s {
		if r == 0x1b || r == '\n' || r == '\r' || r == '\t' || r < 0x20 || r == 0x7f {
			return errors.New("glyph cannot contain terminal control characters")
		}
	}
	if !utf8.ValidString(s) {
		return errors.New("glyph must be valid UTF-8")
	}
	if len([]rune(s)) > 4 {
		return errors.New("glyph is too long")
	}
	return nil
}

func rtuiValidateFormat(s string) error {
	if len(s) > 128 {
		return errors.New("format template is too long")
	}
	for _, r := range s {
		if r == 0x1b || r == '\n' || r == '\r' || r == '\t' || r < 0x20 || r == 0x7f {
			return errors.New("format template cannot contain control characters")
		}
	}
	for i := 0; i < len(s); {
		switch s[i] {
		case '{':
			end := strings.IndexByte(s[i+1:], '}')
			if end < 0 {
				return errors.New("unclosed format placeholder")
			}
			name := s[i+1 : i+1+end]
			switch name {
			case "percent", "value", "max", "remaining", "width":
			default:
				return fmt.Errorf("unknown format placeholder {%s}", name)
			}
			i += end + 2
		case '}':
			return errors.New("unmatched closing brace in format template")
		default:
			i++
		}
	}
	return nil
}

func (t *rtuiTheme) applyStyleMap(role string, raw any) error {
	if role == "" {
		return errors.New("style role name cannot be empty")
	}
	values, ok := raw.(map[string]any)
	if !ok {
		return fmt.Errorf("style %q must be a map", role)
	}
	st := t.styles[role]
	_, hasFG := values["fg"]
	_, hasBG := values["bg"]
	if !hasFG {
		st.fg = 0
	}
	if !hasBG {
		st.bg = 0
	}
	colorSet := false
	reverseSet := false
	for k, v := range values {
		switch k {
		case "fg":
			c, err := rtuiColorFromAny(v)
			if err != nil {
				return fmt.Errorf("style %q fg: %w", role, err)
			}
			st.fg = c
			colorSet = true
		case "bg":
			c, err := rtuiColorFromAny(v)
			if err != nil {
				return fmt.Errorf("style %q bg: %w", role, err)
			}
			st.bg = c
			colorSet = true
		case "bold", "dim", "italic", "underline", "blink", "reverse", "hidden", "crossed":
			if k == "reverse" {
				reverseSet = true
			}
			b, ok := rtuiBoolFromAny(v)
			if !ok {
				return fmt.Errorf("style %q %s must be boolean", role, k)
			}
			var bit uint16
			switch k {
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
			case "hidden":
				bit = rtuiAttrHidden
			case "crossed":
				bit = rtuiAttrCrossed
			}
			if b {
				st.attr |= bit
			} else {
				st.attr &^= bit
			}
		default:
			return fmt.Errorf("unknown style option %q", k)
		}
	}
	if colorSet && !reverseSet {
		// A role that supplies explicit colors should not inherit the default
		// reverse-video attribute from the base theme's role definition.
		st.attr &^= rtuiAttrReverse
	}
	t.styles[role] = st
	t.bgExplicit[role] = hasBG && st.bg != 0
	return nil
}

func (t *rtuiTheme) applyBorderMap(name string, raw any) error {
	if name == "" {
		return errors.New("border style name cannot be empty")
	}
	base := rtuiSingleBorder()
	if existing, ok := t.borderStyles[name]; ok {
		base = existing
	}
	switch v := raw.(type) {
	case string:
		src, ok := t.borderStyles[v]
		if !ok {
			return fmt.Errorf("unknown border style %q referenced by %q", v, name)
		}
		t.borderStyles[name] = src
		return nil
	case map[string]any:
		fields := map[string]*string{
			"tl": &base.TL, "tr": &base.TR, "bl": &base.BL, "br": &base.BR,
			"tm": &base.TM, "bm": &base.BM, "lm": &base.LM, "rm": &base.RM,
			"iv": &base.IV, "ih": &base.IH,
		}
		for k, val := range v {
			ptr, ok := fields[k]
			if !ok {
				return fmt.Errorf("unknown border glyph key %q", k)
			}
			s, ok := val.(string)
			if !ok {
				return fmt.Errorf("border glyph %q must be a string", k)
			}
			if err := rtuiValidateSingleCellGlyph(s); err != nil {
				return fmt.Errorf("border style %q %s: %w", name, k, err)
			}
			*ptr = s
		}
		t.borderStyles[name] = base
		return nil
	default:
		return fmt.Errorf("border style %q must be a style name or glyph map", name)
	}
}

func (t *rtuiTheme) applyGlyphMap(values map[string]any) error {
	for k, v := range values {
		switch k {
		case "progress_h", "progress_v":
			m, ok := v.(map[string]any)
			if !ok {
				return fmt.Errorf("glyphs.%s must be a map", k)
			}
			var pg rtuiProgressGlyphs
			if k == "progress_h" {
				pg = t.progressH
			} else {
				pg = t.progressV
			}
			for gk, gv := range m {
				s, ok := gv.(string)
				if !ok {
					return fmt.Errorf("glyphs.%s.%s must be a string", k, gk)
				}
				switch gk {
				case "filled":
					if err := rtuiValidateSingleCellGlyph(s); err != nil {
						return fmt.Errorf("glyphs.%s.filled: %w", k, err)
					}
					pg.Filled = s
				case "partial":
					if err := rtuiValidateOptionalCellGlyph(s); err != nil {
						return fmt.Errorf("glyphs.%s.partial: %w", k, err)
					}
					pg.Partial = s
				case "empty":
					if err := rtuiValidateSingleCellGlyph(s); err != nil {
						return fmt.Errorf("glyphs.%s.empty: %w", k, err)
					}
					pg.Empty = s
				case "head":
					if err := rtuiValidateOptionalCellGlyph(s); err != nil {
						return fmt.Errorf("glyphs.%s.head: %w", k, err)
					}
					pg.Head = s
				default:
					return fmt.Errorf("unknown %s glyph key %q", k, gk)
				}
			}
			if k == "progress_h" {
				t.progressH = pg
			} else {
				t.progressV = pg
			}
		default:
			s, ok := v.(string)
			if !ok {
				return fmt.Errorf("glyph %q must be a string", k)
			}
			if err := rtuiValidateGlyphText(s); err != nil {
				return fmt.Errorf("glyph %q: %w", k, err)
			}
			t.glyphs[k] = s
		}
	}
	return nil
}

func (t *rtuiTheme) applyMap(m map[string]any) error {
	known := map[string]bool{
		"styles": true, "colors": true, "borders": true, "border_styles": true,
		"glyphs": true, "formats": true, "color_mode": true,
	}
	for section := range m {
		if !known[section] {
			return fmt.Errorf("unknown theme section %q", section)
		}
	}
	for _, section := range []string{"styles", "colors", "border_styles", "glyphs", "formats", "color_mode", "borders"} {
		raw, present := m[section]
		if !present {
			continue
		}
		switch section {
		case "styles", "colors":
			styles, ok := raw.(map[string]any)
			if !ok {
				return fmt.Errorf("theme %s must be a map", section)
			}
			roles := make([]string, 0, len(styles))
			for role := range styles {
				roles = append(roles, role)
			}
			sort.Strings(roles)
			for _, role := range roles {
				if err := t.applyStyleMap(role, styles[role]); err != nil {
					return err
				}
			}
		case "borders":
			borders, ok := raw.(map[string]any)
			if !ok {
				return errors.New("theme borders must be a map")
			}
			roles := make([]string, 0, len(borders))
			for role := range borders {
				roles = append(roles, role)
			}
			sort.Strings(roles)
			for _, role := range roles {
				s, ok := borders[role].(string)
				if !ok {
					return fmt.Errorf("theme border role %q must name a border style", role)
				}
				if _, exists := t.borderStyles[s]; !exists {
					return fmt.Errorf("theme border role %q references unknown style %q", role, s)
				}
				t.borderRoles[role] = s
			}
		case "border_styles":
			borders, ok := raw.(map[string]any)
			if !ok {
				return errors.New("theme border_styles must be a map")
			}
			maps := make([]string, 0, len(borders))
			aliases := make([]string, 0, len(borders))
			for name, val := range borders {
				if _, ok := val.(string); ok {
					aliases = append(aliases, name)
				} else {
					maps = append(maps, name)
				}
			}
			sort.Strings(maps)
			sort.Strings(aliases)
			for _, name := range maps {
				if err := t.applyBorderMap(name, borders[name]); err != nil {
					return err
				}
			}
			pending := aliases
			for len(pending) > 0 {
				next := pending[:0]
				progress := false
				for _, name := range pending {
					alias := borders[name].(string)
					if _, exists := t.borderStyles[alias]; exists {
						if err := t.applyBorderMap(name, alias); err != nil {
							return err
						}
						progress = true
						continue
					}
					next = append(next, name)
				}
				if !progress {
					return fmt.Errorf("theme border style %q references unknown style %q", pending[0], borders[pending[0]])
				}
				pending = next
			}
		case "glyphs":
			glyphs, ok := raw.(map[string]any)
			if !ok {
				return errors.New("theme glyphs must be a map")
			}
			if err := t.applyGlyphMap(glyphs); err != nil {
				return err
			}
		case "formats":
			formats, ok := raw.(map[string]any)
			if !ok {
				return errors.New("theme formats must be a map")
			}
			names := make([]string, 0, len(formats))
			for name := range formats {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				s, ok := formats[name].(string)
				if !ok {
					return fmt.Errorf("format %q must be a string", name)
				}
				if err := rtuiValidateFormat(s); err != nil {
					return fmt.Errorf("format %q: %w", name, err)
				}
				t.formats[name] = s
			}
		case "color_mode":
			s, ok := raw.(string)
			if !ok {
				return errors.New("theme color_mode must be a string")
			}
			switch s {
			case "auto", "mono", "16", "256", "truecolor":
				t.colorMode = s
			default:
				return fmt.Errorf("unknown color_mode %q", s)
			}
		}
	}
	return nil
}

func rtuiBuildTheme(m map[string]any) (*rtuiTheme, error) {
	t := defaultRTUITheme()
	if m != nil {
		if err := t.applyMap(m); err != nil {
			return nil, err
		}
	}
	return t, nil
}

func (t *rtuiTheme) style(role string) rtuiStyle {
	if t == nil {
		return rtuiStyle{}
	}
	st, ok := t.styles[role]
	if !ok {
		return rtuiStyle{}
	}
	return rtuiQuantizeStyle(st, t.colorMode)
}

func (t *rtuiTheme) borderStyle(role string) rtuiBorderChars {
	if t == nil {
		return rtuiSingleBorder()
	}
	name := t.borderRoles[role]
	if name == "" {
		name = role
	}
	if b, ok := t.borderStyles[name]; ok {
		return b
	}
	if b, ok := t.borderStyles[t.borderRoles["default"]]; ok {
		return b
	}
	return rtuiSingleBorder()
}

func (t *rtuiTheme) format(name string) string {
	if t == nil {
		return ""
	}
	return t.formats[name]
}

func (t *rtuiTheme) toMap() map[string]any {
	out := make(map[string]any)
	styles := make(map[string]any, len(t.styles))
	for role, st := range t.styles {
		m := map[string]any{"fg": int(st.fg), "bg": int(st.bg)}
		attrs := []struct {
			name string
			bit  uint16
		}{
			{"bold", rtuiAttrBold}, {"dim", rtuiAttrDim}, {"italic", rtuiAttrItalic},
			{"underline", rtuiAttrUnderline}, {"blink", rtuiAttrBlink},
			{"reverse", rtuiAttrReverse}, {"hidden", rtuiAttrHidden}, {"crossed", rtuiAttrCrossed},
		}
		for _, a := range attrs {
			if st.attr&a.bit != 0 {
				m[a.name] = true
			}
		}
		styles[role] = m
	}
	out["styles"] = styles
	borders := make(map[string]any, len(t.borderRoles))
	for role, name := range t.borderRoles {
		borders[role] = name
	}
	out["borders"] = borders
	borderStyles := make(map[string]any, len(t.borderStyles))
	for name, b := range t.borderStyles {
		borderStyles[name] = map[string]any{
			"tl": b.TL, "tr": b.TR, "bl": b.BL, "br": b.BR,
			"tm": b.TM, "bm": b.BM, "lm": b.LM, "rm": b.RM,
			"iv": b.IV, "ih": b.IH,
		}
	}
	out["border_styles"] = borderStyles
	glyphs := make(map[string]any, len(t.glyphs)+2)
	for k, v := range t.glyphs {
		glyphs[k] = v
	}
	glyphs["progress_h"] = map[string]any{"filled": t.progressH.Filled, "partial": t.progressH.Partial, "empty": t.progressH.Empty, "head": t.progressH.Head}
	glyphs["progress_v"] = map[string]any{"filled": t.progressV.Filled, "partial": t.progressV.Partial, "empty": t.progressV.Empty, "head": t.progressV.Head}
	out["glyphs"] = glyphs
	formats := make(map[string]any, len(t.formats))
	for k, v := range t.formats {
		formats[k] = v
	}
	out["formats"] = formats
	out["color_mode"] = t.colorMode
	return out
}

func rtuiXtermIndexRGB(idx int) (int, int, int) {
	if idx < 16 {
		palette := [16][3]int{
			{0, 0, 0}, {128, 0, 0}, {0, 128, 0}, {128, 128, 0},
			{0, 0, 128}, {128, 0, 128}, {0, 128, 128}, {192, 192, 192},
			{128, 128, 128}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
			{0, 0, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
		}
		return palette[idx][0], palette[idx][1], palette[idx][2]
	}
	if idx >= 232 {
		v := 8 + (idx-232)*10
		return v, v, v
	}
	levels := [6]int{0, 95, 135, 175, 215, 255}
	n := idx - 16
	r := levels[n/36]
	g := levels[(n/6)%6]
	b := levels[n%6]
	return r, g, b
}

func rtuiColorRGBParts(c uint32) (int, int, int, bool) {
	if c&0xff000000 == rtuiColorRGBFlag {
		return int((c >> 16) & 0xff), int((c >> 8) & 0xff), int(c & 0xff), true
	}
	if c&0xff000000 == rtuiColorIndexedFlag {
		r, g, b := rtuiXtermIndexRGB(int(c & 0xff))
		return r, g, b, true
	}
	return 0, 0, 0, false
}

func rtuiNearestIndexed16(r, g, b int) uint8 {
	palette := [16][3]int{
		{0, 0, 0}, {128, 0, 0}, {0, 128, 0}, {128, 128, 0},
		{0, 0, 128}, {128, 0, 128}, {0, 128, 128}, {192, 192, 192},
		{128, 128, 128}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
		{0, 0, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
	}
	best := 0
	bestDist := int64(1 << 62)
	for i, p := range palette {
		dr := int64(r - p[0])
		dg := int64(g - p[1])
		db := int64(b - p[2])
		d := dr*dr + dg*dg + db*db
		if d < bestDist {
			bestDist = d
			best = i
		}
	}
	return uint8(best)
}

func rtuiRGBTo256(r, g, b int) uint8 {
	to6 := func(v int) int {
		if v < 48 {
			return 0
		}
		if v < 115 {
			return 1
		}
		x := (v - 35) / 40
		if x > 5 {
			x = 5
		}
		return x
	}
	return uint8(16 + 36*to6(r) + 6*to6(g) + to6(b))
}

func rtuiQuantizeColor(c uint32, mode string) uint32 {
	if c == 0 || mode == "auto" || mode == "truecolor" {
		return c
	}
	if mode == "mono" {
		return 0
	}
	r, g, b, ok := rtuiColorRGBParts(c)
	if !ok {
		return c
	}
	switch mode {
	case "16":
		return rtuiColorIndexed(rtuiNearestIndexed16(r, g, b))
	case "256":
		if c&0xff000000 == rtuiColorIndexedFlag {
			return c
		}
		return rtuiColorIndexed(rtuiRGBTo256(r, g, b))
	}
	return c
}

func rtuiQuantizeStyle(st rtuiStyle, mode string) rtuiStyle {
	st.fg = rtuiQuantizeColor(st.fg, mode)
	st.bg = rtuiQuantizeColor(st.bg, mode)
	return st
}

func rtuiStyleFromMap(m map[string]any, base rtuiStyle, theme *rtuiTheme) (rtuiStyle, error) {
	st := base
	if role, ok := m["style_role"]; ok {
		s, ok := role.(string)
		if !ok || s == "" {
			return st, errors.New("style_role must be a non-empty string")
		}
		if _, exists := theme.styles[s]; !exists {
			return st, fmt.Errorf("unknown theme style role %q", s)
		}
		st = theme.styles[s]
	}
	for k, v := range m {
		switch k {
		case "fg", "bg":
			c, err := rtuiColorFromAny(v)
			if err != nil {
				return st, err
			}
			if k == "fg" {
				st.fg = c
			} else {
				st.bg = c
			}
		case "bold", "dim", "italic", "underline", "blink", "reverse", "hidden", "crossed":
			b, ok := rtuiBoolFromAny(v)
			if !ok {
				return st, fmt.Errorf("%s must be boolean", k)
			}
			var bit uint16
			switch k {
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
			case "hidden":
				bit = rtuiAttrHidden
			case "crossed":
				bit = rtuiAttrCrossed
			}
			if b {
				st.attr |= bit
			} else {
				st.attr &^= bit
			}
		}
	}
	return rtuiQuantizeStyle(st, theme.colorMode), nil
}

func rtuiExpandFormat(format string, ratio, value, min, max float64, barWidth int) string {
	out := format
	percent := int(math.Round(ratio * 100))
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	formatNumber := func(f float64) string {
		if f == math.Trunc(f) && math.Abs(f) < 1e15 {
			return strconv.FormatInt(int64(f), 10)
		}
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	replacements := map[string]string{
		"{percent}":   strconv.Itoa(percent),
		"{value}":     formatNumber(value),
		"{max}":       formatNumber(max),
		"{remaining}": formatNumber(max - value),
		"{width}":     strconv.Itoa(barWidth),
	}
	for k, v := range replacements {
		out = strings.ReplaceAll(out, k, v)
	}
	return out
}
