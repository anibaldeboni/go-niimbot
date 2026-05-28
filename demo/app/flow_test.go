package app

import (
	"bytes"
	"context"
	"errors"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/anibaldeboni/go-niimbot/demo/discovery"
	"github.com/anibaldeboni/go-niimbot/transport"
)

type fakeScanner struct {
	responses [][]discovery.Device
	calls     int
}

func (f *fakeScanner) Scan(context.Context, time.Duration) ([]discovery.Device, error) {
	i := f.calls
	f.calls++
	if i >= len(f.responses) {
		return nil, nil
	}
	return f.responses[i], nil
}

type fakePrinter struct {
	calls       int
	lastAddress transport.Address
}

func (f *fakePrinter) Print(_ context.Context, address transport.Address, _ image.Image) error {
	f.calls++
	f.lastAddress = address
	return nil
}

func mustParseAddress(t *testing.T, raw string) transport.Address {
	t.Helper()
	addr, err := transport.ParseAddress(raw)
	if err != nil {
		t.Fatalf("ParseAddress(%q) error: %v", raw, err)
	}
	return addr
}

type fakeComposer struct {
	calls int
}

func (f *fakeComposer) Compose(time.Time) (image.Image, error) {
	f.calls++
	return image.NewGray(image.Rect(0, 0, 96, 48)), nil
}

type failingComposer struct{}

func (f *failingComposer) Compose(time.Time) (image.Image, error) {
	return nil, errors.New("bad label config")
}

func TestRunRetriesOnRWhenNoDevices(t *testing.T) {
	in := strings.NewReader("R\n0\ns\n")
	out := &bytes.Buffer{}
	s := &fakeScanner{responses: [][]discovery.Device{{}, {{Name: "Niimbot", Address: mustParseAddress(t, "AA:BB:CC:DD:EE:FF"), Candidate: true}}}}
	p := &fakePrinter{}
	c := &fakeComposer{}
	r := NewRunner(in, out, s, p, c)

	if err := r.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if s.calls < 2 {
		t.Fatalf("scan calls = %d, want >= 2", s.calls)
	}
	if p.calls != 1 {
		t.Fatalf("print calls = %d, want 1", p.calls)
	}
	if c.calls != 1 {
		t.Fatalf("compose calls = %d, want 1", c.calls)
	}

	printed := out.String()
	if !strings.Contains(printed, "[0] Niimbot | Address (MAC/UUID): AA:BB:CC:DD:EE:FF | *") {
		t.Fatalf("expected candidate marker in listing, got output:\n%s", printed)
	}
}

func TestRunQuitsOnQWhenNoDevices(t *testing.T) {
	in := strings.NewReader("Q\n")
	out := &bytes.Buffer{}
	s := &fakeScanner{responses: [][]discovery.Device{{}}}
	p := &fakePrinter{}
	c := &fakeComposer{}
	r := NewRunner(in, out, s, p, c)

	if err := r.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if p.calls != 0 {
		t.Fatalf("print calls = %d, want 0", p.calls)
	}
	if c.calls != 0 {
		t.Fatalf("compose calls = %d, want 0", c.calls)
	}
}

func TestRunCancelsOnNConfirmation(t *testing.T) {
	in := strings.NewReader("0\nn\n")
	out := &bytes.Buffer{}
	s := &fakeScanner{responses: [][]discovery.Device{{{Name: "Niimbot", Address: mustParseAddress(t, "AA:BB:CC:DD:EE:FF")}}}}
	p := &fakePrinter{}
	c := &fakeComposer{}
	r := NewRunner(in, out, s, p, c)

	if err := r.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if p.calls != 0 {
		t.Fatalf("print calls = %d, want 0", p.calls)
	}
	if c.calls != 0 {
		t.Fatalf("compose calls = %d, want 0", c.calls)
	}
}

func TestRunPrintsSelectedDeviceAfterConfirmation(t *testing.T) {
	in := strings.NewReader("0\ns\n")
	out := &bytes.Buffer{}
	s := &fakeScanner{responses: [][]discovery.Device{{
		{Name: "Niimbot D110", Address: mustParseAddress(t, "AA:BB:CC:DD:EE:FF"), Candidate: true},
	}}}
	p := &fakePrinter{}
	c := &fakeComposer{}
	r := NewRunner(in, out, s, p, c)

	if err := r.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if p.calls != 1 {
		t.Fatalf("print calls = %d, want 1", p.calls)
	}
	if p.lastAddress.Value != "AA:BB:CC:DD:EE:FF" {
		t.Fatalf("printed address = %q, want %q", p.lastAddress.Value, "AA:BB:CC:DD:EE:FF")
	}
	if c.calls != 1 {
		t.Fatalf("compose calls = %d, want 1", c.calls)
	}
	printed := out.String()
	if !strings.Contains(printed, "Done (AA:BB:CC:DD:EE:FF)") {
		t.Fatalf("expected selected MAC in success output, got output:\n%s", printed)
	}
}

func TestRunReturnsComposeError(t *testing.T) {
	in := strings.NewReader("0\ns\n")
	out := &bytes.Buffer{}
	s := &fakeScanner{responses: [][]discovery.Device{{
		{Name: "Niimbot", Address: mustParseAddress(t, "AA:BB:CC:DD:EE:FF")},
	}}}
	p := &fakePrinter{}
	c := &failingComposer{}
	r := NewRunner(in, out, s, p, c)

	err := r.Run(context.Background())
	if err == nil {
		t.Fatal("expected compose error")
	}
	if !strings.Contains(err.Error(), "compose label") {
		t.Fatalf("error = %v, want compose label context", err)
	}
	if p.calls != 0 {
		t.Fatalf("print calls = %d, want 0", p.calls)
	}
}

func TestParseSelectionOutOfRange(t *testing.T) {
	if _, err := parseSelection("3", 2); err == nil {
		t.Fatal("expected out-of-range error")
	}
}

func TestParseSelectionValid(t *testing.T) {
	got, err := parseSelection("1", 3)
	if err != nil {
		t.Fatalf("parseSelection() error = %v", err)
	}
	if got != 1 {
		t.Fatalf("parseSelection() = %d, want 1", got)
	}
}

func TestParseConfirm(t *testing.T) {
	cases := []struct {
		in      string
		want    bool
		wantErr bool
	}{
		{"s", true, false},
		{"S", true, false},
		{"n", false, false},
		{"N", false, false},
		{"x", false, true},
	}

	for _, tc := range cases {
		got, err := parseConfirm(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("parseConfirm(%q) expected error", tc.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("parseConfirm(%q) error = %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("parseConfirm(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
