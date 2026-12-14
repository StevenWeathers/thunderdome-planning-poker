package integration

import (
	"context"
	"errors"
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
	// CreateImportLookup makes a custom type, status or priority in the project's owner, setting its ID. The entry
	// must be normalized.
	CreateImportLookup(ctx context.Context, projectID string, kind thunderdome.ItemLookupKind, entry *thunderdome.ItemLookup) error
	// ListSprints and ListReleases are what the project has, whose names an import joins instead of making again
	ListSprints(ctx context.Context, projectID string, teamID string) ([]*thunderdome.Sprint, error)
	ListReleases(ctx context.Context, projectID string) ([]*thunderdome.Release, error)
	// GetProjectCustomFields are the custom fields the project has, and CreateProjectCustomField makes one of its own
	GetProjectCustomFields(ctx context.Context, projectID string) ([]*thunderdome.CustomField, error)
	CreateProjectCustomField(ctx context.Context, projectID string, input thunderdome.CustomFieldInput,
	) (*thunderdome.CustomField, error)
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

// creatable says whether the import can make a type, status or priority for a name of the other tool. Custom types
// are always standard, so an epic or sub-task has to be matched to the project's own.
func creatableType(count thunderdome.ImportCount) bool {
	return !count.IsSubTask && !strings.EqualFold(strings.TrimSpace(count.Name), "epic")
}

// newEntry is the type, status or priority made for a name, with its key, or false for a name that can't be one
func newEntry(name string, category string) (*thunderdome.ItemLookup, bool) {
	entry := &thunderdome.ItemLookup{Name: name, Description: importedDescription, Category: category}
	if thunderdome.NormalizeItemLookup(entry) != nil {
		return nil, false
	}
	entry.NotDelivered = category == thunderdome.ItemCategoryDone && thunderdome.StatusNameNotDelivered(name)

	return entry, true
}

// importedDescription says where an entry the import made came from
const importedDescription = "Made by an import"

// keyTaken says whether an entry with the key exists, hidden or not, as a new one couldn't be made
func keyTaken(entries []*thunderdome.ItemLookup, key string) bool {
	return slices.ContainsFunc(entries, func(e *thunderdome.ItemLookup) bool { return e.Key == key })
}

// ValidateMapping checks that a mapping covers everything the issues use, and only names entries the project offers
// and people with access to it. Entries to make are only for those who can make them, and only for names that are free.
func ValidateMapping(summary thunderdome.ImportSummary, mapping thunderdome.ImportMapping,
	lookups *thunderdome.ItemLookups, users []*thunderdome.ItemAssignee, canCreate bool,
) error {
	allowed := func(entries []*thunderdome.ItemLookup) map[string]bool {
		ids := map[string]bool{}
		for _, e := range offered(entries) {
			ids[e.ID] = true
		}
		return ids
	}
	// every name has an entry, and no entry is for a name the issues don't use
	check := func(counts []thunderdome.ImportCount, chosen map[string]string, entries []*thunderdome.ItemLookup,
		optional bool, makeable func(thunderdome.ImportCount) (string, bool),
	) error {
		ids := allowed(entries)
		names := map[string]bool{}
		for _, c := range counts {
			names[c.Name] = true
			id, ok := chosen[c.Name]
			// nothing is written with a status that only the issues being left out have
			optional := optional || leftOut(c, mapping)
			switch {
			case id == thunderdome.ImportMappingCreate:
				category, can := makeable(c)
				entry, valid := newEntry(c.Name, category)
				if !can || !valid {
					return thunderdome.ErrImportMappingInvalid
				}
				if !canCreate {
					return thunderdome.ErrImportCreateForbidden
				}
				if keyTaken(entries, entry.Key) {
					return thunderdome.ErrImportMappingInvalid
				}
			case (!ok && !optional) || (id == "" && !optional) || (id != "" && !ids[id]):
				return thunderdome.ErrImportMappingInvalid
			}
		}
		for name := range chosen {
			if !names[name] {
				return thunderdome.ErrImportMappingInvalid
			}
		}
		return nil
	}
	typeMakeable := func(c thunderdome.ImportCount) (string, bool) { return "", creatableType(c) }
	anyMakeable := func(thunderdome.ImportCount) (string, bool) { return "", true }
	statusMakeable := func(c thunderdome.ImportCount) (string, bool) { return categoryOf(c), true }
	// a priority that is left out has none
	for _, err := range []error{
		check(summary.Types, mapping.Types, lookups.Types, false, typeMakeable),
		check(summary.Statuses, mapping.Statuses, lookups.Statuses, false, statusMakeable),
		check(summary.Priorities, mapping.Priorities, lookups.Priorities, true, anyMakeable),
	} {
		if err != nil {
			return err
		}
	}

	// two names that would make the same entry can't both be made
	for _, kind := range []struct {
		counts []thunderdome.ImportCount
		chosen map[string]string
	}{{summary.Types, mapping.Types}, {summary.Statuses, mapping.Statuses}, {summary.Priorities, mapping.Priorities}} {
		keys := map[string]bool{}
		for _, c := range kind.counts {
			if kind.chosen[c.Name] != thunderdome.ImportMappingCreate {
				continue
			}
			entry, _ := newEntry(c.Name, "")
			if keys[entry.Key] {
				return thunderdome.ErrImportMappingInvalid
			}
			keys[entry.Key] = true
		}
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

// ValidateFieldMapping checks where the other tool's fields go: only fields the issues have values for, each into a
// custom field of the project that holds text-like values, no two into the same one, or into a text field the import
// makes, which only those who can make entries may ask for
func ValidateFieldMapping(summary thunderdome.ImportSummary, mapping thunderdome.ImportMapping,
	fields []*thunderdome.CustomField, canCreate bool,
) error {
	used := map[string]bool{}
	made := map[string]bool{}
	for name, id := range mapping.Fields {
		if !slices.ContainsFunc(summary.Fields, func(c thunderdome.ImportCount) bool { return c.Name == name }) {
			return thunderdome.ErrImportMappingInvalid
		}
		switch id {
		case "":
		case thunderdome.ImportMappingCreate:
			input := thunderdome.CustomFieldInput{Name: name, Type: thunderdome.CustomFieldText}
			if input.Normalize() != nil ||
				slices.ContainsFunc(fields, func(f *thunderdome.CustomField) bool { return strings.EqualFold(f.Name, input.Name) }) ||
				made[strings.ToLower(input.Name)] {
				return thunderdome.ErrImportMappingInvalid
			}
			if !canCreate {
				return thunderdome.ErrImportCreateForbidden
			}
			made[strings.ToLower(input.Name)] = true
		default:
			i := slices.IndexFunc(fields, func(f *thunderdome.CustomField) bool { return f.ID == id })
			if i < 0 || fields[i].Type == thunderdome.CustomFieldPerson || used[id] {
				return thunderdome.ErrImportMappingInvalid
			}
			used[id] = true
		}
	}

	return nil
}

// suggestFields puts each of the other tool's fields in the project's custom field of the same name, if it has one
func suggestFields(summary thunderdome.ImportSummary, fields []*thunderdome.CustomField) map[string]string {
	suggested := map[string]string{}
	taken := map[string]bool{}
	for _, count := range summary.Fields {
		for _, field := range fields {
			if field.Type != thunderdome.CustomFieldPerson && !taken[field.ID] && strings.EqualFold(field.Name, count.Name) {
				suggested[count.Name] = field.ID
				taken[field.ID] = true
				break
			}
		}
	}

	return suggested
}

// createFields makes the custom fields a mapping asks for, as text fields of the project, and returns the mapping
// with their IDs in place of the request. Those made before a failure are in the mapping it returns with the error.
func (s *Service) createFields(ctx context.Context, projectID string, mapping thunderdome.ImportMapping,
	fields []*thunderdome.CustomField,
) (thunderdome.ImportMapping, error) {
	order := 0
	for _, f := range fields {
		order = max(order, f.SortOrder)
	}
	names := make([]string, 0)
	for name, id := range mapping.Fields {
		if id == thunderdome.ImportMappingCreate {
			names = append(names, name)
		}
	}
	slices.Sort(names)

	for _, name := range names {
		order += 10
		made, err := s.ImportProjects.CreateProjectCustomField(ctx, projectID, thunderdome.CustomFieldInput{
			Name: name, Type: thunderdome.CustomFieldText, SortOrder: order,
		})
		if err != nil {
			return mapping, err
		}
		mapping.Fields[name] = made.ID
	}

	return mapping, nil
}

// leftOut says whether only issues that aren't imported use the name
func leftOut(c thunderdome.ImportCount, mapping thunderdome.ImportMapping) bool {
	return c.ArchivedOnly && !mapping.IncludeArchived
}

// categoryOf is the category a status made for a name of Jira's has
func categoryOf(c thunderdome.ImportCount) string {
	switch c.Category {
	case thunderdome.ItemCategoryDone, thunderdome.ItemCategoryInProgress:
		return c.Category
	default:
		return thunderdome.ItemCategoryToDo
	}
}

// PreviewMapping says what importing the issues with a mapping would do
func PreviewMapping(items []thunderdome.ImportItem, summary thunderdome.ImportSummary, mapping thunderdome.ImportMapping,
	lookups *thunderdome.ItemLookups,
	maxFileBytes int64,
) thunderdome.ImportPreview {
	levels := map[string]int{thunderdome.ImportMappingCreate: thunderdome.ItemLevelStandard}
	for _, t := range lookups.Types {
		levels[t.ID] = t.HierarchyLevel
	}
	level := map[string]int{}
	for _, item := range items {
		level[item.Key] = levels[mapping.Types[item.Type]]
	}

	if !mapping.IncludeArchived {
		items = slices.DeleteFunc(slices.Clone(items), func(i thunderdome.ImportItem) bool { return i.Archived })
	}
	preview := thunderdome.ImportPreview{Create: len(items)}
	if mapping.IncludeAttachments {
		preview.Pictures = summary.Pictures
	}
	for _, item := range items {
		preview.Comments += item.CommentCount
		if mapping.IncludeAttachments {
			preview.AttachmentsLeftOut += item.AttachmentsOver
			for _, a := range item.Attachments {
				if thunderdome.ItemAttachmentNameAllowed(a.Name) && a.Size > 0 && a.Size <= maxFileBytes {
					preview.Attachments++
					preview.AttachmentBytes += a.Size
				} else {
					preview.AttachmentsLeftOut++
				}
			}
		}
	}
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
	count := func(chosen map[string]string) (n int) {
		for _, id := range chosen {
			if id == thunderdome.ImportMappingCreate {
				n++
			}
		}
		return n
	}
	preview.NewTypes, preview.NewStatuses, preview.NewPriorities = count(mapping.Types), count(mapping.Statuses),
		count(mapping.Priorities)
	preview.NewFields = count(mapping.Fields)
	for _, status := range summary.Statuses {
		if leftOut(status, mapping) && mapping.Statuses[status.Name] == thunderdome.ImportMappingCreate {
			preview.NewStatuses--
		}
	}

	return preview
}

// createEntries makes the types, statuses and priorities a mapping asks for, in the project's owner, and returns the
// mapping with their IDs in place of the request. Entries made before a failure are in the mapping it returns with the
// error, so that asking again doesn't make them twice. Statuses and priorities are put after those there are, as
// they can be moved in the settings.
func (s *Service) createEntries(ctx context.Context, projectID string, summary thunderdome.ImportSummary,
	mapping thunderdome.ImportMapping, lookups *thunderdome.ItemLookups,
) (thunderdome.ImportMapping, error) {
	next := func(entries []*thunderdome.ItemLookup) func() int {
		highest := 0
		for _, e := range entries {
			highest = max(highest, e.SortOrder)
		}
		return func() int {
			highest += 10
			return highest
		}
	}
	nextStatus, nextPriority := next(lookups.Statuses), next(lookups.Priorities)

	// the same order every time, so that what is made doesn't depend on the order names were read in
	counts := func(all []thunderdome.ImportCount) []thunderdome.ImportCount {
		sorted := slices.Clone(all)
		slices.SortFunc(sorted, func(a, b thunderdome.ImportCount) int { return strings.Compare(a.Name, b.Name) })
		return sorted
	}
	statusOrder := map[string]int{
		thunderdome.ItemCategoryToDo: 0, thunderdome.ItemCategoryInProgress: 1, thunderdome.ItemCategoryDone: 2,
	}
	statuses := counts(summary.Statuses)
	slices.SortStableFunc(statuses, func(a, b thunderdome.ImportCount) int {
		return statusOrder[categoryOf(a)] - statusOrder[categoryOf(b)]
	})

	makeEntry := func(kind thunderdome.ItemLookupKind, chosen map[string]string, c thunderdome.ImportCount, category string,
		order int,
	) error {
		if chosen[c.Name] != thunderdome.ImportMappingCreate {
			return nil
		}
		entry, _ := newEntry(c.Name, category)
		entry.SortOrder = order
		if err := s.ImportProjects.CreateImportLookup(ctx, projectID, kind, entry); err != nil {
			return err
		}
		chosen[c.Name] = entry.ID

		return nil
	}

	for _, c := range counts(summary.Types) {
		if err := makeEntry(thunderdome.ItemLookupType, mapping.Types, c, "", 0); err != nil {
			return mapping, err
		}
	}
	for _, c := range statuses {
		if mapping.Statuses[c.Name] != thunderdome.ImportMappingCreate || leftOut(c, mapping) {
			continue
		}
		if err := makeEntry(thunderdome.ItemLookupStatus, mapping.Statuses, c, categoryOf(c), nextStatus()); err != nil {
			return mapping, err
		}
	}
	// in the other tool's own order, so that they rank here as they did there
	priorities := counts(summary.Priorities)
	slices.SortStableFunc(priorities, comparePriorities)
	for _, c := range priorities {
		if mapping.Priorities[c.Name] != thunderdome.ImportMappingCreate {
			continue
		}
		if err := makeEntry(thunderdome.ItemLookupPriority, mapping.Priorities, c, "", nextPriority()); err != nil {
			return mapping, err
		}
	}

	return mapping, nil
}

// ImportMappingOptions returns what a ready import's mapping can be chosen from, with a suggestion
func (s *Service) ImportMappingOptions(ctx context.Context, projectID string, importID string, canCreate bool,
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
	fields, err := s.ImportProjects.GetProjectCustomFields(ctx, projectID)
	if err != nil {
		return options, err
	}

	suggested := SuggestMapping(*imp.Summary, lookups, matched)
	suggested.Fields = suggestFields(*imp.Summary, fields)

	return thunderdome.ImportMappingOptions{
		Suggested:  suggested,
		Saved:      withoutCreating(imp.Mapping, canCreate),
		CanCreate:  canCreate,
		Types:      offered(lookups.Types),
		Statuses:   offered(lookups.Statuses),
		Priorities: offered(lookups.Priorities),
		Users:      users,
		Fields:     fields,
	}, nil
}

// SaveImportMapping keeps the mapping chosen for a ready import and says what importing with it would do
func (s *Service) SaveImportMapping(ctx context.Context, projectID string, importID string, canCreate bool,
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
	for _, m := range []*map[string]string{&mapping.Types, &mapping.Statuses, &mapping.Priorities, &mapping.People, &mapping.Fields} {
		if *m == nil {
			*m = map[string]string{}
		}
	}
	if err := ValidateMapping(*imp.Summary, mapping, lookups, users, canCreate); err != nil {
		return thunderdome.ImportPreview{}, err
	}
	fields, err := s.ImportProjects.GetProjectCustomFields(ctx, projectID)
	if err != nil {
		return thunderdome.ImportPreview{}, err
	}
	if err := ValidateFieldMapping(*imp.Summary, mapping, fields, canCreate); err != nil {
		return thunderdome.ImportPreview{}, err
	}
	// files can only be copied to where files are kept outside the database
	if mapping.IncludeAttachments && !s.AttachmentsEnabled {
		return thunderdome.ImportPreview{}, thunderdome.ErrImportMappingInvalid
	}
	items, err := s.Imports.ScannedForSummary(ctx, importID)
	if err != nil {
		return thunderdome.ImportPreview{}, err
	}
	if err := s.Imports.SaveImportMapping(ctx, projectID, importID, mapping); err != nil {
		return thunderdome.ImportPreview{}, err
	}

	preview := PreviewMapping(items, *imp.Summary, mapping, lookups, s.AttachmentMaxBytes)
	preview.FieldValuesDropped = droppedFieldValues(items, mapping, fields)
	sprints, err := s.ImportProjects.ListSprints(ctx, projectID, "")
	if err != nil {
		return thunderdome.ImportPreview{}, err
	}
	releases, err := s.ImportProjects.ListReleases(ctx, projectID)
	if err != nil {
		return thunderdome.ImportPreview{}, err
	}
	preview.NewSprints = countNew(imp.Summary.Sprints, func(name string) bool {
		return slices.ContainsFunc(sprints, func(sp *thunderdome.Sprint) bool { return strings.EqualFold(sp.Name, name) })
	})
	preview.NewReleases = countNew(imp.Summary.Releases, func(name string) bool {
		return slices.ContainsFunc(releases, func(r *thunderdome.Release) bool { return strings.EqualFold(r.Name, name) })
	})

	return preview, nil
}

// droppedFieldValues counts the values that don't suit the custom field they go to, which are left out
func droppedFieldValues(items []thunderdome.ImportItem, mapping thunderdome.ImportMapping,
	fields []*thunderdome.CustomField,
) int {
	dropped := 0
	for _, item := range items {
		for _, value := range item.Fields {
			id := mapping.Fields[value.Name]
			if id == "" {
				continue
			}
			i := slices.IndexFunc(fields, func(f *thunderdome.CustomField) bool { return f.ID == id })
			// a field to be made is text, which takes any value
			if i >= 0 {
				if _, ok := fields[i].ImportValue(value.Value); !ok {
					dropped++
				}
			}
		}
	}

	return dropped
}

// countNew is how many of the groups have a name the project doesn't use
func countNew(groups []thunderdome.ImportGroupCount, exists func(name string) bool) int {
	n := 0
	for _, g := range groups {
		if !exists(g.Name) {
			n++
		}
	}

	return n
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

// withoutCreating is the mapping chosen before, without the entries it asked to be made for someone who can't ask
func withoutCreating(mapping *thunderdome.ImportMapping, canCreate bool) *thunderdome.ImportMapping {
	if mapping == nil || canCreate {
		return mapping
	}
	clean := func(chosen map[string]string) map[string]string {
		kept := make(map[string]string, len(chosen))
		for name, id := range chosen {
			if id != thunderdome.ImportMappingCreate {
				kept[name] = id
			}
		}
		return kept
	}

	return &thunderdome.ImportMapping{
		Types: clean(mapping.Types), Statuses: clean(mapping.Statuses), Priorities: clean(mapping.Priorities),
		People: mapping.People, Fields: clean(mapping.Fields),
		IncludeAttachments: mapping.IncludeAttachments, IncludeArchived: mapping.IncludeArchived,
	}
}

// createRequested makes the entries an import's mapping asks for, if it asks for any, and keeps their IDs in the
// mapping, also when making them fails part way
func (s *Service) createRequested(ctx context.Context, projectID string, imp thunderdome.ProjectImport, canCreate bool) error {
	asks := func(chosen map[string]string) bool {
		for _, id := range chosen {
			if id == thunderdome.ImportMappingCreate {
				return true
			}
		}
		return false
	}
	mapping := *imp.Mapping
	if !asks(mapping.Types) && !asks(mapping.Statuses) && !asks(mapping.Priorities) && !asks(mapping.Fields) {
		return nil
	}

	lookups, err := s.ImportProjects.GetProjectItemLookups(ctx, projectID)
	if err != nil {
		return err
	}
	users, err := s.ImportProjects.GetItemAssignableUsers(ctx, projectID)
	if err != nil {
		return err
	}
	// what was chosen is checked again, as what the project offers or who may ask may have changed since
	if err := ValidateMapping(*imp.Summary, mapping, lookups, users, canCreate); err != nil {
		return err
	}

	fields, err := s.ImportProjects.GetProjectCustomFields(ctx, projectID)
	if err != nil {
		return err
	}
	if err := ValidateFieldMapping(*imp.Summary, mapping, fields, canCreate); err != nil {
		return err
	}

	made, err := s.createEntries(ctx, projectID, *imp.Summary, mapping, lookups)
	if err == nil {
		made, err = s.createFields(ctx, projectID, made, fields)
	}
	if saveErr := s.Imports.SaveImportMapping(ctx, projectID, imp.ID, made); err == nil {
		err = saveErr
	}
	if errors.Is(err, thunderdome.ErrItemLookupExists) || errors.Is(err, thunderdome.ErrItemLookupInvalid) ||
		errors.Is(err, thunderdome.ErrItemPriorityLevelExists) {
		return thunderdome.ErrImportMappingInvalid
	}

	return err
}
