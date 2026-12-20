package http

import (
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// The application errors live in web, these names serve the handlers still in this package
const (
	ECONFLICT       = web.ECONFLICT
	EINTERNAL       = web.EINTERNAL
	EINVALID        = web.EINVALID
	ENOTFOUND       = web.ENOTFOUND
	ENOTIMPLEMENTED = web.ENOTIMPLEMENTED
	EUNAUTHORIZED   = web.EUNAUTHORIZED
)

// Error represents an application-specific error
type Error = web.Error

// ErrorCode unwraps an application error and returns its code
func ErrorCode(err error) string { return web.ErrorCode(err) }

// ErrorMessage unwraps an application error and returns its message
func ErrorMessage(err error) string { return web.ErrorMessage(err) }

// Errorf is a helper function to return an Error with a given code and formatted message
func Errorf(code string, message string) *Error { return web.Errorf(code, message) }
