package thunderdome

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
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

func TestNewProjectImage(t *testing.T) {
	small := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White})
	encode := func(write func(*bytes.Buffer) error) []byte {
		var file bytes.Buffer
		require.NoError(t, write(&file))

		return file.Bytes()
	}
	// a 1 by 1 pixel WebP
	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	require.NoError(t, err)

	tests := []struct {
		name        string
		data        []byte
		contentType string
		err         error
	}{
		{"png", encode(func(b *bytes.Buffer) error { return png.Encode(b, small) }), "image/png", nil},
		{"jpeg", encode(func(b *bytes.Buffer) error { return jpeg.Encode(b, small, nil) }), "image/jpeg", nil},
		{"gif", encode(func(b *bytes.Buffer) error { return gif.Encode(b, small, nil) }), "image/gif", nil},
		{"webp", webp, "image/webp", nil},
		{"a large screenshot", pngDeclaring(5120, 2880), "image/png", nil},
		{"a full page capture", pngDeclaring(1920, 15000), "image/png", nil},
		{"more than the editor would send", pngDeclaring(8064, 6048), "", ErrImageDimensions},
		{"a decompression bomb", pngDeclaring(32000, 32000), "", ErrImageDimensions},
		{"too much memory within the dimensions", pngDeclaring(10000, 10000), "", ErrImageDimensions},
		{"too long", pngDeclaring(1, ProjectImageMaxDimension+1), "", ErrImageDimensions},
		{"no pixels", pngDeclaring(0, 0), "", ErrImageInvalid},
		{"only a signature", []byte("\x89PNG\r\n\x1a\n"), "", ErrImageInvalid},
		{"html", []byte("<html><script></script>"), "", ErrImageInvalid},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), "", ErrImageInvalid},
		{"empty", nil, "", ErrImageInvalid},
		{"too large a file", make([]byte, ProjectImageMaxBytes+1), "", ErrImageTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewProjectImage(tt.data)
			assert.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.contentType, got.ContentType)
		})
	}
}
