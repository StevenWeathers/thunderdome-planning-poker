package web

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ImageTransferTimeout allows for slow connections, the server's own timeouts are set for small requests
const ImageTransferTimeout = 2 * time.Minute

// ReadImageUpload reads an image sent as the request body and checks that it is one that can be kept
func ReadImageUpload(w http.ResponseWriter, r *http.Request) (thunderdome.ProjectImage, error) {
	var none thunderdome.ProjectImage

	// other sites can't send an image content type without the browser asking first
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || !strings.HasPrefix(mediaType, "image/") {
		return none, thunderdome.ErrImageInvalid
	}

	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(ImageTransferTimeout))
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, thunderdome.ProjectImageMaxBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return none, thunderdome.ErrImageTooLarge
		}
		return none, thunderdome.ErrImageInvalid
	}

	// the bytes decide the type, not what the request claims, and the dimensions are checked without decoding
	return thunderdome.NewProjectImage(data)
}

// ServeImage sends an image for the viewer's browser to show
func ServeImage(w http.ResponseWriter, image *thunderdome.ProjectImage) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(ImageTransferTimeout))
	w.Header().Set("Content-Type", image.ContentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(image.Data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// only the viewer's browser may keep it, and not for so long that lost access goes unnoticed
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(image.Data)
}

// ReadAttachmentUpload reads and checks the file a request attaches, whose name is in the name query parameter
func ReadAttachmentUpload(w http.ResponseWriter, r *http.Request, maxBytes int64) (thunderdome.ItemAttachmentFile, error) {
	var file thunderdome.ItemAttachmentFile
	// other sites can't send this content type without the browser asking first, as they can plain text
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/octet-stream" {
		return file, thunderdome.ErrAttachmentInvalid
	}

	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(ImageTransferTimeout))
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return file, thunderdome.ErrAttachmentTooLarge
		}
		return file, thunderdome.ErrAttachmentInvalid
	}

	// the bytes have to be the kind of file the name says
	return thunderdome.NewItemAttachmentFile(r.URL.Query().Get("name"), data, maxBytes)
}

// ServeDownload sends a file someone uploaded, only ever to be saved
func ServeDownload(w http.ResponseWriter, name string, contentType string, data []byte) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(ImageTransferTimeout))
	h := w.Header()
	h.Set("Content-Type", contentType)
	// a download whatever it is, with a name that can't end the header or be taken for a path
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	h.Set("Content-Length", strconv.Itoa(len(data)))
	h.Set("X-Content-Type-Options", "nosniff")
	// should it be opened anyway it can't run anything or load anything
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// MaxJSONRequestBodyBytes is the largest JSON request the API takes, unless a route says otherwise
const MaxJSONRequestBodyBytes = int64(65536)
