// Package itemtransfer holds the rules of moving work items to another project and of cloning them: what the items
// become is decided here, and internal/db/workitem reads and writes it.
package itemtransfer

import (
	"fmt"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Item is an item going to another project, with what it uses there
type Item struct {
	ID, Rank, Key                string
	ParentID                     string
	Depth                        int
	TypeID, StatusID, PriorityID string
}

// Choice is what a type, status or priority the moving items use becomes in the target project
type Choice struct {
	Kind     thunderdome.ItemLookupKind
	SourceID string
	// TargetID is the entry of the target to use, empty for no priority or an entry still to be made
	TargetID string
	// Create is the entry to make in the target instead, a copy of the source's
	Create *thunderdome.ItemLookup
}

// Preview shows what a move takes along, and what the target offers in place of the types, statuses and priorities the
// items use
func Preview(items []*Item, source *thunderdome.ItemLookups, target *thunderdome.ItemLookups,
) *thunderdome.ItemMovePreview {
	return &thunderdome.ItemMovePreview{
		Count:      len(items),
		Types:      used(source.Types, items, thunderdome.ItemLookupType, target.Types),
		Statuses:   used(source.Statuses, items, thunderdome.ItemLookupStatus, target.Statuses),
		Priorities: used(source.Priorities, items, thunderdome.ItemLookupPriority, target.Priorities),
		Target:     *target,
	}
}

// Plan decides what every type, status and priority in use becomes. Without a choice in the mapping that is the entry
// of the target under the same key, and a priority may become none. Entries are made in the target only when
// allowCreate.
func Plan(items []*Item, source *thunderdome.ItemLookups, target *thunderdome.ItemLookups,
	mapping thunderdome.ItemMoveMapping, allowCreate bool,
) ([]Choice, error) {
	choices := make([]Choice, 0)
	for _, set := range []struct {
		kind     thunderdome.ItemLookupKind
		from, to []*thunderdome.ItemLookup
		chosen   map[string]thunderdome.ItemMoveChoice
	}{
		{thunderdome.ItemLookupType, source.Types, target.Types, mapping.Types},
		{thunderdome.ItemLookupStatus, source.Statuses, target.Statuses, mapping.Statuses},
		{thunderdome.ItemLookupPriority, source.Priorities, target.Priorities, mapping.Priorities},
	} {
		for _, entry := range used(set.from, items, set.kind, set.to) {
			choice, err := choose(set.kind, &entry.ItemLookup, set.chosen, set.to, allowCreate)
			if err != nil {
				return nil, err
			}
			choices = append(choices, choice)
		}
	}

	return choices, nil
}

// choose decides which entry of the target an entry of the source becomes
func choose(kind thunderdome.ItemLookupKind, source *thunderdome.ItemLookup,
	chosen map[string]thunderdome.ItemMoveChoice, target []*thunderdome.ItemLookup, allowCreate bool,
) (Choice, error) {
	result := Choice{Kind: kind, SourceID: source.ID}
	choice, ok := chosen[source.ID]
	if !ok {
		result.TargetID = suggestedMatch(source, target)
		if result.TargetID == "" && kind != thunderdome.ItemLookupPriority {
			return result, thunderdome.ErrItemMoveMappingRequired
		}

		return result, nil
	}

	if choice.Create {
		// a type is only made at the standard level
		if !allowCreate || (kind == thunderdome.ItemLookupType && source.HierarchyLevel != thunderdome.ItemLevelStandard) {
			return result, thunderdome.ErrItemMoveInvalid
		}
		result.Create = &thunderdome.ItemLookup{
			Name: source.Name, Description: source.Description, Color: source.Color, SortOrder: source.SortOrder,
			Category: source.Category, NotDelivered: source.NotDelivered,
		}

		return result, thunderdome.NormalizeItemLookup(result.Create)
	}

	if choice.ID == "" {
		if kind == thunderdome.ItemLookupPriority {
			return result, nil
		}

		return result, thunderdome.ErrItemMoveInvalid
	}
	entry := find(target, choice.ID)
	if entry == nil || !usable(source, entry) {
		return result, thunderdome.ErrItemMoveInvalid
	}
	result.TargetID = entry.ID

	return result, nil
}

// CheckLevels confirms sub-items would still sit one level under their parent, the items being given parents first and
// types holding what each source type becomes
func CheckLevels(items []*Item, target []*thunderdome.ItemLookup, types map[string]string) error {
	levels := make(map[string]int, len(items))
	for _, m := range items {
		entry := find(target, types[m.TypeID])
		if entry == nil {
			return thunderdome.ErrItemMoveInvalid
		}
		levels[m.ID] = entry.HierarchyLevel
	}
	for _, m := range items[1:] {
		if levels[m.ID] != levels[m.ParentID]+1 {
			return thunderdome.ErrItemMoveInvalid
		}
	}

	return nil
}

// Ranks ranks the moving items after last, the target's last rank, keeping the order they had among themselves
func Ranks(items []*Item, last string) (map[string]string, error) {
	byRank := slices.Clone(items)
	slices.SortFunc(byRank, func(a *Item, b *Item) int { return strings.Compare(a.Rank, b.Rank) })

	ranks := make(map[string]string, len(items))
	var err error
	for _, m := range byRank {
		if last, err = fracdex.KeyBetween(last, ""); err != nil {
			return nil, fmt.Errorf("rank moved item error: %w", err)
		}
		ranks[m.ID] = last
	}

	return ranks, nil
}

// used lists the entries of a kind the items use, with how many do
func used(entries []*thunderdome.ItemLookup, items []*Item, kind thunderdome.ItemLookupKind,
	target []*thunderdome.ItemLookup,
) []*thunderdome.ItemMoveLookup {
	counts := make(map[string]int)
	order := make([]string, 0)
	for _, m := range items {
		id := m.TypeID
		switch kind {
		case thunderdome.ItemLookupStatus:
			id = m.StatusID
		case thunderdome.ItemLookupPriority:
			id = m.PriorityID
		}
		if id == "" {
			continue
		}
		if counts[id] == 0 {
			order = append(order, id)
		}
		counts[id]++
	}

	result := make([]*thunderdome.ItemMoveLookup, 0, len(order))
	for _, id := range order {
		entry := find(entries, id)
		if entry == nil {
			continue
		}
		result = append(result, &thunderdome.ItemMoveLookup{
			ItemLookup: *entry, Count: counts[id], SuggestedID: suggestedMatch(entry, target),
		})
	}

	return result
}

// suggestedMatch finds the entry of the target offered under the same key, as the item would be kept
func suggestedMatch(entry *thunderdome.ItemLookup, target []*thunderdome.ItemLookup) string {
	index := slices.IndexFunc(target, func(e *thunderdome.ItemLookup) bool {
		return usable(entry, e) && e.Key == entry.Key && e.HierarchyLevel == entry.HierarchyLevel
	})
	if index < 0 {
		return ""
	}

	return target[index].ID
}

// usable reports whether an item using the source can become the target. A pitch stays one in a project that makes no
// new ones.
func usable(source *thunderdome.ItemLookup, target *thunderdome.ItemLookup) bool {
	return !target.Hidden || (source.IsPitch && target.IsPitch)
}

func find(entries []*thunderdome.ItemLookup, id string) *thunderdome.ItemLookup {
	index := slices.IndexFunc(entries, func(e *thunderdome.ItemLookup) bool { return e.ID == id })
	if index < 0 {
		return nil
	}

	return entries[index]
}
