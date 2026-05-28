package label

import (
	"bytes"
	"image"
	"testing"
	"time"
)

var testConfig = LabelConfig{WidthMM: 15, HeightMM: 50, DPI: 203}

func TestFormatTimestamp(t *testing.T) {
	ts := time.Date(2026, 5, 27, 14, 3, 0, 0, time.Local)

	if got, want := FormatTimestamp(ts), "27/05/2026 14:03"; got != want {
		t.Fatalf("FormatTimestamp() = %q, want %q", got, want)
	}
}

func TestCenterX(t *testing.T) {
	if got := centerX(96, 40); got != 28 {
		t.Fatalf("centerX(96, 40) = %d, want 28", got)
	}
	if got := centerX(96, 200); got != 0 {
		t.Fatalf("centerX(96, 200) = %d, want 0", got)
	}
}

func TestMillimetersToPixelsRound203DPI(t *testing.T) {
	cases := []struct {
		name string
		mm   float64
		dpi  int
		want int
	}{
		{name: "15mm", mm: 15, dpi: 203, want: 120},
		{name: "50mm", mm: 50, dpi: 203, want: 400},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := millimetersToPixels(tc.mm, tc.dpi)
			if err != nil {
				t.Fatalf("millimetersToPixels() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("millimetersToPixels() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestMillimetersToPixelsRejectsInvalidInput(t *testing.T) {
	if _, err := millimetersToPixels(0, 203); err == nil {
		t.Fatal("expected error for mm <= 0")
	}
	if _, err := millimetersToPixels(10, 0); err == nil {
		t.Fatal("expected error for dpi <= 0")
	}
}

func TestLabelConfigValidate(t *testing.T) {
	cfg := LabelConfig{WidthMM: 15, HeightMM: 50, DPI: 203}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	bad := LabelConfig{WidthMM: -1, HeightMM: 50, DPI: 203}
	if err := bad.Validate(); err == nil {
		t.Fatal("expected error for invalid width")
	}
}

func TestComposeLabelUsesDerivedDimensions(t *testing.T) {
	img, err := ComposeLabel(testConfig, "go-niimbot", "27/05/2026 14:03")
	if err != nil {
		t.Fatalf("ComposeLabel() error = %v", err)
	}

	if got, want := img.Bounds().Dx(), 120; got != want {
		t.Fatalf("width = %d, want %d", got, want)
	}
	if got, want := img.Bounds().Dy(), 400; got != want {
		t.Fatalf("height = %d, want %d", got, want)
	}
}

func TestComposeLabelBounds(t *testing.T) {
	img, err := ComposeLabel(testConfig, "go-niimbot", "27/05/2026 14:03")
	if err != nil {
		t.Fatalf("ComposeLabel() error = %v", err)
	}

	if got, want := img.Bounds().Dx(), 120; got != want {
		t.Fatalf("width = %d, want %d", got, want)
	}
	if got, want := img.Bounds().Dy(), 400; got != want {
		t.Fatalf("height = %d, want %d", got, want)
	}
}

func TestComposeLabelRejectsEmptyLines(t *testing.T) {
	if _, err := ComposeLabel(testConfig, "", "27/05/2026 14:03"); err == nil {
		t.Fatal("expected error for empty line1")
	}
	if _, err := ComposeLabel(testConfig, "go-niimbot", ""); err == nil {
		t.Fatal("expected error for empty line2")
	}
	if _, err := ComposeLabel(testConfig, "   ", "27/05/2026 14:03"); err == nil {
		t.Fatal("expected error for blank line1")
	}
}

func TestComposeLabelIsDeterministic(t *testing.T) {
	imgA, err := ComposeLabel(testConfig, "go-niimbot", "27/05/2026 14:03")
	if err != nil {
		t.Fatalf("ComposeLabel() error = %v", err)
	}
	imgB, err := ComposeLabel(testConfig, "go-niimbot", "27/05/2026 14:03")
	if err != nil {
		t.Fatalf("ComposeLabel() error = %v", err)
	}

	grayA := mustGray(t, imgA)
	grayB := mustGray(t, imgB)
	if !bytes.Equal(grayA.Pix, grayB.Pix) {
		t.Fatal("expected deterministic output for same inputs")
	}
}

func mustGray(t *testing.T, img image.Image) *image.Gray {
	t.Helper()
	gray, ok := img.(*image.Gray)
	if !ok {
		t.Fatalf("unexpected image type %T", img)
	}
	return gray
}
