package workitem

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListTestFolders gets the project's test folders by name
func (s *Service) ListTestFolders(ctx context.Context, projectID string) ([]*thunderdome.TestFolder, error) {
	return listTestFolders(ctx, s.DB, projectID)
}

func listTestFolders(ctx context.Context, q querier, projectID string) ([]*thunderdome.TestFolder, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT f.id, COALESCE(f.parent_id::text, ''), f.name,
			(SELECT COUNT(*) FROM thunderdome.test_case c WHERE c.folder_id = f.id AND c.archived_at IS NULL)
		FROM thunderdome.test_folder f WHERE f.project_id = $1 ORDER BY lower(f.name), f.created_at, f.id`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("list test folders error: %w", err)
	}
	defer rows.Close()

	folders := make([]*thunderdome.TestFolder, 0)
	for rows.Next() {
		f := &thunderdome.TestFolder{}
		if err := rows.Scan(&f.ID, &f.ParentID, &f.Name, &f.CaseCount); err != nil {
			return nil, fmt.Errorf("scan test folder error: %w", err)
		}
		folders = append(folders, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list test folders error: %w", err)
	}

	return folders, nil
}

// ensureTestFolder checks that the folder is one of the project's. None at all is the top level.
func ensureTestFolder(ctx context.Context, q querier, projectID string, folderID string) error {
	if folderID == "" {
		return nil
	}
	var found bool
	if err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.test_folder WHERE project_id = $1 AND id = $2)`,
		projectID, folderID,
	).Scan(&found); err != nil {
		return fmt.Errorf("find test folder error: %w", err)
	}
	if !found {
		return thunderdome.ErrTestFolderNotFound
	}

	return nil
}

// testFolderTree is a project's folders by ID, for working out how deep they go
type testFolderTree map[string]*thunderdome.TestFolder

// depth is how many folders lead to one and include it, none for the top level
func (t testFolderTree) depth(folderID string) int {
	depth := 0
	for folder := t[folderID]; folder != nil && depth <= len(t); folder = t[folder.ParentID] {
		depth++
	}

	return depth
}

// height is how many levels a folder and what is in it take up
func (t testFolderTree) height(folderID string) int {
	height := 0
	for id, folder := range t {
		if folder.ParentID == folderID && id != folderID {
			height = max(height, t.height(id))
		}
	}

	return height + 1
}

// within reports whether a folder is the other one or somewhere inside it
func (t testFolderTree) within(folderID string, otherID string) bool {
	for steps := 0; folderID != "" && steps <= len(t); steps++ {
		if folderID == otherID {
			return true
		}
		folder := t[folderID]
		if folder == nil {
			return false
		}
		folderID = folder.ParentID
	}

	return false
}

func readTestFolderTree(ctx context.Context, q querier, projectID string) (testFolderTree, error) {
	folders, err := listTestFolders(ctx, q, projectID)
	if err != nil {
		return nil, err
	}
	tree := testFolderTree{}
	for _, folder := range folders {
		tree[folder.ID] = folder
	}

	return tree, nil
}

// CreateTestFolder adds a folder to a project's tests
func (s *Service) CreateTestFolder(ctx context.Context, projectID string, input thunderdome.TestFolderInput,
) (*thunderdome.TestFolder, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}

	folder := &thunderdome.TestFolder{ParentID: input.ParentID, Name: input.Name}
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		tree, err := readTestFolderTree(ctx, tx, projectID)
		if err != nil {
			return err
		}
		if len(tree) >= thunderdome.TestFoldersMaxPerProject {
			return thunderdome.ErrTestFolderLimitReached
		}
		if input.ParentID != "" && tree[input.ParentID] == nil {
			return thunderdome.ErrTestFolderNotFound
		}
		if tree.depth(input.ParentID)+1 > thunderdome.TestFolderMaxDepth {
			return thunderdome.ErrTestFolderTooDeep
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.test_folder (project_id, parent_id, name) VALUES ($1, NULLIF($2, '')::uuid, $3)
			RETURNING id`,
			projectID, input.ParentID, input.Name,
		).Scan(&folder.ID); err != nil {
			return fmt.Errorf("create test folder error: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return folder, nil
}

// UpdateTestFolder renames a folder or moves it and what is in it
func (s *Service) UpdateTestFolder(ctx context.Context, projectID string, folderID string,
	input thunderdome.TestFolderInput,
) (*thunderdome.TestFolder, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}

	var updated *thunderdome.TestFolder
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		tree, err := readTestFolderTree(ctx, tx, projectID)
		if err != nil {
			return err
		}
		folder := tree[folderID]
		if folder == nil || (input.ParentID != "" && tree[input.ParentID] == nil) {
			return thunderdome.ErrTestFolderNotFound
		}
		if input.ParentID != folder.ParentID {
			if tree.within(input.ParentID, folderID) {
				return thunderdome.ErrTestFolderInvalid
			}
			if tree.depth(input.ParentID)+tree.height(folderID) > thunderdome.TestFolderMaxDepth {
				return thunderdome.ErrTestFolderTooDeep
			}
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.test_folder SET parent_id = NULLIF($3, '')::uuid, name = $4
			WHERE project_id = $1 AND id = $2`,
			projectID, folderID, input.ParentID, input.Name,
		); err != nil {
			return fmt.Errorf("update test folder error: %w", err)
		}
		folder.ParentID, folder.Name = input.ParentID, input.Name
		updated = folder

		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// DeleteTestFolder removes a folder, moving its cases and folders up to where it was
func (s *Service) DeleteTestFolder(ctx context.Context, projectID string, folderID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureTestFolder(ctx, tx, projectID, folderID); err != nil {
			return err
		}
		for _, statement := range []string{
			`UPDATE thunderdome.test_case c SET folder_id = f.parent_id FROM thunderdome.test_folder f
			WHERE f.project_id = $1 AND f.id = $2 AND c.folder_id = f.id`,
			`UPDATE thunderdome.test_folder c SET parent_id = f.parent_id FROM thunderdome.test_folder f
			WHERE f.project_id = $1 AND f.id = $2 AND c.parent_id = f.id`,
			`DELETE FROM thunderdome.test_folder WHERE project_id = $1 AND id = $2`,
		} {
			if _, err := tx.ExecContext(ctx, statement, projectID, folderID); err != nil {
				return fmt.Errorf("delete test folder error: %w", err)
			}
		}

		return nil
	})
}
