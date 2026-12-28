package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// The priorities a test case can have
const (
	TestCasePriorityLow      = "low"
	TestCasePriorityMedium   = "medium"
	TestCasePriorityHigh     = "high"
	TestCasePriorityCritical = "critical"
)

const (
	// TestCaseTitleMaxLength is the longest a test case's title may be, in characters
	TestCaseTitleMaxLength = 256
	// TestCaseTextMaxBytes is the most one rich text of a test case may take up, such as an expected result
	TestCaseTextMaxBytes = 20000
	// TestCaseMaxSteps is the most steps a test case may have
	TestCaseMaxSteps = 100
	// TestCaseMaxLabels is the most labels a test case may have
	TestCaseMaxLabels = 20
	// TestCasesMaxPerProject is the most test cases a project may have, archived ones included
	TestCasesMaxPerProject = 5000
	// TestFolderNameMaxLength is the longest a folder's name may be, in characters
	TestFolderNameMaxLength = 100
	// TestFolderMaxDepth is how deeply folders may be nested, counting the one at the top
	TestFolderMaxDepth = 5
	// TestFoldersMaxPerProject is the most folders a project may have
	TestFoldersMaxPerProject = 500
)

var (
	// ErrTestCaseNotFound is returned when the project has no such test case
	ErrTestCaseNotFound = errors.New("TEST_CASE_NOT_FOUND")
	// ErrTestCaseInvalid is returned when a test case lacks a title or something of it is out of range
	ErrTestCaseInvalid = errors.New("TEST_CASE_INVALID")
	// ErrTestCaseLimitReached is returned when a project has as many test cases as it may
	ErrTestCaseLimitReached = errors.New("TEST_CASE_LIMIT_REACHED")
	// ErrTestFolderNotFound is returned when the project has no such folder
	ErrTestFolderNotFound = errors.New("TEST_FOLDER_NOT_FOUND")
	// ErrTestFolderInvalid is returned when a folder lacks a name, or would be put inside itself
	ErrTestFolderInvalid = errors.New("TEST_FOLDER_INVALID")
	// ErrTestFolderTooDeep is returned when folders would be nested deeper than they may
	ErrTestFolderTooDeep = errors.New("TEST_FOLDER_TOO_DEEP")
	// ErrTestFolderLimitReached is returned when a project has as many folders as it may
	ErrTestFolderLimitReached = errors.New("TEST_FOLDER_LIMIT_REACHED")
)

var testCasePriorities = []string{
	TestCasePriorityLow, TestCasePriorityMedium, TestCasePriorityHigh, TestCasePriorityCritical,
}

// TestStep is one step of a test case: what to do and what should then happen, both sanitized HTML
type TestStep struct {
	Action   string `json:"action"`
	Expected string `json:"expected"`
}

// TestCaseSummary is a test case as it is listed, without its text
type TestCaseSummary struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	// FolderID is empty for a case at the top level
	FolderID   string     `json:"folderId"`
	Title      string     `json:"title"`
	Priority   string     `json:"priority"`
	Labels     []string   `json:"labels"`
	ArchivedAt *time.Time `json:"archivedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

// TestCase is a test that can be run again and again
type TestCase struct {
	TestCaseSummary
	// Preconditions is sanitized HTML of what has to be true before the steps
	Preconditions string     `json:"preconditions"`
	Steps         []TestStep `json:"steps"`
	// Revision goes up each time what a tester reads changes: the title, preconditions, steps or files
	Revision  int    `json:"revision"`
	CreatedBy string `json:"createdBy"`
	// ChangedSinceRun is set when the case was edited after it last passed
	ChangedSinceRun bool `json:"changedSinceRun"`
}

// TestCaseInput is what a test case is made or changed with. A change replaces all of it.
type TestCaseInput struct {
	FolderID      string     `json:"folderId" validate:"omitempty,uuid"`
	Title         string     `json:"title"`
	Preconditions string     `json:"preconditions"`
	Steps         []TestStep `json:"steps"`
	// Priority is low, medium, high or critical, medium when empty
	Priority string   `json:"priority"`
	Labels   []string `json:"labels"`
}

// Normalize trims the input and checks it. The text still has to be sanitized.
func (in *TestCaseInput) Normalize() error {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || utf8.RuneCountInString(in.Title) > TestCaseTitleMaxLength {
		return ErrTestCaseInvalid
	}
	if in.Priority == "" {
		in.Priority = TestCasePriorityMedium
	}
	if !slices.Contains(testCasePriorities, in.Priority) {
		return ErrTestCaseInvalid
	}
	if len(in.Preconditions) > TestCaseTextMaxBytes || len(in.Steps) > TestCaseMaxSteps {
		return ErrTestCaseInvalid
	}
	steps := make([]TestStep, 0, len(in.Steps))
	for _, step := range in.Steps {
		step.Action, step.Expected = strings.TrimSpace(step.Action), strings.TrimSpace(step.Expected)
		if len(step.Action) > TestCaseTextMaxBytes || len(step.Expected) > TestCaseTextMaxBytes {
			return ErrTestCaseInvalid
		}
		if step.Action == "" && step.Expected == "" {
			continue
		}
		steps = append(steps, step)
	}
	in.Steps = steps

	labels, err := normalizeTestCaseLabels(in.Labels)
	if err != nil {
		return err
	}
	in.Labels = labels

	return nil
}

// normalizeTestCaseLabels keeps each label once, by the same rules as the labels of work items
func normalizeTestCaseLabels(labels []string) ([]string, error) {
	kept := make([]string, 0, len(labels))
	for _, label := range labels {
		label = strings.TrimSpace(label)
		if label == "" || slices.ContainsFunc(kept, func(other string) bool { return strings.EqualFold(other, label) }) {
			continue
		}
		if utf8.RuneCountInString(label) > ItemLabelMaxLength {
			return nil, ErrTestCaseInvalid
		}
		kept = append(kept, label)
	}
	if len(kept) > TestCaseMaxLabels {
		return nil, ErrTestCaseInvalid
	}

	return kept, nil
}

// TestFolder groups test cases, and can hold other folders
type TestFolder struct {
	ID string `json:"id"`
	// ParentID is empty for a folder at the top level
	ParentID string `json:"parentId"`
	Name     string `json:"name"`
	// CaseCount is how many cases that aren't archived are directly in the folder
	CaseCount int `json:"caseCount"`
}

// TestFolderInput is what a folder is made or changed with
type TestFolderInput struct {
	ParentID string `json:"parentId" validate:"omitempty,uuid"`
	Name     string `json:"name"`
}

// Normalize trims the input and checks it
func (in *TestFolderInput) Normalize() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > TestFolderNameMaxLength {
		return ErrTestFolderInvalid
	}

	return nil
}

// TestLinkedItem is a work item a test case is linked to
type TestLinkedItem struct {
	ID    string `json:"id"`
	Key   string `json:"itemKey"`
	Title string `json:"title"`
}

// TestItemLinkInput names the work item to link a test case to
type TestItemLinkInput struct {
	ItemID string `json:"itemId" validate:"required,uuid"`
}
