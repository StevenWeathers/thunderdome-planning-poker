package thunderdome

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWikiRunbookInputNormalize(t *testing.T) {
	id := "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
	tooMany := make([]string, WikiRunbookMaxServices+1)
	for i := range tooMany {
		tooMany[i] = strings.Replace(id, "6ba7b810", "6ba7b8"+string(rune('a'+i%26))+string(rune('a'+i/26)), 1)
	}
	tomorrow := time.Now().UTC().AddDate(0, 0, 1).Format(time.DateOnly)

	tests := []struct {
		name     string
		input    WikiRunbookInput
		severity string
		wantErr  error
	}{
		{"empty is for any severity and never tested", WikiRunbookInput{}, "", nil},
		{"case and space tidied", WikiRunbookInput{Severity: " SEV2 ", LastTestedOn: " 2026-12-01 "}, "sev2", nil},
		{"unknown severity", WikiRunbookInput{Severity: "sev9"}, "", ErrWikiRunbookInvalid},
		{"bad date", WikiRunbookInput{LastTestedOn: "12/01/2026"}, "", ErrWikiRunbookInvalid},
		{"impossible date", WikiRunbookInput{LastTestedOn: "2026-02-30"}, "", ErrWikiRunbookInvalid},
		{"a day that hasn't come", WikiRunbookInput{LastTestedOn: "2999-01-01"}, "", ErrWikiRunbookInvalid},
		{"tomorrow is let through for time zones", WikiRunbookInput{LastTestedOn: tomorrow}, "", nil},
		{"services", WikiRunbookInput{ServiceIDs: &[]string{id}}, "", nil},
		{"no services is every one taken off", WikiRunbookInput{ServiceIDs: &[]string{}}, "", nil},
		{"a service that is not an ID", WikiRunbookInput{ServiceIDs: &[]string{"nope"}}, "", ErrWikiRunbookInvalid},
		{"the same service twice", WikiRunbookInput{ServiceIDs: &[]string{id, id}}, "", ErrWikiRunbookInvalid},
		{"too many services", WikiRunbookInput{ServiceIDs: &tooMany}, "", ErrWikiRunbookLimitReached},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			assert.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr == nil {
				assert.Equal(t, tt.severity, tt.input.Severity)
			}
		})
	}
}

func TestWikiRunbookQueryNormalize(t *testing.T) {
	id := "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
	tests := []struct {
		name    string
		query   WikiRunbookQuery
		wantErr error
	}{
		{"everything", WikiRunbookQuery{}, nil},
		{"a service", WikiRunbookQuery{ServiceID: id}, nil},
		{"no service", WikiRunbookQuery{ServiceID: WikiRunbookServiceFilterNone}, nil},
		{"a service that is not an ID", WikiRunbookQuery{ServiceID: "nope"}, ErrWikiRunbookInvalid},
		{"a severity", WikiRunbookQuery{Severity: "SEV1"}, nil},
		{"a severity that is not one", WikiRunbookQuery{Severity: "high"}, ErrWikiRunbookInvalid},
		{"untested days", WikiRunbookQuery{UntestedDays: WikiRunbookDefaultUntestedDays}, nil},
		{"negative days", WikiRunbookQuery{UntestedDays: -1}, ErrWikiRunbookInvalid},
		{"too many days", WikiRunbookQuery{UntestedDays: WikiRunbookMaxUntestedDays + 1}, ErrWikiRunbookInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, tt.query.Normalize(), tt.wantErr)
		})
	}
}
