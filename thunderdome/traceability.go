package thunderdome

// The gaps the traceability report finds in a requirement
const (
	// TraceGapNoWork is a requirement nothing satisfies
	TraceGapNoWork = "noWork"
	// TraceGapWorkNotDone is a requirement whose work is not all done
	TraceGapWorkNotDone = "workNotDone"
	// TraceGapNoRequirement is work that satisfies or verifies no requirement
	TraceGapNoRequirement = "noRequirement"
)

// TraceabilityNoRelease is the release filter for requirements that are in none
const TraceabilityNoRelease = "none"

// TraceWork is an item that satisfies or verifies a requirement
type TraceWork struct {
	LinkedItem
	// Kind is satisfies or verifies, as the work reads it
	Kind string `json:"kind"`
}

// TraceCoverage counts how much of a set of requirements is built
type TraceCoverage struct {
	Requirements int `json:"requirements"`
	// WithWork is the requirements something satisfies
	WithWork int `json:"withWork"`
	// WorkDone is the requirements all of whose work is done
	WorkDone int `json:"workDone"`
	// Verified is the requirements that done work verifies
	Verified int `json:"verified"`
	// Percent is the share of requirements whose work is done, whole numbers
	Percent int `json:"percent"`
}

// TraceReleaseCoverage is the coverage of the requirements of one release
type TraceReleaseCoverage struct {
	// ReleaseID is empty for requirements that are in no release
	ReleaseID   string `json:"releaseId"`
	ReleaseName string `json:"releaseName"`
	TraceCoverage
}

// TraceRequirement is a requirement with the work that satisfies it
type TraceRequirement struct {
	LinkedItem
	ReleaseID   string `json:"releaseId"`
	ReleaseName string `json:"releaseName"`
	// Work is what satisfies or verifies the requirement, with that of the requirements derived from it
	Work []*TraceWork `json:"work"`
	// WorkTotal and WorkDone count the work that satisfies it, leaving out work that was not delivered
	WorkTotal int `json:"workTotal"`
	WorkDone  int `json:"workDone"`
	// Progress is the share of that work done, whole numbers
	Progress int `json:"progress"`
	// ApprovalStatus is where its sign off is, empty without reviewers
	ApprovalStatus string `json:"approvalStatus"`
	// Verified is set when done work verifies it. A requirement with test cases, where the project's Tests are on, is
	// verified only when they all passed.
	Verified bool `json:"verified"`
	// Tests are the test cases linked to it and to the requirements derived from it, none while Tests are off
	Tests []*TraceTestCase `json:"tests"`
	// Verdict is passed, failed or notRun from those cases, empty without any
	Verdict string `json:"verdict"`
	// VerifiedByWork is what done work says, whatever the tests say
	VerifiedByWork bool `json:"-"`
	// Children is how many requirements derive from it
	Children int `json:"children"`
	// Gap is TraceGapNoWork, TraceGapWorkNotDone or empty
	Gap string `json:"gap"`
}

// Traceability is how the requirements of a project trace to work, and the work that traces to none
type Traceability struct {
	Coverage     TraceCoverage           `json:"coverage"`
	Releases     []*TraceReleaseCoverage `json:"releases"`
	Requirements []*TraceRequirement     `json:"requirements"`
	// WithoutRequirement is work that satisfies or verifies no requirement
	WithoutRequirement []*LinkedItem `json:"withoutRequirement"`
	// WithoutRequirementTruncated is set when there is more of it than is listed
	WithoutRequirementTruncated bool `json:"withoutRequirementTruncated"`
}

// TraceabilityWithoutRequirementLimit is the most work without a requirement the report lists
const TraceabilityWithoutRequirementLimit = 500

// TestVerdictNotRun is the verdict of cases that haven't all passed, none of which failed
const TestVerdictNotRun = "notRun"

// TraceTestCase is a test case checking a requirement, with its latest result
type TraceTestCase struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Status is the latest result that counts, empty while not run
	Status string `json:"status"`
	// ChangedSinceRun is set when the case was edited after it passed
	ChangedSinceRun bool `json:"changedSinceRun"`
}

// TestVerdict is what the latest results of cases say together: failed if any failed, passed if all passed, otherwise
// not run, which covers blocked and skipped ones. Empty without cases.
func TestVerdict(cases []*TraceTestCase) string {
	if len(cases) == 0 {
		return ""
	}
	verdict := TestResultPassed
	for _, c := range cases {
		switch c.Status {
		case TestResultFailed:
			return TestResultFailed
		case TestResultPassed:
		default:
			verdict = TestVerdictNotRun
		}
	}

	return verdict
}
