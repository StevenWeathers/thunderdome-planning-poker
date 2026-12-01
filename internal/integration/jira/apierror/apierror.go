// Package apierror turns Jira's answers to failed calls into the errors common to every tool
package apierror

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const messageMax = 500

// From describes a failed call by its status, keeping err for anything that may pass
func From(status int, header http.Header, body []byte, err error) error {
	switch status {
	case http.StatusUnauthorized:
		return errors.Join(thunderdome.ErrConnectionUnauthorized, err)
	case http.StatusTooManyRequests:
		seconds, _ := strconv.Atoi(header.Get("Retry-After"))
		return &thunderdome.RateLimitedError{After: time.Duration(max(seconds, 0)) * time.Second}
	case http.StatusBadRequest, http.StatusForbidden, http.StatusNotFound:
		return &thunderdome.WriteRefusedError{Message: message(body)}
	default:
		return err
	}
}

// message is Jira's explanation, taken only from the shape Jira uses so that nothing else is quoted
func message(body []byte) string {
	var answer struct {
		ErrorMessages []string          `json:"errorMessages"`
		Errors        map[string]string `json:"errors"`
	}
	if json.Unmarshal(body, &answer) != nil {
		return ""
	}
	messages := answer.ErrorMessages
	for _, field := range slices.Sorted(maps.Keys(answer.Errors)) {
		messages = append(messages, answer.Errors[field])
	}
	text := []rune(strings.Join(messages, " "))

	return string(text[:min(len(text), messageMax)])
}
