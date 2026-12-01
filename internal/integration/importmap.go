package integration

import (
	"context"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ImportProjectStore is what an import needs to know of the project it goes into
type ImportProjectStore interface {
	GetProjectItemLookups(ctx context.Context, projectID string) (*thunderdome.ItemLookups, error)
	GetItemAssignableUsers(ctx context.Context, projectID string) ([]*thunderdome.ItemAssignee, error)
	// AssignableUsersByEmail returns the user ID of each of the emails, in lower case, that someone with access to the
	// project has verified
	AssignableUsersByEmail(ctx context.Context, projectID string, emails []string) (map[string]string, error)
}

// offered are the entries a project offers for new use
func offered(entries []*thunderdome.ItemLookup) []*thunderdome.ItemLookup {
	return slices.DeleteFunc(slices.Clone(entries), func(e *thunderdome.ItemLookup) bool { return e.Hidden })
}

func byName(entries []*thunderdome.ItemLookup, name string) *thunderdome.ItemLookup {
	for _, e := range entries {
		if strings.EqualFold(strings.TrimSpace(e.Name), strings.TrimSpace(name)) {
			return e
		}
	}

	return nil
}

func firstWhere(entries []*thunderdome.ItemLookup, match func(*thunderdome.ItemLookup) bool) *thunderdome.ItemLookup {
	for _, e := range entries {
		if match(e) {
			return e
		}
	}

	return nil
}

// SuggestMapping matches the other tool's names to the project's entries: by name where there is one that matches,
// otherwise by what a name stands for, which is the level of a type and the category of a status. Priorities with no
// match stay without. People are matched by verified email.
func SuggestMapping(summary thunderdome.ImportSummary, lookups *thunderdome.ItemLookups,
	usersByEmail map[string]string,
) thunderdome.ImportMapping {
	mapping := thunderdome.ImportMapping{
		Types: map[string]string{}, Statuses: map[string]string{}, Priorities: map[string]string{}, People: map[string]string{},
	}
	types, statuses, priorities := offered(lookups.Types), offered(lookups.Statuses), offered(lookups.Priorities)

	atLevel := func(level int) func(*thunderdome.ItemLookup) bool {
		return func(e *thunderdome.ItemLookup) bool { return e.HierarchyLevel == level }
	}
	for _, t := range summary.Types {
		chosen := byName(types, t.Name)
		switch {
		case chosen != nil:
		case t.IsSubTask:
			chosen = firstWhere(types, atLevel(thunderdome.ItemLevelSubTask))
		case strings.EqualFold(t.Name, "epic"):
			chosen = firstWhere(types, atLevel(thunderdome.ItemLevelEpic))
		default:
			chosen = firstWhere(types, atLevel(thunderdome.ItemLevelStandard))
		}
		if chosen != nil {
			mapping.Types[t.Name] = chosen.ID
		}
	}

	byOrder := slices.Clone(statuses)
	slices.SortStableFunc(byOrder, func(a, b *thunderdome.ItemLookup) int { return a.SortOrder - b.SortOrder })
	for _, s := range summary.Statuses {
		chosen := byName(statuses, s.Name)
		if chosen == nil {
			chosen = firstWhere(byOrder, func(e *thunderdome.ItemLookup) bool { return e.Category == s.Category })
		}
		if chosen != nil {
			mapping.Statuses[s.Name] = chosen.ID
		}
	}

	for _, p := range summary.Priorities {
		mapping.Priorities[p.Name] = ""
		if chosen := byName(priorities, p.Name); chosen != nil {
			mapping.Priorities[p.Name] = chosen.ID
		}
	}

	for _, person := range summary.People {
		if id, ok := usersByEmail[strings.ToLower(person.Email)]; ok && person.Email != "" {
			mapping.People[person.Key()] = id
		}
	}

	return mapping
}

// ValidateMapping checks that a mapping covers everything the issues use, and only names entries the project offers
// and people with access to it
func ValidateMapping(summary thunderdome.ImportSummary, mapping thunderdome.ImportMapping,
	lookups *thunderdome.ItemLookups, users []*thunderdome.ItemAssignee,
) error {
	allowed := func(entries []*thunderdome.ItemLookup) map[string]bool {
		ids := map[string]bool{}
		for _, e := range offered(entries) {
			ids[e.ID] = true
		}
		return ids
	}
	// every name has an entry, and no entry is for a name the issues don't use
	check := func(counts []thunderdome.ImportCount, chosen map[string]string, ids map[string]bool, optional bool) bool {
		names := map[string]bool{}
		for _, c := range counts {
			names[c.Name] = true
			id, ok := chosen[c.Name]
			if (!ok && !optional) || (id == "" && !optional) || (id != "" && !ids[id]) {
				return false
			}
		}
		for name := range chosen {
			if !names[name] {
				return false
			}
		}
		return true
	}
	// a priority that is left out has none
	if !check(summary.Types, mapping.Types, allowed(lookups.Types), false) ||
		!check(summary.Statuses, mapping.Statuses, allowed(lookups.Statuses), false) ||
		!check(summary.Priorities, mapping.Priorities, allowed(lookups.Priorities), true) {
		return thunderdome.ErrImportMappingInvalid
	}

	for key, userID := range mapping.People {
		if !slices.ContainsFunc(summary.People, func(p thunderdome.ImportPersonCount) bool { return p.Key() == key }) {
			return thunderdome.ErrImportMappingInvalid
		}
		if userID != "" && !slices.ContainsFunc(users, func(u *thunderdome.ItemAssignee) bool { return u.ID == userID }) {
			return thunderdome.ErrImportMappingInvalid
		}
	}

	return nil
}

// PreviewMapping says what importing the issues with a mapping would do
func PreviewMapping(items []thunderdome.ImportItem, summary thunderdome.ImportSummary, mapping thunderdome.ImportMapping,
	lookups *thunderdome.ItemLookups,
) thunderdome.ImportPreview {
	levels := map[string]int{}
	for _, t := range lookups.Types {
		levels[t.ID] = t.HierarchyLevel
	}
	level := map[string]int{}
	for _, item := range items {
		level[item.Key] = levels[mapping.Types[item.Type]]
	}

	preview := thunderdome.ImportPreview{Create: len(items)}
	for _, item := range items {
		if parent, ok := level[item.ParentKey]; ok && item.ParentKey != "" && level[item.Key] != parent+1 {
			preview.ParentDropped++
		}
	}
	for _, person := range summary.People {
		if mapping.People[person.Key()] != "" {
			preview.PeopleMatched++
		} else {
			preview.PeopleAsText++
		}
	}

	return preview
}

// ImportMappingOptions returns what a ready import's mapping can be chosen from, with a suggestion
func (s *Service) ImportMappingOptions(ctx context.Context, projectID string, importID string,
) (thunderdome.ImportMappingOptions, error) {
	var options thunderdome.ImportMappingOptions
	imp, err := s.readyImport(ctx, projectID, importID)
	if err != nil {
		return options, err
	}
	lookups, err := s.ImportProjects.GetProjectItemLookups(ctx, projectID)
	if err != nil {
		return options, err
	}
	users, err := s.ImportProjects.GetItemAssignableUsers(ctx, projectID)
	if err != nil {
		return options, err
	}
	emails := make([]string, 0, len(imp.Summary.People))
	for _, p := range imp.Summary.People {
		if p.Email != "" {
			emails = append(emails, p.Email)
		}
	}
	matched, err := s.ImportProjects.AssignableUsersByEmail(ctx, projectID, emails)
	if err != nil {
		return options, err
	}

	return thunderdome.ImportMappingOptions{
		Suggested:  SuggestMapping(*imp.Summary, lookups, matched),
		Saved:      imp.Mapping,
		Types:      offered(lookups.Types),
		Statuses:   offered(lookups.Statuses),
		Priorities: offered(lookups.Priorities),
		Users:      users,
	}, nil
}

// SaveImportMapping keeps the mapping chosen for a ready import and says what importing with it would do
func (s *Service) SaveImportMapping(ctx context.Context, projectID string, importID string,
	mapping thunderdome.ImportMapping,
) (thunderdome.ImportPreview, error) {
	imp, err := s.readyImport(ctx, projectID, importID)
	if err != nil {
		return thunderdome.ImportPreview{}, err
	}
	lookups, err := s.ImportProjects.GetProjectItemLookups(ctx, projectID)
	if err != nil {
		return thunderdome.ImportPreview{}, err
	}
	users, err := s.ImportProjects.GetItemAssignableUsers(ctx, projectID)
	if err != nil {
		return thunderdome.ImportPreview{}, err
	}
	for _, m := range []*map[string]string{&mapping.Types, &mapping.Statuses, &mapping.Priorities, &mapping.People} {
		if *m == nil {
			*m = map[string]string{}
		}
	}
	if err := ValidateMapping(*imp.Summary, mapping, lookups, users); err != nil {
		return thunderdome.ImportPreview{}, err
	}
	items, err := s.Imports.ScannedForSummary(ctx, importID)
	if err != nil {
		return thunderdome.ImportPreview{}, err
	}
	if err := s.Imports.SaveImportMapping(ctx, projectID, importID, mapping); err != nil {
		return thunderdome.ImportPreview{}, err
	}

	return PreviewMapping(items, *imp.Summary, mapping, lookups), nil
}

// readyImport returns an import whose issues are read and which hasn't been started
func (s *Service) readyImport(ctx context.Context, projectID string, importID string) (thunderdome.ProjectImport, error) {
	imp, err := s.Imports.GetImport(ctx, projectID, importID)
	if err != nil {
		return imp, err
	}
	if imp.State != thunderdome.ImportStateReady || imp.Summary == nil {
		return imp, thunderdome.ErrImportState
	}

	return imp, nil
}
