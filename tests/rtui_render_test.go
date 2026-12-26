package main

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

func TestRTUICellCompact(t *testing.T) {
	if sz := unsafe.Sizeof(rtuiCell{}); sz > 32 {
		t.Fatalf("rtuiCell size = %d, want <= 32", sz)
	}
}

func TestRTUITokenizeSanitizesControls(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"a\x1b[31mred\x1b[0m\x07", "ared"},
		{"\x1b]0;title\x07ok\x1b[2J!", "ok!"},
		{"A\x1bPdcs\x1b\\B", "AB"},
		{"x\x00\x01\x7fy", "xy"},
		{"e\u0301", "e\u0301"},
		{"界", "界"},
	}
	for _, tc := range cases {
		var out strings.Builder
		for _, tok := range rtuiTokenizeText(tc.in) {
			if tok.kind == rtuiTextGlyph {
				out.WriteString(tok.text)
			}
		}
		if got := out.String(); got != tc.want {
			t.Errorf("rtuiTokenizeText(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestRTUIRendererTextAndClipping(t *testing.T) {
	r := newRTUIRenderer(6, 3)
	if n := r.putText(0, 0, "ab\ncd"); n != 4 {
		t.Fatalf("putText newline placed = %d, want 4", n)
	}
	if r.desired.cellAt(0, 0).glyph != "a" || r.desired.cellAt(1, 0).glyph != "b" ||
		r.desired.cellAt(0, 1).glyph != "c" || r.desired.cellAt(1, 1).glyph != "d" {
		t.Fatalf("newline layout wrong: %+v", r.desired.cells)
	}
	rtab := newRTUIRenderer(9, 1)
	if n := rtab.putText(0, 0, "\tx"); n != 9 {
		t.Fatalf("tab placed = %d, want 9", n)
	}
	if rtab.desired.cellAt(8, 0).glyph != "x" {
		t.Fatalf("tab did not place x at col 8")
	}

	r.clear()
	if n := r.putText(2, 4, "xyz"); n != 2 {
		t.Fatalf("right clipping placed = %d, want 2", n)
	}
	if r.desired.cellAt(4, 2).glyph != "x" || r.desired.cellAt(5, 2).glyph != "y" {
		t.Fatalf("right clipped cells wrong")
	}

	r.clear()
	if n := r.putText(0, -2, "ABCD"); n != 2 {
		t.Fatalf("left clipping placed = %d, want 2", n)
	}
	if r.desired.cellAt(0, 0).glyph != "C" || r.desired.cellAt(1, 0).glyph != "D" {
		t.Fatalf("left clipped cells wrong")
	}
	if n := r.putText(-1, 0, "ABC"); n != 0 {
		t.Fatalf("negative row placed = %d, want 0", n)
	}
	if n := r.putText(99, 0, "ABC"); n != 0 {
		t.Fatalf("out-of-range row placed = %d, want 0", n)
	}
}

func TestRTUIRendererWideAndCombining(t *testing.T) {
	r := newRTUIRenderer(8, 2)
	if n := r.putText(0, 0, "界e\u0301\x1b[31m!\x07"); n != 3 {
		t.Fatalf("placed = %d, want 3 glyphs", n)
	}
	c0 := r.desired.cellAt(0, 0)
	c1 := r.desired.cellAt(1, 0)
	c2 := r.desired.cellAt(2, 0)
	c3 := r.desired.cellAt(3, 0)
	if c0.glyph != "界" || c0.width != 2 {
		t.Fatalf("wide lead = %+v", c0)
	}
	if c1.width != 0 || c1.glyph != "" {
		t.Fatalf("wide continuation = %+v", c1)
	}
	if c2.glyph != "e\u0301" || c2.width != 1 {
		t.Fatalf("combining glyph = %+v", c2)
	}
	if c3.glyph != "!" || c3.width != 1 {
		t.Fatalf("sanitized glyph = %+v", c3)
	}

	// Overwrite the continuation cell: the old wide lead must be cleared too.
	if n := r.putText(0, 1, "X"); n != 1 {
		t.Fatalf("overwrite placed = %d, want 1", n)
	}
	if r.desired.cellAt(0, 0).glyph != " " || r.desired.cellAt(0, 0).width != 1 {
		t.Fatalf("old wide lead not cleared: %+v", r.desired.cellAt(0, 0))
	}
	if r.desired.cellAt(1, 0).glyph != "X" || r.desired.cellAt(1, 0).width != 1 {
		t.Fatalf("overwritten cell = %+v", r.desired.cellAt(1, 0))
	}

	// Overwrite a wide glyph from its lead and from the cell after it.
	r.clear()
	r.putText(0, 0, "A界B")
	if r.desired.cellAt(3, 0).glyph != "B" {
		t.Fatalf("setup wide layout failed")
	}
	r.putText(0, 2, "Z")
	if r.desired.cellAt(1, 0).glyph != " " || r.desired.cellAt(2, 0).glyph != "Z" || r.desired.cellAt(3, 0).glyph != "B" {
		t.Fatalf("wide middle overwrite wrong: %+v", r.desired.cells)
	}
}

func TestRTUIRendererDifferentialAndStyles(t *testing.T) {
	r := newRTUIRenderer(4, 2)
	r.putText(0, 0, "abc")
	r.desired.setCell(3, 0, "d", 1, rtuiColorIndexed(1), 0, rtuiAttrBold)
	r.putText(0, 1, "ef")

	var writes [][]byte
	write := func(b []byte) error {
		cp := append([]byte(nil), b...)
		writes = append(writes, cp)
		return nil
	}
	if err := r.renderFrame(write); err != nil {
		t.Fatal(err)
	}
	if len(writes) != 1 {
		t.Fatalf("initial render writes = %d, want 1", len(writes))
	}
	first := string(writes[0])
	if !strings.Contains(first, "\x1b[2J") {
		t.Fatalf("initial render missing full clear: %q", first)
	}
	if !strings.Contains(first, "aef") || !strings.Contains(first, "ef") {
		t.Fatalf("initial render missing text: %q", first)
	}
	if !strings.Contains(first, "\x1b[1;31md") {
		t.Fatalf("initial render missing style transition: %q", first)
	}
	if !strings.Contains(first, "\x1b[0m") {
		t.Fatalf("initial render did not reset style: %q", first)
	}

	// No changes: no terminal write.
	if err := r.renderFrame(write); err != nil {
		t.Fatal(err)
	}
	if len(writes) != 1 {
		t.Fatalf("unchanged render wrote again: %d", len(writes))
	}

	// Change one cell: only a small diff should be emitted.
	r.putText(0, 1, "X")
	if err := r.renderFrame(write); err != nil {
		t.Fatal(err)
	}
	if len(writes) != 2 {
		t.Fatalf("diff render writes = %d, want 2", len(writes))
	}
	diff := string(writes[1])
	if strings.Contains(diff, "\x1b[2J") {
		t.Fatalf("incremental render performed full clear: %q", diff)
	}
	if !strings.Contains(diff, "\x1b[1;2H") || !strings.Contains(diff, "X") {
		t.Fatalf("diff render wrong: %q", diff)
	}

	// Invalidate forces a full redraw.
	r.invalidate()
	if err := r.renderFrame(write); err != nil {
		t.Fatal(err)
	}
	if len(writes) != 3 || !strings.Contains(string(writes[2]), "\x1b[2J") {
		t.Fatalf("invalidate did not force full redraw")
	}
}

func TestRTUIRendererWideDiffAndResize(t *testing.T) {
	r := newRTUIRenderer(4, 1)
	r.putText(0, 0, "界")
	var writes [][]byte
	write := func(b []byte) error {
		writes = append(writes, append([]byte(nil), b...))
		return nil
	}
	if err := r.renderFrame(write); err != nil {
		t.Fatal(err)
	}
	r.putText(0, 0, "a")
	if err := r.renderFrame(write); err != nil {
		t.Fatal(err)
	}
	if len(writes) < 2 {
		t.Fatal("missing wide diff write")
	}
	diff := string(writes[1])
	if strings.Contains(diff, "\x1b[2J") || !strings.Contains(diff, "a ") {
		t.Fatalf("wide replacement diff = %q, want narrow cell plus cleared continuation", diff)
	}
	if r.desired.cellAt(0, 0).glyph != "a" || r.desired.cellAt(1, 0).glyph != " " {
		t.Fatalf("desired wide replacement wrong")
	}

	// Resize clears buffers and marks invalid.
	r.resize(2, 2)
	if !r.invalid || r.width != 2 || r.height != 2 {
		t.Fatalf("resize state wrong")
	}
	r.putText(0, 0, "xy")
	if err := r.renderFrame(write); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(writes[len(writes)-1]), "\x1b[2J") {
		t.Fatalf("render after resize was not a full redraw")
	}
}

func TestRTUIRendererWriteFailureInvalidates(t *testing.T) {
	r := newRTUIRenderer(3, 1)
	r.putText(0, 0, "abc")
	errWrite := errors.New("write failed")
	if err := r.renderFrame(func([]byte) error { return errWrite }); !errors.Is(err, errWrite) {
		t.Fatalf("render error = %v, want %v", err, errWrite)
	}
	if !r.invalid {
		t.Fatal("failed write should invalidate displayed state")
	}
	var got []byte
	if err := r.renderFrame(func(b []byte) error {
		got = append(got, b...)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got, []byte("\x1b[2J")) {
		t.Fatalf("recovery render was not full redraw: %q", got)
	}
}

func TestRTUIRendererZeroSize(t *testing.T) {
	r := newRTUIRenderer(0, 0)
	if n := r.putText(0, 0, "abc"); n != 0 {
		t.Fatalf("zero-size placed = %d, want 0", n)
	}
	called := false
	if err := r.renderFrame(func([]byte) error {
		called = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("zero-size render should not write")
	}
}

func TestRTUIEmojiClusterWidthsAndTokenization(t *testing.T) {
	flagEngland := "🏴\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F"
	cases := []struct {
		name  string
		text  string
		width int
	}{
		{"koala", "🐨", 2},
		{"apple", "🍎", 2},
		{"rocket", "🚀", 2},
		{"sparkles", "✨", 2},
		{"flag-tags", flagEngland, 2},
		{"flag-ri", "🇺🇸", 2},
		{"zwj-family", "👨\u200d👩\u200d👧\u200d👦", 2},
		{"skin-tone", "👍🏽", 2},
		{"keycap", "1\ufe0f\u20e3", 2},
		{"heart-vs16", "\u2764\ufe0f", 2},
		{"combining", "e\u0301", 1},
	}
	for _, tc := range cases {
		clusters := rtuiLineClusters(tc.text)
		if len(clusters) != 1 || clusters[0].text != tc.text || clusters[0].width != tc.width {
			t.Errorf("%s: line clusters = %#v, want one cluster width %d", tc.name, clusters, tc.width)
		}
		bounds := rtuiGraphemeBounds(tc.text)
		runes := len([]rune(tc.text))
		if len(bounds) != 2 || bounds[0] != 0 || bounds[1] != runes {
			t.Errorf("%s: grapheme bounds = %v, want [0 %d]", tc.name, bounds, runes)
		}
		if got := rtuiTextDisplayCol(tc.text, runes); got != tc.width {
			t.Errorf("%s: display col = %d, want %d", tc.name, got, tc.width)
		}
		tokens := rtuiTokenizeText(tc.text)
		glyphs := make([]rtuiTextToken, 0, len(tokens))
		for _, tok := range tokens {
			if tok.kind == rtuiTextGlyph {
				glyphs = append(glyphs, tok)
			}
		}
		if len(glyphs) != 1 || glyphs[0].text != tc.text || glyphs[0].width != tc.width {
			t.Errorf("%s: tokenized glyphs = %#v, want one width-%d token", tc.name, glyphs, tc.width)
		}

		r := newRTUIRenderer(8, 1)
		n := r.putText(0, 0, "A"+tc.text+"B")
		if n != 3 {
			t.Errorf("%s: putText placed %d glyphs, want 3", tc.name, n)
		}
		if r.desired.cellAt(0, 0).glyph != "A" || r.desired.cellAt(0, 0).width != 1 {
			t.Errorf("%s: leading A cell = %+v", tc.name, r.desired.cellAt(0, 0))
		}
		c1 := r.desired.cellAt(1, 0)
		if c1.glyph != tc.text || int(c1.width) != tc.width {
			t.Errorf("%s: cluster cell = %+v", tc.name, c1)
		}
		next := 1 + tc.width
		if tc.width == 2 && r.desired.cellAt(2, 0).width != 0 {
			t.Errorf("%s: wide continuation cell = %+v", tc.name, r.desired.cellAt(2, 0))
		}
		if got := r.desired.cellAt(next, 0); got.glyph != "B" || got.width != 1 {
			t.Errorf("%s: trailing B cell = %+v, want at %d", tc.name, got, next)
		}
	}
}

type rtuiBenchTerminal struct {
	width, height int
	bytesWritten  atomic.Int64
	writes        atomic.Int64
}

func (t *rtuiBenchTerminal) size() (int, int, error) { return t.width, t.height, nil }
func (t *rtuiBenchTerminal) write(p []byte) error {
	t.bytesWritten.Add(int64(len(p)))
	t.writes.Add(1)
	return nil
}
func (t *rtuiBenchTerminal) enterRaw() error     { return nil }
func (t *rtuiBenchTerminal) leaveRaw() error     { return nil }
func (t *rtuiBenchTerminal) enterAlt() error     { return nil }
func (t *rtuiBenchTerminal) leaveAlt() error     { return nil }
func (t *rtuiBenchTerminal) enableMouse() error  { return nil }
func (t *rtuiBenchTerminal) disableMouse() error { return nil }
func (t *rtuiBenchTerminal) hideCursor() error   { return nil }
func (t *rtuiBenchTerminal) showCursor() error   { return nil }

func newRTUIBenchSession(b *testing.B, width, height int) (*rtuiBenchTerminal, *rtuiSession) {
	b.Helper()
	resetRTUITestState()
	term := &rtuiBenchTerminal{width: width, height: height}
	if err := rtuiOpenWithTerminal(term); err != nil {
		b.Fatalf("open bench session: %v", err)
	}
	b.Cleanup(func() {
		_ = rtuiCloseSession()
		resetRTUITestState()
	})
	s := rtuiActiveSession()
	if s == nil {
		b.Fatal("no active bench session")
	}
	return term, s
}

func BenchmarkRTUIRendererUnchanged(b *testing.B) {
	r := newRTUIRenderer(120, 40)
	for y := 0; y < r.height; y++ {
		r.putText(y, 0, strings.Repeat("x", r.width))
	}
	discard := func([]byte) error { return nil }
	if err := r.renderFrame(discard); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := r.renderFrame(discard); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRTUIRendererSingleCellUpdate(b *testing.B) {
	r := newRTUIRenderer(120, 40)
	for y := 0; y < r.height; y++ {
		r.putText(y, 0, strings.Repeat("x", r.width))
	}
	if err := r.renderFrame(func([]byte) error { return nil }); err != nil {
		b.Fatal(err)
	}
	var total int64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ch := "a"
		if i&1 == 1 {
			ch = "b"
		}
		r.putText(10, 10, ch)
		if err := r.renderFrame(func(p []byte) error {
			total += int64(len(p))
			return nil
		}); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(total)/float64(b.N), "output-bytes/op")
}

func BenchmarkRTUIRendererFullScreenUpdate(b *testing.B) {
	r := newRTUIRenderer(120, 40)
	if err := r.renderFrame(func([]byte) error { return nil }); err != nil {
		b.Fatal(err)
	}
	var total int64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.clear()
		ch := byte('a')
		if i&1 == 1 {
			ch = 'b'
		}
		line := strings.Repeat(string([]byte{ch}), r.width)
		for y := 0; y < r.height; y++ {
			r.putText(y, 0, line)
		}
		if err := r.renderFrame(func(p []byte) error {
			total += int64(len(p))
			return nil
		}); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(total)/float64(b.N), "output-bytes/op")
}

func BenchmarkRTUIWidgetSetDifferential(b *testing.B) {
	term, _ := newRTUIBenchSession(b, 120, 40)
	label, err := rtuiSessionCreateWidget("label")
	if err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionSetWidget(label, map[string]any{"x": 2, "y": 2, "width": 40, "height": 1, "text": "initial"}); err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionAddWidget(0, label); err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		b.Fatal(err)
	}
	term.bytesWritten.Store(0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		text := "alpha"
		if i&1 == 1 {
			text = "bravo"
		}
		if err := rtuiSessionSetWidget(label, map[string]any{"text": text}); err != nil {
			b.Fatal(err)
		}
		if err := rtuiSessionRender(); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(term.bytesWritten.Load())/float64(b.N), "output-bytes/op")
}

func BenchmarkRTUITableScroll(b *testing.B) {
	term, _ := newRTUIBenchSession(b, 100, 30)
	rows := make([]any, 200)
	for i := range rows {
		rows[i] = []any{i, "row"}
	}
	table, err := rtuiSessionCreateWidget("table")
	if err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionSetWidget(table, map[string]any{
		"x": 1, "y": 1, "width": 60, "height": 20,
		"rows": rows,
	}); err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionAddWidget(0, table); err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		b.Fatal(err)
	}
	term.bytesWritten.Store(0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := rtuiSessionSetWidget(table, map[string]any{"selected": i % len(rows)}); err != nil {
			b.Fatal(err)
		}
		if err := rtuiSessionRender(); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(term.bytesWritten.Load())/float64(b.N), "output-bytes/op")
}

func BenchmarkRTUILayout(b *testing.B) {
	for _, count := range []int{10, 100, 500} {
		b.Run(fmt.Sprintf("widgets=%d", count), func(b *testing.B) {
			_, s := newRTUIBenchSession(b, 120, 40)
			for i := 0; i < count; i++ {
				id, err := rtuiSessionCreateWidget("label")
				if err != nil {
					b.Fatal(err)
				}
				if err := rtuiSessionSetWidget(id, map[string]any{
					"x": i%20 + 1, "y": i/20 + 1, "width": 6, "height": 1, "text": "x",
				}); err != nil {
					b.Fatal(err)
				}
				if err := rtuiSessionAddWidget(0, id); err != nil {
					b.Fatal(err)
				}
			}
			s.mu.Lock()
			s.root.rect = rtuiRect{x: 0, y: 0, w: s.renderer.width, h: s.renderer.height}
			s.mu.Unlock()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.mu.Lock()
				rtuiLayoutWidget(s.root, s.theme)
				s.mu.Unlock()
			}
		})
	}
}

func BenchmarkRTUIAsyncSubmit(b *testing.B) {
	term, _ := newRTUIBenchSession(b, 100, 30)
	label, err := rtuiSessionCreateWidget("label")
	if err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionSetWidget(label, map[string]any{"x": 1, "y": 1, "width": 30, "height": 1, "text": "initial"}); err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionAddWidget(0, label); err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		b.Fatal(err)
	}
	term.bytesWritten.Store(0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		text := "queued-a"
		if i&1 == 1 {
			text = "queued-b"
		}
		if err := rtuiSessionSubmit(label, map[string]any{"text": text}, 0); err != nil {
			b.Fatal(err)
		}
		if err := rtuiSessionRender(); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(term.bytesWritten.Load())/float64(b.N), "output-bytes/op")
}

func BenchmarkRTUIAsyncSubmitParallel(b *testing.B) {
	_, _ = newRTUIBenchSession(b, 100, 30)
	label, err := rtuiSessionCreateWidget("label")
	if err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionSetWidget(label, map[string]any{"x": 1, "y": 1, "width": 30, "height": 1, "text": "initial"}); err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionAddWidget(0, label); err != nil {
		b.Fatal(err)
	}
	if err := rtuiSessionRender(); err != nil {
		b.Fatal(err)
	}
	var failures atomic.Int64
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if err := rtuiSessionSubmit(label, map[string]any{"text": "queued"}, 0); err != nil {
				failures.Add(1)
				return
			}
			if err := rtuiSessionRender(); err != nil {
				failures.Add(1)
				return
			}
		}
	})
	b.StopTimer()
	if failures.Load() != 0 {
		b.Fatalf("parallel submit failures = %d", failures.Load())
	}
}

func BenchmarkRTUIPollIdleNonblocking(b *testing.B) {
	_, _ = newRTUIBenchSession(b, 80, 24)
	// Prime the session state so the benchmark measures idle polling only.
	if ev, err := rtuiSessionPoll(0); err != nil || ev != nil {
		b.Fatalf("initial idle poll = %#v, %v", ev, err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ev, err := rtuiSessionPoll(0)
		if err != nil {
			b.Fatal(err)
		}
		if ev != nil {
			b.Fatalf("unexpected idle event: %#v", ev)
		}
	}
}

func BenchmarkRTUISessionOpenClose(b *testing.B) {
	resetRTUITestState()
	b.Cleanup(resetRTUITestState)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		term := &rtuiBenchTerminal{width: 80, height: 24}
		if err := rtuiOpenWithTerminal(term); err != nil {
			b.Fatal(err)
		}
		if err := rtuiCloseSession(); err != nil {
			b.Fatal(err)
		}
	}
}

type rtuiBenchIdleInputTerminal struct {
	*rtuiBenchTerminal
	wakes atomic.Int64
}

func (t *rtuiBenchIdleInputTerminal) readInput(timeoutMs int) ([]byte, bool, error) {
	t.wakes.Add(1)
	if timeoutMs > 0 {
		time.Sleep(time.Duration(timeoutMs) * time.Millisecond)
	}
	return nil, false, nil
}

func BenchmarkRTUIPollIdleTimeoutWakeups(b *testing.B) {
	resetRTUITestState()
	term := &rtuiBenchIdleInputTerminal{rtuiBenchTerminal: &rtuiBenchTerminal{width: 80, height: 24}}
	if err := rtuiOpenWithTerminal(term); err != nil {
		b.Fatal(err)
	}
	defer func() {
		_ = rtuiCloseSession()
		resetRTUITestState()
	}()
	if ev, err := rtuiSessionPoll(0); err != nil || ev != nil {
		b.Fatalf("initial poll = %#v, %v", ev, err)
	}
	term.wakes.Store(0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ev, err := rtuiSessionPoll(25)
		if err != nil || ev != nil {
			b.Fatalf("idle timeout poll = %#v, %v", ev, err)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(term.wakes.Load())/float64(b.N), "wakes/op")
}

func BenchmarkRTUITableScrollSizes(b *testing.B) {
	for _, rowsCount := range []int{100, 1000, 10000} {
		for _, tree := range []bool{false, true} {
			name := fmt.Sprintf("rows=%d/tree=%v", rowsCount, tree)
			b.Run(name, func(b *testing.B) {
				term, _ := newRTUIBenchSession(b, 100, 24)
				rows := make([]any, rowsCount)
				for i := range rows {
					if tree {
						rows[i] = map[string]any{
							"cells":    []any{i, fmt.Sprintf("row-%d", i), i % 100},
							"children": []any{map[string]any{"cells": []any{i, "child", 1}}},
						}
					} else {
						rows[i] = []any{i, fmt.Sprintf("row-%d", i), i % 100}
					}
				}
				table, err := rtuiSessionCreateWidget("table")
				if err != nil {
					b.Fatal(err)
				}
				opts := map[string]any{
					"x": 1, "y": 1, "width": 80, "height": 20,
					"headers": []any{"ID", "NAME", "PCT"},
					"rows":    rows,
				}
				if tree {
					opts["tree"] = true
				}
				if err := rtuiSessionSetWidget(table, opts); err != nil {
					b.Fatal(err)
				}
				if err := rtuiSessionAddWidget(0, table); err != nil {
					b.Fatal(err)
				}
				if err := rtuiSessionRender(); err != nil {
					b.Fatal(err)
				}
				term.bytesWritten.Store(0)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if err := rtuiSessionSetWidget(table, map[string]any{"selected": i % rowsCount}); err != nil {
						b.Fatal(err)
					}
					if err := rtuiSessionRender(); err != nil {
						b.Fatal(err)
					}
				}
				b.StopTimer()
				b.ReportMetric(float64(term.bytesWritten.Load())/float64(b.N), "output-bytes/op")
			})
		}
	}
}
