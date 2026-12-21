package adminapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// handleGetInstanceConfig gets how this instance is configured
//
//	@Summary		Get Instance Configuration
//	@Description	get the feature flags, sign in methods, limits and cleanup ages of this instance, each with its setting
//	@Description	name. Secrets are never included.
//	@Tags			admin
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=[]thunderdome.ConfigSection}
//	@Failure		403	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/config [get]
func (s *Service) handleGetInstanceConfig() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		web.Success(w, http.StatusOK, s.Config.Settings, nil)
	}
}
