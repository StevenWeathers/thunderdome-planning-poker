package thunderdome

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// The states of a pitch. People set shaping and ready, the betting table sets not bet, and bet means the pitch is in a
// sprint.
const (
	PitchStateShaping = "shaping"
	PitchStateReady   = "ready"
	PitchStateNotBet  = "notBet"
	PitchStateBet     = "bet"
)

// The appetites of a pitch: how much time it is worth
const (
	PitchAppetiteSmall = "small"
	PitchAppetiteBig   = "big"
)

// PitchTextMaxLength is the longest the solution, rabbit holes or no-gos of a pitch can be, as a description
const PitchTextMaxLength = 50000

var (
	// ErrItemNotPitch is returned when what only a pitch has is changed on another item
	ErrItemNotPitch = errors.New("ITEM_NOT_PITCH")
	// ErrPitchesOff is returned when a pitch is changed in a project that has pitches turned off
	ErrPitchesOff = errors.New("PITCHES_OFF")
	// ErrPitchInvalid is returned for an appetite or state that can't be set
	ErrPitchInvalid = errors.New("PITCH_INVALID")
	// ErrPitchNotReady is returned when a pitch without a problem or appetite is marked ready
	ErrPitchNotReady = errors.New("PITCH_NOT_READY")
	// ErrPitchInCycle is returned when a pitch that is in a sprint would lose what it was bet with, or its state changed
	ErrPitchInCycle = errors.New("PITCH_IN_CYCLE")
)

// ItemPitch is what a pitch has beside its description, which is its problem
type ItemPitch struct {
	Solution    string `json:"solution"`
	RabbitHoles string `json:"rabbitHoles"`
	NoGos       string `json:"noGos"`
	// Appetite is small or big, empty when not chosen
	Appetite string `json:"appetite"`
	// State is shaping, ready, notBet or bet
	State string `json:"state"`
	// StartedAt is when work first began under the pitch since it was bet on, which its appetite is counted from
	StartedAt *time.Time `json:"startedAt,omitempty"`
}

// ItemPitchPatch changes some of what a pitch has, leaving out what stays as it is
type ItemPitchPatch struct {
	Solution    *string `json:"solution"`
	RabbitHoles *string `json:"rabbitHoles"`
	NoGos       *string `json:"noGos"`
	// Appetite is small, big or empty to clear it
	Appetite *string `json:"appetite"`
	// State is shaping, ready or notBet
	State *string `json:"state"`
}

// Validate reports whether the values given can be set
func (p ItemPitchPatch) Validate() error {
	for _, text := range []*string{p.Solution, p.RabbitHoles, p.NoGos} {
		if text != nil && utf8.RuneCountInString(*text) > PitchTextMaxLength {
			return ErrPitchInvalid
		}
	}
	if p.Appetite != nil && !slices.Contains([]string{"", PitchAppetiteSmall, PitchAppetiteBig}, *p.Appetite) {
		return ErrPitchInvalid
	}
	if p.State != nil && !slices.Contains([]string{PitchStateShaping, PitchStateReady, PitchStateNotBet}, *p.State) {
		return ErrPitchInvalid
	}

	return nil
}

// markup is every tag but a picture's, which says something without words
var markup = regexp.MustCompile(`(?i)<(/?[a-hj-z]|/?i[a-ln-z])[^>]*>`)

// RichTextEmpty reports whether sanitized HTML has neither words nor pictures
func RichTextEmpty(html string) bool {
	return strings.TrimSpace(strings.ReplaceAll(markup.ReplaceAllString(html, ""), "&nbsp;", " ")) == ""
}

const (
	// DefaultBigAppetiteWeeks and DefaultSmallAppetiteWeeks are how long the appetites are until a project says otherwise
	DefaultBigAppetiteWeeks   = 6
	DefaultSmallAppetiteWeeks = 2
	// MaxAppetiteWeeks is the longest an appetite can be
	MaxAppetiteWeeks = 26
)

var (
	// ErrAppetiteSettingsInvalid is returned when an appetite length is out of range
	ErrAppetiteSettingsInvalid = errors.New("APPETITE_SETTINGS_INVALID")
	// ErrItemNotScope is returned when only a scope, an item right under a pitch, can be changed so
	ErrItemNotScope = errors.New("ITEM_NOT_SCOPE")
)

// AppetiteSettings are how long a project's big and small batches are. One left out keeps its length.
type AppetiteSettings struct {
	BigAppetiteWeeks   int `json:"bigAppetiteWeeks"`
	SmallAppetiteWeeks int `json:"smallAppetiteWeeks"`
}

// Valid reports whether the lengths given can be set
func (a AppetiteSettings) Valid() bool {
	valid := func(weeks int) bool { return weeks >= 0 && weeks <= MaxAppetiteWeeks }

	return valid(a.BigAppetiteWeeks) && valid(a.SmallAppetiteWeeks) && (a.BigAppetiteWeeks > 0 || a.SmallAppetiteWeeks > 0)
}
