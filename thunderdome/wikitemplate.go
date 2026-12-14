package thunderdome

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	// ErrWikiTemplateNotFound is returned when a wiki has no such template
	ErrWikiTemplateNotFound = errors.New("WIKI_TEMPLATE_NOT_FOUND")
	// ErrWikiTemplateInvalid is returned when a template has no name, or too long a one
	ErrWikiTemplateInvalid = errors.New("WIKI_TEMPLATE_INVALID")
	// ErrWikiTemplateNameTaken is returned when the wiki has a template of the name
	ErrWikiTemplateNameTaken = errors.New("WIKI_TEMPLATE_NAME_TAKEN")
	// ErrWikiTemplatesFull is returned when a wiki already has as many templates as it can
	ErrWikiTemplatesFull = errors.New("WIKI_TEMPLATES_FULL")
)

const (
	// WikiTemplateNameMaxLength is the most characters a template's name has
	WikiTemplateNameMaxLength = 60
	// WikiTemplatesMax is the most templates a wiki has
	WikiTemplatesMax = 50
)

// WikiTemplateName tidies and validates the name of a template
func WikiTemplateName(name string) (string, error) {
	name = strings.TrimSpace(strings.ToValidUTF8(name, ""))
	if name == "" || utf8.RuneCountInString(name) > WikiTemplateNameMaxLength || strings.ContainsRune(name, 0) {
		return "", ErrWikiTemplateInvalid
	}

	return name, nil
}

// WikiTemplateSummary names a template
type WikiTemplateSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// WikiTemplate is what a new page can start with, as the page it was copied from was
type WikiTemplate struct {
	WikiTemplateSummary
	// Format is rich or markdown
	Format string `json:"format"`
	// Markdown is the source of a Markdown one, empty for a rich text one
	Markdown string `json:"markdown"`
	// BodyHTML is sanitized
	BodyHTML string `json:"bodyHtml"`
}
