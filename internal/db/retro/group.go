package retro

import (
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// removeEmptyGroups removes the retro's groups that have no cards, returning how many there were. Cards go with
// their group, so only a group with none is ever removed.
func removeEmptyGroups(tx *sql.Tx, retroID string) (int64, error) {
	result, err := tx.Exec(
		`DELETE FROM thunderdome.retro_group g
		WHERE g.retro_id = $1 AND NOT EXISTS (SELECT 1 FROM thunderdome.retro_item i WHERE i.group_id = g.id);`,
		retroID,
	)
	if err != nil {
		return 0, fmt.Errorf("remove empty retro groups error: %v", err)
	}

	return result.RowsAffected()
}

// RetroMergeGroups moves every card of the group into another of the retro's, which keeps its own name unless it
// has none, and removes the emptied group. It returns the retro's cards and groups as they are now.
func (d *Service) RetroMergeGroups(retroID string, fromGroupID string, intoGroupID string) ([]*thunderdome.RetroItem, []*thunderdome.RetroGroup, error) {
	if fromGroupID == intoGroupID {
		return nil, nil, thunderdome.ErrRetroGroupInvalid
	}

	tx, err := d.DB.Begin()
	if err != nil {
		return nil, nil, fmt.Errorf("merge retro groups begin error: %v", err)
	}
	defer tx.Rollback() // no-op once committed

	var found int
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM thunderdome.retro_group WHERE retro_id = $1 AND id IN ($2, $3);`,
		retroID, fromGroupID, intoGroupID,
	).Scan(&found); err != nil {
		return nil, nil, fmt.Errorf("merge retro groups lookup error: %v", err)
	}
	if found != 2 {
		return nil, nil, thunderdome.ErrRetroGroupInvalid
	}

	if _, err := tx.Exec(
		`UPDATE thunderdome.retro_group SET name = (SELECT name FROM thunderdome.retro_group WHERE id = $2 AND retro_id = $1)
		WHERE id = $3 AND retro_id = $1 AND COALESCE(name, '') = '';`,
		retroID, fromGroupID, intoGroupID,
	); err != nil {
		return nil, nil, fmt.Errorf("merge retro groups name error: %v", err)
	}
	if _, err := tx.Exec(
		`UPDATE thunderdome.retro_item SET group_id = $3, updated_date = NOW() WHERE retro_id = $1 AND group_id = $2;`,
		retroID, fromGroupID, intoGroupID,
	); err != nil {
		return nil, nil, fmt.Errorf("merge retro groups move error: %v", err)
	}
	if _, err := removeEmptyGroups(tx, retroID); err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf("merge retro groups commit error: %v", err)
	}

	return d.GetRetroItems(retroID), d.GetRetroGroups(retroID), nil
}

// RetroUngroup gives every card of the group but the first its own group. The first stays, without the name that
// belonged to all of them. It returns the retro's cards and groups as they are now.
func (d *Service) RetroUngroup(retroID string, groupID string) ([]*thunderdome.RetroItem, []*thunderdome.RetroGroup, error) {
	tx, err := d.DB.Begin()
	if err != nil {
		return nil, nil, fmt.Errorf("ungroup retro begin error: %v", err)
	}
	defer tx.Rollback() // no-op once committed

	rows, err := tx.Query(
		`SELECT i.id FROM thunderdome.retro_item i
		JOIN thunderdome.retro_group g ON g.id = i.group_id
		WHERE i.retro_id = $1 AND g.retro_id = $1 AND g.id = $2
		ORDER BY i.created_date ASC, i.id ASC FOR UPDATE OF i;`,
		retroID, groupID,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("ungroup retro lookup error: %v", err)
	}
	itemIDs := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, nil, fmt.Errorf("ungroup retro scan error: %v", err)
		}
		itemIDs = append(itemIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("ungroup retro rows error: %v", err)
	}
	if len(itemIDs) < 2 {
		return nil, nil, thunderdome.ErrRetroGroupInvalid
	}

	for _, itemID := range itemIDs[1:] {
		var newGroupID string
		if err := tx.QueryRow(
			`INSERT INTO thunderdome.retro_group (retro_id) VALUES ($1) RETURNING id;`, retroID,
		).Scan(&newGroupID); err != nil {
			return nil, nil, fmt.Errorf("ungroup retro insert group error: %v", err)
		}
		if _, err := tx.Exec(
			`UPDATE thunderdome.retro_item SET group_id = $3, updated_date = NOW() WHERE retro_id = $1 AND id = $2;`,
			retroID, itemID, newGroupID,
		); err != nil {
			return nil, nil, fmt.Errorf("ungroup retro move error: %v", err)
		}
	}
	if _, err := tx.Exec(
		`UPDATE thunderdome.retro_group SET name = NULL WHERE retro_id = $1 AND id = $2;`, retroID, groupID,
	); err != nil {
		return nil, nil, fmt.Errorf("ungroup retro name error: %v", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf("ungroup retro commit error: %v", err)
	}

	return d.GetRetroItems(retroID), d.GetRetroGroups(retroID), nil
}
