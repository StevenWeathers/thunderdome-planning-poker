package thunderdome

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUserAvatar(t *testing.T) {
	// wide, with a red left side, a green middle and a blue right side
	wide := image.NewRGBA(image.Rect(0, 0, 900, 300))
	for x := 0; x < 900; x++ {
		c := color.RGBA{R: 255, A: 255}
		switch {
		case x >= 600:
			c = color.RGBA{B: 255, A: 255}
		case x >= 300:
			c = color.RGBA{G: 255, A: 255}
		}
		for y := 0; y < 300; y++ {
			wide.Set(x, y, c)
		}
	}
	tiny := image.NewRGBA(image.Rect(0, 0, 40, 40))

	encode := func(write func(*bytes.Buffer) error) []byte {
		var file bytes.Buffer
		require.NoError(t, write(&file))

		return file.Bytes()
	}

	tests := []struct {
		name string
		data []byte
		err  error
		// the size the avatar is stored at
		size int
	}{
		{name: "png is cut to a square and scaled down", data: encode(func(b *bytes.Buffer) error { return png.Encode(b, wide) }), size: UserAvatarSize},
		{name: "jpeg", data: encode(func(b *bytes.Buffer) error { return jpeg.Encode(b, wide, nil) }), size: UserAvatarSize},
		{name: "gif", data: encode(func(b *bytes.Buffer) error { return gif.Encode(b, wide, nil) }), size: UserAvatarSize},
		{name: "a small picture isn't made larger", data: encode(func(b *bytes.Buffer) error { return png.Encode(b, tiny) }), size: 40},
		{name: "not an image", data: []byte("<svg onload=alert(1)></svg>"), err: ErrImageInvalid},
		{name: "empty", data: nil, err: ErrImageInvalid},
		{name: "too many pixels", data: pngDeclaring(65535, 65535), err: ErrImageDimensions},
		{name: "file too large", data: bytes.Repeat([]byte("a"), UserAvatarMaxBytes+1), err: ErrImageTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			avatar, err := NewUserAvatar(tt.data)
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "image/png", avatar.ContentType)

			stored, err := png.Decode(bytes.NewReader(avatar.Data))
			require.NoError(t, err)
			assert.Equal(t, tt.size, stored.Bounds().Dx())
			assert.Equal(t, tt.size, stored.Bounds().Dy())
		})
	}

	t.Run("the middle of the picture is kept", func(t *testing.T) {
		avatar, err := NewUserAvatar(encode(func(b *bytes.Buffer) error { return png.Encode(b, wide) }))
		require.NoError(t, err)
		stored, err := png.Decode(bytes.NewReader(avatar.Data))
		require.NoError(t, err)

		r, g, b, _ := stored.At(UserAvatarSize/2, UserAvatarSize/2).RGBA()
		assert.Zero(t, r)
		assert.NotZero(t, g)
		assert.Zero(t, b)
	})
}

func TestUploadedAvatarSetting(t *testing.T) {
	first := UploadedAvatarSetting(time.UnixMilli(1700000000000))
	second := UploadedAvatarSetting(time.UnixMilli(1700000000001))

	assert.Equal(t, "upload-1700000000000", first)
	assert.NotEqual(t, first, second)
	assert.True(t, IsUploadedAvatar(first))
	assert.False(t, IsUploadedAvatar("robohash"))
	assert.False(t, IsUploadedAvatar(""))
}
