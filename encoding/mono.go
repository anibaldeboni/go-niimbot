package encoding

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math/bits"
)

var ErrInvalidImage = errors.New("invalid image")

const PrintWidth = 96

func EncodeImage(img image.Image) ([][]byte, error) {
	if img == nil {
		return nil, fmt.Errorf("%w: image is required", ErrInvalidImage)
	}

	bounds := img.Bounds()
	if bounds.Dx() != PrintWidth {
		return nil, fmt.Errorf("%w: width must be %d, got %d", ErrInvalidImage, PrintWidth, bounds.Dx())
	}
	if bounds.Dy() == 0 {
		return nil, fmt.Errorf("%w: height must be greater than zero", ErrInvalidImage)
	}

	lines := make([][]byte, 0, bounds.Dy())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		packed := make([]byte, PrintWidth/8)
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			gray := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
			if gray.Y < 128 {
				index := x - bounds.Min.X
				packed[index/8] |= 1 << uint(7-(index%8))
			}
		}

		counts := [3]byte{}
		for i := range len(counts) {
			counts[i] = byte(bits.OnesCount32(binary.BigEndian.Uint32(packed[i*4 : (i+1)*4])))
		}

		line := make([]byte, 6+len(packed))
		binary.BigEndian.PutUint16(line[:2], uint16(y-bounds.Min.Y))
		line[2] = counts[0]
		line[3] = counts[1]
		line[4] = counts[2]
		line[5] = 0x01
		copy(line[6:], packed)

		lines = append(lines, line)
	}

	return lines, nil
}
