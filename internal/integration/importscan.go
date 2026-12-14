package integration

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the kinds of link a work item has, which other tools' names are matched to
var linkKinds = []string{"blocks", "duplicate", "duplicates", "relates", "relates to"}

// Summarize says what the issues of a scan hold, and what importing them changes or leaves out to fit a project's
// work items. Nothing is left out without being said here.
func Summarize(items []thunderdome.ImportItem, truncated bool) thunderdome.ImportSummary {
	known := make(map[string]struct{}, len(items))
	parents := make(map[string]string, len(items))
	for _, item := range items {
		known[item.Key] = struct{}{}
		parents[item.Key] = item.ParentKey
	}

	types := map[string]*thunderdome.ImportCount{}
	statuses := map[string]*thunderdome.ImportCount{}
	priorities := map[string]*thunderdome.ImportCount{}
	people := map[string]*thunderdome.ImportPersonCount{}
	fields := map[string]*thunderdome.ImportCount{}
	findings := map[string]int{}
	// comments are counted themselves, as the people and issues they are on are counted elsewhere
	var comments, restricted, over int
	var attachments int
	var pictures int
	var attachmentBytes int64
	// the sprints and releases the issues are in, each once, and how many issues are in each
	sprints := map[string]*thunderdome.ImportGroupCount{}
	releases := map[string]*thunderdome.ImportGroupCount{}
	active := map[string]bool{}
	manyReleases := 0
	archived := 0
	// the statuses that an issue which isn't archived has
	liveStatuses := map[string]bool{}

	count := func(counts map[string]*thunderdome.ImportCount, name string, make func() thunderdome.ImportCount) {
		if name == "" {
			return
		}
		if counts[name] == nil {
			c := make()
			counts[name] = &c
		}
		counts[name].Count++
	}
	named := func(p *thunderdome.ImportPerson) {
		if p == nil {
			return
		}
		key := p.Key()
		if people[key] == nil {
			people[key] = &thunderdome.ImportPersonCount{ImportPerson: *p}
		}
		people[key].Count++
	}

	for _, item := range items {
		count(types, item.Type, func() thunderdome.ImportCount {
			return thunderdome.ImportCount{Name: item.Type, IsSubTask: item.IsSubTask}
		})
		count(statuses, item.Status, func() thunderdome.ImportCount {
			return thunderdome.ImportCount{Name: item.Status, Category: item.StatusCategory}
		})
		count(priorities, item.Priority, func() thunderdome.ImportCount {
			return thunderdome.ImportCount{Name: item.Priority, Rank: item.PriorityRank}
		})
		// a person is counted once for an issue, whatever they did on it
		seen := map[string]bool{}
		namedOnce := func(p *thunderdome.ImportPerson) {
			if p != nil && !seen[p.Key()] {
				seen[p.Key()] = true
				named(p)
			}
		}
		namedOnce(item.Assignee)
		for i := range item.CoAssignees {
			namedOnce(&item.CoAssignees[i])
		}
		namedOnce(item.Reporter)
		for i := range item.CommentAuthors {
			namedOnce(&item.CommentAuthors[i])
		}
		for _, field := range item.Fields {
			count(fields, field.Name, func() thunderdome.ImportCount { return thunderdome.ImportCount{Name: field.Name} })
		}
		comments += item.CommentCount
		attachments += len(item.Attachments)
		pictures += item.Pictures
		for _, a := range item.Attachments {
			attachmentBytes += a.Size
		}
		restricted += item.CommentsRestricted
		over += item.CommentsOver
		if item.Archived {
			archived++
		} else {
			liveStatuses[item.Status] = true
		}
		for code, has := range map[string]bool{
			thunderdome.ImportFindingCommentsMissing: item.CommentsMissing,
			thunderdome.ImportFindingChecklistCut:    item.ChecklistCut > 0,
			thunderdome.ImportFindingChecklistOver:   item.ChecklistOver > 0,
			thunderdome.ImportFindingWebLinksOver:    item.WebLinksOver > 0,
			thunderdome.ImportFindingFilesLinked:     item.FilesLinked > 0,
			thunderdome.ImportFindingCustomFields:    item.CustomFieldsDropped,
		} {
			if has {
				findings[code]++
			}
		}

		for _, sprint := range item.Sprints {
			if sprints[sprint.ID] == nil {
				sprints[sprint.ID] = &thunderdome.ImportGroupCount{Name: sprint.Name, State: sprint.State}
			}
			sprints[sprint.ID].Count++
			if sprint.State == thunderdome.ImportSprintActive {
				active[sprint.ID] = true
			}
		}
		for _, release := range item.Releases {
			if releases[release.ID] == nil {
				state := "upcoming"
				if release.Released {
					state = "released"
				}
				releases[release.ID] = &thunderdome.ImportGroupCount{Name: release.Name, State: state}
			}
			releases[release.ID].Count++
		}
		// a work item is in one release
		if len(item.Releases) > 1 {
			manyReleases++
		}

		if utf8.RuneCountInString(item.Title) > thunderdome.ItemTitleMaxLength {
			findings[thunderdome.ImportFindingTitleCut]++
		}
		if utf8.RuneCountInString(item.StoryPoints) > thunderdome.ItemStoryPointsMaxLength {
			findings[thunderdome.ImportFindingPointsDropped]++
		}
		if len(item.Labels) > thunderdome.ItemMaxLabels {
			findings[thunderdome.ImportFindingLabelsDropped]++
		}
		if slices.ContainsFunc(item.Labels, func(l string) bool { return utf8.RuneCountInString(l) > thunderdome.ItemLabelMaxLength }) {
			findings[thunderdome.ImportFindingLabelCut]++
		}
		if item.ParentKey != "" {
			if _, ok := known[item.ParentKey]; !ok {
				findings[thunderdome.ImportFindingParentMissing]++
			}
		}
		if ancestors(item.Key, parents) > thunderdome.ItemLevelSubTask {
			findings[thunderdome.ImportFindingTooDeep]++
		}

		converted, missing := false, false
		for _, link := range item.Links {
			if !slices.Contains(linkKinds, strings.ToLower(link.Kind)) {
				converted = true
			}
			if _, ok := known[link.Key]; !ok {
				missing = true
			}
		}
		if converted {
			findings[thunderdome.ImportFindingLinkConverted]++
		}
		if missing {
			findings[thunderdome.ImportFindingLinkMissing]++
		}
	}

	if manyReleases > 0 {
		findings[thunderdome.ImportFindingReleasesDropped] = manyReleases
	}
	// a project runs one sprint at a time, so those running beyond the first are made as planned
	if len(active) > 1 {
		findings[thunderdome.ImportFindingSprintsNotStarted] = len(active) - 1
	}
	if restricted > 0 {
		findings[thunderdome.ImportFindingCommentsRestricted] = restricted
	}
	if over > 0 {
		findings[thunderdome.ImportFindingCommentsOver] = over
	}

	for name, status := range statuses {
		status.ArchivedOnly = !liveStatuses[name]
	}

	summary := thunderdome.ImportSummary{
		Total: len(items), Archived: archived, Comments: comments, Attachments: attachments, AttachmentBytes: attachmentBytes, Pictures: pictures,
		Truncated: truncated,
		Sprints:   sortedGroups(sprints), Releases: sortedGroups(releases),
		Fields: sortedCounts(fields),
		Types:  sortedCounts(types), Statuses: sortedCounts(statuses), Priorities: sortedPriorities(priorities),
		People: make([]thunderdome.ImportPersonCount, 0, len(people)), Findings: make([]thunderdome.ImportFinding, 0, len(findings)),
	}
	for _, p := range people {
		summary.People = append(summary.People, *p)
	}
	slices.SortFunc(summary.People, func(a, b thunderdome.ImportPersonCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Name, b.Name), strings.Compare(a.ID, b.ID))
	})
	for code, n := range findings {
		summary.Findings = append(summary.Findings, thunderdome.ImportFinding{Code: code, Count: n})
	}
	slices.SortFunc(summary.Findings, func(a, b thunderdome.ImportFinding) int { return strings.Compare(a.Code, b.Code) })

	return summary
}

// ancestors counts the parents above an issue that are in the import, stopping at a loop
func ancestors(key string, parents map[string]string) int {
	n := 0
	for parent := parents[key]; parent != ""; parent = parents[parent] {
		if _, ok := parents[parent]; !ok || n > len(parents) {
			break
		}
		n++
	}

	return n
}

func sortedCounts(counts map[string]*thunderdome.ImportCount) []thunderdome.ImportCount {
	list := make([]thunderdome.ImportCount, 0, len(counts))
	for _, c := range counts {
		list = append(list, *c)
	}
	slices.SortFunc(list, func(a, b thunderdome.ImportCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Name, b.Name))
	})

	return list
}

func sortedGroups(groups map[string]*thunderdome.ImportGroupCount) []thunderdome.ImportGroupCount {
	list := make([]thunderdome.ImportGroupCount, 0, len(groups))
	for _, g := range groups {
		list = append(list, *g)
	}
	slices.SortFunc(list, func(a, b thunderdome.ImportGroupCount) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.State, b.State))
	})

	return list
}

// sortedPriorities puts the priorities in the order the other tool has them, highest first, those it didn't place
// after, and each by how many issues have it
func sortedPriorities(counts map[string]*thunderdome.ImportCount) []thunderdome.ImportCount {
	list := sortedCounts(counts)
	slices.SortStableFunc(list, comparePriorities)

	return list
}

// comparePriorities orders by the place in the other tool's order, with those that have none last
func comparePriorities(a, b thunderdome.ImportCount) int {
	switch {
	case a.Rank == b.Rank:
		return 0
	case a.Rank == 0:
		return 1
	case b.Rank == 0:
		return -1
	}

	return cmp.Compare(a.Rank, b.Rank)
}
