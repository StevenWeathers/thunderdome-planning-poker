// Package itemimport holds the rules of importing issues from another tool: what a staged issue, its people, links,
// sprints and releases become is decided here, and internal/db/workitem reads and writes it.
package itemimport

import (
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Values are what a work item takes from an issue as it is, once fitted to what a work item can hold
type Values struct {
	Title, StoryPoints string
	// ExternalKey and URL say where the item came from
	ExternalKey, URL     string
	Labels               []string
	CreatedAt, UpdatedAt time.Time
	// StartDate and EndDate are YYYY-MM-DD, empty when not set
	StartDate, EndDate           string
	ChecklistDone, AcceptanceMet int
}

// IssueValues fits an issue to a work item, now standing in for when it was made if it doesn't say
func IssueValues(issue thunderdome.ImportItem, now time.Time) Values {
	v := Values{
		Title:       Cut(strings.TrimSpace(issue.Title), thunderdome.ItemTitleMaxLength),
		StoryPoints: issue.StoryPoints,
		ExternalKey: Cut(issue.Key, thunderdome.ItemExternalIDMaxLength),
		URL:         webAddress(issue.URL),
		Labels:      labels(issue.Labels),
		EndDate:     Day(issue.DueDate),
		StartDate:   Day(issue.StartDate),
	}
	if v.Title == "" {
		v.Title = issue.Key
	}
	if utf8.RuneCountInString(v.StoryPoints) > thunderdome.ItemStoryPointsMaxLength {
		v.StoryPoints = ""
	}
	// an issue can't start after it was due, which a work item's dates can't say
	if v.EndDate != "" && v.StartDate > v.EndDate {
		v.StartDate = ""
	}
	v.CreatedAt, v.UpdatedAt = Times(issue.CreatedAt, issue.UpdatedAt, now)
	for _, entry := range issue.Checklist {
		if entry.Checked {
			v.ChecklistDone++
		}
	}
	for _, criterion := range issue.AcceptanceCriteria {
		if criterion.Met {
			v.AcceptanceMet++
		}
	}

	return v
}

// Times are when something imported was made and last changed, now when the other tool doesn't say it was made and
// never changed before it was made
func Times(created time.Time, updated time.Time, now time.Time) (time.Time, time.Time) {
	if created.IsZero() {
		created = now
	}
	if updated.IsZero() || updated.Before(created) {
		updated = created
	}

	return created, updated
}

// Day is a moment as a day to store, empty when there is none
func Day(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.UTC().Format(time.DateOnly)
}

// Cut shortens text to a number of characters
func Cut(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}

	return string([]rune(text)[:limit])
}

// labels keeps the labels a work item can have: the first of them that are not repeated, none too long
func labels(given []string) []string {
	kept := make([]string, 0, min(len(given), thunderdome.ItemMaxLabels))
	for _, label := range given {
		label = Cut(strings.TrimSpace(label), thunderdome.ItemLabelMaxLength)
		if label == "" || slices.ContainsFunc(kept, func(k string) bool { return strings.EqualFold(k, label) }) {
			continue
		}
		if len(kept) == thunderdome.ItemMaxLabels {
			break
		}
		kept = append(kept, label)
	}

	return kept
}

// webAddress is the address when it is a web page, as the link to where an item came from
func webAddress(address string) string {
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		len(address) > thunderdome.ItemExternalLinkMaxLength {
		return ""
	}

	return address
}

// Person is the user a mapping made of someone, or otherwise their name to keep as written
func Person(mapping thunderdome.ImportMapping, who *thunderdome.ImportPerson) (userID string, name string) {
	if who == nil {
		return "", ""
	}
	if id := mapping.People[who.Key()]; id != "" {
		return id, ""
	}

	return "", Cut(who.Name, 200)
}

// Reporter is the user who reported an issue, or their name when the mapping made no user of them or that user can't
// open the project
func Reporter(mapping thunderdome.ImportMapping, issue thunderdome.ImportItem,
	canOpen func(userID string) (bool, error),
) (userID string, name string, err error) {
	userID, name = Person(mapping, issue.Reporter)
	if userID == "" {
		return "", name, nil
	}
	open, err := canOpen(userID)
	if err != nil {
		return "", "", err
	}
	if !open {
		return "", issue.Reporter.Name, nil
	}

	return userID, "", nil
}

// Assignees are the users the mapping made of those assigned to an issue, and the names of the others to keep as
// written
func Assignees(mapping thunderdome.ImportMapping, issue thunderdome.ImportItem,
	canOpen func(userID string) (bool, error),
) ([]string, string, error) {
	people := issue.CoAssignees
	if issue.Assignee != nil {
		people = append([]thunderdome.ImportPerson{*issue.Assignee}, people...)
	}

	ids := make([]string, 0, len(people))
	names := make([]string, 0, len(people))
	for _, who := range people {
		id, name := Person(mapping, &who)
		if id != "" {
			open, err := canOpen(id)
			if err != nil {
				return nil, "", err
			}
			// someone who has lost access since the mapping was chosen is kept as the name written on the issue
			if !open {
				id, name = "", who.Name
			}
		}
		if id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		} else if name != "" {
			names = append(names, name)
		}
	}

	return ids, Cut(strings.Join(names, ", "), 200), nil
}

// the number at the end of an issue's key, after the dash of Jira's or the hash of GitHub's
var sourceNumber = regexp.MustCompile(`[-#]([0-9]{1,9})$`)

// KeptNumber is the number an issue had when a work item may keep it: the project hadn't issued it when the import
// started, at startNumber. Whether it has been taken since is for the caller to check.
func KeptNumber(key string, startNumber int) (int, bool) {
	match := sourceNumber.FindStringSubmatch(key)
	if match == nil {
		return 0, false
	}
	n, err := strconv.Atoi(match[1])
	if err != nil || n <= startNumber || n > thunderdome.ImportMaxKeptNumber {
		return 0, false
	}

	return n, true
}

// LinkEnds is how the work item of an issue joins that of the issue a link of it names, false when there is nothing to
// join. A kind a work item has no name for is related.
func LinkEnds(itemID string, otherID string, link thunderdome.ImportLink,
) (source string, target string, kind string, ok bool) {
	if itemID == "" || otherID == "" || itemID == otherID {
		return "", "", "", false
	}

	switch strings.ToLower(strings.TrimSpace(link.Kind)) {
	case "blocks", "blocker":
		kind = "blocks"
	case "duplicate", "duplicates":
		kind = "duplicates"
	default:
		kind = "relates"
	}
	// a link read from the other end says that issue blocks or duplicates this one
	if !link.Outward && kind != "relates" {
		return otherID, itemID, kind, true
	}

	return itemID, otherID, kind, true
}
