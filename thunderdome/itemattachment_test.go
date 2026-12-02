package thunderdome

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func zipOf(t *testing.T, names ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for _, name := range names {
		file, err := writer.Create(name)
		require.NoError(t, err)
		_, err = file.Write([]byte("<x/>"))
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())

	return buf.Bytes()
}

func TestNewItemAttachmentFile(t *testing.T) {
	small := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White})
	var pngFile, jpegFile bytes.Buffer
	require.NoError(t, png.Encode(&pngFile, small))
	require.NoError(t, jpeg.Encode(&jpegFile, small, nil))
	docx := zipOf(t, "[Content_Types].xml", "word/document.xml")

	tests := []struct {
		name        string
		fileName    string
		data        []byte
		contentType string
		err         error
	}{
		{"png", "screenshot.png", pngFile.Bytes(), "image/png", nil},
		{"jpg", "photo.JPG", jpegFile.Bytes(), "image/jpeg", nil},
		{"jpeg", "photo.jpeg", jpegFile.Bytes(), "image/jpeg", nil},
		{"text", "notes.txt", []byte("some notes\nin two lines"), "text/plain", nil},
		{"markdown", "README.md", []byte("# Title"), "text/markdown", nil},
		{"json", "data.json", []byte(`{"a": [1, 2]}`), "application/json", nil},
		{"pdf", "spec.pdf", []byte("%PDF-1.7\n1 0 obj"), "application/pdf", nil},
		{"older word", "memo.doc", append(append([]byte{}, oleSignature...), 0, 0, 0), "application/msword", nil},
		{
			"word", "memo.docx", docx,
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document", nil,
		},

		{"a png named as a jpg", "photo.jpg", pngFile.Bytes(), "", ErrAttachmentInvalid},
		{"an executable named as a png", "photo.png", []byte("MZ\x90\x00\x03"), "", ErrAttachmentInvalid},
		{"a script named as text", "run.txt", []byte("hello\x00world"), "", ErrAttachmentInvalid},
		{"text that isn't utf-8", "notes.txt", []byte{0xff, 0xfe, 0xfd}, "", ErrAttachmentInvalid},
		{"json that isn't", "data.json", []byte("{nope"), "", ErrAttachmentInvalid},
		{"a pdf that isn't", "spec.pdf", []byte("hello"), "", ErrAttachmentInvalid},
		{"a doc that isn't", "memo.doc", []byte("hello"), "", ErrAttachmentInvalid},
		{"a zip named as docx", "memo.docx", zipOf(t, "other.txt"), "", ErrAttachmentInvalid},
		{"not a zip named as docx", "memo.docx", []byte("PK"), "", ErrAttachmentInvalid},
		{"svg", "logo.svg", []byte("<svg onload='x()'/>"), "", ErrAttachmentInvalid},
		{"html", "page.html", []byte("<script>x()</script>"), "", ErrAttachmentInvalid},
		{"video", "clip.mp4", []byte("....ftypmp42"), "", ErrAttachmentInvalid},
		{"no extension", "notes", []byte("notes"), "", ErrAttachmentInvalid},
		{"nothing in it", "notes.txt", nil, "", ErrAttachmentInvalid},
		{"no name", "", []byte("notes"), "", ErrAttachmentInvalid},
		{"too large", "notes.txt", bytes.Repeat([]byte("a"), 1025), "", ErrAttachmentTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := NewItemAttachmentFile(tt.fileName, tt.data, 1024*1024*20)
			if tt.name == "too large" {
				file, err = NewItemAttachmentFile(tt.fileName, tt.data, 1024)
			}
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.contentType, file.ContentType)
		})
	}
}

func TestCleanAttachmentName(t *testing.T) {
	long := strings.Repeat("é", 300) + ".pdf"

	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "report.pdf", "report.pdf"},
		{"a unix path", "../../etc/passwd.txt", "passwd.txt"},
		{"a windows path", `C:\Users\me\notes.txt`, "notes.txt"},
		{"quotes and controls", "a\"b\r\nc.txt", "abc.txt"},
		{"direction override", "evil\u202egpj.txt", "evilgpj.txt"},
		{"spaces", "  notes.txt  ", "notes.txt"},
		{"dots", "..", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, cleanAttachmentName(tt.in))
		})
	}

	t.Run("a long name keeps its extension", func(t *testing.T) {
		got := cleanAttachmentName(long)
		assert.Len(t, []rune(got), ItemAttachmentMaxNameLength)
		assert.True(t, strings.HasSuffix(got, ".pdf"))
	})
}
