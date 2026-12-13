package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestImportingFieldsOfAnotherTool(t *testing.T) {
	ctx := context.Background()
	risk := &thunderdome.CustomField{ID: "f-risk", Name: "Risk", Type: thunderdome.CustomFieldSelect, Options: []string{"Low", "High"}}
	owner := &thunderdome.CustomField{ID: "f-owner", Name: "Owner", Type: thunderdome.CustomFieldPerson}
	cost := &thunderdome.CustomField{ID: "f-cost", Name: "Cost", Type: thunderdome.CustomFieldNumber}

	setup := func(fields ...*thunderdome.CustomField) (*integration.Service, *importStore, *projectsStub) {
		server, _ := jiraProject(t, 200)
		service, imports := importService(server, true)
		summary := importedSummary()
		summary.Fields = []thunderdome.ImportCount{{Name: "risk", Count: 2}, {Name: "Customer", Count: 1}, {Name: "Cost", Count: 1}}
		imports.imp = thunderdome.ProjectImport{ID: "import", State: thunderdome.ImportStateReady, Summary: &summary}
		imports.items = []thunderdome.ImportItem{
			{Key: "A-1", Type: "Epic", Fields: []thunderdome.ImportField{{Name: "risk", Value: "High"}, {Name: "Cost", Value: "1,200"}}},
			{Key: "A-2", Type: "Task", Fields: []thunderdome.ImportField{{Name: "risk", Value: "Severe"}, {Name: "Cost", Value: "lots"}}},
		}
		projects := &projectsStub{lookups: projectLookups(), users: []*thunderdome.ItemAssignee{{ID: "user-ada"}}, fields: fields}
		service.ImportProjects = projects

		return service, imports, projects
	}
	save := func(service *integration.Service, canCreate bool, fields map[string]string) (thunderdome.ImportPreview, error) {
		options, err := service.ImportMappingOptions(ctx, "project", "import", canCreate)
		require.NoError(t, err)
		mapping := options.Suggested
		mapping.Fields = fields

		return service.SaveImportMapping(ctx, "project", "import", canCreate, mapping)
	}

	t.Run("offers the project's fields and suggests the one of the same name, but never a person", func(t *testing.T) {
		service, _, _ := setup(risk, owner, cost)

		options, err := service.ImportMappingOptions(ctx, "project", "import", false)

		require.NoError(t, err)
		assert.Len(t, options.Fields, 3)
		assert.Equal(t, map[string]string{"risk": "f-risk", "Cost": "f-cost"}, options.Suggested.Fields)
	})

	t.Run("previews the values that don't suit their field", func(t *testing.T) {
		service, imports, _ := setup(risk, cost)

		preview, err := save(service, false, map[string]string{"risk": "f-risk", "Cost": "f-cost"})

		require.NoError(t, err)
		assert.Equal(t, 2, preview.FieldValuesDropped, "Severe is no choice and lots is no number")
		assert.Equal(t, 0, preview.NewFields)
		assert.Equal(t, "f-risk", imports.saved.Fields["risk"])
	})

	t.Run("refuses a field the issues don't have, a person, a missing field, or two into one", func(t *testing.T) {
		for name, fields := range map[string]map[string]string{
			"unknown source":  {"Nope": "f-risk"},
			"a person":        {"risk": "f-owner"},
			"a missing field": {"risk": "f-gone"},
			"two into one":    {"risk": "f-risk", "Cost": "f-risk"},
		} {
			t.Run(name, func(t *testing.T) {
				service, imports, _ := setup(risk, owner, cost)

				_, err := save(service, false, fields)

				assert.ErrorIs(t, err, thunderdome.ErrImportMappingInvalid)
				assert.Nil(t, imports.saved)
			})
		}
	})

	t.Run("makes a text field only for those who can, and not one a field already has", func(t *testing.T) {
		service, _, _ := setup(risk, cost)
		_, err := save(service, false, map[string]string{"Customer": thunderdome.ImportMappingCreate})
		assert.ErrorIs(t, err, thunderdome.ErrImportCreateForbidden)

		preview, err := save(service, true, map[string]string{"Customer": thunderdome.ImportMappingCreate})
		require.NoError(t, err)
		assert.Equal(t, 1, preview.NewFields)

		_, err = save(service, true, map[string]string{"Cost": thunderdome.ImportMappingCreate})
		assert.ErrorIs(t, err, thunderdome.ErrImportMappingInvalid, "the project has a field named Cost")
	})

	t.Run("makes the fields when the import starts, and keeps their IDs in the mapping", func(t *testing.T) {
		service, imports, projects := setup(risk)
		mapping := integration.SuggestMapping(importedSummary(), projectLookups(), nil)
		mapping.Fields = map[string]string{"Customer": thunderdome.ImportMappingCreate, "risk": "f-risk"}
		imports.imp.Mapping = &mapping

		require.NoError(t, service.StartImportRun(ctx, "project", "import", true))

		assert.Equal(t, []string{"Customer"}, projects.madeFields)
		assert.Equal(t, "field-Customer", imports.saved.Fields["Customer"])
		assert.Equal(t, "f-risk", imports.saved.Fields["risk"])
	})

	t.Run("lists the fields the issues have values for in the summary", func(t *testing.T) {
		summary := integration.Summarize([]thunderdome.ImportItem{
			{Key: "A", Fields: []thunderdome.ImportField{{Name: "Customer", Value: "x"}, {Name: "Cost", Value: "1"}}},
			{Key: "B", Fields: []thunderdome.ImportField{{Name: "Customer", Value: "y"}}},
		}, false)

		assert.Equal(t, []thunderdome.ImportCount{{Name: "Customer", Count: 2}, {Name: "Cost", Count: 1}}, summary.Fields)
	})
}
