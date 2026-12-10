package location

import (
	"errors"
	"testing"
	"time"
)

func TestAPositionIsReadAsThePlatformHandsItOver(t *testing.T) {
	f, ok := parseFix("-22.90561234;-47.06081234;8.5;1765300000000")
	if !ok {
		t.Fatal("a whole position was refused")
	}
	if f.Latitude != -22.90561234 || f.Longitude != -47.06081234 || f.Accuracy != 8.5 || !f.At.Equal(time.UnixMilli(1765300000000)) {
		t.Fatalf("read %+v", f)
	}
	if f, ok := parseFix("-22.9;-47.0;-1;1765300000000"); !ok || f.Accuracy != 0 {
		t.Fatalf("an unknown accuracy reads %+v, %v; want 0", f, ok)
	}
	for _, bad := range []string{
		"", "1;2;3", "a;2;3;4", "1;2;3;0", "91;0;5;1765300000000", "0;181;5;1765300000000",
		"0;0;5;1765300000000", // the null island: a platform's empty answer, never a place
		"-22,9;-47,0;5;1765300000000",
	} {
		if f, ok := parseFix(bad); ok {
			t.Errorf("parseFix(%q) = %+v, want none", bad, f)
		}
	}
}

func TestEveryCodeHasItsError(t *testing.T) {
	for code, want := range map[string]error{
		"":                  nil,
		"unsupported":       ErrUnsupported,
		"asking":            ErrAsking,
		"permission_denied": ErrPermissionDenied,
		"disabled":          ErrDisabled,
		"anything else":     ErrUnavailable,
	} {
		if got := errorOf(code); !errors.Is(got, want) || (want == nil) != (got == nil) {
			t.Errorf("errorOf(%q) = %v, want %v", code, got, want)
		}
	}
}

func TestAPositionBelongsToAMomentNearIt(t *testing.T) {
	at := time.Date(2026, 12, 9, 14, 32, 0, 0, time.UTC)
	for gap, want := range map[time.Duration]bool{
		0: true, 90 * time.Second: true, -90 * time.Second: true,
		2 * time.Minute: true, 2*time.Minute + time.Second: false, -3 * time.Minute: false,
	} {
		if got := near(at.Add(gap), at, 2*time.Minute); got != want {
			t.Errorf("near(%v) = %v, want %v", gap, got, want)
		}
	}
}

func TestStatesNameThemselves(t *testing.T) {
	for s, want := range map[State]string{Off: "off", Asking: "asking", Denied: "denied", Disabled: "disabled", On: "on"} {
		if s.String() != want {
			t.Errorf("%d = %q, want %q", s, s.String(), want)
		}
	}
}
