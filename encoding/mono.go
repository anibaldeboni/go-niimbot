package encoding

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/bits"

	xdraw "golang.org/x/image/draw"
)

var ErrInvalidImage = errors.New("invalid image")

type EncodedImage struct {
	Lines  [][]byte
	Width  uint16
	Height uint16
}

func EncodeImage(img image.Image) (EncodedImage, error) {
	if img == nil {
		return EncodedImage{}, fmt.Errorf("%w: image is required", ErrInvalidImage)
	}

	bounds := img.Bounds()
	if bounds.Dx() == 0 {
		return EncodedImage{}, fmt.Errorf("%w: width must be greater than zero", ErrInvalidImage)
	}
	if bounds.Dy() == 0 {
		return EncodedImage{}, fmt.Errorf("%w: height must be greater than zero", ErrInvalidImage)
	}

	alignedWidth := (bounds.Dx() / 8) * 8
	if alignedWidth < 8 {
		return EncodedImage{}, fmt.Errorf("%w: width must be at least 8 pixels", ErrInvalidImage)
	}

	effective := img
	effectiveBounds := bounds
	if bounds.Dx() != alignedWidth {
		scaledHeight := int(math.Round(float64(bounds.Dy()) * float64(alignedWidth) / float64(bounds.Dx())))
		if scaledHeight < 1 {
			return EncodedImage{}, fmt.Errorf("%w: height must be at least 1 pixel after resize", ErrInvalidImage)
		}

		dst := image.NewGray(image.Rect(0, 0, alignedWidth, scaledHeight))
		xdraw.BiLinear.Scale(dst, dst.Bounds(), toRGBA(img, bounds), bounds, draw.Over, nil)
		effective = dst
		effectiveBounds = dst.Bounds()
	}

	packedWidth := effectiveBounds.Dx() / 8
	countsLen := (packedWidth + 3) / 4
	lines := make([][]byte, 0, effectiveBounds.Dy())
	for y := effectiveBounds.Min.Y; y < effectiveBounds.Max.Y; y++ {
		packed := make([]byte, packedWidth)
		for x := effectiveBounds.Min.X; x < effectiveBounds.Max.X; x++ {
			gray := color.GrayModel.Convert(effective.At(x, y)).(color.Gray)
			if gray.Y < 128 {
				index := x - effectiveBounds.Min.X
				packed[index/8] |= 1 << uint(7-(index%8))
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
		binary.BigEndian.PutUint16(line[:2], uint16(y-effectiveBounds.Min.Y))
		copy(line[2:2+len(counts)], counts)
		line[2+len(counts)] = 0x01
		copy(line[3+len(counts):], packed)

		lines = append(lines, line)
	}

	return EncodedImage{
		Lines:  lines,
		Width:  uint16(effectiveBounds.Dx()),
		Height: uint16(effectiveBounds.Dy()),
	}, nil
}

func toRGBA(img image.Image, bounds image.Rectangle) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(dst, dst.Bounds(), img, bounds.Min, draw.Src)
	return dst
}

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}
