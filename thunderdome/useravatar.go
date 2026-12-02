package thunderdome

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/anthonynsimon/bild/transform"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/saferimg"
)

const (
	// UserAvatarMaxBytes is the largest file that can be uploaded as an avatar
	UserAvatarMaxBytes = 2 << 20
	// UserAvatarSize is the width and height, in pixels, an uploaded avatar is stored at
	UserAvatarSize = 256
	// UserAvatarMaxDimension is the widest or tallest an uploaded picture may be, in pixels
	UserAvatarMaxDimension = 8000
	// UserAvatarMaxMemory is the most memory an uploaded picture may need once decoded, which is about 16 million pixels
	UserAvatarMaxMemory = 64 << 20
	// UserAvatarPrefix starts the avatar setting of a person whose avatar is a picture they uploaded
	UserAvatarPrefix = "upload-"
)

// ErrAvatarNotFound is returned when the user has not uploaded an avatar
var ErrAvatarNotFound = errors.New("AVATAR_NOT_FOUND")

// userAvatarFormats are the pictures that can be uploaded. SVG is left out as it can carry scripts.
var userAvatarFormats = []string{"png", "jpeg", "gif", "webp"}

// UserAvatar is the picture a user uploaded to be their avatar
type UserAvatar struct {
	ContentType string
	Data        []byte
}

// IsUploadedAvatar says whether an avatar setting is a picture the user uploaded
func IsUploadedAvatar(avatar string) bool {
	return strings.HasPrefix(avatar, UserAvatarPrefix)
}

// UploadedAvatarSetting is the avatar setting for a picture uploaded at a time. It changes with each picture so that
// the address the picture is read from does too, and a browser doesn't show one that was replaced.
func UploadedAvatarSetting(at time.Time) string {
	return UserAvatarPrefix + strconv.FormatInt(at.UnixMilli(), 10)
}

// NewUserAvatar checks an uploaded file, whose bytes alone decide its type, and makes the avatar from it: the middle
// of the picture as a square of UserAvatarSize pixels, kept as a PNG. Nothing else of the file is kept, which leaves
// out where a photo was taken, and all but the first frame of an animation.
func NewUserAvatar(data []byte) (UserAvatar, error) {
	var avatar UserAvatar
	if len(data) > UserAvatarMaxBytes {
		return avatar, ErrImageTooLarge
	}

	config, format, _, err := saferimg.PeekConfig(bytes.NewReader(data))
	if err != nil || !slices.Contains(userAvatarFormats, format) {
		return avatar, ErrImageInvalid
	}

	err = saferimg.ShouldDecode(saferimg.Opts{
		MaxWidth:  UserAvatarMaxDimension,
		MaxHeight: UserAvatarMaxDimension,
		MaxMemory: UserAvatarMaxMemory,
	}, config)
	if errors.Is(err, saferimg.ErrInvalidDimension) {
		return avatar, ErrImageInvalid
	}
	if err != nil {
		return avatar, ErrImageDimensions
	}

	picture, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return avatar, ErrImageInvalid
	}

	bounds := picture.Bounds()
	side := min(bounds.Dx(), bounds.Dy())
	x := bounds.Min.X + (bounds.Dx()-side)/2
	y := bounds.Min.Y + (bounds.Dy()-side)/2
	square := transform.Crop(picture, image.Rect(x, y, x+side, y+side))
	// a small picture isn't made larger, which would only make it blurred
	size := min(side, UserAvatarSize)

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, transform.Resize(square, size, size, transform.Linear)); err != nil {
		return avatar, ErrImageInvalid
	}

	return UserAvatar{ContentType: "image/png", Data: encoded.Bytes()}, nil
}
