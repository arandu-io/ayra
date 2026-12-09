package shell

import (
	"image"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/app"
	"github.com/arandu-io/ayra/engine/gpu/headless"
	"github.com/arandu-io/ayra/engine/io/event"
	"github.com/arandu-io/ayra/engine/op"
	"github.com/arandu-io/ayra/engine/unit"
	"github.com/arandu-io/ayra/theme"
)

// A camera screen among others asks, on the frames it draws, for the window
// to stay clear so the camera's preview behind it shows; the other screens get
// their ground back. Each frame is drawn on a surface with nothing under it,
// and its corner -- under the status bar -- is read.
func TestAScreenCanAskForATransparentWindowFrameByFrame(t *testing.T) {
	win, err := headless.NewWindow(40, 80)
	if err != nil {
		t.Skipf("no drawing surface: %v", err)
	}
	defer win.Release()

	var corners []uint8 // the alpha under the status bar, per frame
	var bars []bool     // whether the bars were transparent after each frame
	shot := func(ops *op.Ops) {
		if err := win.Frame(ops); err != nil {
			t.Fatalf("frame: %v", err)
		}
		img := image.NewRGBA(image.Rectangle{Max: win.Size()})
		if err := win.Screenshot(img); err != nil {
			t.Fatalf("screenshot: %v", err)
		}
		corners = append(corners, img.RGBAAt(1, 1).A)
	}
	inset := func() app.FrameEvent {
		return app.FrameEvent{
			Size:   image.Pt(40, 80),
			Insets: app.Insets{Top: 10, Bottom: 10},
			Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Frame:  shot,
		}
	}
	host := &scripted{events: []event.Event{inset(), inset(), inset(), inset(), app.DestroyEvent{}}}
	clear := []bool{false, true, true, false}
	frame := 0
	err = loop(host, Config{Title: "x", Scheme: theme.Light}, nil, func(c ayra.Context) ayra.Dimensions {
		if frame > 0 {
			bars = append(bars, host.bars.StatusColor.A == 0 && host.bars.NavigationColor.A == 0)
		}
		c.Overlay.Transparent = clear[frame]
		frame++
		return ayra.Dimensions{}
	})
	if err != nil {
		t.Fatalf("loop: %v", err)
	}

	for i, want := range clear {
		if got := corners[i] == 0; got != want {
			t.Errorf("frame %d: the strip under the status bar has alpha %d, want transparent %v", i, corners[i], want)
		}
	}
	// The bars follow from the next frame: clear after frames 1 and 2 asked,
	// painted again after frame 3 stopped asking.
	if want := []bool{false, true, true}; len(bars) != 3 || bars[0] != want[0] || bars[1] != want[1] || bars[2] != want[2] {
		t.Errorf("the bars were transparent at frames 1-3: %v, want %v", bars, want)
	}
}
