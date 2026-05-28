package encoding

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"math/bits"
	"testing"

	xdraw "golang.org/x/image/draw"
)

func TestEncodeImageProducesExpectedLinePayloads(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 96, 2))
	for x := 0; x < 96; x++ {
		img.SetGray(x, 0, color.Gray{Y: 0})
		img.SetGray(x, 1, color.Gray{Y: 255})
	}

	encoded, err := EncodeImage(img)
	if err != nil {
		t.Fatalf("EncodeImage returned error: %v", err)
	}
	if encoded.Width != 96 || encoded.Height != 2 {
		t.Fatalf("dimensions = %dx%d, want 96x2", encoded.Width, encoded.Height)
	}
	if len(encoded.Lines) != 2 {
		t.Fatalf("len(lines) = %d, want 2", len(encoded.Lines))
	}

	wantFirst := append([]byte{0x00, 0x00, 32, 32, 32, 0x01}, bytes.Repeat([]byte{0xff}, 12)...)
	wantSecond := append([]byte{0x00, 0x01, 0, 0, 0, 0x01}, bytes.Repeat([]byte{0x00}, 12)...)

	if !bytes.Equal(encoded.Lines[0], wantFirst) {
		t.Fatalf("line 0 = %x, want %x", encoded.Lines[0], wantFirst)
	}
	if !bytes.Equal(encoded.Lines[1], wantSecond) {
		t.Fatalf("line 1 = %x, want %x", encoded.Lines[1], wantSecond)
	}
}

func TestEncodeImageScalesDownToAlignedWidth(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 95, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 95; x++ {
			shade := uint8((x * 255) / (95 - 1))
			if y%2 == 1 {
				shade = 255 - shade
			}
			img.SetGray(x, y, color.Gray{Y: shade})
		}
	}

	encoded, err := EncodeImage(img)
	if err != nil {
		t.Fatalf("EncodeImage returned error: %v", err)
	}
	if encoded.Width != 88 || encoded.Height != 5 {
		t.Fatalf("dimensions = %dx%d, want 88x5", encoded.Width, encoded.Height)
	}
	if len(encoded.Lines) != int(encoded.Height) {
		t.Fatalf("len(lines) = %d, want %d", len(encoded.Lines), encoded.Height)
	}

	want := expectedEncodedLines(t, img, int(encoded.Width), int(encoded.Height))
	for i := range want {
		if !bytes.Equal(encoded.Lines[i], want[i]) {
			t.Fatalf("line %d = %x, want %x", i, encoded.Lines[i], want[i])
		}
	}
	if got := len(encoded.Lines[0]); got != 2+((88/8+3)/4)+1+(88/8) {
		t.Fatalf("line length = %d, want %d", got, 2+((88/8+3)/4)+1+(88/8))
	}
	if !bytes.Equal(encoded.Lines[0][2:5], want[0][2:5]) {
		t.Fatalf("counts = %v, want %v", encoded.Lines[0][2:5], want[0][2:5])
	}
}

func TestEncodeImageRejectsImagesNarrowerThanOneByte(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 7, 1))

	_, err := EncodeImage(img)
	if err == nil {
		t.Fatal("EncodeImage returned nil error")
	}
	if !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("errors.Is(err, ErrInvalidImage) = false, err = %v", err)
	}
}

func expectedEncodedLines(t *testing.T, img image.Image, width int, height int) [][]byte {
	t.Helper()

	dst := image.NewGray(image.Rect(0, 0, width, height))
	xdraw.BiLinear.Scale(dst, dst.Bounds(), toRGBAForTest(img), img.Bounds(), draw.Over, nil)

	packedWidth := width / 8
	countsLen := (packedWidth + 3) / 4
	lines := make([][]byte, 0, height)
	for y := 0; y < height; y++ {
		packed := make([]byte, packedWidth)
		for x := 0; x < width; x++ {
			if dst.GrayAt(x, y).Y < 128 {
				packed[x/8] |= 1 << uint(7-(x%8))
			}
		}

		counts := make([]byte, countsLen)
		for i := 0; i < countsLen; i++ {
			start := i * 4
			end := min(start+4, len(packed))
			var chunk [4]byte
			copy(chunk[:], packed[start:end])
			counts[i] = byte(bits.OnesCount32(binary.BigEndian.Uint32(chunk[:])))
		}

		line := make([]byte, 2+len(counts)+1+len(packed))
		binary.BigEndian.PutUint16(line[:2], uint16(y))
		copy(line[2:2+len(counts)], counts)
		line[2+len(counts)] = 0x01
		copy(line[3+len(counts):], packed)
		lines = append(lines, line)
	}

	return lines
}

func toRGBAForTest(img image.Image) *image.RGBA {
	bounds := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(dst, dst.Bounds(), img, bounds.Min, draw.Src)
	return dst
}
