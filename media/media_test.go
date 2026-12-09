package media_test

import (
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/arandu-io/ayra/media"
)

// A screen asks whether there are pickers before it draws the buttons that
// open them, and the answer has to be what the calls do.
func TestSupportedIsWhatTheCallsDo(t *testing.T) {
	want := runtime.GOOS == "android" || runtime.GOOS == "ios"
	if media.Supported() != want {
		t.Fatalf("Supported() = %v on %s, want %v", media.Supported(), runtime.GOOS, want)
	}
	if want {
		return
	}
	done := func(media.File, error) { t.Error("done called on a platform without pickers") }
	if err := media.PickImage(media.ImageOptions{}, done); !errors.Is(err, media.ErrUnsupported) {
		t.Errorf("PickImage = %v, want ErrUnsupported", err)
	}
	if err := media.TakePhoto(media.ImageOptions{}, done); !errors.Is(err, media.ErrUnsupported) {
		t.Errorf("TakePhoto = %v, want ErrUnsupported", err)
	}
	if err := media.PickDocument(media.DocumentOptions{Types: []string{"application/pdf"}}, done); !errors.Is(err, media.ErrUnsupported) {
		t.Errorf("PickDocument = %v, want ErrUnsupported", err)
	}
	if err := media.Open(media.File{Name: "a.pdf", Data: []byte("%PDF")}); !errors.Is(err, media.ErrUnsupported) {
		t.Errorf("Open = %v, want ErrUnsupported", err)
	}
	if err := media.Play("k", media.File{Data: []byte{1}}); !errors.Is(err, media.ErrUnsupported) {
		t.Errorf("Play = %v, want ErrUnsupported", err)
	}
	media.Pause()
	media.Seek(time.Second)
	media.Stop()
	if p := media.Current(); p != (media.Playback{}) {
		t.Errorf("Current = %+v, want nothing loaded", p)
	}
}

// A name comes from another application, or from the other side of a
// conversation, and is written in a directory: it never leaves it, never
// hides, and always says what it is.
func TestSafeNameKeepsAFileInItsDirectory(t *testing.T) {
	for _, c := range []struct{ name, typ, want string }{
		{"contrato.pdf", "application/pdf", "contrato.pdf"},
		{"../../etc/passwd", "", "passwd"},
		{`C:\Users\ana\nota fiscal.PDF`, "application/pdf", "nota fiscal.PDF"},
		{"..", "application/pdf", "arquivo.pdf"},
		{".hidden", "", "hidden"},
		{"", "image/jpeg", "arquivo.jpg"},
		{"foto", "image/png", "foto.png"},
		{"a\x00b\nc.pdf", "", "abc.pdf"},
		{`what?<is>|this:.pdf`, "", "what__is__this_.pdf"},
		{"voz", "audio/mp4; codecs=mp4a", "voz.m4a"},
		{"relatório versão 2.pdf", "", "relatório versão 2.pdf"},
		{"no extension at all", "application/x-unknown", "no extension at all"},
	} {
		if got := media.SafeName(c.name, c.typ); got != c.want {
			t.Errorf("SafeName(%q, %q) = %q, want %q", c.name, c.typ, got, c.want)
		}
	}
	long := media.SafeName(strings.Repeat("a", 300)+".pdf", "")
	if len(long) != 100 || !strings.HasSuffix(long, ".pdf") {
		t.Errorf("a long name is %d characters (%q), want 100 ending in .pdf", len(long), long[len(long)-8:])
	}
}

func TestExtensionOfTheTypesAConversationCarries(t *testing.T) {
	for typ, want := range map[string]string{
		"image/jpeg": ".jpg", "IMAGE/PNG": ".png", "image/webp": ".webp", "application/pdf": ".pdf",
		"audio/mp4": ".m4a", "audio/x-m4a": ".m4a", "audio/mp4a-latm": ".m4a", "audio/ogg": ".ogg", "audio/webm;codecs=opus": ".webm",
		"audio/mpeg": ".mp3", "application/zip": "", "": "",
	} {
		if got := media.Extension(typ); got != want {
			t.Errorf("Extension(%q) = %q, want %q", typ, got, want)
		}
	}
}

func TestProgressIsAFractionOfTheSound(t *testing.T) {
	for _, c := range []struct {
		p    media.Playback
		want float64
	}{
		{media.Playback{}, 0},
		{media.Playback{Position: 3 * time.Second, Duration: 12 * time.Second}, 0.25},
		{media.Playback{Position: 13 * time.Second, Duration: 12 * time.Second}, 1},
		{media.Playback{Position: -time.Second, Duration: 12 * time.Second}, 0},
	} {
		if got := c.p.Progress(); got != c.want {
			t.Errorf("%+v.Progress() = %v, want %v", c.p, got, c.want)
		}
	}
}
