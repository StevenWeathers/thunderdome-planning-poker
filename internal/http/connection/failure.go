package connection

import (
	"errors"
	"net/http"
	"slices"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the errors a person can act on, by the status they are sent with. None is 401, which would sign the person out.
var connectionErrors = map[int][]error{
	http.StatusNotFound: {
		thunderdome.ErrConnectionNotFound, thunderdome.ErrIssueTargetNotFound, thunderdome.ErrIssueLinkNotFound,
		thunderdome.ErrImportNotFound,
	},
	http.StatusConflict: {
		thunderdome.ErrIssueExists, thunderdome.ErrIssueCreationPending, thunderdome.ErrImportActive,
		thunderdome.ErrImportState,
	},
	http.StatusRequestEntityTooLarge: {thunderdome.ErrImportFileTooLarge},
	http.StatusForbidden: {
		thunderdome.ErrConnectionOwnerOnly, thunderdome.ErrConnectionSubscriptionNeeded, thunderdome.ErrImportCreateForbidden, thunderdome.ErrImportFileDisabled,
	},
	http.StatusBadRequest: {
		thunderdome.ErrConnectionProviderUnknown, thunderdome.ErrConnectionAddressInvalid,
		thunderdome.ErrConnectionAccountRequired, thunderdome.ErrConnectionInvalid,
		thunderdome.ErrConnectionAddressNotAllowed, thunderdome.ErrConnectionUnauthorized,
		thunderdome.ErrConnectionFailed, thunderdome.ErrConnectionReconnectRequired,
		thunderdome.ErrConnectionUnsupported, thunderdome.ErrIssueSelectionInvalid,
		thunderdome.ErrConnectionReadOnly, thunderdome.ErrEstimateFieldInvalid, thunderdome.ErrEstimateStoryNotLinked,
		thunderdome.ErrIssueInvalid, thunderdome.ErrPageInvalid, thunderdome.ErrPageOutcomeUnknown, thunderdome.ErrIssueOutcomeUnknown, thunderdome.ErrImportMappingInvalid,
		thunderdome.ErrImportFileInvalid, thunderdome.ErrImportFileEmpty, thunderdome.ErrImportFileTooMany,
		thunderdome.ErrImportFileDuplicateKey,
	},
}

// Failure writes the response matching an error of a call to another tool, logging unexpected ones
func Failure(logger *otelzap.Logger, w http.ResponseWriter, r *http.Request, action string, err error) {
	// the tool's explanation of a rejected search is what lets someone correct it
	var queryErr *thunderdome.IssueQueryError
	if errors.As(err, &queryErr) {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, queryErr.Error()))
		return
	}
	// likewise why it turned down a change, such as a field it requires
	var refused *thunderdome.WriteRefusedError
	if errors.As(err, &refused) {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.IssueRefusedCode+": "+refused.Message))
		return
	}

	for status, known := range connectionErrors {
		if i := slices.IndexFunc(known, func(e error) bool { return errors.Is(err, e) }); i >= 0 {
			web.Failure(w, status, web.Errorf(web.EINVALID, known[i].Error()))
			return
		}
	}

	sessionUserID, _ := r.Context().Value(web.ContextKeyUserID).(string)
	logger.Ctx(r.Context()).Error(action+" error", zap.Error(err), zap.String("session_user_id", sessionUserID),
		zap.String("entity_user_id", r.PathValue("userId")), zap.String("connection_id", r.PathValue("connectionId")))
	web.Failure(w, http.StatusInternalServerError, err)
}
