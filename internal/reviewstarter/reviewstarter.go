// Package reviewstarter holds the review templates that come with the app, in each of its languages. They are kept on
// the server so that a review cycle can use one without it being saved as a template of anyone's own.
package reviewstarter

import (
	"embed"
	"encoding/json"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Blank is the starter with nothing asked yet, which only a template can be made from
const Blank = "blank"

//go:embed locales/*.json
var locales embed.FS

// Starter is a template that comes with the app
type Starter struct {
	Key     string                            `json:"key"`
	Content thunderdome.ReviewTemplateContent `json:"content"`
}

type question struct {
	// words names its heading, its statement being the same with Statement after
	words    string
	answer   string
	optional bool
}

type starter struct {
	key string
	// name is the word the starter is named by, or the name itself when it is an acronym
	name      string
	acronym   bool
	types     []string
	questions []question
}

var (
	periodic = []string{thunderdome.ReviewTypeSelf, thunderdome.ReviewTypeReporting, thunderdome.ReviewTypePeer}
	text     = thunderdome.ReviewAnswerText
	rated    = thunderdome.ReviewAnswerRatingText
)

var starters = []starter{
	{key: Blank, types: periodic, questions: []question{{answer: text}}},
	{key: "soia", name: "SOIA", acronym: true, types: periodic, questions: []question{
		{words: "situation", answer: text}, {words: "observation", answer: text},
		{words: "impact", answer: text}, {words: "action", answer: text},
	}},
	{key: "sbi", name: "SBI", acronym: true, types: periodic, questions: []question{
		{words: "situation", answer: text}, {words: "behavior", answer: text}, {words: "impact", answer: text},
	}},
	{key: "startStopContinue", name: "starterStartStopContinue", types: periodic, questions: []question{
		{words: "start", answer: text}, {words: "stop", answer: text}, {words: "continue", answer: text},
	}},
	{key: "self", name: "starterSelf", types: []string{thunderdome.ReviewTypeSelf}, questions: []question{
		{words: "accomplishments", answer: text}, {words: "growth", answer: text}, {words: "overall", answer: rated},
	}},
	{key: "upward", name: "starterUpward", types: []string{thunderdome.ReviewTypeUpward}, questions: []question{
		{words: "support", answer: rated}, {words: "communication", answer: rated},
		{words: "change", answer: text, optional: true},
	}},
}

func words(locale string) map[string]string {
	raw, err := locales.ReadFile("locales/" + locale + ".json")
	if err != nil {
		raw, _ = locales.ReadFile("locales/en.json")
	}
	found := make(map[string]string)
	// the files are part of the build, and tested
	_ = json.Unmarshal(raw, &found)

	return found
}

func (s starter) content(said map[string]string) thunderdome.ReviewTemplateContent {
	name := s.name
	if !s.acronym {
		name = said[s.name]
	}
	content := thunderdome.ReviewTemplateContent{
		Name:         name,
		Instructions: said["starterInstructions"],
		ReviewTypes:  append([]string{}, s.types...),
		RatingScale:  []string{said["scaleLow"], said["scaleMid"], said["scaleHigh"]},
	}
	for _, q := range s.questions {
		content.Questions = append(content.Questions, &thunderdome.ReviewQuestion{
			Heading:     said[q.words],
			Statement:   said[q.words+"Statement"],
			AnswerType:  q.answer,
			Choices:     []string{},
			Required:    !q.optional,
			ReviewTypes: append([]string{}, s.types...),
		})
	}

	return content
}

// All lists the starters in a language, English when it isn't one of the app's
func All(locale string) []Starter {
	said := words(locale)
	all := make([]Starter, 0, len(starters))
	for _, s := range starters {
		all = append(all, Starter{Key: s.key, Content: s.content(said)})
	}

	return all
}

// Content is what a starter asks in a language, for a cycle running the kinds of review given. A cycle running upward
// reviews with a starter that asks nothing of them gets the upward starter's questions for those. It tells whether
// there is a starter of the key that asks anything.
func Content(key string, locale string, kinds []string) (thunderdome.ReviewTemplateContent, bool) {
	for _, s := range starters {
		if s.key == key && key != Blank {
			said := words(locale)
			content := s.content(said)
			if slices.Contains(kinds, thunderdome.ReviewTypeUpward) &&
				!slices.Contains(content.ReviewTypes, thunderdome.ReviewTypeUpward) {
				upward := starters[slices.IndexFunc(starters, func(s starter) bool {
					return s.key == thunderdome.ReviewTypeUpward
				})].content(said)
				content.ReviewTypes = append(content.ReviewTypes, upward.ReviewTypes...)
				content.Questions = append(content.Questions, upward.Questions...)
			}

			return content, true
		}
	}

	return thunderdome.ReviewTemplateContent{}, false
}
