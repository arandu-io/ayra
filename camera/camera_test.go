package camera_test

import (
	"errors"
	"image"
	"math"
	"runtime"
	"testing"

	"github.com/arandu-io/ayra/camera"
)

// A screen asks whether there is a camera before it asks for one, and the
// answer has to be the one Start gives.
func TestSupportedIsWhatStartCanDo(t *testing.T) {
	want := runtime.GOOS == "android" || runtime.GOOS == "ios"
	if camera.Supported() != want {
		t.Fatalf("Supported() = %v on %s, want %v", camera.Supported(), runtime.GOOS, want)
	}
	if want {
		return
	}
	if err := camera.Start(camera.Config{OnFrame: func(camera.Frame) {}}); !errors.Is(err, camera.ErrUnsupported) {
		t.Errorf("Start = %v, want ErrUnsupported", err)
	}
	if err := camera.SetTorch(true); !errors.Is(err, camera.ErrUnsupported) {
		t.Errorf("SetTorch = %v, want ErrUnsupported", err)
	}
	if err := camera.SetFacing(camera.Front); !errors.Is(err, camera.ErrUnsupported) {
		t.Errorf("SetFacing = %v, want ErrUnsupported", err)
	}
	if err := camera.SetZoom(2); !errors.Is(err, camera.ErrUnsupported) {
		t.Errorf("SetZoom = %v, want ErrUnsupported", err)
	}
	if err := camera.SetExposureBias(-1); !errors.Is(err, camera.ErrUnsupported) {
		t.Errorf("SetExposureBias = %v, want ErrUnsupported", err)
	}
	if err := camera.SetMonochrome(true); !errors.Is(err, camera.ErrUnsupported) {
		t.Errorf("SetMonochrome = %v, want ErrUnsupported", err)
	}
	camera.Stop() // does nothing, and does not panic
}

func TestStartRefusesAConfigurationItCannotUse(t *testing.T) {
	if err := camera.Start(camera.Config{}); err == nil || errors.Is(err, camera.ErrUnsupported) {
		t.Errorf("Start without OnFrame = %v, want a refusal of the configuration", err)
	}
	bad := []camera.Config{
		{Width: -1, Height: 720, OnFrame: func(camera.Frame) {}},
		{Facing: camera.Facing(7), OnFrame: func(camera.Frame) {}},
		{FrameRate: -1, OnFrame: func(camera.Frame) {}},
		{FrameRate: 241, OnFrame: func(camera.Frame) {}},
		// Below 1 would move to another lens; a zoom is a number of times.
		{Zoom: 0.5, OnFrame: func(camera.Frame) {}},
		{Zoom: math.NaN(), OnFrame: func(camera.Frame) {}},
		{ExposureBias: 20, OnFrame: func(camera.Frame) {}},
		{ExposureBias: math.Inf(-1), OnFrame: func(camera.Frame) {}},
	}
	for _, cfg := range bad {
		if err := camera.Start(cfg); err == nil || errors.Is(err, camera.ErrUnsupported) {
			t.Errorf("Start(%+v) = %v, want a refusal of the configuration", cfg, err)
		}
	}
	if err := camera.SetFacing(camera.Facing(7)); err == nil || errors.Is(err, camera.ErrUnsupported) {
		t.Errorf("SetFacing(7) = %v, want a refusal", err)
	}
	for _, z := range []float64{0, 0.9, math.Inf(1)} {
		if err := camera.SetZoom(z); err == nil || errors.Is(err, camera.ErrUnsupported) {
			t.Errorf("SetZoom(%v) = %v, want a refusal", z, err)
		}
	}
	if err := camera.SetExposureBias(math.NaN()); err == nil || errors.Is(err, camera.ErrUnsupported) {
		t.Errorf("SetExposureBias(NaN) = %v, want a refusal", err)
	}
}

// The native preview fills the view the way the box drawn over it must:
// scaled until no side is short, centred, the overflow cut evenly.
func TestCoverFillsTheViewAndCentresTheOverflow(t *testing.T) {
	cases := []struct {
		picture, view image.Point
		scale         float64
		offset        image.Point
	}{
		{image.Pt(1080, 1920), image.Pt(1080, 2400), 1.25, image.Pt(-135, 0)},
		{image.Pt(1920, 1080), image.Pt(2400, 1080), 1.25, image.Pt(0, -135)},
		{image.Pt(1920, 1080), image.Pt(1920, 1080), 1, image.Pt(0, 0)},
		{image.Pt(640, 480), image.Pt(320, 480), 1, image.Pt(-160, 0)},
	}
	for _, c := range cases {
		scale, offset := camera.Cover(c.picture, c.view)
		if scale != c.scale || offset != c.offset {
			t.Errorf("Cover(%v, %v) = %v, %v, want %v, %v", c.picture, c.view, scale, offset, c.scale, c.offset)
		}
	}
	if scale, offset := camera.Cover(image.Point{}, image.Pt(10, 10)); scale != 0 || offset != (image.Point{}) {
		t.Errorf("Cover of an empty picture = %v, %v, want 0 and no offset", scale, offset)
	}
}

func TestNamesOfStatesAndLenses(t *testing.T) {
	for s, want := range map[camera.State]string{
		camera.Idle: "idle", camera.NeedsPermission: "needs permission", camera.Opening: "opening",
		camera.Running: "running", camera.Paused: "paused", camera.Failed: "failed", camera.State(99): "unknown",
	} {
		if s.String() != want {
			t.Errorf("State(%d) = %q, want %q", s, s.String(), want)
		}
	}
	if camera.Back.String() != "back" || camera.Front.String() != "front" {
		t.Errorf("lenses are %q and %q", camera.Back, camera.Front)
	}
}

// nv12 is a picture the way a phone delivers it: a padded luma plane and one
// interleaved chroma buffer, U then V one byte apart. The left half is dark,
// the right half bright, and a bright marker sits in the top-left corner, so a
// test can tell where a turned picture put each.
func nv12(w, h int) camera.Frame {
	yStride, uvStride := w+8, w+8
	y := make([]byte, yStride*h)
	for py := 0; py < h; py++ {
		for px := 0; px < w; px++ {
			v := byte(30)
			if px >= w/2 || (px < 4 && py < 4) {
				v = 220
			}
			y[py*yStride+px] = v
		}
	}
	chroma := make([]byte, uvStride*(h/2))
	for i := range chroma {
		chroma[i] = 128 // grey: no colour
	}
	return camera.Frame{
		Y: y, U: chroma, V: chroma[1:],
		YStride: yStride, UVStride: uvStride, UVPixelStride: 2,
		Width: w, Height: h,
	}
}

func luma(img *image.RGBA, x, y int) byte { return img.RGBAAt(x, y).G }

func TestPreviewStandsThePictureUpright(t *testing.T) {
	f := nv12(32, 16)
	cases := []struct {
		rotation int
		w, h     int
		marker   image.Point // where the top-left marker lands
	}{
		{0, 32, 16, image.Pt(1, 1)},
		{90, 16, 32, image.Pt(14, 1)},
		{180, 32, 16, image.Pt(30, 14)},
		{270, 16, 32, image.Pt(1, 30)},
	}
	for _, c := range cases {
		f.Rotation = c.rotation
		if w, h := f.UprightSize(); w != c.w || h != c.h {
			t.Fatalf("rotation %d: upright size %dx%d, want %dx%d", c.rotation, w, h, c.w, c.h)
		}
		dst := image.NewRGBA(image.Rect(0, 0, c.w, c.h))
		if err := f.Preview(dst); err != nil {
			t.Fatalf("rotation %d: %v", c.rotation, err)
		}
		if got := luma(dst, c.marker.X, c.marker.Y); got < 200 {
			t.Errorf("rotation %d: the marker is not at %v (luma %d)", c.rotation, c.marker, got)
		}
		if a := dst.RGBAAt(c.marker.X, c.marker.Y).A; a != 255 {
			t.Errorf("rotation %d: alpha %d, want opaque", c.rotation, a)
		}
	}
}

func TestPreviewMirrorsTheFrontLensAndScales(t *testing.T) {
	f := nv12(32, 16)
	f.Facing = camera.Front
	dst := image.NewRGBA(image.Rect(0, 0, 8, 4)) // a quarter of the size
	if err := f.Preview(dst); err != nil {
		t.Fatal(err)
	}
	// Mirrored, the bright half is on the left and the dark one on the right.
	if l, r := luma(dst, 1, 3), luma(dst, 6, 3); l < 200 || r > 60 {
		t.Errorf("front preview: left luma %d, right luma %d, want bright then dark", l, r)
	}
}

func TestPreviewRefusesPlanesThatAreTooShort(t *testing.T) {
	f := nv12(32, 16)
	f.V = f.V[:10]
	if err := f.Preview(image.NewRGBA(image.Rect(0, 0, 8, 4))); err == nil {
		t.Error("a short chroma plane was accepted")
	}
	f = nv12(32, 16)
	f.Rotation = 45
	if err := f.Preview(image.NewRGBA(image.Rect(0, 0, 8, 4))); err == nil {
		t.Error("a rotation of 45 degrees was accepted")
	}
}
