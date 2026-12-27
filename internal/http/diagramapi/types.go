package diagramapi

import (
	"context"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/diagramlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// DiagramDataSvc stores the diagrams of projects, teams, departments and organizations
type DiagramDataSvc interface {
	ListDiagramTemplates(ctx context.Context, scope thunderdome.DiagramScope) ([]*thunderdome.DiagramTemplate, error)
	CreateDiagramTemplate(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, name string) error
	RenameDiagramTemplate(ctx context.Context, scope thunderdome.DiagramScope, templateID string, name string) error
	DeleteDiagramTemplate(ctx context.Context, scope thunderdome.DiagramScope, templateID string) error
	GetDiagramShare(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) (*thunderdome.DiagramShare, error)
	CreateDiagramShare(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, version int) (string, error)
	DeleteDiagramShare(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) error
	GetSharedDiagram(ctx context.Context, token string) (*thunderdome.SharedDiagram, error)
	ListDiagrams(ctx context.Context, scope thunderdome.DiagramScope, userID string) ([]*thunderdome.Diagram, error)
	GetDiagramApproval(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
		version int) (*thunderdome.DiagramApproval, error)
	SetDiagramApprovalRule(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, version int, min int) error
	RequestDiagramApproval(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, version int,
		approverIDs []string) error
	DecideDiagramApproval(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, version int,
		decision string, note string) error
	RemoveDiagramApprover(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, version int, approverID string,
		isAdmin bool) error
	DropForeignDiagramLinks(ctx context.Context, scope thunderdome.DiagramScope, data *thunderdome.DiagramData) error
	IsDiagramFavorite(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string) (bool, error)
	SetDiagramFavorite(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, favorite bool) error
	GetDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) (*thunderdome.Diagram, error)
	CreateDiagram(ctx context.Context, scope thunderdome.DiagramScope, userID string, name string,
		data thunderdome.DiagramData) (*thunderdome.Diagram, error)
	UpdateDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, name string,
		data thunderdome.DiagramData, revision int) (*thunderdome.Diagram, error)
	DeleteDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) error
	IsDiagramWatched(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string) (bool, error)
	SetDiagramWatch(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, watching bool) error
	ListDiagramComments(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) ([]*thunderdome.DiagramComment, error)
	AddDiagramComment(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, html string,
		parentID string, targetID string) error
	UpdateDiagramComment(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, commentID string,
		html string) error
	DeleteDiagramComment(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, commentID string,
		isAdmin bool) error
	ResolveDiagramComment(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, commentID string,
		resolved bool) error
	AddDiagramCommentReaction(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, commentID string,
		reaction string) error
	RemoveDiagramCommentReaction(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
		reactionID string) error
	ListDiagramHistory(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) ([]*thunderdome.DiagramHistoryEntry, error)
	GetDiagramHistoryEntry(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
		entryID string) (*thunderdome.DiagramHistoryEntry, error)
	RestoreDiagramHistory(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, entryID string) error
	RestoreDiagramVersion(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, version int) error
	GetViewableDiagramVersion(ctx context.Context, viewerID string, diagramID string,
		version int) (*thunderdome.DiagramVersion, error)
	ListDiagramLabels(ctx context.Context, scope thunderdome.DiagramScope) ([]*thunderdome.DiagramLabel, error)
	CreateDiagramLabel(ctx context.Context, scope thunderdome.DiagramScope, name string, color string) (*thunderdome.DiagramLabel, error)
	UpdateDiagramLabel(ctx context.Context, scope thunderdome.DiagramScope, labelID string, name string, color string) error
	DeleteDiagramLabel(ctx context.Context, scope thunderdome.DiagramScope, labelID string) error
	CloneDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
		target thunderdome.DiagramScope, name string, version int, images map[string]string) (*thunderdome.Diagram, error)
	MoveDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
		target thunderdome.DiagramScope, images map[string]string) error
	DiagramImages(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) ([]string, error)
	DiagramlessProjects(ctx context.Context, projectIDs []string) ([]string, error)
	FindDiagram(ctx context.Context, viewerID string, diagramID string) (*thunderdome.DiagramLocation, error)
	SetDiagramDetails(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, description string, labelIDs []string) error
	ListItemDiagrams(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemDiagram, error)
	AttachDiagram(ctx context.Context, projectID string, itemID string, diagramID string, userID string) error
	DetachDiagram(ctx context.Context, projectID string, itemID string, diagramID string) error
	ApplyDiagramOps(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
		ops []thunderdome.DiagramOp) (int, error)
	PublishDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, note string,
		revision int) (int, error)
	ListDiagramVersions(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) ([]*thunderdome.DiagramVersion, error)
	GetDiagramVersion(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
		version int) (*thunderdome.DiagramVersion, error)
}

// DiagramReloader tells those with a diagram open that it was changed
type DiagramReloader interface {
	Reload(diagramID string)
	// Commented tells them that its comments changed
	Commented(diagramID string)
	// Close ends the connections of those with the diagram open
	Close(diagramID string)
}

// Live tells those with a diagram open what happens to it, and lets them work on it together
type Live interface {
	DiagramReloader
	ServeWs(access diagramlive.Access) http.HandlerFunc
}
