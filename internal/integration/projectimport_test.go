package integration_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// importStore keeps one import in memory
type importStore struct {
	imp      thunderdome.ProjectImport
	items    []thunderdome.ImportItem
	released []time.Duration
	failed   string
	summary  *thunderdome.ImportSummary
	claimed  bool
	saved    *thunderdome.ImportMapping
}

func (s *importStore) StartImportRun(context.Context, string, string) error {
	s.imp.State = thunderdome.ImportStateRunning
	return nil
}

func (s *importStore) FinishImport(context.Context, string) error {
	s.imp.State = thunderdome.ImportStateDone
	return nil
}

func (s *importStore) SaveImportMapping(_ context.Context, _ string, _ string, mapping thunderdome.ImportMapping) error {
	s.saved = &mapping
	return nil
}

func (s *importStore) CreateImport(_ context.Context, imp thunderdome.ProjectImport) (thunderdome.ProjectImport, error) {
	if s.imp.ID != "" {
		return imp, thunderdome.ErrImportActive
	}
	imp.ID, imp.State = "import", thunderdome.ImportStateScanning
	s.imp = imp

	return imp, nil
}

func (s *importStore) CreateStagedImport(_ context.Context, imp thunderdome.ProjectImport, items []thunderdome.ImportItem, summary thunderdome.ImportSummary) (thunderdome.ProjectImport, error) {
	if s.imp.ID != "" {
		return imp, thunderdome.ErrImportActive
	}
	imp.ID, imp.State, imp.Summary = "import", thunderdome.ImportStateReady, &summary
	s.imp, s.items, s.summary = imp, items, &summary

	return imp, nil
}

func (s *importStore) GetImport(context.Context, string, string) (thunderdome.ProjectImport, error) {
	return s.imp, nil
}

func (s *importStore) CurrentImport(context.Context, string) (thunderdome.ProjectImport, error) {
	if s.imp.ID == "" {
		return s.imp, thunderdome.ErrImportNotFound
	}
	return s.imp, nil
}

func (s *importStore) ClaimImport(context.Context, time.Duration) (thunderdome.ProjectImport, bool, error) {
	if s.imp.ID == "" || (s.imp.State != thunderdome.ImportStateScanning && s.imp.State != thunderdome.ImportStateRunning) || s.claimed {
		return s.imp, false, nil
	}
	s.claimed = true
	s.imp.Attempts++

	return s.imp, true, nil
}

func (s *importStore) AddScanned(_ context.Context, _ string, items []thunderdome.ImportItem, cursor string) (int, error) {
	if s.imp.State != thunderdome.ImportStateScanning {
		return 0, thunderdome.ErrImportState
	}
	s.items = append(s.items, items...)
	s.imp.Cursor, s.imp.Attempts = cursor, 0

	return len(s.items), nil
}

func (s *importStore) ScannedForSummary(context.Context, string) ([]thunderdome.ImportItem, error) {
	return s.items, nil
}

func (s *importStore) FinishScan(_ context.Context, _ string, summary thunderdome.ImportSummary) error {
	s.imp.State, s.summary = thunderdome.ImportStateReady, &summary
	return nil
}

func (s *importStore) ReleaseImport(_ context.Context, _ string, wait time.Duration) error {
	s.released = append(s.released, wait)
	s.claimed = false
	return nil
}

func (s *importStore) FailImport(_ context.Context, _ string, reason string) error {
	s.imp.State, s.failed = thunderdome.ImportStateFailed, reason
	return nil
}

func (s *importStore) CancelImport(context.Context, string, string) error { return nil }

// jiraProject is a Data Center with three issues that it gives two at a time
func jiraProject(t *testing.T, status int) (*httptest.Server, *[]string) {
	var searches []string
	issue := func(n int) string {
		return fmt.Sprintf(`{"id":"%d","key":"ABC-%d","fields":{"summary":"Issue %d","issuetype":{"name":"Task"},`+
			`"status":{"name":"Open","statusCategory":{"key":"new"}},"labels":[]}}`, n, n, n)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		switch r.URL.Path {
		case "/rest/api/2/field":
			_, _ = w.Write([]byte(`[]`))
		case "/rest/api/2/search":
			searches = append(searches, r.URL.Query().Get("startAt"))
			start, _ := strconv.Atoi(r.URL.Query().Get("startAt"))
			issues := []string{issue(1), issue(2), issue(3)}[start:min(start+2, 3)]
			_, _ = w.Write([]byte(`{"total":3,"issues":[` + strings.Join(issues, ",") + `]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	return server, &searches
}

func importService(server *httptest.Server, subscribed bool) (*integration.Service, *importStore) {
	conn := connectionTo(server.URL)
	conn.Status = thunderdome.ConnectionStatusOK
	imports := &importStore{}
	service := newService(&store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "token"}}, subscribed)
	service.Imports = imports
	service.Estimates = &estimateStore{}

	return service, imports
}

func TestScanningAProject(t *testing.T) {
	ctx := context.Background()
	me := integration.Actor{UserID: owner}

	t.Run("reads every page and says what it found", func(t *testing.T) {
		server, searches := jiraProject(t, http.StatusOK)
		service, imports := importService(server, true)

		started, err := service.StartImport(ctx, me, "project", "c1", "ABC")
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ImportStateScanning, started.State)
		ran, err := service.RunNextImport(ctx)
		require.NoError(t, err)
		require.True(t, ran)

		assert.Equal(t, []string{"0", "2"}, *searches)
		assert.Equal(t, thunderdome.ImportStateReady, imports.imp.State)
		require.NotNil(t, imports.summary)
		assert.Equal(t, 3, imports.summary.Total)
		assert.False(t, imports.summary.Truncated)
		assert.Equal(t, []thunderdome.ImportCount{{Name: "Task", Count: 3}}, imports.summary.Types)
	})

	t.Run("a project has one import at a time", func(t *testing.T) {
		server, _ := jiraProject(t, http.StatusOK)
		service, _ := importService(server, true)

		_, err := service.StartImport(ctx, me, "project", "c1", "ABC")
		require.NoError(t, err)
		_, err = service.StartImport(ctx, me, "project", "c1", "ABC")
		assert.ErrorIs(t, err, thunderdome.ErrImportActive)
	})

	t.Run("only the owner's connection, and while subscribed", func(t *testing.T) {
		server, _ := jiraProject(t, http.StatusOK)
		service, _ := importService(server, true)
		_, err := service.StartImport(ctx, integration.Actor{UserID: other}, "project", "c1", "ABC")
		assert.ErrorIs(t, err, thunderdome.ErrConnectionNotFound)

		service, _ = importService(server, false)
		_, err = service.StartImport(ctx, me, "project", "c1", "ABC")
		assert.ErrorIs(t, err, thunderdome.ErrConnectionSubscriptionNeeded)
	})

	t.Run("refuses a project key that isn't one", func(t *testing.T) {
		server, _ := jiraProject(t, http.StatusOK)
		service, _ := importService(server, true)
		_, err := service.StartImport(ctx, me, "project", "c1", `ABC" OR 1=1`)
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	})

	t.Run("gives up when Jira rejects the token", func(t *testing.T) {
		server, _ := jiraProject(t, http.StatusUnauthorized)
		service, imports := importService(server, true)
		_, err := service.StartImport(ctx, me, "project", "c1", "ABC")
		require.NoError(t, err)

		_, err = service.RunNextImport(ctx)
		require.NoError(t, err)

		assert.Equal(t, thunderdome.ImportStateFailed, imports.imp.State)
		assert.Equal(t, thunderdome.ImportReasonUnauthorized, imports.failed)
	})

	t.Run("waits and tries again when Jira fails", func(t *testing.T) {
		server, _ := jiraProject(t, http.StatusBadGateway)
		service, imports := importService(server, true)
		_, err := service.StartImport(ctx, me, "project", "c1", "ABC")
		require.NoError(t, err)

		_, err = service.RunNextImport(ctx)
		require.NoError(t, err)

		assert.Equal(t, thunderdome.ImportStateScanning, imports.imp.State)
		require.Len(t, imports.released, 1)
		assert.Positive(t, imports.released[0])
	})

	t.Run("gives up on an import claimed too often without progress", func(t *testing.T) {
		server, _ := jiraProject(t, http.StatusOK)
		service, imports := importService(server, true)
		_, err := service.StartImport(ctx, me, "project", "c1", "ABC")
		require.NoError(t, err)
		imports.imp.Attempts = 50

		_, err = service.RunNextImport(ctx)
		require.NoError(t, err)

		assert.Equal(t, thunderdome.ImportStateFailed, imports.imp.State)
	})
}

// writerStub writes in chunks, leaving what is left after each
type writerStub struct {
	left   []int
	err    error
	chunks int
	linked bool
	// recorded is whether what was in the sprints was recorded
	recorded bool
	linkFail error

	// the files of the issues written, and what became of them
	include  bool
	tasks    []thunderdome.ImportFiles
	added    []string
	finished map[string][3]int
	gaveUp   bool
	quota    bool
	// pictures counts those kept, replaced is each text changed to show them, and edited says people have changed the texts
	pictures int
	replaced []string
	edited   bool
	started  bool
}

func (w *writerStub) WriteImportChunk(context.Context, thunderdome.ProjectImport, int) (int, error) {
	w.chunks++
	if w.err != nil {
		return 0, w.err
	}
	remaining := w.left[0]
	w.left = w.left[1:]

	return remaining, nil
}

func (w *writerStub) WriteImportSprintRecords(context.Context, thunderdome.ProjectImport) error {
	w.recorded = true
	return nil
}

func (w *writerStub) WriteImportLinks(context.Context, thunderdome.ProjectImport) error {
	w.linked = true
	return w.linkFail
}

func TestWritingAnImportInTheBackground(t *testing.T) {
	ctx := context.Background()
	running := func(writer *writerStub) (*integration.Service, *importStore) {
		server, _ := jiraProject(t, http.StatusOK)
		service, imports := importService(server, true)
		imports.imp = thunderdome.ProjectImport{ID: "import", State: thunderdome.ImportStateRunning}
		service.Writer = writer

		return service, imports
	}

	t.Run("writes until nothing is left, then joins them and finishes", func(t *testing.T) {
		writer := &writerStub{left: []int{120, 70, 20, 0}}
		service, imports := running(writer)

		ran, err := service.RunNextImport(ctx)

		require.NoError(t, err)
		require.True(t, ran)
		assert.Equal(t, 4, writer.chunks)
		assert.True(t, writer.recorded, "what was in the sprints is recorded before the links")
		assert.True(t, writer.linked)
		assert.Equal(t, thunderdome.ImportStateDone, imports.imp.State)
	})

	t.Run("leaves it when it was cancelled", func(t *testing.T) {
		writer := &writerStub{err: thunderdome.ErrImportState}
		service, imports := running(writer)

		_, err := service.RunNextImport(ctx)

		require.NoError(t, err)
		assert.False(t, writer.linked)
		assert.Equal(t, thunderdome.ImportStateRunning, imports.imp.State)
		assert.Empty(t, imports.released)
	})

	t.Run("waits and tries again when writing fails", func(t *testing.T) {
		writer := &writerStub{err: errors.New("database is down")}
		service, imports := running(writer)

		_, err := service.RunNextImport(ctx)

		require.NoError(t, err)
		assert.Equal(t, thunderdome.ImportStateRunning, imports.imp.State)
		require.Len(t, imports.released, 1)
		assert.Positive(t, imports.released[0])
	})

	t.Run("waits and tries again when the links fail, and doesn't finish", func(t *testing.T) {
		writer := &writerStub{left: []int{0}, linkFail: errors.New("database is down")}
		service, imports := running(writer)

		_, err := service.RunNextImport(ctx)

		require.NoError(t, err)
		assert.Equal(t, thunderdome.ImportStateRunning, imports.imp.State)
		assert.Len(t, imports.released, 1)
	})

	t.Run("is started only by the service", func(t *testing.T) {
		writer := &writerStub{left: []int{0}}
		service, imports := running(writer)
		summary := importedSummary()
		imports.imp = thunderdome.ProjectImport{ID: "import", State: thunderdome.ImportStateReady, Summary: &summary, Mapping: &thunderdome.ImportMapping{}}

		require.NoError(t, service.StartImportRun(ctx, "project", "import", false))

		assert.Equal(t, thunderdome.ImportStateRunning, imports.imp.State)
	})
}

func (w *writerStub) StartImportFiles(_ context.Context, imp thunderdome.ProjectImport) (bool, error) {
	w.started = true
	return w.include && len(w.tasks) > 0 && imp.Mapping != nil && imp.Mapping.IncludeAttachments, nil
}

func (w *writerStub) NextImportFiles(context.Context, thunderdome.ProjectImport, int) ([]thunderdome.ImportFiles, error) {
	if len(w.tasks) == 0 {
		return nil, nil
	}
	task := w.tasks[0]

	return []thunderdome.ImportFiles{task}, nil
}

func (w *writerStub) AddImportedAttachment(_ context.Context, _ thunderdome.ProjectImport, _ string,
	source thunderdome.ImportAttachment, _ thunderdome.ItemAttachmentFile, _ int64,
) (bool, error) {
	if w.quota {
		return false, thunderdome.ErrAttachmentQuotaReached
	}
	w.added = append(w.added, source.ID)

	return true, nil
}

func (w *writerStub) FinishImportFiles(_ context.Context, _ thunderdome.ProjectImport, key string, copied int, skipped int, failed int) error {
	if w.finished == nil {
		w.finished = map[string][3]int{}
	}
	w.finished[key] = [3]int{copied, skipped, failed}
	w.tasks = w.tasks[1:]

	return nil
}

func (w *writerStub) GiveUpImportFiles(context.Context, thunderdome.ProjectImport) error {
	w.gaveUp = true
	w.tasks = nil

	return nil
}

func (w *writerStub) AddImportedPicture(context.Context, thunderdome.ProjectImport, thunderdome.ProjectImage) (string, error) {
	if w.quota {
		return "", thunderdome.ErrImageQuotaReached
	}
	w.pictures++

	return fmt.Sprintf("picture-%d", w.pictures), nil
}

func (w *writerStub) ReplaceImportedDescription(_ context.Context, _ thunderdome.ProjectImport, _ string, written string,
	replacement string,
) (bool, error) {
	if w.edited {
		return false, nil
	}
	w.replaced = append(w.replaced, "description|"+written+"|"+replacement)

	return true, nil
}

func (w *writerStub) ReplaceImportedComment(_ context.Context, _ thunderdome.ProjectImport, _ string, id string,
	written string, replacement string,
) (bool, error) {
	if w.edited {
		return false, nil
	}
	w.replaced = append(w.replaced, "comment "+id+"|"+written+"|"+replacement)

	return true, nil
}

func TestStartingAFileImport(t *testing.T) {
	ctx := context.Background()
	me := integration.Actor{UserID: owner}
	items := []thunderdome.ImportItem{
		{ID: "1", Key: "A-1", Title: "One", Type: "Task", Status: "Done", StatusCategory: thunderdome.ItemCategoryDone},
		{ID: "2", Key: "A-2", Title: "Two", Type: "Bug", Status: "Open", StatusCategory: thunderdome.ItemCategoryToDo},
	}

	t.Run("stages the issues as ready, with what they hold", func(t *testing.T) {
		service, imports := importService(httptest.NewServer(http.NotFoundHandler()), true)

		started, err := service.StartFileImport(ctx, me, "project", thunderdome.ProjectImport{Provider: thunderdome.ImportProviderCSV}, items)

		require.NoError(t, err)
		assert.Equal(t, thunderdome.ImportStateReady, started.State)
		assert.Equal(t, thunderdome.ImportProviderCSV, imports.imp.Provider)
		assert.Equal(t, owner, imports.imp.UserID)
		assert.Empty(t, imports.imp.ConnectionID)
		assert.Equal(t, items, imports.items)
		require.NotNil(t, imports.summary)
		assert.Equal(t, 2, imports.summary.Total)
		assert.Len(t, imports.summary.Types, 2)
	})

	t.Run("a project has one import at a time", func(t *testing.T) {
		service, imports := importService(httptest.NewServer(http.NotFoundHandler()), true)
		imports.imp.ID = "going"

		_, err := service.StartFileImport(ctx, me, "project", thunderdome.ProjectImport{Provider: thunderdome.ImportProviderCSV}, items)

		assert.ErrorIs(t, err, thunderdome.ErrImportActive)
	})

	t.Run("needs issues, and no more than an import reads", func(t *testing.T) {
		service, _ := importService(httptest.NewServer(http.NotFoundHandler()), true)

		_, err := service.StartFileImport(ctx, me, "project", thunderdome.ProjectImport{Provider: thunderdome.ImportProviderCSV}, nil)
		assert.ErrorIs(t, err, thunderdome.ErrImportFileEmpty)

		_, err = service.StartFileImport(ctx, me, "project", thunderdome.ProjectImport{Provider: thunderdome.ImportProviderCSV},
			make([]thunderdome.ImportItem, thunderdome.ImportMaxItems+1))
		assert.ErrorIs(t, err, thunderdome.ErrImportFileTooMany)
	})
}
