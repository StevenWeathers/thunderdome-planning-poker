package thunderdome

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/saferimg"
)

const (
	// ItemAttachmentDefaultMaxBytes is the largest file that can be attached to a work item, unless set otherwise
	ItemAttachmentDefaultMaxBytes = 10 << 20
	// ItemAttachmentCeilingBytes is the most the largest file may be set to, as files are held in memory while they
	// are moved
	ItemAttachmentCeilingBytes = 100 << 20
	// ProjectAttachmentsDefaultMaxBytes is the most a project's attachments may take up together, unless set otherwise
	ProjectAttachmentsDefaultMaxBytes = 500 << 20
	// ItemAttachmentMaxNameLength is the longest a file name is kept, in characters
	ItemAttachmentMaxNameLength = 200
)

var (
	// ErrAttachmentNotFound is returned when the item has no such attachment
	ErrAttachmentNotFound = errors.New("ATTACHMENT_NOT_FOUND")
	// ErrAttachmentInvalid is returned when a file isn't one of the allowed types, or isn't what its name says
	ErrAttachmentInvalid = errors.New("ATTACHMENT_INVALID")
	// ErrAttachmentTooLarge is returned when a file is larger than the limit for one
	ErrAttachmentTooLarge = errors.New("ATTACHMENT_TOO_LARGE")
	// ErrAttachmentQuotaReached is returned when a project's attachments would exceed its limit
	ErrAttachmentQuotaReached = errors.New("ATTACHMENT_QUOTA_REACHED")
	// ErrAttachmentForbidden is returned when someone other than the uploader or a project admin removes an attachment
	ErrAttachmentForbidden = errors.New("ATTACHMENT_FORBIDDEN")
	// ErrAttachmentsUnavailable is returned when files can't be attached because they aren't kept outside the database
	ErrAttachmentsUnavailable = errors.New("ATTACHMENTS_UNAVAILABLE")
)

// ItemAttachment is a file attached to a work item
type ItemAttachment struct {
	ID          string    `json:"id"`
	ItemID      string    `json:"itemId"`
	Name        string    `json:"name"`
	ContentType string    `json:"contentType"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"createdAt"`
	// CreatedBy is nil when their account is gone
	CreatedBy *ItemAssignee `json:"createdBy"`
	// ImportedAuthor names who attached it in the tool it was imported from, when there is no account to show
	ImportedAuthor string `json:"importedAuthor,omitempty"`
}

// ItemAttachmentList is an item's attachments and how much of the project's room they and the others use
type ItemAttachmentList struct {
	Attachments []*ItemAttachment `json:"attachments"`
	// UsedBytes is what all of the project's attachments take up, LimitBytes the most they may and MaxFileBytes the
	// largest one file may be
	UsedBytes    int64 `json:"usedBytes"`
	LimitBytes   int64 `json:"limitBytes"`
	MaxFileBytes int64 `json:"maxFileBytes"`
	// CanUpload is false where subscriptions are on and the project isn't subscribed; its files stay listed
	CanUpload bool `json:"canUpload"`
}

// ItemAttachmentFile is an uploaded file that has been checked
type ItemAttachmentFile struct {
	Name        string
	ContentType string
	Data        []byte
}

// itemAttachmentTypes are the files that can be attached, by extension. SVG, HTML and anything else that can carry
// scripts are left out, and so are video and archives.
var itemAttachmentTypes = map[string]func(data []byte) (string, bool){
	".png":  imageAttachment("png", "image/png"),
	".jpg":  imageAttachment("jpeg", "image/jpeg"),
	".jpeg": imageAttachment("jpeg", "image/jpeg"),
	".gif":  imageAttachment("gif", "image/gif"),
	".webp": imageAttachment("webp", "image/webp"),
	".txt":  textAttachment("text/plain", false),
	".md":   textAttachment("text/markdown", false),
	".json": textAttachment("application/json", true),
	".pdf":  pdfAttachment,
	".doc":  docAttachment,
	".docx": docxAttachment,
}

// ItemAttachmentExtensions are the extensions that can be attached, for telling people
func ItemAttachmentExtensions() []string {
	extensions := make([]string, 0, len(itemAttachmentTypes))
	for extension := range itemAttachmentTypes {
		extensions = append(extensions, extension)
	}
	slices.Sort(extensions)

	return extensions
}

// NewItemAttachmentFile checks an uploaded file. The name must end in an allowed extension and the bytes must be that
// kind of file, so one that was only renamed is refused. The name is cleaned of what a path or a header could be made
// of.
func NewItemAttachmentFile(name string, data []byte, maxBytes int64) (ItemAttachmentFile, error) {
	var file ItemAttachmentFile
	if int64(len(data)) > maxBytes {
		return file, ErrAttachmentTooLarge
	}

	name = cleanAttachmentName(name)
	check, ok := itemAttachmentTypes[strings.ToLower(path.Ext(name))]
	if !ok || len(data) == 0 {
		return file, ErrAttachmentInvalid
	}
	contentType, ok := check(data)
	if !ok {
		return file, ErrAttachmentInvalid
	}

	return ItemAttachmentFile{Name: name, ContentType: contentType, Data: data}, nil
}

// cleanAttachmentName keeps the last part of a path, without control or formatting characters, and not too long
func cleanAttachmentName(name string) string {
	name = strings.ReplaceAll(name, `\`, "/")
	name = path.Base(name)
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '"' || r == utf8.RuneError {
			return -1
		}

		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "." || name == ".." || name == "/" {
		return ""
	}

	if runes := []rune(name); len(runes) > ItemAttachmentMaxNameLength {
		// the extension is what says what it is
		extension := path.Ext(name)
		if len([]rune(extension)) > 10 {
			extension = ""
		}
		keep := ItemAttachmentMaxNameLength - len([]rune(extension))
		name = string(runes[:keep]) + extension
	}

	return name
}

func imageAttachment(format string, contentType string) func([]byte) (string, bool) {
	return func(data []byte) (string, bool) {
		config, found, _, err := saferimg.PeekConfig(bytes.NewReader(data))
		if err != nil || found != format {
			return "", false
		}
		err = saferimg.ShouldDecode(saferimg.Opts{
			MaxWidth:  ProjectImageMaxDimension,
			MaxHeight: ProjectImageMaxDimension,
			MaxMemory: ProjectImageMaxMemory,
		}, config)
		if err != nil {
			return "", false
		}

		return contentType, true
	}
}

// textAttachment accepts text that is UTF-8 and has no NUL, which is what separates it from the many files that aren't
func textAttachment(contentType string, jsonOnly bool) func([]byte) (string, bool) {
	return func(data []byte) (string, bool) {
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return "", false
		}
		if jsonOnly && !json.Valid(data) {
			return "", false
		}

		return contentType, true
	}
}

func pdfAttachment(data []byte) (string, bool) {
	head := data
	if len(head) > 1024 {
		head = head[:1024]
	}

	return "application/pdf", bytes.Contains(head, []byte("%PDF-"))
}

// the header of the older Word format, a compound file
var oleSignature = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}

func docAttachment(data []byte) (string, bool) {
	return "application/msword", bytes.HasPrefix(data, oleSignature)
}

// docxAttachment accepts a zip that holds a Word document. Only its list of files is read.
func docxAttachment(data []byte) (string, bool) {
	const contentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", false
	}
	var typed, document bool
	for _, file := range reader.File {
		switch file.Name {
		case "[Content_Types].xml":
			typed = true
		case "word/document.xml":
			document = true
		}
	}

	return contentType, typed && document
}

// ItemAttachmentNameAllowed says whether a file name ends in an extension that can be attached
func ItemAttachmentNameAllowed(name string) bool {
	_, ok := itemAttachmentTypes[strings.ToLower(path.Ext(cleanAttachmentName(name)))]

	return ok
}
