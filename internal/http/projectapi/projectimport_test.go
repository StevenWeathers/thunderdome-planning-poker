package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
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

func importRequest(method string, body string) *http.Request {
	req := httptest.NewRequest(method, "/", strings.NewReader(body))
	req.SetPathValue("projectId", scopeItemID)
	req.SetPathValue("importId", childID)
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID)

	return req.WithContext(ctx)
}

func TestProjectImportStart(t *testing.T) {
	validate = validator.New()
	good := `{"connectionId":"` + childID + `","containerKey":" ABC "}`

	tests := []struct {
		name          string
		body          string
		subscribed    bool
		subscriptions bool
		admin         bool
		err           error
		want          int
		wantStarted   bool
	}{
		{name: "a subscribed project", body: good, subscribed: true, subscriptions: true, want: http.StatusCreated, wantStarted: true},
		{name: "subscriptions off", body: good, want: http.StatusCreated, wantStarted: true},
		{name: "a project that isn't subscribed", body: good, subscriptions: true, want: http.StatusForbidden},
		{name: "a global admin needs no subscription", body: good, subscriptions: true, admin: true,
			want: http.StatusCreated, wantStarted: true},
		{name: "no connection", body: `{"containerKey":"ABC"}`, subscribed: true, want: http.StatusBadRequest},
		{name: "no project to read", body: `{"connectionId":"` + childID + `"}`, subscribed: true, want: http.StatusBadRequest},
		{name: "not JSON", body: `nope`, subscribed: true, want: http.StatusBadRequest},
		{name: "one already going", body: good, subscribed: true, err: thunderdome.ErrImportActive,
			want: http.StatusConflict, wantStarted: true},
		{name: "someone else's connection", body: good, subscribed: true, err: thunderdome.ErrConnectionNotFound,
			want: http.StatusNotFound, wantStarted: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &importSvcStub{err: tt.err}
			s := &Service{
				IntegrationSvc: stub, Logger: otelzap.New(zap.NewNop()), Config: &Config{SubscriptionsEnabled: tt.subscriptions},
				Guard: &access.Guard{Subscriptions: imageSubscriptionStub{subscribed: tt.subscribed}, Options: access.Options{SubscriptionsEnabled: tt.subscriptions}},
			}
			req := importRequest(http.MethodPost, tt.body)
			if tt.admin {
				req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserType, thunderdome.AdminUserType))
			}
			res := httptest.NewRecorder()

			s.handleProjectImportStart()(res, req)

			assert.Equal(t, tt.want, res.Code)
			if tt.wantStarted {
				// the key is trimmed, and it is the signed in person's own connection that is used
				assert.Equal(t, []string{ownerUserID, scopeItemID, childID, "ABC"}, stub.started)
			} else {
				assert.Empty(t, stub.started)
			}
		})
	}
}

func TestProjectImportGetAndCancel(t *testing.T) {
	validate = validator.New()
	stub := &importSvcStub{}
	s := &Service{Guard: &access.Guard{}, IntegrationSvc: stub, Logger: otelzap.New(zap.NewNop()), ProjectDataSvc: importProjectStub{manage: true}, Config: &Config{}}

	res := httptest.NewRecorder()
	s.handleProjectImportGet()(res, importRequest(http.MethodGet, ""))
	require.Equal(t, http.StatusOK, res.Code)
	assert.Contains(t, res.Body.String(), `"total":3`)
	// what the tool sent is never part of the answer
	assert.NotContains(t, res.Body.String(), "descriptionHtml")

	res = httptest.NewRecorder()
	s.handleProjectImportCancel()(res, importRequest(http.MethodDelete, ""))
	assert.Equal(t, http.StatusOK, res.Code)
	assert.Equal(t, childID, stub.cancelled)

	stub.err = thunderdome.ErrImportState
	res = httptest.NewRecorder()
	s.handleProjectImportCancel()(res, importRequest(http.MethodDelete, ""))
	assert.Equal(t, http.StatusConflict, res.Code)

	stub.err = thunderdome.ErrImportNotFound
	res = httptest.NewRecorder()
	s.handleProjectImportGet()(res, importRequest(http.MethodGet, ""))
	assert.Equal(t, http.StatusNotFound, res.Code)

	req := importRequest(http.MethodGet, "")
	req.SetPathValue("importId", "not-an-id")
	res = httptest.NewRecorder()
	s.handleProjectImportGet()(res, req)
	assert.Equal(t, http.StatusBadRequest, res.Code)
}

func TestProjectImportMapping(t *testing.T) {
	validate = validator.New()
	stub := &importSvcStub{}
	s := &Service{Guard: &access.Guard{}, IntegrationSvc: stub, Logger: otelzap.New(zap.NewNop()), ProjectDataSvc: importProjectStub{manage: true}, Config: &Config{}}

	res := httptest.NewRecorder()
	s.handleProjectImportMappingGet()(res, importRequest(http.MethodGet, ""))
	require.Equal(t, http.StatusOK, res.Code)
	assert.Contains(t, res.Body.String(), `"suggested"`)
	// people are offered by name, never by email
	assert.NotContains(t, res.Body.String(), "email")

	body := `{"types":{"Task":"t1"},"statuses":{"Open":"s1"},"priorities":{"High":""},"people":{"a":"` + ownerUserID + `"}}`
	res = httptest.NewRecorder()
	s.handleProjectImportMappingSave()(res, importRequest(http.MethodPut, body))
	require.Equal(t, http.StatusOK, res.Code)
	assert.Contains(t, res.Body.String(), `"create":4`)
	assert.Equal(t, map[string]string{"Task": "t1"}, stub.mapping.Types)
	assert.Equal(t, map[string]string{"a": ownerUserID}, stub.mapping.People)

	for name, tt := range map[string]struct {
		body string
		err  error
		want int
	}{
		"not JSON":              {body: "nope", want: http.StatusBadRequest},
		"a mapping that is bad": {body: body, err: thunderdome.ErrImportMappingInvalid, want: http.StatusBadRequest},
		"not ready":             {body: body, err: thunderdome.ErrImportState, want: http.StatusConflict},
		"no such import":        {body: body, err: thunderdome.ErrImportNotFound, want: http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			stub.err = tt.err
			res := httptest.NewRecorder()

			s.handleProjectImportMappingSave()(res, importRequest(http.MethodPut, tt.body))

			assert.Equal(t, tt.want, res.Code)
		})
	}
}

func TestProjectImportRun(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name          string
		subscribed    bool
		subscriptions bool
		err           error
		want          int
		wantRun       bool
	}{
		{name: "a subscribed project", subscribed: true, subscriptions: true, want: http.StatusOK, wantRun: true},
		{name: "subscriptions off", want: http.StatusOK, wantRun: true},
		{name: "a project that isn't subscribed", subscriptions: true, want: http.StatusForbidden},
		{name: "not ready, or already going", subscribed: true, err: thunderdome.ErrImportState,
			want: http.StatusConflict, wantRun: true},
		{name: "no such import", subscribed: true, err: thunderdome.ErrImportNotFound,
			want: http.StatusNotFound, wantRun: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &importSvcStub{err: tt.err}
			s := &Service{
				IntegrationSvc: stub, Logger: otelzap.New(zap.NewNop()), Config: &Config{SubscriptionsEnabled: tt.subscriptions},
				Guard:          &access.Guard{Subscriptions: imageSubscriptionStub{subscribed: tt.subscribed}, Options: access.Options{SubscriptionsEnabled: tt.subscriptions}},
				ProjectDataSvc: importProjectStub{manage: true},
			}
			res := httptest.NewRecorder()

			s.handleProjectImportRun()(res, importRequest(http.MethodPost, ""))

			assert.Equal(t, tt.want, res.Code)
			if tt.wantRun {
				assert.Equal(t, []string{scopeItemID, childID}, stub.run)
			} else {
				assert.Empty(t, stub.run)
			}
		})
	}
}

func TestProjectImportCurrent(t *testing.T) {
	validate = validator.New()
	stub := &importSvcStub{}
	s := &Service{Guard: &access.Guard{}, IntegrationSvc: stub, Logger: otelzap.New(zap.NewNop()), ProjectDataSvc: importProjectStub{manage: true}, Config: &Config{}}

	res := httptest.NewRecorder()
	s.handleProjectImportCurrent()(res, importRequest(http.MethodGet, ""))
	require.Equal(t, http.StatusOK, res.Code)
	assert.Contains(t, res.Body.String(), `"state":"running"`)

	// a project that has had none is not an error, there is just nothing to come back to
	stub.err = thunderdome.ErrImportNotFound
	res = httptest.NewRecorder()
	s.handleProjectImportCurrent()(res, importRequest(http.MethodGet, ""))
	require.Equal(t, http.StatusOK, res.Code)
	assert.Contains(t, res.Body.String(), `"data":{}`)
}

// importProjectStub is what the person administers
type importProjectStub struct {
	ProjectDataSvc
	manage bool
}

func (p importProjectStub) GetProjectContext(context.Context, string, string) (*thunderdome.ProjectContext, error) {
	return &thunderdome.ProjectContext{CanManage: p.manage}, nil
}

func TestProjectImportEntriesMayBeMadeBy(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name          string
		manage        bool
		subscribed    bool
		subscriptions bool
		admin         bool
		want          bool
	}{
		{name: "those who administer a subscribed owner", manage: true, subscribed: true, subscriptions: true, want: true},
		{name: "those who administer an owner when subscriptions are off", manage: true, want: true},
		{name: "a global admin", admin: true, subscriptions: true, want: true},
		{name: "those who administer an owner that isn't subscribed", manage: true, subscriptions: true},
		{name: "a project admin who doesn't administer the owner", subscribed: true, subscriptions: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &importSvcStub{}
			s := &Service{
				IntegrationSvc: stub, Logger: otelzap.New(zap.NewNop()), Config: &Config{SubscriptionsEnabled: tt.subscriptions},
				Guard:          &access.Guard{Subscriptions: imageSubscriptionStub{subscribed: tt.subscribed}, Options: access.Options{SubscriptionsEnabled: tt.subscriptions}},
				ProjectDataSvc: importProjectStub{manage: tt.manage},
			}
			for name, handler := range map[string]func() http.HandlerFunc{
				"options": s.handleProjectImportMappingGet, "save": s.handleProjectImportMappingSave,
				"run": s.handleProjectImportRun,
			} {
				stub.canCreate = !tt.want
				req := importRequest(http.MethodPut, `{}`)
				if tt.admin {
					req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserType, thunderdome.AdminUserType))
				}
				res := httptest.NewRecorder()

				handler()(res, req)

				// a project that isn't subscribed has the import refused before it asks
				if name == "run" && tt.subscriptions && !tt.subscribed && !tt.admin {
					assert.Equal(t, http.StatusForbidden, res.Code, name)
					continue
				}
				assert.Equal(t, tt.want, stub.canCreate, name)
			}
		})
	}
}

func (s *importSvcStub) StartFileImport(_ context.Context, actor integration.Actor, projectID string,
	source thunderdome.ProjectImport, items []thunderdome.ImportItem,
) (thunderdome.ProjectImport, error) {
	s.started = append(s.started, actor.UserID, projectID, source.Provider)
	s.source = source
	s.fileItems = items

	return thunderdome.ProjectImport{ID: childID, State: thunderdome.ImportStateReady}, s.err
}

func TestProjectImportFileStart(t *testing.T) {
	validate = validator.New()
	csv := "title,type\nSign in,Story\nSign out,Story\n"
	xml := `<rss><channel><item><key id="1">A-1</key><summary>S</summary></item></channel></rss>`

	tests := []struct {
		name          string
		format        string
		body          string
		csvAllowed    bool
		xmlAllowed    bool
		subscribed    bool
		subscriptions bool
		err           error
		want          int
		wantItems     int
		wantProvider  string
	}{
		{name: "a csv file", format: "csv", body: csv, csvAllowed: true, subscribed: true, subscriptions: true,
			want: http.StatusCreated, wantItems: 2, wantProvider: thunderdome.ImportProviderCSV},
		{name: "a Jira XML export", format: "jira_xml", body: xml, xmlAllowed: true, subscribed: true, subscriptions: true,
			want: http.StatusCreated, wantItems: 1, wantProvider: thunderdome.ImportProviderJiraXML},
		{name: "a Trello board export", format: "trello_json", body: `{"name":"Board","lists":[],"cards":[{"id":"c1","name":"S"}]}`,
			want: http.StatusCreated, wantItems: 1, wantProvider: thunderdome.ImportProviderTrello},
		{name: "JSON that is not a Trello export", format: "trello_json", body: `{"name":"Board"}`, want: http.StatusBadRequest},
		{name: "Jira XML import turned off", format: "jira_xml", body: xml, csvAllowed: true, subscribed: true,
			want: http.StatusForbidden},
		{name: "XML that is not an export", format: "jira_xml", body: "<html/>", xmlAllowed: true, want: http.StatusBadRequest},
		{name: "subscriptions off", format: "csv", body: csv, csvAllowed: true, want: http.StatusCreated, wantItems: 2, wantProvider: thunderdome.ImportProviderCSV},
		{name: "a project that isn't subscribed", format: "csv", body: csv, csvAllowed: true, subscriptions: true,
			want: http.StatusForbidden},
		{name: "csv import turned off", format: "csv", body: csv, subscribed: true, want: http.StatusForbidden},
		{name: "a kind of file that isn't known", format: "pdf", body: csv, csvAllowed: true, want: http.StatusBadRequest},
		{name: "no kind of file", body: csv, csvAllowed: true, want: http.StatusBadRequest},
		{name: "an empty file", format: "csv", body: "", csvAllowed: true, want: http.StatusBadRequest},
		{name: "no column of titles", format: "csv", body: "type\nStory\n", csvAllowed: true, want: http.StatusBadRequest},
		{name: "a file over the limit", format: "csv", body: "title\n" + strings.Repeat("x", thunderdome.ImportFileMaxBytes),
			csvAllowed: true, want: http.StatusRequestEntityTooLarge},
		{name: "one already going", format: "csv", body: csv, csvAllowed: true, err: thunderdome.ErrImportActive,
			want: http.StatusConflict, wantItems: 2, wantProvider: thunderdome.ImportProviderCSV},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &importSvcStub{err: tt.err}
			s := &Service{
				IntegrationSvc: stub, Logger: otelzap.New(zap.NewNop()),
				Config: &Config{SubscriptionsEnabled: tt.subscriptions, AllowCsvImport: tt.csvAllowed, AllowJiraImport: tt.xmlAllowed},
				Guard:  &access.Guard{Subscriptions: imageSubscriptionStub{subscribed: tt.subscribed}, Options: access.Options{SubscriptionsEnabled: tt.subscriptions}},
			}
			req := importRequest(http.MethodPost, tt.body)
			req.URL.RawQuery = "format=" + tt.format
			res := httptest.NewRecorder()

			s.handleProjectImportFileStart()(res, req)

			assert.Equal(t, tt.want, res.Code, res.Body.String())
			assert.Len(t, stub.fileItems, tt.wantItems)
			if tt.wantItems > 0 {
				assert.Equal(t, []string{ownerUserID, scopeItemID, tt.wantProvider}, stub.started)
				if tt.wantProvider == thunderdome.ImportProviderTrello {
					assert.Equal(t, thunderdome.ImportTrelloBaseURL, stub.source.BaseURL)
					assert.Equal(t, "Board", stub.source.ContainerKey)
				}
			} else {
				assert.Empty(t, stub.started)
			}
		})
	}
}

// a file is the body of the request, which the limit on JSON bodies must leave for the handler to limit
func TestProjectImportFileUploadsAreNotLimitedLikeJSON(t *testing.T) {
	post := func(path string) *http.Request {
		return httptest.NewRequest(http.MethodPost, path, strings.NewReader("x"))
	}
	base := "/api/projects/" + scopeProjectID + "/imports"

	assert.True(t, IsProjectImportFileUpload(post(base+"/file"), ""))
	assert.True(t, IsProjectImportFileUpload(post("/pre"+base+"/file"), "/pre"))
	assert.False(t, IsProjectImportFileUpload(post(base), ""))
	assert.False(t, IsProjectImportFileUpload(post(base+"/"+childID+"/run"), ""))
	assert.False(t, IsProjectImportFileUpload(httptest.NewRequest(http.MethodGet, base+"/file", nil), ""))
}
