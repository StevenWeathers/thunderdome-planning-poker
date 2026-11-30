// Package saferimg checks what decoding an image would cost before anything decodes it. A small file can declare
// enormous dimensions, so limiting the upload size is not enough.
//
// Copied from https://github.com/iamcalledrob/saferimg, see README.md for what differs.
package saferimg

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
)

// Opts are the limits an image must stay within, zero values are not checked
type Opts struct {
	// MaxWidth, in pixels, of the image
	MaxWidth int
	// MaxHeight, in pixels, of the image
	MaxHeight int
	// MaxMemory, in bytes, that this image can take up after being decoded
	MaxMemory int
}

var (
	// ErrExceedsMaxMemory is returned when the decoded image would be larger than MaxMemory
	ErrExceedsMaxMemory = errors.New("required memory exceeds max")
	// ErrExceedsMaxDimension is returned when the image is wider or taller than allowed
	ErrExceedsMaxDimension = errors.New("dimension exceeds max")
	// ErrInvalidDimension is returned when the image has no pixels
	ErrInvalidDimension = errors.New("invalid dimension")
)

// ShouldDecode performs safety checks, returning an error if a future decode should not proceed
func ShouldDecode(opts Opts, config image.Config) error {
	if config.Width <= 0 || config.Height <= 0 {
		return fmt.Errorf("%w: %dx%d", ErrInvalidDimension, config.Width, config.Height)
	}
	if opts.MaxWidth != 0 && config.Width > opts.MaxWidth {
		return fmt.Errorf("%w: width %d > %d", ErrExceedsMaxDimension, config.Width, opts.MaxWidth)
	}
	if opts.MaxHeight != 0 && config.Height > opts.MaxHeight {
		return fmt.Errorf("%w: height %d > %d", ErrExceedsMaxDimension, config.Height, opts.MaxHeight)
	}

	if required := EstimatedMemory(config); opts.MaxMemory != 0 && required > opts.MaxMemory {
		return fmt.Errorf("%w: %db > %db", ErrExceedsMaxMemory, required, opts.MaxMemory)
	}

	return nil
}

// PeekConfig decodes the image config from r. The reader returned replays the stream from its start, for a decoder
// that expects to read the config too. The formats to recognize must be registered with the image package.
func PeekConfig(r io.Reader) (config image.Config, format string, replay io.Reader, err error) {
	read := new(bytes.Buffer)

	config, format, err = image.DecodeConfig(io.TeeReader(r, read))
	if err != nil {
		return config, format, nil, err
	}

	return config, format, io.MultiReader(read, r), nil
}

// EstimatedMemory returns the memory needed to store a decoded image of this config, without the decoder's own
// overhead. Sizes too large to count are reported as the largest int.
func EstimatedMemory(config image.Config) int {
	if config.Width <= 0 || config.Height <= 0 {
		return 0
	}
	perPixel := BytesPerPixel(config.ColorModel)
	if config.Width > math.MaxInt/perPixel/config.Height {
		return math.MaxInt
	}

	return config.Width * config.Height * perPixel
}

// BytesPerPixel returns the color model's bytes per pixel, or a worst case of 16 if unknown
func BytesPerPixel(cm color.Model) int {
	// a palette is a slice, so it is told apart by type. Its pixels are one byte indexes.
	if _, ok := cm.(color.Palette); ok {
		return 1
	}

	switch cm {
	case color.RGBAModel, color.NRGBAModel, color.CMYKModel, color.NYCbCrAModel:
		return 4
	case color.RGBA64Model, color.NRGBA64Model:
		return 8
	case color.GrayModel:
		return 1
	case color.Gray16Model:
		return 2
	case color.YCbCrModel:
		return 3
	default:
		return 16
	}
}
