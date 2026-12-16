package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitiativeInputNormalize(t *testing.T) {
	valid := InitiativeInput{Title: "  Move  ", StartDate: "2027-01-01", EndDate: "2027-03-31"}

	tests := []struct {
		name   string
		mutate func(*InitiativeInput)
		err    error
		check  func(*testing.T, InitiativeInput)
	}{
		{name: "tidies and defaults the status", check: func(t *testing.T, i InitiativeInput) {
			assert.Equal(t, "Move", i.Title)
			assert.Equal(t, InitiativeStatusPlanned, i.Status)
		}},
		{name: "needs a title", mutate: func(i *InitiativeInput) { i.Title = "  " }, err: ErrInitiativeInvalid},
		{name: "title length", mutate: func(i *InitiativeInput) { i.Title = strings.Repeat("a", InitiativeTitleMaxLength+1) },
			err: ErrInitiativeInvalid},
		{name: "description length", mutate: func(i *InitiativeInput) {
			i.Description = strings.Repeat("a", InitiativeDescriptionMaxLength+1)
		}, err: ErrInitiativeInvalid},
		{name: "status is one of them", mutate: func(i *InitiativeInput) { i.Status = "fine" }, err: ErrInitiativeInvalid},
		{name: "done is a status", mutate: func(i *InitiativeInput) { i.Status = InitiativeStatusDone }},
		{name: "dates are dates", mutate: func(i *InitiativeInput) { i.StartDate = "soon" }, err: ErrInitiativeInvalid},
		{name: "ends after it starts", mutate: func(i *InitiativeInput) { i.EndDate = "2026-12-31" }, err: ErrInitiativeInvalid},
		{name: "may be one day", mutate: func(i *InitiativeInput) { i.EndDate = i.StartDate }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := valid
			if tt.mutate != nil {
				tt.mutate(&in)
			}
			err := in.Normalize()
			assert.ErrorIs(t, err, tt.err)
			if tt.check != nil {
				tt.check(t, in)
			}
		})
	}
}

func TestInitiativeFilterNormalize(t *testing.T) {
	assert.NoError(t, (&InitiativeFilter{}).Normalize())
	assert.NoError(t, (&InitiativeFilter{PeriodFrom: "2027-01-01", Status: InitiativeStatusAtRisk}).Normalize())
	assert.ErrorIs(t, (&InitiativeFilter{PeriodTo: "x"}).Normalize(), ErrInitiativeInvalid)
	assert.ErrorIs(t, (&InitiativeFilter{Status: "fine"}).Normalize(), ErrInitiativeInvalid)
}

func TestInitiativeProgress(t *testing.T) {
	assert.Equal(t, 0.0, InitiativeProgress(0, 0))
	assert.Equal(t, 0.0, InitiativeProgress(3, 0))
	assert.InDelta(t, 0.25, InitiativeProgress(1, 4), 1e-9)
	assert.Equal(t, 1.0, InitiativeProgress(5, 4))
}
