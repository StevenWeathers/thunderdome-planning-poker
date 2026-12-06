package itemautomation

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type storeStub struct {
	projects   []string
	listErr    error
	failing    string
	archived   []string
	archiveFor map[string]int
}

func (s *storeStub) ListAutomationProjects(context.Context) ([]string, error) {
	return s.projects, s.listErr
}

func (s *storeStub) ArchiveDoneItems(_ context.Context, projectID string) (int, error) {
	s.archived = append(s.archived, projectID)
	if projectID == s.failing {
		return 0, errors.New("boom")
	}

	return s.archiveFor[projectID], nil
}

func TestRunOnce(t *testing.T) {
	logger := otelzap.New(zap.NewNop())

	t.Run("every project is looked at, and one that fails doesn't stop the rest", func(t *testing.T) {
		store := &storeStub{projects: []string{"a", "b", "c"}, failing: "b", archiveFor: map[string]int{"c": 3}}
		(&Runner{Store: store, Logger: logger}).RunOnce(context.Background())

		assert.Equal(t, []string{"a", "b", "c"}, store.archived)
	})

	t.Run("nothing is archived when the projects can't be listed", func(t *testing.T) {
		store := &storeStub{projects: []string{"a"}, listErr: errors.New("down")}
		(&Runner{Store: store, Logger: logger}).RunOnce(context.Background())

		assert.Empty(t, store.archived)
	})

	t.Run("it stops when the context ends", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		store := &storeStub{projects: []string{"a", "b"}}
		(&Runner{Store: store, Logger: logger}).RunOnce(ctx)

		assert.Empty(t, store.archived)
	})
}
