package workitem

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// itemKey is the key of an item of a type, numbered within its project. A type with a key prefix, such as a
// requirement, takes that in place of the project's key.
func itemKey(ctx context.Context, q querier, typeID string, projectKey string, number int) (string, error) {
	var prefix string
	if err := q.QueryRowContext(ctx,
		`SELECT COALESCE(key_prefix, '') FROM thunderdome.item_type WHERE id = $1`, typeID,
	).Scan(&prefix); err != nil {
		return "", fmt.Errorf("get item key prefix error: %w", err)
	}
	if prefix != "" {
		projectKey = prefix
	}

	return fmt.Sprintf("%s-%d", projectKey, number), nil
}

// checkRequirementLink makes sure the links only requirements take go between the right kinds of item: work satisfies
// or verifies a requirement, and a requirement derives from another
func checkRequirementLink(ctx context.Context, tx *sql.Tx, linkType string, sourceID string, targetID string) error {
	if linkType != linkSatisfies && linkType != linkVerifies && linkType != linkDerives {
		return nil
	}

	var sourceIsRequirement, targetIsRequirement bool
	if err := tx.QueryRowContext(ctx,
		`SELECT
			(SELECT t.is_requirement FROM thunderdome.project_item i JOIN thunderdome.item_type t ON t.id = i.type_id
				WHERE i.id = $1),
			(SELECT t.is_requirement FROM thunderdome.project_item i JOIN thunderdome.item_type t ON t.id = i.type_id
				WHERE i.id = $2)`,
		sourceID, targetID,
	).Scan(&sourceIsRequirement, &targetIsRequirement); err != nil {
		return fmt.Errorf("get requirement link types error: %w", err)
	}

	valid := targetIsRequirement && (sourceIsRequirement == (linkType == linkDerives))
	if !valid {
		return thunderdome.ErrItemRelationInvalid
	}

	return nil
}

const (
	// requirementDraftStatus is the status key a new requirement starts in
	requirementDraftStatus = "draft"
	// incidentStartStatus is the status key a new incident starts in
	incidentStartStatus = "investigating"
)

// startStatus is the key of the status a new item of the type starts in, empty for the first one offered
func startStatus(itemType *thunderdome.ItemLookup) string {
	switch {
	case itemType.IsRequirement:
		return requirementDraftStatus
	case itemType.IsIncident:
		return incidentStartStatus
	}

	return ""
}
