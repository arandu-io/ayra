// Package media is the device's own ways to bring a file into an application
// and to show or play one it received: a picture from the gallery, a photo
// taken with the camera application, a document from the system's file
// picker, a document opened in the application the person uses for it, and a
// short sound played with a position that moves.
//
// Each picker is the platform's own screen, opened over the application: the
// person chooses there, and the application is handed the bytes, the name and
// the type of what was chosen, or ErrCanceled when they came back with
// nothing. No permission is asked for any of them -- the gallery and the file
// picker give the application only what the person chose, and the photo is
// taken by the camera application -- and none of them reads storage on its
// own. A picture is made small enough to send before it is handed over: its
// longer side fits ImageOptions.MaxSide and it is a JPEG of
// ImageOptions.Quality, turned upright.
//
// On Android the Java half is io.arandu.ayra.media: an activity of its own,
// transparent, starts the picker for a result (the application's activity is
// a single instance, whose results the system cancels) and a content provider
// lends the camera application the file to write the photo to and the viewer
// the document to read. On iOS it is PHPickerViewController,
// UIImagePickerController with the camera, UIDocumentPickerViewController and
// QLPreviewController, presented over the window's root view controller. The
// player is MediaPlayer on Android and AVAudioPlayer on iOS. The other targets
// have none of it: every call answers [ErrUnsupported] and [Supported] says so
// first.
package media

import (
	"errors"
	"strings"
	"sync"
)

// File is a file handed to or by the application, whole.
type File struct {
	// Name is what the person sees the file called, without a directory:
	// "contrato.pdf", "foto.jpg".
	Name string
	// Type is its media type: "image/jpeg", "application/pdf", "audio/mp4".
	Type string
	// Data is the file.
	Data []byte
}

// ImageOptions is how a picture is made ready to send.
type ImageOptions struct {
	// MaxSide is the longest the longer side may be, in pixels. Zero is
	// 1600, which keeps a document or a plate legible at a few hundred
	// kilobytes. A picture already smaller keeps its size.
	MaxSide int
	// Quality is the JPEG quality, from 1 to 100. Zero is 80.
	Quality int
}

// The sizes a picture is made to when the options leave them out.
const (
	DefaultMaxSide = 1600
	DefaultQuality = 80
)

func (o ImageOptions) resolved() ImageOptions {
	if o.MaxSide <= 0 {
		o.MaxSide = DefaultMaxSide
	}
	if o.Quality <= 0 {
		o.Quality = DefaultQuality
	}
	o.Quality = min(o.Quality, 100)
	return o
}

// DocumentOptions is what the file picker offers and accepts.
type DocumentOptions struct {
	// Types are the media types the picker offers, such as
	// "application/pdf" and "image/*". Empty offers every file.
	Types []string
	// MaxBytes is the largest file taken; a larger one ends the request with
	// ErrTooLarge before it is read. Zero takes any size.
	MaxBytes int64
}

// Errors the pickers, the viewer and the player report.
var (
	// ErrUnsupported is a call on a target without this package's pickers.
	ErrUnsupported = errors.New("media: not supported on this platform")
	// ErrCanceled is the person coming back from the picker without a file.
	ErrCanceled = errors.New("media: canceled")
	// ErrBusy is a picker asked for while another one is still open.
	ErrBusy = errors.New("media: another picker is open")
	// ErrPermissionDenied is the camera refused to the application. It
	// happens only where the application itself declares the camera (to read
	// pictures live, for example): the system then lets the camera
	// application be opened only once the person allowed it.
	ErrPermissionDenied = errors.New("media: permission denied")
	// ErrNoApp is a device with no application to take the photo or to open
	// the document.
	ErrNoApp = errors.New("media: no application on the device can do this")
	// ErrTooLarge is a document larger than DocumentOptions.MaxBytes.
	ErrTooLarge = errors.New("media: the file is too large")
	// ErrUnreadable is a file the platform handed over and could not read,
	// or a picture it could not decode.
	ErrUnreadable = errors.New("media: the file could not be read")
	// ErrEmpty is a file with no bytes, handed to Open or Play.
	ErrEmpty = errors.New("media: the file is empty")
)

// Supported reports whether this platform has the pickers, the viewer and
// the player.
func Supported() bool { return supported }

// The pickers, as the platform halves know them.
const (
	kindGallery = iota
	kindCamera
	kindDocument
)

// PickImage opens the system's photo picker and hands done the picture
// chosen, made ready to send by opts, or ErrCanceled. It returns at once;
// done is called later, once, on a goroutine of its own, so it posts what it
// was given to the frame that draws it. ErrBusy while another picker is
// open.
func PickImage(opts ImageOptions, done func(File, error)) error {
	return request(kindGallery, nil, opts.resolved(), 0, done)
}

// TakePhoto opens the device's camera application to take one photo and
// hands done the photo, made ready to send by opts, or ErrCanceled. It
// returns at once, as PickImage does.
func TakePhoto(opts ImageOptions, done func(File, error)) error {
	return request(kindCamera, nil, opts.resolved(), 0, done)
}

// PickDocument opens the system's file picker on the types asked and hands
// done the file chosen, as it is, or ErrCanceled, or ErrTooLarge. It returns
// at once, as PickImage does.
func PickDocument(opts DocumentOptions, done func(File, error)) error {
	types := make([]string, 0, len(opts.Types))
	for _, t := range opts.Types {
		if t = strings.TrimSpace(strings.ToLower(t)); t != "" && strings.Contains(t, "/") {
			types = append(types, t)
		}
	}
	return request(kindDocument, types, ImageOptions{}, max(opts.MaxBytes, 0), done)
}

// Open shows a file in the application the person uses for its type -- the
// PDF viewer, the gallery -- over this one, which comes back when they
// return. The file is written to the application's own cache, under its
// name, and only that application is let read it. ErrNoApp when none
// opens the type.
func Open(f File) error {
	if !supported {
		return ErrUnsupported
	}
	if len(f.Data) == 0 {
		return ErrEmpty
	}
	f.Name = SafeName(f.Name, f.Type)
	return open(f)
}

// request opens a picker unless one is open.
func request(kind int, types []string, opts ImageOptions, maxBytes int64, done func(File, error)) error {
	if !supported {
		return ErrUnsupported
	}
	if done == nil {
		return errors.New("media: a picker needs a function to hand the file to")
	}
	id, err := pickers.begin(done)
	if err != nil {
		return err
	}
	if err := pick(id, kind, types, opts, maxBytes); err != nil {
		pickers.end(id)
		return err
	}
	return nil
}

// hub is the picker that is open, if any: one at a time, as the platform
// shows one at a time, so a second tap on a button while the first picker
// opens does not stack two.
type hub struct {
	mu   sync.Mutex
	next int
	open int
	done func(File, error)
}

var pickers hub

func (h *hub) begin(done func(File, error)) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.done != nil {
		return 0, ErrBusy
	}
	h.next++
	h.open, h.done = h.next, done
	return h.open, nil
}

// end forgets a request without answering it.
func (h *hub) end(id int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.open == id {
		h.open, h.done = 0, nil
	}
}

// finish answers the request id with what the platform said; an answer to a
// request no longer open (a picker the system brought back after the process
// was restarted) is dropped.
func (h *hub) finish(id int, f File, code, detail string) {
	h.mu.Lock()
	done := h.done
	if h.open != id {
		done = nil
	} else {
		h.open, h.done = 0, nil
	}
	h.mu.Unlock()
	if done == nil {
		return
	}
	err := errorOf(code, detail)
	if err == nil && len(f.Data) == 0 {
		err = ErrUnreadable
	}
	if err != nil {
		f = File{}
	} else {
		f.Name = SafeName(f.Name, f.Type)
	}
	go done(f, err)
}

// errorOf turns the platform's code into the package's error.
func errorOf(code, detail string) error {
	switch code {
	case "":
		return nil
	case "canceled":
		return ErrCanceled
	case "busy":
		return ErrBusy
	case "permission_denied":
		return ErrPermissionDenied
	case "no_app":
		return ErrNoApp
	case "too_large":
		return ErrTooLarge
	case "unreadable":
		if detail != "" {
			return errors.Join(ErrUnreadable, errors.New("media: "+detail))
		}
		return ErrUnreadable
	case "empty":
		return ErrEmpty
	}
	if detail != "" {
		return errors.New("media: " + code + ": " + detail)
	}
	return errors.New("media: " + code)
}

// SafeName is a file's name fit to be written in a directory and shown: no
// folder, no control character, no character a file system refuses, at most
// 100 characters, never empty or a dot, and with an extension for its type
// when it has none ("arquivo" of "application/pdf" is "arquivo.pdf").
func SafeName(name, typ string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(func(r rune) rune {
		switch {
		case r < 0x20, r == 0x7f:
			return -1
		case strings.ContainsRune(`:*?"<>|`, r):
			return '_'
		}
		return r
	}, name)
	name = strings.Trim(strings.TrimSpace(name), ".")
	ext := extensionOf(name)
	stem := strings.TrimSuffix(name, ext)
	if ext == "" {
		ext = Extension(typ)
	}
	if stem == "" {
		stem = "arquivo"
	}
	if r := []rune(stem); len(r)+len(ext) > 100 {
		stem = string(r[:max(100-len(ext), 1)])
	}
	return stem + ext
}

// extensionOf is the extension of a name, dot included, when it looks like
// one: up to five letters or digits after the last dot.
func extensionOf(name string) string {
	i := strings.LastIndex(name, ".")
	if i <= 0 || len(name)-i > 6 || i == len(name)-1 {
		return ""
	}
	for _, r := range name[i+1:] {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return ""
		}
	}
	return name[i:]
}

// Extension is the usual extension of a media type, dot included, or empty
// when it is not one of the types a conversation carries.
func Extension(typ string) string {
	typ = strings.ToLower(strings.TrimSpace(typ))
	if i := strings.IndexByte(typ, ';'); i >= 0 {
		typ = strings.TrimSpace(typ[:i])
	}
	switch typ {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/heic":
		return ".heic"
	case "image/gif":
		return ".gif"
	case "application/pdf":
		return ".pdf"
	case "audio/mp4", "audio/m4a", "audio/x-m4a", "audio/aac", "audio/mp4a-latm":
		return ".m4a"
	case "audio/ogg", "application/ogg":
		return ".ogg"
	case "audio/webm":
		return ".webm"
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "text/plain":
		return ".txt"
	}
	return ""
}
