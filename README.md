<p align="center">
  <img src=".github/logo.svg" alt="Arandu" width="180">
</p>

<h1 align="center">arandu-io/ayra</h1>

<p align="center">Native Applications for Arandu</p>

<p align="center">
<a href="https://github.com/arandu-io/ayra/actions/workflows/ci.yml"><img src="https://github.com/arandu-io/ayra/actions/workflows/ci.yml/badge.svg" alt="Build Status"></a>
<a href="https://pkg.go.dev/github.com/arandu-io/ayra"><img src="https://pkg.go.dev/badge/github.com/arandu-io/ayra.svg" alt="Go Reference"></a>
<a href="https://github.com/arandu-io/ayra/tags"><img src="https://img.shields.io/github/v/tag/arandu-io/ayra?label=version" alt="Latest Version"></a>
<a href="LICENSE.md"><img src="https://img.shields.io/github/license/arandu-io/ayra" alt="License"></a>
</p>

---

## About

`ayra` draws an Arandu application as a native one: its own window, its own
rendering, its own input, and an artefact that installs — on macOS, Windows,
Linux, Android, iOS and in a browser through WebAssembly.

It is not the web application in a frame. Nothing here renders markup, loads a
stylesheet or runs a script.

```go
package main

import (
	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/layout"
	"github.com/arandu-io/ayra/shell"
	"github.com/arandu-io/ayra/widget"
)

func main() {
	var pay widget.Button

	shell.Exit(shell.Run(shell.Config{Title: "Faturas"}, func(c ayra.Context) ayra.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(c.Context,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return widget.TextProps{
					Content: "Faturas em aberto",
					Role:    widget.Heading,
				}.Layout(c.With(gtx))
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return widget.ButtonProps{
					Label:   "Pagar",
					Variant: widget.Destructive,
				}.Layout(c.With(gtx), &pay)
			}),
		)
	}))
}
```

The vocabulary is the one the web components already use — `Variant`, `Size`,
the token names — so a developer who can write a screen for the browser can
write this one. What is **not** shared is code: markup, stylesheet classes and
browser behaviours have no meaning in a drawing list, and a component that
tried to serve both would carry one medium's compromises into the other.

## Making it look like your product

The widgets are restylable the way the web components are (ADR-0131): each
publishes the parts it draws -- `root`, `title`, `label` -- under the names the
web component publishes in `data-part`, and the application, a variant it
registers, or one instance overrides any of them: a fill, a border, a radius, an
inset, a type.

```go
package main

import (
	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
	"github.com/arandu-io/ayra/widget"
)

var pay widget.Button

// payButton is a button of a variant the product registers, with its corners
// overridden on this one instance.
func payButton(c ayra.Context) ayra.Dimensions {
	return widget.ButtonProps{
		Label: "Pagar",
		ComponentProps: widget.ComponentProps{
			Custom: "brand", // a variant the theme registers, not a value of an enum
			Parts:  theme.Parts{"root": {Radius: theme.Pt(999)}},
		},
	}.Layout(c, &pay)
}

func main() { _ = payButton }
```

`theme/css` builds the theme from the product's own stylesheet, so the native
half is the web half's colours and not a copy of them. `mask`, `icons` and the
primitives a product's own widgets are written from (`widget.Surface`,
`widget.DrawText`, `widget.Clickable`) are exported. `parity_test.go` keeps the
set of components equal to the browser half's: a component added there fails
here until it has a pair or a written reason.

## What it is, and what it is not

**It draws for a server that is running.** Authorization is decided on the
server, always. There is no local policy, no local cache and no offline queue,
and there will not be: the credential the data path requires comes from a
session -- a cookie, or a bearer token the server issued and the application
hands the client with `client.WithBearer` -- and a process on a device does not
mint one.

**Screen readers reach one platform.** Of the nine platform backends beneath
this library, one walks a semantic tree; the other eight do not. On macOS,
Windows, iOS, Linux and in a browser, an application built here is one surface
with no accessible children. It is declared rather than discovered, and a test
guards the count so a regression cannot pass quietly.

Eight of those nine are unwritten rather than unreachable, and saying otherwise
would be claiming a limit the platforms do not impose: a browser can carry the
tree as elements beneath the canvas, Windows and the Linux desktops expose it
over interfaces this library can already speak, and the two Apple platforms
need code in a language this library already compiles. What is a real limit is
narrower and outlives all of that — a node here carries a label, a description,
a class from a set of five, and two flags. It cannot say that one control
describes another, that a region changed and should be read out now, or that a
box is half-checked. Those are missing from the model, not from the backends,
and a platform written before the node grows would be nine implementations of a
field that does not exist.

**The browser target is a preview.** The same native application, opened
without installing — a demonstration and a component catalogue. It is not a way
to build a web application, and the web half of Arandu is not going anywhere.

**Without a GPU it does not open.** There is no software rasteriser. On a
remote desktop session, a virtual machine without passthrough or a server host,
window creation can fail before any of this runs; the failure is detected at
start-up and reported with what was missing.

## Push notifications and live video

Two capabilities that need the device itself are packages of their own, so an
application that never imports them carries none of their code.

`push` is the device's half of a push notification and nothing else: the
permission, the token the server addresses the device by, the notification that
arrived while the application was open, and the one a person touched.

`live` plays the video a camera's node serves over a WebSocket, decoded by the
phone's hardware, and `widget.VideoProps` draws the frame it leaves with a hook
for what goes on top of the picture.

```go
package main

import (
	"context"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/live"
	"github.com/arandu-io/ayra/push"
	"github.com/arandu-io/ayra/shell"
	"github.com/arandu-io/ayra/widget"
)

func main() {
	var video widget.Video

	player := live.NewPlayer(live.PlayerConfig{
		Endpoint: "wss://api1.example.test/live/camera-7",
		// The pass is short-lived and the node ends a session every few
		// minutes, so the application is asked for a new one each time.
		Pass: func(ctx context.Context) (string, error) { return "", nil },
	})
	player.Start()

	go func() {
		if _, err := push.Request(context.Background()); err != nil {
			return
		}
		for opened := range push.Opened() {
			_ = opened.Link // where the notification that was touched goes
		}
	}()

	shell.Exit(shell.Run(shell.Config{Title: "Cameras"}, func(c ayra.Context) ayra.Dimensions {
		player.SetRedraw(c.Redraw)
		frame := player.Frame()
		return widget.VideoProps{
			Frame:   frame.Image,
			Seq:     frame.Seq,
			Label:   "Gate camera",
			Caption: caption(player.Status()),
		}.Layout(c, &video)
	}))
}

// caption is the sentence a state needs; the words are the application's.
func caption(status live.Status) string {
	switch status.State {
	case live.StateWaiting, live.StateStarting:
		return "Preparing the video"
	case live.StateLost:
		return "No signal from the camera"
	case live.StateFailed:
		return "The video is not available"
	}
	return ""
}
```

What each needs from the platform, and what it costs:

- **Push on Android** is Firebase Cloud Messaging, and the application is built
  with the libraries the project chooses: `aru native:build -android-lib DIR`
  takes the `.aar` and `.jar` files of `firebase-messaging` and what it depends
  on, and `-google-services` takes the project's `google-services.json`, which
  is never kept in a repository. Nothing is downloaded or carried by `aru` or by
  this module.
- **Push on iOS** is the APNs device token, without the Firebase SDK; `push.Kind`
  says which of the two a token is, because a server sending through Firebase
  maps an APNs token to a registration token. The provisioning profile needs the
  Push Notifications capability, and `aru` refuses to sign without it.
- **Live video** decodes with MediaCodec on Android and VideoToolbox on iOS and
  macOS. The windows of the other targets have no decoder: the stream connects
  and reports `live.ErrUnsupported`, and an application on them shows the status
  and the overlay over no picture, or hands `live.PlayerConfig.Decoder` its own.
  `live.Supported` says so before a socket is opened, so a screen can choose a
  still picture where there is no decoder. A player closes its socket five
  seconds after nothing has asked it for a frame, which is what a camera scrolled
  out of the screen or an application in the background does; a screen that wants
  it at once calls `Pause` on `ayra.Background` and `Resume` on `ayra.Foreground`
  (`shell.Config.OnLifecycle`).
  The decoded picture is converted to RGBA once on its way to the screen; on a
  phone at 1080p that conversion is the cost that matters, and drawing a codec
  surface as a texture would remove it.
- Neither package keeps anything: no queue that outlives the process, no cache
  of a message or a picture. The server decides what a device is sent and what it
  may watch.

## The device's camera

`camera` is the device's own camera, live, for an application that reads what
it sees -- a plate, a code, a document. It hands over the newest picture as the
planes of a 4:2:0 image, by pointer and without a copy, for the length of one
call; a handler still busy with the last picture returns at once and the new
one is dropped, so nothing queues behind a slow reader. The permission, the
lens, the torch and the trips to the background are the package's.

```go
package main

import (
	"image"
	"sync"
	"sync/atomic"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/camera"
	"github.com/arandu-io/ayra/shell"
	"github.com/arandu-io/ayra/widget"
)

func main() {
	var (
		video   widget.Video
		mu      sync.Mutex
		shown   *image.RGBA
		seq     uint64
		busy    atomic.Bool
		redraw  func()
		caption = "Allow the camera to read"
	)
	pictures := make(chan []byte, 1)

	go func() { // the reader: one picture at a time
		for gray := range pictures {
			_ = gray // read it: a plate, a code
			busy.Store(false)
		}
	}()

	_ = camera.Start(camera.Config{
		Width: 1280, Height: 720,
		OnFrame: func(f camera.Frame) { // the camera's thread; f is lent
			w, h := f.UprightSize()
			preview := image.NewRGBA(image.Rect(0, 0, w/4, h/4))
			_ = f.Preview(preview)
			mu.Lock()
			shown, seq = preview, seq+1
			again := redraw
			mu.Unlock()
			if again != nil {
				again()
			}
			if !busy.CompareAndSwap(false, true) {
				return // the reader has the last one: drop this one
			}
			pictures <- append([]byte(nil), f.Y...) // copy what outlives the call
		},
		OnStatus: func(s camera.Status) {
			mu.Lock()
			defer mu.Unlock()
			switch s.State {
			case camera.Running:
				caption = ""
			case camera.Failed:
				caption = "The camera is not available"
			}
		},
	})

	shell.Exit(shell.Run(shell.Config{Title: "Reader"}, func(c ayra.Context) ayra.Dimensions {
		mu.Lock()
		redraw = c.Redraw
		frame, n, text := shown, seq, caption
		mu.Unlock()
		return widget.VideoProps{Frame: frame, Seq: n, Caption: text, Label: "Camera"}.Layout(c, &video)
	}))
}
```

- **Android** is Camera2 with an `ImageReader` of `YUV_420_888` that keeps the
  newest picture; the Java half is compiled from the package's `android`
  directory and the camera permission is written into the manifest by the same
  import. The permission is asked once per `Start`: a refusal is reported as
  `camera.ErrPermissionDenied` and not asked again in a loop. The camera is
  released when the activity stops -- the application hidden -- and opens
  again, by itself, when it starts (`camera.Paused`). A pause alone keeps it
  running: another application's window floating over this one (a chat
  bubble, a picture-in-picture video) pauses the activity but the person still
  sees the camera. `Frame.Rotation` says how far to turn the picture to stand
  upright.
- **iOS** is an `AVCaptureSession` with a video data output of bi-planar 4:2:0
  (NV12) that drops late pictures; the connection turns them upright, so
  `Frame.Rotation` is 0. The application's `Info.plist` needs
  `NSCameraUsageDescription`, which `aru` does not write yet. It compiles and is
  not yet tested on a device.
- **Other targets** have no camera here: `camera.Supported` is false and
  `camera.Start` answers `camera.ErrUnsupported`.
- `Frame.Preview` draws a small upright copy for the screen, mirrored for the
  front lens; the frame itself is what the sensor saw, which is what a reader
  wants. `camera.SetFacing` changes the lens and `camera.SetTorch` lights the
  torch (`camera.ErrNoTorch` on a lens without one; `Status.Torch` says so
  first).
- `camera.SetZoom` zooms at once, from 1 (the lens's own field; never below,
  which would move to an ultra-wide lens) up to `Status.MaxZoom`; it crops the
  sensor, so the reader's pictures show what the preview shows and
  `camera.Cover` still places a box on it. `camera.SetExposureBias` sets the
  exposure compensation in EV, held to what the lens takes
  (`camera.ErrNoExposure` without one; `Status.Exposure` says so first): -1
  keeps a headlight or a reflective plate from burning out at night.
  `camera.SetMonochrome` shows the preview in black and white and leaves the
  reader's pictures in colour (Android: a `GLSurfaceView` that draws each
  picture without its colour, in place of the `SurfaceView` and behind Ayra's
  view as it was, so the video blinks once; iOS answers
  `camera.ErrNoMonochrome`). `Config.Zoom`, `Config.ExposureBias` and
  `Config.Monochrome` open the camera with them.

### The native preview

A small copy drawn by Go is enough to show that the camera is on; it is not
enough to aim at a plate. `Config.Preview` asks the platform to show the camera
itself, behind the application: full size, at the camera's frame rate, from
edge to edge of the window (under the status and navigation bars), scaled to
cover it and cut evenly, and without passing through Go or waiting for the
reader. The application is drawn over it, transparent where nothing is drawn,
so its boxes and buttons stay where it puts them. `OnFrame` still receives
every picture for the reader, at the size asked.

```go
package main

import (
	"image"
	"image/color"
	"sync"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/camera"
	"github.com/arandu-io/ayra/engine/op/clip"
	"github.com/arandu-io/ayra/engine/op/paint"
	"github.com/arandu-io/ayra/shell"
)

func main() {
	var (
		mu      sync.Mutex
		picture image.Point     // the upright size of the pictures read
		found   image.Rectangle // what the reader found, in those pictures
	)
	_ = camera.Start(camera.Config{
		Width: 1920, Height: 1080,
		Preview: true, FrameRate: 30, Stabilization: true,
		OnFrame: func(f camera.Frame) {
			w, h := f.UprightSize()
			mu.Lock()
			picture = image.Pt(w, h) // and the reader writes found
			mu.Unlock()
		},
	})

	shell.Exit(shell.Run(shell.Config{Title: "Reader", Transparent: true}, func(c ayra.Context) ayra.Dimensions {
		mu.Lock()
		size, box := picture, found
		mu.Unlock()
		// The preview covers the whole window, bars included; the context is
		// the safe area inside it, so the box is placed from Window.
		if c.Overlay == nil {
			return ayra.Dimensions{Size: c.Constraints.Max}
		}
		win := c.Overlay.Window
		scale, offset := camera.Cover(size, win.Size())
		if scale > 0 && !box.Empty() {
			r := image.Rect(int(float64(box.Min.X)*scale), int(float64(box.Min.Y)*scale),
				int(float64(box.Max.X)*scale), int(float64(box.Max.Y)*scale)).Add(offset).Add(win.Min)
			st := clip.Rect(r).Push(c.Ops)
			paint.ColorOp{Color: color.NRGBA{R: 0xFA, G: 0xCC, B: 0x15, A: 0x60}}.Add(c.Ops)
			paint.PaintOp{}.Add(c.Ops)
			st.Pop()
		}
		return ayra.Dimensions{Size: c.Constraints.Max}
	}))
}
```

- `Config.Transparent` on the shell leaves the window clear: no background
  fill, and the system bars drawn transparent over the preview. An
  application whose camera is one screen among others leaves it false and sets
  `c.Overlay.Transparent = true` while that screen draws; the other screens
  keep their ground. The context
  stays the safe area, so controls laid out the usual way avoid the bars;
  `c.Overlay.Window` is the whole window in the context's coordinates, for
  what has to line up with the preview.
- `camera.Cover(picture, view)` is the same arithmetic the preview uses: the
  scale that fills the view and the offset that centres the overflow, so a box
  found in an upright picture of `picture` lands on the plate seen behind it.
- `Config.FrameRate` asks for a steady rate (the camera's range whose top is
  that rate) and `Config.Stabilization` for the lens's video stabilisation
  when it has one; focus stays continuous.
- **Android** puts a `SurfaceView` for the camera behind the application's
  view, sized to cover the window and turned with the display, as a second
  output of the same Camera2 session; the application's view becomes
  translucent and is placed over it. **iOS** puts an
  `AVCaptureVideoPreviewLayer` (aspect fill) under the application's view; it
  compiles and is not yet tested on a device.

## Haptic feedback

`haptic` is the short touch feedback under the finger. It names what the moment
means, and each platform plays its own pattern for it, under the person's
settings:

```go
package main

import "github.com/arandu-io/ayra/haptic"

func plateRead(fresh bool) {
	if fresh {
		haptic.Play(haptic.Confirm) // a plate read; Tap for a control, Reject for a refusal
	}
}

func main() { plateRead(true) }
```

`haptic.Play` returns at once and is safe from any goroutine. Android plays it
through the window's `View.performHapticFeedback` (no permission), iOS through
`UIImpactFeedbackGenerator` and `UINotificationFeedbackGenerator`; elsewhere it
is silence and `haptic.Supported` is false. Nothing may depend on it: a person
who turned touch feedback off feels nothing.

## The application's settings page

A permission refused is not asked again by the platform: Android stops showing
its dialog after the second refusal, iOS after the first. `appsettings.Open`
takes the person to the application's own page in the system's settings,
where the switch is, and the screen asks again when the application comes
back to the foreground.

```go
package main

import (
	"errors"

	"github.com/arandu-io/ayra/appsettings"
	"github.com/arandu-io/ayra/camera"
)

func main() {
	_ = camera.Start(camera.Config{
		OnFrame: func(camera.Frame) {},
		OnStatus: func(s camera.Status) {
			if s.State == camera.Failed && errors.Is(s.Err, camera.ErrPermissionDenied) && appsettings.Supported() {
				_ = appsettings.Open() // from a button "Abrir ajustes", never on its own
			}
		},
	})
}
```

- **Android** opens `Settings.ACTION_APPLICATION_DETAILS_SETTINGS` for the
  application's package from the current activity, so Back returns to it.
- **iOS** opens `UIApplication.openSettingsURLString`; it compiles and is not
  yet tested on a device.
- **Other targets** answer `appsettings.ErrUnsupported`.

## How hot the device runs

`thermal.Current()` says how hot the device is running -- `Nominal`, `Light`,
`Moderate`, `Severe`, `Critical`, or `Unknown` where the platform does not say
-- so work that runs without pause (a camera read picture after picture) can
ease off before the system throttles it. Android reads PowerManager's thermal
status (Android 10 and later, through `io.arandu.ayra.thermal.AyraThermal`);
iOS the process's `thermalState` (built, not yet run on a device). A read is a
call across the bridge, fine every few seconds.

## Secrets on the device

`securestore` keeps an application's small secrets -- a session token, a
refresh token, a key -- sealed by the platform's own key store, never in an
ordinary file a backup or a copied phone would hand over.

```go
package main

import (
	"log"

	"github.com/arandu-io/ayra/securestore"
)

func main() {
	if !securestore.Supported() {
		return // a desktop build decides for itself; nothing is faked here
	}
	if err := securestore.Put("session", []byte("refresh token")); err != nil {
		log.Printf("keeping the session: %v", err)
	}
	token, ok, err := securestore.Get("session")
	if err != nil || !ok {
		return // signed out: ask to sign in
	}
	_ = token
	_ = securestore.Delete("session") // on sign-out
}
```

- **Android** seals each value with AES-256-GCM under a key generated in the
  Android Keystore, which never leaves it, with the value's name as
  associated data, in a file of the application's no-backup directory named by
  the SHA-256 of the name. A value that no longer opens (the key went with the
  lock screen, the data was restored on another phone) is deleted and read as
  absent.
- **iOS** keeps each value as a Keychain generic password,
  `kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly`: readable by a background
  task after the first unlock, never restored to another device. It compiles
  and is not yet tested on a device.
- **Other targets** answer `securestore.ErrUnsupported`. Names are 1 to
  `MaxKey` bytes, values up to `MaxValue` (64 KiB): a file to protect is sealed
  with a key kept here.

## Pictures, documents and voice messages

`media` brings a file in through the platform's own screens and shows or
plays one the application received; `recorder` records a voice message. It is
what a messenger's paper clip and microphone need, with no permission asked for
the pickers: the gallery and the file picker hand over only what the person
chose, and the photo is taken by the camera application.

```go
package main

import (
	"errors"
	"log"

	"github.com/arandu-io/ayra/media"
	"github.com/arandu-io/ayra/recorder"
)

func main() {
	if !media.Supported() {
		return // a desktop build hides the clip and the microphone
	}
	// A picture, made ready to send: upright, its longer side at most 1600
	// pixels, a JPEG of quality 80. done runs once, on a goroutine of its own.
	_ = media.PickImage(media.ImageOptions{}, func(f media.File, err error) {
		if errors.Is(err, media.ErrCanceled) {
			return
		}
		log.Printf("%s, %s, %d bytes", f.Name, f.Type, len(f.Data))
	})
	_ = media.PickDocument(media.DocumentOptions{
		Types:    []string{"application/pdf", "image/jpeg", "image/png"},
		MaxBytes: 20 << 20, // a larger one answers media.ErrTooLarge unread
	}, func(media.File, error) {})

	// Hold to record, let go to send.
	switch err := recorder.Start(recorder.Options{}); {
	case errors.Is(err, recorder.ErrAsking):
		return // the system asks for the microphone; the next press records
	case err != nil:
		return
	}
	status := recorder.Current() // every frame: Elapsed, and Level from 0 to 1
	_ = status
	voice, length, err := recorder.Stop() // "audio.m4a", "audio/mp4"
	if err != nil {
		return // recorder.ErrTooShort under a second
	}
	log.Printf("%s of voice", length)

	// One sound at a time, named by a key; Current says how far it went.
	_ = media.Play("message-1", voice)
	_ = media.Current().Progress()
	_ = media.Open(media.File{Name: "contrato.pdf", Type: "application/pdf", Data: []byte("%PDF-1.7")})
}
```

- **Android** starts each picker from a transparent activity of the package's
  own (`io.arandu.ayra.media.AyraMediaActivity`), because the system cancels
  the results of what a single-instance activity starts: the photo picker
  (`ACTION_PICK_IMAGES`, from Android 13; `ACTION_GET_CONTENT` before), the
  camera application (`ACTION_IMAGE_CAPTURE`, writing into a file the package's
  provider lends it) and the document picker (`ACTION_OPEN_DOCUMENT`). A
  picture is subsampled while decoded, turned by its EXIF orientation and
  scaled with `Bitmap.compress`. `Open` lends the file to the viewer through the
  same provider (`ACTION_VIEW`, read only); the player is `MediaPlayer`. An
  application that declares the camera for itself (package `camera`) has the
  permission asked before the camera application opens, as the system
  requires. `recorder` is `MediaRecorder` (AAC in MPEG-4, 44.1 kHz, 64 kbit/s,
  mono) and its import adds `RECORD_AUDIO`, asked at the first `Start`.
- **iOS** presents `PHPickerViewController`, `UIImagePickerController` with
  the camera, `UIDocumentPickerViewController` and `QLPreviewController`; the
  player is `AVAudioPlayer` (it does not play Ogg or WebM) and the recorder
  `AVAudioRecorder`. The application's `Info.plist` needs
  `NSCameraUsageDescription` and `NSMicrophoneUsageDescription`. It compiles
  and is not yet tested on a device.
- **Other targets** answer `media.ErrUnsupported` and
  `recorder.ErrUnsupported`.

## Where the device is

`location` reads the device's position while the application is in use, at
the platform's highest accuracy, and nothing in the background.

```go
package main

import (
	"errors"
	"log"
	"time"

	"github.com/arandu-io/ayra/location"
)

func main() {
	switch err := location.Start(); {
	case errors.Is(err, location.ErrAsking):
		return // the system asks; Start again once the person answered
	case errors.Is(err, location.ErrPermissionDenied):
		return // only the application's settings give it back
	case errors.Is(err, location.ErrDisabled):
		// switched off on the device: the updates begin when it is on
	}
	// The place of something that happened now: a position measured no more
	// than two minutes from it.
	if fix, ok := location.Recent(time.Now(), 2*time.Minute); ok {
		log.Printf("%.6f, %.6f within %.0f m", fix.Latitude, fix.Longitude, fix.Accuracy)
	}
	location.Stop() // when the application goes to the background
}
```

- **Android** uses `LocationManager` (the GPS and the network providers, no
  Google Play services) and the package's manifest fragment declares
  `ACCESS_FINE_LOCATION` and `ACCESS_COARSE_LOCATION`, asked together at the
  first `Start`; a person who chooses the approximate position on Android 12
  still gets one, from the network. No background permission is declared.
- **iOS** uses `CLLocationManager` with `kCLLocationAccuracyBest` and the "when
  in use" authorization; the application's `Info.plist` needs
  `NSLocationWhenInUseUsageDescription` (built, not yet run on a device).

## Install

```sh
go get github.com/arandu-io/ayra
```

macOS, Windows and the browser target build with the Go toolchain and nothing
else. **Linux needs its development packages first** -- X11, Wayland, EGL,
Vulkan and xkbcommon -- because the window and the input come from those
libraries through cgo. Without them the build fails at the first C header and
reads like a broken checkout; the list this project's own CI installs is in
`.github/workflows/ci.yml`.

Packaging for a phone needs that platform's own toolchain: an Android SDK with
its build tools, and Xcode with a provisioning profile for iOS. Both are stated
here rather than found out after the Go half has finished compiling.

## The name

**Ayra** comes from Old Tupi *a'yra*: son, and, in the sense recorded by
Navarro, someone originary or native of a land — *"filho de uma dada terra"*.
An application built here is one born for the platform it runs on.

`a'yra` is the rigorous spelling, where the apostrophe is a glottal stop and
the `y` is a central vowel with no equivalent in Portuguese; the historical
form is /aˈʔɨ.ɾa/. `ayra` is the spelling this project uses, with precedent in
Barbosa's *Curso de Tupi Antigo* (1956, §240).

Sources: Navarro, *Dicionário de Tupi Antigo* (2013); Carvalho and Birchall,
LIAMES v. 22 (2022); Dooley, *Léxico Guarani, dialeto Mbyá* (1998).

## Learning Arandu

The API reference is generated from the doc comments and lives on
[pkg.go.dev](https://pkg.go.dev/github.com/arandu-io/ayra). Every exported
symbol carries one, and that is deliberate: it is the documentation that cannot
drift from the code, because it sits in the same file.

A listing is one control that is two layouts. `widget.DataTable` asks a server
for a page the way Kyse's DataTable does -- the same state, the same parameter
names, so the route that draws the table in the browser answers the app -- and
draws a table on a wide screen and cards on a phone, with the filters in a sheet,
an endless list and pull to refresh. The choice is the width of the window, under
600 points, and never the width of the room the table is given: a compact table in a
narrow panel of a tablet or a desktop stays a table. `Mode` (`ModeTable`,
`ModeCards`) is the explicit exception; whoever uses the table only describes the
columns (`Primary`, `CardHidden`, `Actions`). It owns no data: it asks a `DataSource`, and
`ServerSource` is the one that speaks an Arandu route.

The controls are the part worth reading first. Each one is a `Props` value you
fill in and a state value you hold, and the doc comment on each says what the
control guarantees and, where it matters, the fault the shape prevents.

`aru native:build -list` prints every platform this builds for and what each one
needs before it will. `aru native:dev` is the loop to develop in: it watches the
native sources and rebuilds.

The complete application guide lives at
[arandu.io/native](https://arandu.io/native). It follows the public workflow:
register the module, publish the six-file starter, develop with `native:run` or
`native:dev`, and build the selected platform artifact with `native:build`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Before opening a pull request, the
commands at the top of that file have to pass, and CI runs them plus the ones a
laptop cannot: a known vulnerability in either module, a dependency that entered
the graph without a decision, and the pictures — every screen is drawn headless
in both palettes at two densities and compared with the approved one, because
everything below a layout call compiles whether or not it works.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report a
vulnerability. Never open a public issue for one.

## License

Open-sourced software licensed under the [MIT license](LICENSE.md). See
[THIRD_PARTY.md](THIRD_PARTY.md) for what travels with it.
