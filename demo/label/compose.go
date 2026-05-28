package label

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"time"
)

type LabelConfig struct {
	WidthMM  float64
	HeightMM float64
	DPI      int
}

func (c LabelConfig) Validate() error {
	if c.WidthMM <= 0 {
		return fmt.Errorf("invalid label width mm: %v", c.WidthMM)
	}
	if c.HeightMM <= 0 {
		return fmt.Errorf("invalid label height mm: %v", c.HeightMM)
	}
	if c.DPI <= 0 {
		return fmt.Errorf("invalid dpi: %d", c.DPI)
	}
	return nil
}

func FormatTimestamp(ts time.Time) string {
	return ts.Format("02/01/2006 15:04")
}

func centerX(containerWidth, contentWidth int) int {
	if contentWidth >= containerWidth {
		return 0
	}
	return (containerWidth - contentWidth) / 2
}

func millimetersToPixels(mm float64, dpi int) (int, error) {
	if mm <= 0 {
		return 0, fmt.Errorf("invalid millimeters: %v", mm)
	}
	if dpi <= 0 {
		return 0, fmt.Errorf("invalid dpi: %d", dpi)
	}

	px := int(math.Round(mm / 25.4 * float64(dpi)))
	if px <= 0 {
		return 0, fmt.Errorf("invalid derived pixels: %d", px)
	}

	return px, nil
}

func ComposeLabel(cfg LabelConfig, line1, line2 string) (image.Image, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	if strings.TrimSpace(line1) == "" || strings.TrimSpace(line2) == "" {
		return nil, fmt.Errorf("both lines are required")
	}

	width, err := millimetersToPixels(cfg.WidthMM, cfg.DPI)
	if err != nil {
		return nil, err
	}
	height, err := millimetersToPixels(cfg.HeightMM, cfg.DPI)
	if err != nil {
		return nil, err
	}

	img := image.NewGray(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)

	// Render deterministic centered bars representing each line width.
	w1 := min(width, len(line1)*4)
	w2 := min(width, len(line2)*4)
	y1 := height / 4
	y2 := (height * 2) / 3
	drawBar(img, centerX(width, w1), y1, w1, 3)
	drawBar(img, centerX(width, w2), y2, w2, 3)

	return img, nil
}

func drawBar(img *image.Gray, x, y, w, h int) {
	draw.Draw(img, image.Rect(x, y, x+w, y+h), &image.Uniform{C: color.Black}, image.Point{}, draw.Src)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
