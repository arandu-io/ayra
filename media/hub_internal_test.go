package media

import (
	"errors"
	"testing"
	"time"
)

// answer waits for the request's function, which runs on a goroutine of its
// own.
func answer(t *testing.T, got chan result) result {
	t.Helper()
	select {
	case r := <-got:
		return r
	case <-time.After(2 * time.Second):
		t.Fatal("the request was never answered")
	}
	return result{}
}

type result struct {
	f   File
	err error
}

// One picker is open at a time: a second tap while the first opens is told
// so, and the answer goes to the request it belongs to, once.
func TestOnePickerAtATimeAnsweredOnce(t *testing.T) {
	var h hub
	got := make(chan result, 2)
	id, err := h.begin(func(f File, err error) { got <- result{f, err} })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.begin(func(File, error) {}); !errors.Is(err, ErrBusy) {
		t.Fatalf("a second picker = %v, want ErrBusy", err)
	}
	h.finish(id+7, File{Name: "x.jpg", Data: []byte{1}}, "", "")
	h.finish(id, File{Name: "../nota.pdf", Type: "application/pdf", Data: []byte("%PDF-1.7")}, "", "")
	r := answer(t, got)
	if r.err != nil || r.f.Name != "nota.pdf" || string(r.f.Data) != "%PDF-1.7" {
		t.Fatalf("answer = %+v, %v; want nota.pdf and its bytes", r.f, r.err)
	}
	h.finish(id, File{Data: []byte{2}}, "", "")
	select {
	case r := <-got:
		t.Fatalf("answered twice: %+v", r)
	case <-time.After(50 * time.Millisecond):
	}
	if _, err := h.begin(func(File, error) {}); err != nil {
		t.Fatalf("a picker after the answer = %v, want it to open", err)
	}
}

func TestThePlatformsCodesAreThePackagesErrors(t *testing.T) {
	for code, want := range map[string]error{
		"canceled": ErrCanceled, "permission_denied": ErrPermissionDenied, "no_app": ErrNoApp,
		"too_large": ErrTooLarge, "unreadable": ErrUnreadable, "busy": ErrBusy, "empty": ErrEmpty,
	} {
		var h hub
		got := make(chan result, 1)
		id, _ := h.begin(func(f File, err error) { got <- result{f, err} })
		h.finish(id, File{Name: "a", Data: []byte{1}}, code, "")
		if r := answer(t, got); !errors.Is(r.err, want) || r.f.Data != nil {
			t.Errorf("code %q answered %+v, %v; want %v and no file", code, r.f, r.err, want)
		}
	}
	if err := errorOf("unreadable", "not a picture"); !errors.Is(err, ErrUnreadable) {
		t.Errorf("unreadable with a detail = %v, want it to be ErrUnreadable", err)
	}
	if err := errorOf("strange", ""); err == nil || err.Error() != "media: strange" {
		t.Errorf("an unknown code = %v", err)
	}
}

// A file the platform said it read and handed over empty is not a file.
func TestAnEmptyAnswerIsUnreadable(t *testing.T) {
	var h hub
	got := make(chan result, 1)
	id, _ := h.begin(func(f File, err error) { got <- result{f, err} })
	h.finish(id, File{Name: "foto.jpg"}, "", "")
	if r := answer(t, got); !errors.Is(r.err, ErrUnreadable) {
		t.Errorf("an empty file answered %v, want ErrUnreadable", r.err)
	}
}

func TestImageOptionsFillWhatIsLeftOut(t *testing.T) {
	if o := (ImageOptions{}).resolved(); o.MaxSide != 1600 || o.Quality != 80 {
		t.Errorf("zero options = %+v, want 1600 and 80", o)
	}
	if o := (ImageOptions{MaxSide: 800, Quality: 300}).resolved(); o.MaxSide != 800 || o.Quality != 100 {
		t.Errorf("options = %+v, want 800 and a quality held to 100", o)
	}
}
