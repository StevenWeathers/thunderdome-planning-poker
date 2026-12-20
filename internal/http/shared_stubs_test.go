package http

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type importSvcStub struct {
	IntegrationSvc
	err       error
	started   []string
	cancelled string
	mapping   thunderdome.ImportMapping
	run       []string
	canCreate bool
	fileItems []thunderdome.ImportItem
	source    thunderdome.ProjectImport
}

func (s *importSvcStub) StartImport(_ context.Context, actor integration.Actor, projectID string, connectionID string,
	containerKey string,
) (thunderdome.ProjectImport, error) {
	s.started = append(s.started, actor.UserID, projectID, connectionID, containerKey)
	return thunderdome.ProjectImport{ID: childID, State: thunderdome.ImportStateScanning}, s.err
}

// the router hands these to the service when it is made
func (s *importSvcStub) SetStoriesNotifier(func(string)) {}

func (s *importSvcStub) WakeJobs() {}

func (s *importSvcStub) GetImport(context.Context, string, string) (thunderdome.ProjectImport, error) {
	return thunderdome.ProjectImport{ID: childID, State: thunderdome.ImportStateReady,
		Summary: &thunderdome.ImportSummary{Total: 3}}, s.err
}

func (s *importSvcStub) CancelImport(_ context.Context, _ string, importID string) error {
	s.cancelled = importID
	return s.err
}

func (s *importSvcStub) ImportMappingOptions(_ context.Context, _ string, _ string, canCreate bool,
) (thunderdome.ImportMappingOptions, error) {
	s.canCreate = canCreate
	return thunderdome.ImportMappingOptions{
		Suggested: thunderdome.ImportMapping{Types: map[string]string{"Task": "t1"}},
		Users:     []*thunderdome.ItemAssignee{{ID: ownerUserID, Name: "Ada"}},
	}, s.err
}

func (s *importSvcStub) SaveImportMapping(_ context.Context, _ string, _ string, canCreate bool,
	mapping thunderdome.ImportMapping,
) (thunderdome.ImportPreview, error) {
	s.mapping, s.canCreate = mapping, canCreate
	return thunderdome.ImportPreview{Create: 4}, s.err
}

func (s *importSvcStub) StartImportRun(_ context.Context, projectID string, importID string, canCreate bool) error {
	s.canCreate = canCreate
	s.run = append(s.run, projectID, importID)
	return s.err
}

func (s *importSvcStub) CurrentImport(context.Context, string) (thunderdome.ProjectImport, error) {
	return thunderdome.ProjectImport{ID: childID, State: thunderdome.ImportStateRunning}, s.err
}

func (s *importSvcStub) StartFileImport(_ context.Context, actor integration.Actor, projectID string,
	source thunderdome.ProjectImport, items []thunderdome.ImportItem,
) (thunderdome.ProjectImport, error) {
	s.started = append(s.started, actor.UserID, projectID, source.Provider)
	s.source = source
	s.fileItems = items

	return thunderdome.ProjectImport{ID: childID, State: thunderdome.ImportStateReady}, s.err
}
