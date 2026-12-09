// Package camera is the device's own camera, live: the newest picture as the
// planes of a 4:2:0 image, handed to the application by pointer, with the
// permission, the lens, the torch, the zoom, the exposure and the
// application's trips to the background handled here.
//
// It is for an application that reads the pictures -- a plate, a code, a
// document -- rather than one that records them. A picture is lent, never
// queued: the camera keeps only the newest one, the application's handler is
// called with it and the picture goes back when the handler returns, so a
// handler that is still busy with the last one answers at once and that
// picture is dropped. Nothing waits behind a slow reader, and nothing it reads
// is old.
//
// On Android the Java half is io.arandu.ayra.camera.AyraCamera (Camera2 and an
// ImageReader of YUV_420_888), which the packager compiles from this package's
// android directory when the package is in the graph, and the camera
// permission is written into the manifest by the same import. On iOS it is an
// AVCaptureSession with a video data output of bi-planar 4:2:0 (NV12). The
// other targets have no camera here: [Start] answers [ErrUnsupported] and
// [Supported] says so first.
package camera

import (
	"errors"
	"fmt"
	"image"
	"sync"
	"time"
)

// Facing is which way the lens looks.
type Facing uint8

const (
	// Back is the lens on the back of the device, away from the person.
	Back Facing = iota
	// Front is the lens on the screen's side, towards the person.
	Front
)

// String names the lens.
func (f Facing) String() string {
	if f == Front {
		return "front"
	}
	return "back"
}

// State is where the camera is.
type State uint8

// The states a camera reports, in the order a start goes through them.
const (
	// Idle is a camera not asked for, or stopped.
	Idle State = iota
	// NeedsPermission is the camera waiting for the person to allow it.
	NeedsPermission
	// Opening is the camera being opened.
	Opening
	// Running is pictures arriving.
	Running
	// Paused is the application out of sight: the camera is released and
	// opens again, by itself, when the application returns. A window of
	// another application floating over this one (a chat bubble, a
	// picture-in-picture video) does not pause it: only the application
	// being hidden does.
	Paused
	// Failed is a camera that cannot be used; Status.Err says why.
	Failed
)

// String names the state.
func (s State) String() string {
	switch s {
	case Idle:
		return "idle"
	case NeedsPermission:
		return "needs permission"
	case Opening:
		return "opening"
	case Running:
		return "running"
	case Paused:
		return "paused"
	case Failed:
		return "failed"
	}
	return "unknown"
}

// Status is what the camera reports when its state changes.
type Status struct {
	State  State
	Facing Facing
	// Width and Height are the size of the pictures, as the sensor writes
	// them, once the camera is Running. Zero before.
	Width, Height int
	// Torch is whether the lens in use has a torch [SetTorch] can light.
	Torch bool
	// MaxZoom is the largest zoom [SetZoom] takes on the lens in use, 1 when
	// it has none. Zero before the camera is Running.
	MaxZoom float64
	// Exposure is whether the lens takes an exposure compensation
	// ([SetExposureBias]).
	Exposure bool
	// Monochrome is whether the preview can be shown in black and white
	// ([SetMonochrome]).
	Monochrome bool
	// Err is why the camera Failed: ErrPermissionDenied, ErrNoCamera, or the
	// platform's own reason. Nil in every other state.
	Err error
}

// Frame is one picture.
//
// Y, U and V are the camera's own memory. They are valid only while the
// handler that received the Frame is running; the picture goes back to the
// camera when it returns. A handler that needs the pixels later converts them
// or copies them before it returns.
type Frame struct {
	Y, U, V []byte
	// YStride is the distance between two rows of the luma plane. UVStride is
	// the same for a chroma plane, and UVPixelStride the distance between two
	// samples of one row: 1 when the chroma is planar, 2 when it is one
	// interleaved buffer seen as two planes, which is what most devices give.
	YStride, UVStride, UVPixelStride int
	// Width and Height are the picture as the sensor wrote it.
	Width, Height int
	// Rotation is how many degrees clockwise the picture is turned to stand
	// upright for the person holding the device: 0, 90, 180 or 270. A sensor
	// is mounted on its side, so on a phone held upright it is usually 90.
	Rotation int
	// Facing is the lens the picture came from. The picture of the front lens
	// is what the sensor sees, not mirrored; Preview mirrors it.
	Facing Facing
	// Timestamp is the sensor's clock when the picture was taken. Only the
	// difference between two pictures means anything.
	Timestamp time.Duration
}

// Config is what Start is given.
type Config struct {
	// Width and Height are the size wanted. The camera gives the closest it
	// has, with the same shape when it can. Zero is 1280 by 720, which is
	// enough to read a plate or a code at a few metres and cheap to convert.
	Width, Height int
	// Facing is the lens to open first. The zero value is Back.
	Facing Facing
	// Preview shows the camera's own video under the window, edge to edge:
	// drawn by the platform at the camera's frame rate, in the shape of the
	// pictures OnFrame gets, turned upright and scaled to cover the window
	// (the overflow is cut, nothing is stretched, no bars). It does not pass
	// through Go and does not wait for OnFrame, so a busy reader never slows
	// it. The window has to let it through: shell.Config.Transparent, and a
	// screen that paints nothing where the video is to be seen. [Cover] maps a
	// picture's coordinates to the window's. On Android it is a SurfaceView
	// under the application's view; on iOS an AVCaptureVideoPreviewLayer
	// under the application's layer.
	Preview bool
	// FrameRate asks for this many pictures a second, fixed when the lens
	// can hold it: a short exposure keeps a moving plate sharp. Zero leaves
	// the camera's choice.
	FrameRate int
	// Stabilization turns on the camera's video stabilization, where the lens
	// has it. It steadies a picture held by hand.
	Stabilization bool
	// Zoom is the zoom to open with: 1 (or zero) is none, 2 shows half the
	// width. It is limited to what the lens takes (Status.MaxZoom) and is never
	// below 1, which is the lens's own field. The zoom crops the sensor, so
	// the preview and the pictures OnFrame gets show the same field, and
	// [Cover] still maps one onto the other.
	Zoom float64
	// ExposureBias is the exposure compensation to open with, in EV:
	// negative darkens the scene, so a headlight or a reflective plate does
	// not burn out at night. It is limited to what the lens takes, and
	// ignored by a lens without compensation (Status.Exposure).
	ExposureBias float64
	// Monochrome shows the preview in black and white. Only the picture the
	// person sees changes: the pictures OnFrame gets keep their colour, so a
	// reader reads exactly what it read before. It needs Preview.
	Monochrome bool
	// OnFrame is called on the camera's thread for each picture, with the
	// picture lent for the length of the call. It has to be short: a handler
	// busy with the last picture returns at once, and this one is dropped.
	OnFrame func(Frame)
	// OnStatus is called when the camera changes state, on the camera's
	// thread or the platform's. It may be nil.
	OnStatus func(Status)
}

// Errors a camera reports.
var (
	// ErrUnsupported is a start on a target without a camera in this package.
	ErrUnsupported = errors.New("camera: no camera on this platform")
	// ErrPermissionDenied is the person, or the device's policy, refusing the
	// camera. It is asked again on the next Start, never in a loop.
	ErrPermissionDenied = errors.New("camera: permission denied")
	// ErrNoCamera is a device without a lens facing the way asked, or without
	// any.
	ErrNoCamera = errors.New("camera: no camera")
	// ErrNoTorch is a torch asked of a lens that has none.
	ErrNoTorch = errors.New("camera: this lens has no torch")
	// ErrNotRunning is a lens change or a torch asked of a camera not started.
	ErrNotRunning = errors.New("camera: not started")
	// ErrNoExposure is an exposure compensation asked of a lens that takes
	// none, which Status.Exposure says beforehand.
	ErrNoExposure = errors.New("camera: this lens has no exposure compensation")
	// ErrNoMonochrome is a black and white preview asked where the platform
	// half cannot draw one, which Status.Monochrome says beforehand.
	ErrNoMonochrome = errors.New("camera: this platform cannot show the preview in black and white")
)

// DefaultWidth and DefaultHeight are the size of Config's zero value.
const (
	DefaultWidth  = 1280
	DefaultHeight = 720
)

// Supported reports whether this target has a camera in this package, so a
// screen can say so before it asks.
func Supported() bool { return supported }

// Start asks for the camera and returns once it has been asked: the
// permission, if the person has not given it, and the opening happen in the
// background, and OnStatus hears each step. Calling it again replaces the
// handlers, and the size and lens when they changed.
func Start(cfg Config) error {
	if cfg.OnFrame == nil {
		return errors.New("camera: Config.OnFrame is required")
	}
	if cfg.Width < 0 || cfg.Height < 0 {
		return fmt.Errorf("camera: a size of %dx%d", cfg.Width, cfg.Height)
	}
	if cfg.Width == 0 || cfg.Height == 0 {
		cfg.Width, cfg.Height = DefaultWidth, DefaultHeight
	}
	if cfg.Facing != Back && cfg.Facing != Front {
		return fmt.Errorf("camera: facing %d is neither Back nor Front", cfg.Facing)
	}
	if cfg.FrameRate < 0 || cfg.FrameRate > 240 {
		return fmt.Errorf("camera: a frame rate of %d", cfg.FrameRate)
	}
	if err := checkZoom(cfg.Zoom, true); err != nil {
		return err
	}
	if err := checkExposure(cfg.ExposureBias); err != nil {
		return err
	}
	cfg.Zoom = max(cfg.Zoom, 1)
	if !supported {
		return ErrUnsupported
	}
	hub.set(cfg.OnFrame, cfg.OnStatus)
	return start(cfg)
}

// Stop releases the camera and forgets that it was wanted: it does not open
// again when the application returns from the background.
func Stop() {
	if supported {
		stop()
	}
}

// SetFacing changes the lens. The camera closes and opens again with the
// other one, and OnStatus hears it.
func SetFacing(f Facing) error {
	if f != Back && f != Front {
		return fmt.Errorf("camera: facing %d is neither Back nor Front", f)
	}
	if !supported {
		return ErrUnsupported
	}
	return setFacing(f)
}

// SetTorch lights or turns off the torch of the lens in use. It answers
// ErrNoTorch for a lens without one, which Status.Torch says beforehand.
func SetTorch(on bool) error {
	if !supported {
		return ErrUnsupported
	}
	return setTorch(on)
}

// SetZoom changes the zoom of the lens in use, at once and without closing
// the camera: 1 is none, 2 shows half the width. A zoom beyond what the lens
// takes is held at Status.MaxZoom. The zoom crops the sensor, so the pictures
// OnFrame gets show what the preview shows.
func SetZoom(ratio float64) error {
	if err := checkZoom(ratio, false); err != nil {
		return err
	}
	if !supported {
		return ErrUnsupported
	}
	return setZoom(ratio)
}

// SetExposureBias changes the exposure compensation, in EV, at once: negative
// darkens, 0 is the camera's own exposure. It is held within what the lens
// takes, and answers ErrNoExposure for a lens without compensation.
func SetExposureBias(ev float64) error {
	if err := checkExposure(ev); err != nil {
		return err
	}
	if !supported {
		return ErrUnsupported
	}
	return setExposure(ev)
}

// SetMonochrome shows the preview in black and white, or in colour again.
// Only the preview changes; the pictures OnFrame gets keep their colour. On
// Android the preview's surface is exchanged, so the video blinks once; it
// answers ErrNoMonochrome where the platform cannot draw it.
func SetMonochrome(on bool) error {
	if !supported {
		return ErrUnsupported
	}
	return setMonochrome(on)
}

// checkZoom refuses a zoom that is not a number of times: below 1, or not
// finite. Zero is allowed in a Config, where it means none.
func checkZoom(z float64, zeroIsNone bool) error {
	if zeroIsNone && z == 0 {
		return nil
	}
	if !(z >= 1 && z <= 1000) {
		return fmt.Errorf("camera: a zoom of %v", z)
	}
	return nil
}

// checkExposure refuses a compensation no camera has: beyond 10 EV either
// way, or not finite.
func checkExposure(ev float64) error {
	if !(ev >= -10 && ev <= 10) {
		return fmt.Errorf("camera: an exposure compensation of %v EV", ev)
	}
	return nil
}

// hub holds the application's handlers. There is one camera per process, as
// there is one per device.
var hub handlers

type handlers struct {
	mu       sync.RWMutex
	onFrame  func(Frame)
	onStatus func(Status)
}

func (h *handlers) set(onFrame func(Frame), onStatus func(Status)) {
	h.mu.Lock()
	h.onFrame, h.onStatus = onFrame, onStatus
	h.mu.Unlock()
}

func (h *handlers) frame(f Frame) {
	h.mu.RLock()
	fn := h.onFrame
	h.mu.RUnlock()
	if fn != nil {
		fn(f)
	}
}

func (h *handlers) status(s Status) {
	h.mu.RLock()
	fn := h.onStatus
	h.mu.RUnlock()
	if fn != nil {
		fn(s)
	}
}

// statusOf builds a Status from what a platform half reports: the reason of a
// failure arrives as a code, or as the platform's own words.
func statusOf(state State, facing Facing, width, height int, torch bool, code, detail string) Status {
	s := Status{State: state, Facing: facing, Width: width, Height: height, Torch: torch}
	if state != Failed {
		return s
	}
	switch code {
	case "permission_denied":
		s.Err = ErrPermissionDenied
	case "no_camera":
		s.Err = ErrNoCamera
	default:
		if detail == "" {
			detail = "the camera failed"
		}
		s.Err = errors.New("camera: " + detail)
	}
	return s
}

// errorOf turns the code a platform half answers a request with into an error.
func errorOf(code string) error {
	switch code {
	case "":
		return nil
	case "no_torch":
		return ErrNoTorch
	case "not_running":
		return ErrNotRunning
	case "no_camera":
		return ErrNoCamera
	case "no_exposure":
		return ErrNoExposure
	case "no_monochrome":
		return ErrNoMonochrome
	}
	return errors.New("camera: " + code)
}

// Cover is how a picture of the given upright size lies on a view that a
// preview covers: scaled by scale, the same on both axes, and moved by offset,
// which is negative on the axis that overflows. A point (x, y) of the upright
// picture is at (x*scale+offset.X, y*scale+offset.Y) in the view. It is the
// mapping Config.Preview draws with, for a view the size of the window.
func Cover(picture, view image.Point) (scale float64, offset image.Point) {
	if picture.X <= 0 || picture.Y <= 0 || view.X <= 0 || view.Y <= 0 {
		return 0, image.Point{}
	}
	scale = max(float64(view.X)/float64(picture.X), float64(view.Y)/float64(picture.Y))
	offset = image.Pt(
		int((float64(view.X)-float64(picture.X)*scale)/2),
		int((float64(view.Y)-float64(picture.Y)*scale)/2),
	)
	return scale, offset
}

// UprightSize is the size of the picture once turned by Rotation.
func (f Frame) UprightSize() (w, h int) {
	if f.Rotation%180 != 0 {
		return f.Height, f.Width
	}
	return f.Width, f.Height
}

// Preview draws the picture, upright and scaled to fill dst's bounds, into
// dst, taking the nearest sample for each pixel. It reads as many samples as
// dst has pixels and nothing else, so a small preview can be drawn from every
// picture the camera gives. The front lens is drawn mirrored, the way a person
// expects to see themselves; the Frame itself is not.
//
// The colour is BT.601 full range, which is what a device camera's 4:2:0 is.
// The aspect is dst's: a dst with the picture's upright shape draws it
// undistorted.
func (f Frame) Preview(dst *image.RGBA) error {
	if err := f.check(); err != nil {
		return err
	}
	b := dst.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || h < 1 {
		return nil
	}
	rotation := ((f.Rotation % 360) + 360) % 360
	if rotation%90 != 0 {
		return fmt.Errorf("camera: rotation %d is not a multiple of 90", f.Rotation)
	}
	fw, fh := f.UprightSize()
	for dy := 0; dy < h; dy++ {
		ry := dy * fh / h
		row := dst.Pix[dst.PixOffset(b.Min.X, b.Min.Y+dy):]
		for dx := 0; dx < w; dx++ {
			rx := dx * fw / w
			if f.Facing == Front {
				rx = fw - 1 - rx
			}
			var sx, sy int
			switch rotation {
			case 0:
				sx, sy = rx, ry
			case 90:
				sx, sy = ry, f.Height-1-rx
			case 180:
				sx, sy = f.Width-1-rx, f.Height-1-ry
			default:
				sx, sy = f.Width-1-ry, rx
			}
			luma := int(f.Y[sy*f.YStride+sx])
			ci := (sy>>1)*f.UVStride + (sx>>1)*f.UVPixelStride
			u := int(f.U[ci]) - 128
			v := int(f.V[ci]) - 128
			o := dx * 4
			row[o] = clamp(luma + (359*v)>>8)
			row[o+1] = clamp(luma - (88*u+183*v)>>8)
			row[o+2] = clamp(luma + (454*u)>>8)
			row[o+3] = 255
		}
	}
	return nil
}

// check reports whether every sample the geometry names is inside its plane.
func (f Frame) check() error {
	if f.Width < 2 || f.Height < 2 || f.YStride < f.Width || f.UVStride <= 0 || f.UVPixelStride <= 0 {
		return fmt.Errorf("camera: a frame of %dx%d with strides %d/%d/%d", f.Width, f.Height, f.YStride, f.UVStride, f.UVPixelStride)
	}
	if need := (f.Height-1)*f.YStride + f.Width; len(f.Y) < need {
		return fmt.Errorf("camera: the luma plane has %d bytes and the frame needs %d", len(f.Y), need)
	}
	cw, ch := (f.Width+1)/2, (f.Height+1)/2
	need := (ch-1)*f.UVStride + (cw-1)*f.UVPixelStride + 1
	if len(f.U) < need || len(f.V) < need {
		return fmt.Errorf("camera: the chroma planes have %d and %d bytes and the frame needs %d", len(f.U), len(f.V), need)
	}
	return nil
}

func clamp(v int) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v)
}
