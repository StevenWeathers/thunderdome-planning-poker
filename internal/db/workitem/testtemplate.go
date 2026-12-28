package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// snapshotTests reads a project's test folders and the text of its unarchived cases for a template. Like the
// descriptions of work items they lose their images, and files stay behind.
func (s *Service) snapshotTests(ctx context.Context, projectID string,
) ([]thunderdome.TemplateTestFolder, []thunderdome.TemplateTestCase, error) {
	folders, err := listTestFolders(ctx, s.DB, projectID)
	if err != nil {
		return nil, nil, err
	}
	// a folder comes after the one it is in
	tree := testFolderTree{}
	for _, f := range folders {
		tree[f.ID] = f
	}
	slices.SortStableFunc(folders, func(a, b *thunderdome.TestFolder) int { return tree.depth(a.ID) - tree.depth(b.ID) })
	refs := make(map[string]int, len(folders))
	templateFolders := make([]thunderdome.TemplateTestFolder, 0, len(folders))
	for _, f := range folders {
		refs[f.ID] = len(templateFolders) + 1
		templateFolders = append(templateFolders,
			thunderdome.TemplateTestFolder{Ref: refs[f.ID], Parent: refs[f.ParentID], Name: f.Name})
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT COALESCE(folder_id::text, ''), title, preconditions, steps, priority, array_to_json(labels)
		FROM thunderdome.test_case WHERE project_id = $1 AND archived_at IS NULL
		ORDER BY lower(title), created_at, id`, projectID)
	if err != nil {
		return nil, nil, fmt.Errorf("get template test cases error: %w", err)
	}
	defer rows.Close()

	cases := make([]thunderdome.TemplateTestCase, 0)
	for rows.Next() {
		var c thunderdome.TemplateTestCase
		var folderID string
		var steps, labels []byte
		if err := rows.Scan(&folderID, &c.Title, &c.Preconditions, &steps, &c.Priority, &labels); err != nil {
			return nil, nil, fmt.Errorf("scan template test case error: %w", err)
		}
		if err := json.Unmarshal(steps, &c.Steps); err != nil {
			return nil, nil, fmt.Errorf("decode template test steps error: %w", err)
		}
		if err := json.Unmarshal(labels, &c.Labels); err != nil {
			return nil, nil, fmt.Errorf("decode template test labels error: %w", err)
		}
		c.Folder = refs[folderID]
		c.Preconditions = projectImages.ReplaceAllString(c.Preconditions, "")
		for i := range c.Steps {
			c.Steps[i].Action = projectImages.ReplaceAllString(c.Steps[i].Action, "")
			c.Steps[i].Expected = projectImages.ReplaceAllString(c.Steps[i].Expected, "")
		}
		cases = append(cases, c)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("get template test cases error: %w", err)
	}

	return templateFolders, cases, nil
}

// applyTemplateTests makes the test folders and cases of a template in a new project
func applyTemplateTests(ctx context.Context, tx *sql.Tx, projectID string, userID string,
	content *thunderdome.ProjectTemplateContent,
) error {
	folders := make(map[int]string, len(content.TestFolders))
	for _, f := range content.TestFolders {
		var id string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.test_folder (project_id, parent_id, name)
			VALUES ($1, NULLIF($2, '')::uuid, $3) RETURNING id`, projectID, folders[f.Parent], f.Name,
		).Scan(&id); err != nil {
			return fmt.Errorf("apply template test folder error: %w", err)
		}
		folders[f.Ref] = id
	}

	for _, c := range content.TestCases {
		steps := c.Steps
		if steps == nil {
			steps = []thunderdome.TestStep{}
		}
		encoded, err := json.Marshal(steps)
		if err != nil {
			return fmt.Errorf("encode template test steps error: %w", err)
		}
		labels, err := managedLabels(ctx, tx, projectID, c.Labels)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.test_case
				(project_id, folder_id, title, preconditions, steps, priority, labels, created_by)
			VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7::text[], NULLIF($8, '')::uuid)`,
			projectID, folders[c.Folder], c.Title, c.Preconditions, string(encoded), c.Priority, labels, userID,
		); err != nil {
			return fmt.Errorf("apply template test case error: %w", err)
		}
	}

	return nil
}
