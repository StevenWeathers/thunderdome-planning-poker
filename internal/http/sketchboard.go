package http

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sketchboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// sketchboardAPI serves the sketchboards of projects, teams, departments and organizations
func (s *Service) sketchboardAPI() *sketchboardapi.Service {
	return &sketchboardapi.Service{
		Guard:              s.guard(),
		Logger:             s.Logger,
		SketchboardDataSvc: s.SketchboardDataSvc,
		Live:               s.sketchboardLive,
		Images:             sketchboardImages{s},
		ImageUploads:       s.Config.FeatureProjectImageUploads,
	}
}

// sketchboardImages keeps a project's board pictures with the project's, and those of other owners in the owner's wiki,
// which works for this whether or not the wiki itself is turned on
type sketchboardImages struct{ s *Service }

func (i sketchboardImages) Add(ctx context.Context, scope thunderdome.SketchboardScope, orgID string, userID string,
	image thunderdome.ProjectImage,
) (string, error) {
	if scope.ProjectID != "" {
		limit, err := i.s.projectAPI().ProjectImagesLimit(ctx, scope.ProjectID)
		if err != nil {
			return "", err
		}

		return i.s.WorkItemDataSvc.CreateImage(ctx, scope.ProjectID, userID, image, limit)
	}

	wikiScope := thunderdome.WikiScope(scope)
	limit, err := i.s.wikiAPI().WikiImagesLimit(ctx, wikiScope, orgID)
	if err != nil {
		return "", err
	}
	wikiID, err := i.s.WikiDataSvc.EnsureWiki(ctx, wikiScope)
	if err != nil {
		return "", err
	}

	return i.s.WikiDataSvc.CreateImage(ctx, wikiScope, wikiID, userID, image, limit)
}

func (i sketchboardImages) Get(ctx context.Context, scope thunderdome.SketchboardScope,
	imageID string,
) (*thunderdome.ProjectImage, error) {
	if scope.ProjectID != "" {
		return i.s.WorkItemDataSvc.GetImage(ctx, scope.ProjectID, imageID)
	}

	wikiID, err := i.s.WikiDataSvc.WikiID(ctx, thunderdome.WikiScope(scope))
	if err != nil {
		return nil, err
	}
	if wikiID == "" {
		return nil, thunderdome.ErrImageNotFound
	}

	return i.s.WikiDataSvc.GetImage(ctx, wikiID, imageID)
}
