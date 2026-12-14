package thunderdome

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func solid(width int, height int, fill color.NRGBA) *image.NRGBA {
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for x := range width {
		for y := range height {
			picture.SetNRGBA(x, y, fill)
		}
	}

	return picture
}

func TestNewEntityLogo(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	encode := func(write func(*bytes.Buffer) error) []byte {
		var file bytes.Buffer
		require.NoError(t, write(&file))

		return file.Bytes()
	}
	asPNG := func(picture image.Image) []byte {
		return encode(func(b *bytes.Buffer) error { return png.Encode(b, picture) })
	}

	tests := []struct {
		name string
		data []byte
		err  error
		// the size the logo is stored at
		width, height int
	}{
		{name: "wide is scaled to fit with padding", data: asPNG(solid(900, 300, red)), width: 256, height: 256},
		{name: "tall is scaled to fit with padding", data: asPNG(solid(300, 900, red)), width: 256, height: 256},
		{name: "square is scaled down", data: asPNG(solid(1000, 1000, red)), width: 256, height: 256},
		{name: "jpeg", data: encode(func(b *bytes.Buffer) error { return jpeg.Encode(b, solid(900, 300, red), nil) }), width: 256, height: 256},
		{name: "gif", data: encode(func(b *bytes.Buffer) error { return gif.Encode(b, solid(900, 300, red), nil) }), width: 256, height: 256},
		{name: "a small logo isn't made larger", data: asPNG(solid(40, 20, red)), width: 40, height: 40},
		{name: "not an image", data: []byte("<svg onload=alert(1)></svg>"), err: ErrImageInvalid},
		{name: "empty", data: nil, err: ErrImageInvalid},
		{name: "too many pixels", data: pngDeclaring(65535, 65535), err: ErrImageDimensions},
		{name: "file too large", data: bytes.Repeat([]byte("a"), EntityLogoMaxBytes+1), err: ErrImageTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logo, err := NewEntityLogo(tt.data)
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "image/png", logo.ContentType)

			stored, err := png.Decode(bytes.NewReader(logo.Data))
			require.NoError(t, err)
			assert.Equal(t, tt.width, stored.Bounds().Dx())
			assert.Equal(t, tt.height, stored.Bounds().Dy())
		})
	}

	t.Run("the whole logo is kept, with transparent padding around it", func(t *testing.T) {
		logo, err := NewEntityLogo(asPNG(solid(900, 300, red)))
		require.NoError(t, err)
		stored, err := png.Decode(bytes.NewReader(logo.Data))
		require.NoError(t, err)

		opaque := func(x int, y int) bool {
			_, _, _, a := stored.At(x, y).RGBA()
			return a != 0
		}
		// the 900 x 300 logo becomes 256 x 85 in the middle: both its sides are still there
		assert.True(t, opaque(0, 128), "the left edge")
		assert.True(t, opaque(255, 128), "the right edge")
		assert.True(t, opaque(128, 128), "the middle")
		assert.False(t, opaque(128, 2), "padding above")
		assert.False(t, opaque(128, 253), "padding below")
	})
}
