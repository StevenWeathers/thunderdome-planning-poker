package http

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/diagramapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/mcpapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/orgapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/riskapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sketchboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/testapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/userapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikiapi"
)

// written reviews run to many long answers
const maxReviewRequestBodyBytes = int64(4 << 20)

const maxJSONRequestBodyBytes = web.MaxJSONRequestBodyBytes

func (s *Service) panicRecovery(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				s.Logger.Error(fmt.Sprintf("http handler recovering from panic error: %v", err))
				w.WriteHeader(http.StatusInternalServerError)
			}
		}()

		h.ServeHTTP(w, r)
	})
}

func (s *Service) requestBodyLimit(h http.Handler, prefix string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !shouldLimitJSONRequestBody(r, prefix) || (projectapi.IsImageUpload(r, prefix) && s.Config.FeatureProjectImageUploads) ||
			(isAttachmentUpload(r, prefix) && s.Config.FeatureProjectAttachments) ||
			(storyboardapi.IsStoryboardAttachmentUpload(r, prefix) && s.Config.FeatureStoryboardAttachments) ||
			(userapi.IsUserAvatarUpload(r, prefix) && s.Config.FeatureUserAvatarUploads) ||
			(orgapi.IsEntityLogoUpload(r, prefix) && s.Config.FeatureLogoUploads) ||
			(sketchboardapi.IsImageUpload(r, prefix) && s.Config.FeatureSketchboard && s.Config.FeatureProjectImageUploads) ||
			(diagramapi.IsImageUpload(r, prefix) && s.Config.FeatureDiagram && s.Config.FeatureProjectImageUploads) ||
			projectapi.IsProjectImportFileUpload(r, prefix) || diagramapi.IsDiagramSQL(r, prefix) || diagramapi.IsDiagramSpec(r, prefix) || diagramapi.IsDiagramImport(r, prefix) || orgapi.IsReportingImport(r, prefix) || orgapi.IsProfileImport(r, prefix) || riskapi.IsImport(r, prefix) || (riskapi.IsAttachmentUpload(r, prefix) && s.Config.FeatureRiskAttachments) ||
			(testapi.IsAttachmentUpload(r, prefix) && s.Config.FeatureProjectAttachments) || storyboardapi.IsStoryboardImport(r, prefix) || isCodeWebhook(r, prefix) ||
			wikiapi.IsWikiBody(r, prefix, s.wikiConfig) || (mcpapi.IsRequest(r, prefix) && s.Config.FeatureMCP && s.Config.ExternalAPIEnabled) {
			h.ServeHTTP(w, r)
			return
		}

		limit := maxJSONRequestBodyBytes
		if r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, prefix+"/api/my-reviews/") {
			limit = maxReviewRequestBodyBytes
		}
		if sketchboardapi.IsElementsSave(r, prefix) && s.Config.FeatureSketchboard {
			limit = sketchboardapi.MaxElementsRequestBytes
		}
		limitedBody := http.MaxBytesReader(w, r.Body, limit)
		defer limitedBody.Close()

		body, err := io.ReadAll(limitedBody)
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				s.Failure(w, r, http.StatusRequestEntityTooLarge, Errorf(EINVALID, "REQUEST_TOO_LARGE"))
				return
			}

			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		r.Body = io.NopCloser(bytes.NewReader(body))
		h.ServeHTTP(w, r)
	})
}

func shouldLimitJSONRequestBody(r *http.Request, prefix string) bool {
	if r.Body == nil || r.Body == http.NoBody {
		return false
	}

	if r.Method != http.MethodPost && r.Method != http.MethodPut && r.Method != http.MethodPatch {
		return false
	}

	return strings.HasPrefix(r.URL.Path, prefix+"/api/")
}
