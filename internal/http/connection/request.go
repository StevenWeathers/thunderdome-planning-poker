package connection

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Actor is who the request is by, as the calls to other tools take it
func Actor(ctx context.Context) integration.Actor {
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)

	return integration.Actor{UserID: userID, IsAdmin: userType == thunderdome.AdminUserType}
}

// ReadBody decodes and validates a request body. Errors don't repeat the body, which holds a token.
func ReadBody(w http.ResponseWriter, r *http.Request, into any) bool {
	body, err := io.ReadAll(r.Body)
	if err == nil {
		err = json.Unmarshal(body, into)
	}
	if err == nil {
		err = validate.Struct(into)
	}
	if err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrConnectionInvalid.Error()))
		return false
	}

	return true
}

// AllowSlowCall gives a call to another tool longer than the server's write timeout
func AllowSlowCall(w http.ResponseWriter) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(httpx.DefaultTimeout + 5*time.Second))
}

var validate = validator.New()
