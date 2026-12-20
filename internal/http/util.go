package http

import (
	"context"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/registration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Success returns the successful response including any data and meta
func (s *Service) Success(w http.ResponseWriter, r *http.Request, code int, data any, meta any) {
	web.Success(w, code, data, meta)
}

// Failure responds with an error and its associated status code header
func (s *Service) Failure(w http.ResponseWriter, r *http.Request, code int, err error) {
	web.Failure(w, code, err)
}

// getLimitOffsetFromRequest gets the limit and offset query parameters from the request
// defaulting to 20 for limit and 0 for offset
func getLimitOffsetFromRequest(r *http.Request) (limit int, offset int) {
	return web.LimitOffset(r)
}

// getSearchFromRequest gets the search query parameter from the request
func getSearchFromRequest(r *http.Request) (search string, err error) {
	query := r.URL.Query()
	Search := query.Get("search")
	searchErr := validate.Var(Search, "required,min=3")
	if searchErr != nil {
		return "", searchErr
	}

	return Search, nil
}

// get the index template from embedded filesystem
func (s *Service) getIndexTemplate(filesystem fs.FS) *template.Template {
	ctx := context.Background()
	// get the html template from dist, have it ready for requests
	tmplContent, ioErr := fs.ReadFile(filesystem, "index.html")
	if ioErr != nil {
		s.Logger.Ctx(ctx).Error("Error opening index template")
		if !s.Config.EmbedUseOS {
			s.Logger.Ctx(ctx).Fatal(ioErr.Error())
		}
	}

	tmplString := string(tmplContent)
	tmpl, tmplErr := template.New("index").Parse(tmplString)
	if tmplErr != nil {
		s.Logger.Ctx(ctx).Error("Error parsing index template")
		if !s.Config.EmbedUseOS {
			s.Logger.Ctx(ctx).Fatal(tmplErr.Error())
		}
	}

	return tmpl
}

func getWebsocketConnectSrc(secureProtocol bool, websocketSubdomain string, appDomain string) string {
	wcs := "wss://"
	if !secureProtocol {
		wcs = "ws://"
	}
	sub := websocketSubdomain
	if sub != "" {
		sub = fmt.Sprintf("%s.", sub)
	}

	return fmt.Sprintf("%s%s%s", wcs, sub, appDomain)
}

// inviteEmail returns the address to store and send an invite to, matching how the invitee's account
// stores it so that they can accept. OIDC and Google accounts keep the provider's address as is.
func (s *Service) inviteEmail(ctx context.Context, email string) (string, error) {
	typed := strings.ToLower(email)
	sanitized := thunderdome.SanitizeEmail(email)
	if s.Config.OIDCAuth.Enabled {
		return typed, nil
	}
	if typed == sanitized {
		return sanitized, nil
	}

	google, err := s.AuthDataSvc.HasGoogleAccount(ctx, typed)
	if err != nil {
		return "", err
	}
	if google {
		return typed, nil
	}

	return sanitized, nil
}

// ssoEnabled checks if SSO is enabled based on the configuration
// It checks if LDAP, Header Auth, or OIDC Auth is enabled
// and returns true if any of them are enabled, otherwise false
// This is used to determine if SSO is enabled for the application
func (s *Service) ssoEnabled() bool {
	if s.Config.LdapEnabled {
		return true
	} else if s.Config.HeaderAuthEnabled {
		return true
	} else if s.Config.OIDCAuth.Enabled {
		return true
	} else {
		return false
	}
}

// immutableCache lets clients cache files forever, only use it for files with a content hash in their name
func immutableCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// directory listings change between builds; http.FileServer drops the header from error responses
		if !strings.HasSuffix(r.URL.Path, "/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		next.ServeHTTP(w, r)
	})
}

// the rules of accounts and text, shared with the sign in handlers
var (
	validateUserAccount              = registration.ValidateAccount
	validateUserAccountWithPasswords = registration.ValidateAccountWithPasswords
	validateUserPassword             = registration.ValidatePassword
	sanitizeUserInputForLogs         = web.SanitizeForLogs
	containsLink                     = web.ContainsLink
)

func (s *Service) googleAccountBlocksRegistration(ctx context.Context, email string) (bool, error) {
	return registration.GoogleAccountBlocksRegistration(ctx, s.Config.MagicLinkRequired, s.AuthDataSvc, email)
}
