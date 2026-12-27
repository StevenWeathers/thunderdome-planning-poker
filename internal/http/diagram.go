package http

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/diagramapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// diagramAPI serves the diagrams of projects, teams, departments and organizations
func (s *Service) diagramAPI() *diagramapi.Service {
	return &diagramapi.Service{
		Guard:          s.guard(),
		Logger:         s.Logger,
		DiagramDataSvc: s.DiagramDataSvc,
		DiagramLive:    s.diagramLive,
		Images:         diagramImages{sketchboardImages{s}},
		Owners:         diagramOwners{s},
		ImageUploads:   s.Config.FeatureProjectImageUploads,
		PublicLinks:    s.Config.FeatureDiagramPublicLinks,
		TrustedProxies: s.Config.TrustedProxies,
		ShareLimiters:  s.diagramShareLimiters,
	}
}

// diagramOwners answers for owners as for those of sketchboards, which are the same
type diagramOwners struct{ s *Service }

func (o diagramOwners) Paid(ctx context.Context, scope thunderdome.DiagramScope, orgID string) (bool, error) {
	return sketchboardOwners(o).Paid(ctx, thunderdome.SketchboardScope(scope), orgID)
}

func (o diagramOwners) Mentionable(ctx context.Context, scope thunderdome.DiagramScope,
) ([]*thunderdome.WikiMentionable, error) {
	return sketchboardOwners(o).Mentionable(ctx, thunderdome.SketchboardScope(scope))
}

func (o diagramOwners) Targets(ctx context.Context, userID string) ([]*thunderdome.DiagramTarget, error) {
	return o.s.SketchboardDataSvc.SketchboardTargets(ctx, userID)
}

func (o diagramOwners) CanDraw(ctx context.Context, userID string, userType string,
	target thunderdome.DiagramTarget,
) bool {
	return sketchboardOwners(o).CanDraw(ctx, userID, userType, target)
}

// diagramImages keeps diagrams' pictures where those of the owner's sketchboards are
type diagramImages struct{ boards sketchboardImages }

func (i diagramImages) Add(ctx context.Context, scope thunderdome.DiagramScope, orgID string, userID string,
	image thunderdome.ProjectImage,
) (string, error) {
	return i.boards.Add(ctx, thunderdome.SketchboardScope(scope), orgID, userID, image)
}

func (i diagramImages) Get(ctx context.Context, scope thunderdome.DiagramScope,
	imageID string,
) (*thunderdome.ProjectImage, error) {
	return i.boards.Get(ctx, thunderdome.SketchboardScope(scope), imageID)
}
