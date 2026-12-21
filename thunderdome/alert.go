package thunderdome

import (
	"errors"
	"time"
)

var ErrAlertEndNotAfterStart = errors.New("ALERT_END_NOT_AFTER_START")

type Alert struct {
	ID             string `json:"id" db:"id"`
	Name           string `json:"name" db:"name"`
	Type           string `json:"type" db:"type"`
	Content        string `json:"content" db:"content"`
	Active         bool   `json:"active" db:"active"`
	AllowDismiss   bool   `json:"allowDismiss" db:"allow_dismiss"`
	RegisteredOnly bool   `json:"registeredOnly" db:"registered_only"`
	// when the alert starts and stops being shown, either left out for no limit
	StartsAt    *time.Time `json:"startsAt" db:"starts_at"`
	EndsAt      *time.Time `json:"endsAt" db:"ends_at"`
	CreatedDate time.Time  `json:"createdDate" db:"created_date"`
	UpdatedDate time.Time  `json:"updatedDate" db:"updated_date"`
}

// LiveAt says whether the alert is shown at the given time: from its start and until, but not at, its end
func (a Alert) LiveAt(t time.Time) bool {
	return a.Active &&
		(a.StartsAt == nil || !a.StartsAt.After(t)) &&
		(a.EndsAt == nil || a.EndsAt.After(t))
}
