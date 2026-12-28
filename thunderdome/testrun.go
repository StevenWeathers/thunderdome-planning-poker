package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// What a tester can record for a case
const (
	TestResultPassed  = "passed"
	TestResultFailed  = "failed"
	TestResultBlocked = "blocked"
	TestResultSkipped = "skipped"
)

const (
	// TestPlanNameMaxLength is the longest a plan's name may be, in characters
	TestPlanNameMaxLength = 100
	// TestPlansMaxPerProject is the most plans a project may have
	TestPlansMaxPerProject = 500
	// TestRunLabelMaxLength is the longest the build or environment of a run may be, in characters
	TestRunLabelMaxLength = 100
	// TestRunsMaxPerPlan is the most runs a plan may have
	TestRunsMaxPerPlan = 500
	// TestResultsMaxPerCase is the most times a case may be recorded in one run
	TestResultsMaxPerCase = 100
)

var (
	// ErrTestPlanNotFound is returned when the project has no such plan
	ErrTestPlanNotFound = errors.New("TEST_PLAN_NOT_FOUND")
	// ErrTestPlanInvalid is returned when a plan lacks a name, or names both a release and a sprint
	ErrTestPlanInvalid = errors.New("TEST_PLAN_INVALID")
	// ErrTestPlanLimitReached is returned when a project has as many plans as it may
	ErrTestPlanLimitReached = errors.New("TEST_PLAN_LIMIT_REACHED")
	// ErrTestRunNotFound is returned when the project has no such run
	ErrTestRunNotFound = errors.New("TEST_RUN_NOT_FOUND")
	// ErrTestRunInvalid is returned when a run's build or environment is too long
	ErrTestRunInvalid = errors.New("TEST_RUN_INVALID")
	// ErrTestRunClosed is returned when changing a closed run
	ErrTestRunClosed = errors.New("TEST_RUN_CLOSED")
	// ErrTestRunLimitReached is returned when a plan has as many runs as it may
	ErrTestRunLimitReached = errors.New("TEST_RUN_LIMIT_REACHED")
	// ErrTestRunCaseNotFound is returned when the case isn't part of the run
	ErrTestRunCaseNotFound = errors.New("TEST_RUN_CASE_NOT_FOUND")
	// ErrTestHasResults is returned when removing a case, run or plan that results were recorded for
	ErrTestHasResults = errors.New("TEST_HAS_RESULTS")
	// ErrTestCaseInClosedRun is returned when removing a case that a closed run lists, which is locked
	ErrTestCaseInClosedRun = errors.New("TEST_CASE_IN_CLOSED_RUN")
	// ErrTestResultNotFound is returned when the run has no such result
	ErrTestResultNotFound = errors.New("TEST_RESULT_NOT_FOUND")
	// ErrTestResultInvalid is returned when a result lacks a status or its note is too large
	ErrTestResultInvalid = errors.New("TEST_RESULT_INVALID")
	// ErrTestResultLimitReached is returned when a case was recorded as often as it may be in a run
	ErrTestResultLimitReached = errors.New("TEST_RESULT_LIMIT_REACHED")
	// ErrTestCaseChanged is returned when a case changed since the tester read it
	ErrTestCaseChanged = errors.New("TEST_CASE_CHANGED")
)

// TestCounts is how many cases stand at each result
type TestCounts struct {
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Blocked int `json:"blocked"`
	Skipped int `json:"skipped"`
	NotRun  int `json:"notRun"`
}

// TestPlan is a list of cases to run, optionally for one release or sprint
type TestPlan struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"projectId"`
	Name      string    `json:"name"`
	ReleaseID string    `json:"releaseId"`
	SprintID  string    `json:"sprintId"`
	CaseCount int       `json:"caseCount"`
	RunCount  int       `json:"runCount"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TestPlanDetail is a plan with its cases and runs
type TestPlanDetail struct {
	TestPlan
	Cases []*TestCaseSummary `json:"cases"`
	Runs  []*TestRun         `json:"runs"`
}

// TestPlanInput is what a plan is made of
type TestPlanInput struct {
	Name      string   `json:"name"`
	ReleaseID string   `json:"releaseId" validate:"omitempty,uuid"`
	SprintID  string   `json:"sprintId" validate:"omitempty,uuid"`
	CaseIDs   []string `json:"caseIds" validate:"max=5000,dive,uuid"`
}

// Normalize tidies the input and checks what the database can't
func (i *TestPlanInput) Normalize() error {
	i.Name = strings.TrimSpace(i.Name)
	if i.Name == "" || utf8.RuneCountInString(i.Name) > TestPlanNameMaxLength || (i.ReleaseID != "" && i.SprintID != "") {
		return ErrTestPlanInvalid
	}
	// never nil, which the database would take as unknown rather than none
	if i.CaseIDs == nil {
		i.CaseIDs = []string{}
	}
	slices.Sort(i.CaseIDs)
	i.CaseIDs = slices.Compact(i.CaseIDs)

	return nil
}

// TestRun is one execution of a plan
type TestRun struct {
	ID          string     `json:"id"`
	PlanID      string     `json:"planId"`
	PlanName    string     `json:"planName"`
	Build       string     `json:"build"`
	Environment string     `json:"environment"`
	ClosedAt    *time.Time `json:"closedAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	Counts      TestCounts `json:"counts"`
}

// TestRunInput says what a run is run against
type TestRunInput struct {
	Build       string `json:"build"`
	Environment string `json:"environment"`
}

// Normalize tidies the input and checks its lengths
func (i *TestRunInput) Normalize() error {
	i.Build, i.Environment = strings.TrimSpace(i.Build), strings.TrimSpace(i.Environment)
	if utf8.RuneCountInString(i.Build) > TestRunLabelMaxLength ||
		utf8.RuneCountInString(i.Environment) > TestRunLabelMaxLength {
		return ErrTestRunInvalid
	}

	return nil
}

// TestRunDetail is a run with its cases
type TestRunDetail struct {
	TestRun
	Cases []*TestRunCase `json:"cases"`
}

// TestRunCase is where a case stands in a run. Its title is the latest result's, or the case's while not run.
type TestRunCase struct {
	CaseID   string `json:"caseId"`
	Title    string `json:"title"`
	Priority string `json:"priority"`
	// Status is the latest result, empty while not run
	Status     string     `json:"status"`
	RecordedAt *time.Time `json:"recordedAt"`
	// who is to run it, empty when nobody
	AssigneeID   string `json:"assigneeId"`
	AssigneeName string `json:"assigneeName"`
}

// TestRunCaseAssignInput names who is to run a case, empty for nobody
type TestRunCaseAssignInput struct {
	UserID string `json:"userId" validate:"omitempty,uuid"`
}

// TestRunCasesInput names cases to add to a run
type TestRunCasesInput struct {
	CaseIDs []string `json:"caseIds" validate:"required,max=5000,dive,uuid"`
}

// TestFile is a file as a result keeps it
type TestFile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// TestResult is one recording of a case in a run, with the case as it was then
type TestResult struct {
	ID             string     `json:"id"`
	Status         string     `json:"status"`
	Note           string     `json:"note"`
	Title          string     `json:"title"`
	Preconditions  string     `json:"preconditions"`
	Steps          []TestStep `json:"steps"`
	CaseRevision   int        `json:"caseRevision"`
	RecordedBy     string     `json:"recordedBy"`
	RecordedByName string     `json:"recordedByName"`
	CreatedAt      time.Time  `json:"createdAt"`
	// CaseFiles are the case's files as they were, Files those of the result itself
	CaseFiles []*TestFile `json:"caseFiles"`
	Files     []*TestFile `json:"files"`
	// Bugs are the work items linked to a failure
	Bugs []*TestLinkedItem `json:"bugs"`
}

// TestResultBugInput names the bug to link to a failed result
type TestResultBugInput struct {
	ItemID string `json:"itemId" validate:"required,uuid"`
}

// TestRunCaseDetail is a case of a run: as it says now, and what was recorded, newest first
type TestRunCaseDetail struct {
	Run     TestRun       `json:"run"`
	Case    *TestCase     `json:"case"`
	Results []*TestResult `json:"results"`
	// ReleaseID and SprintID are the plan's, which a bug raised from a result starts with
	ReleaseID string `json:"releaseId"`
	SprintID  string `json:"sprintId"`
}

// TestResultInput is what a tester records
type TestResultInput struct {
	Status string `json:"status"`
	Note   string `json:"note"`
	// Revision is that of the case the tester read
	Revision int `json:"revision"`
}

// Normalize tidies the input and checks what it says
func (i *TestResultInput) Normalize() error {
	i.Note = strings.TrimSpace(i.Note)
	statuses := []string{TestResultPassed, TestResultFailed, TestResultBlocked, TestResultSkipped}
	if !slices.Contains(statuses, i.Status) || len(i.Note) > TestCaseTextMaxBytes {
		return ErrTestResultInvalid
	}

	return nil
}

// TestSummary is where the testing of a release or a sprint stands
type TestSummary struct {
	Counts TestCounts `json:"counts"`
	Runs   []*TestRun `json:"runs"`
}
