package encoding

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestEncodeImageProducesExpectedLinePayloads(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 96, 2))
	for x := 0; x < 96; x++ {
		img.SetGray(x, 0, color.Gray{Y: 0})
		img.SetGray(x, 1, color.Gray{Y: 255})
	}

	lines, err := EncodeImage(img)
	if err != nil {
		t.Fatalf("EncodeImage returned error: %v", err)
	}
	if len(lines) != 2 {
		t.Fatalf("len(lines) = %d, want 2", len(lines))
	}

	wantFirst := append([]byte{0x00, 0x00, 32, 32, 32, 0x01}, bytes.Repeat([]byte{0xff}, 12)...)
	wantSecond := append([]byte{0x00, 0x01, 0, 0, 0, 0x01}, bytes.Repeat([]byte{0x00}, 12)...)

	if !bytes.Equal(lines[0], wantFirst) {
		t.Fatalf("line 0 = %x, want %x", lines[0], wantFirst)
	}
	if !bytes.Equal(lines[1], wantSecond) {
		t.Fatalf("line 1 = %x, want %x", lines[1], wantSecond)
	}
}

func TestEncodeImageRejectsUnsupportedWidth(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 95, 1))
	if _, err := EncodeImage(img); err == nil {
		t.Fatal("EncodeImage returned nil error for 95-pixel width")
	}
}
