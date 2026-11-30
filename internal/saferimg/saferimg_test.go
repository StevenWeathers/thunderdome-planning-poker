package saferimg

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pngDeclaring is a tiny PNG header claiming the dimensions, as a decompression bomb would
func pngDeclaring(width uint32, height uint32) []byte {
	header := make([]byte, 13)
	binary.BigEndian.PutUint32(header[0:], width)
	binary.BigEndian.PutUint32(header[4:], height)
	header[8], header[9] = 8, 6 // 8 bit RGBA

	chunk := append([]byte("IHDR"), header...)
	file := binary.BigEndian.AppendUint32([]byte("\x89PNG\r\n\x1a\n"), uint32(len(header)))
	file = append(file, chunk...)

	return binary.BigEndian.AppendUint32(file, crc32.ChecksumIEEE(chunk))
}

func TestShouldDecode(t *testing.T) {
	rgba := func(width int, height int) image.Config {
		return image.Config{Width: width, Height: height, ColorModel: color.RGBAModel}
	}
	opts := Opts{MaxWidth: 1000, MaxHeight: 800, MaxMemory: 2_000_000}

	tests := []struct {
		name   string
		opts   Opts
		config image.Config
		want   error
	}{
		{"within the limits", opts, rgba(700, 700), nil},
		{"too wide", opts, rgba(1001, 1), ErrExceedsMaxDimension},
		{"too tall", opts, rgba(1, 801), ErrExceedsMaxDimension},
		{"too much memory", opts, rgba(1000, 800), ErrExceedsMaxMemory},
		{"no pixels", opts, rgba(0, 10), ErrInvalidDimension},
		{"a size that would overflow", Opts{MaxMemory: 1}, rgba(math.MaxInt32, math.MaxInt), ErrExceedsMaxMemory},
		{"no limits", Opts{}, rgba(100000, 100000), nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, ShouldDecode(tt.opts, tt.config), tt.want)
		})
	}
}

func TestPeekConfig(t *testing.T) {
	t.Run("a small file can declare a huge image", func(t *testing.T) {
		file := pngDeclaring(32000, 32000)
		require.Less(t, len(file), 100)

		config, format, _, err := PeekConfig(bytes.NewReader(file))
		require.NoError(t, err)
		assert.Equal(t, "png", format)
		assert.ErrorIs(t, ShouldDecode(Opts{MaxMemory: 32 << 20}, config), ErrExceedsMaxMemory)
	})

	t.Run("replays what it read", func(t *testing.T) {
		var file bytes.Buffer
		require.NoError(t, png.Encode(&file, image.NewRGBA(image.Rect(0, 0, 3, 2))))
		original := bytes.Clone(file.Bytes())

		_, _, replay, err := PeekConfig(&file)
		require.NoError(t, err)
		got, err := io.ReadAll(replay)
		require.NoError(t, err)
		assert.Equal(t, original, got)
	})

	t.Run("not an image", func(t *testing.T) {
		_, _, _, err := PeekConfig(bytes.NewReader([]byte("text")))
		assert.Error(t, err)
	})
}

func TestBytesPerPixel(t *testing.T) {
	assert.Equal(t, 1, BytesPerPixel(color.Palette{color.Black}))
	assert.Equal(t, 4, BytesPerPixel(color.NRGBAModel))
	assert.Equal(t, 3, BytesPerPixel(color.YCbCrModel))
	assert.Equal(t, 16, BytesPerPixel(nil))
}
