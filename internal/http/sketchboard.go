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
		Owners:             sketchboardOwners{s},
		ImageUploads:       s.Config.FeatureProjectImageUploads,
		WithoutDiagrams:    !s.Config.FeatureDiagram,
		PublicLinks:        s.Config.FeatureSketchboardPublicLinks,
		TrustedProxies:     s.Config.TrustedProxies,
	}
}

// sketchboardOwners answers for owners as their wikis do, which the same people work in
type sketchboardOwners struct{ s *Service }

func (o sketchboardOwners) Paid(ctx context.Context, scope thunderdome.SketchboardScope, orgID string) (bool, error) {
	return o.s.wikiAPI().OwnerPaid(ctx, thunderdome.WikiScope(scope), orgID)
}

func (o sketchboardOwners) CanDraw(ctx context.Context, userID string, userType string,
	target thunderdome.SketchboardTarget,
) bool {
	if target.Kind == thunderdome.WikiOwnerProject && !o.s.Config.FeatureProject {
		return false
	}

	return o.s.wikiAPI().CanWriteTarget(ctx, userID, userType, &thunderdome.WikiTarget{
		Kind: target.Kind, ID: target.ID, DepartmentID: target.DepartmentID, OrganizationID: target.OrganizationID,
	})
}

func (o sketchboardOwners) Mentionable(ctx context.Context, scope thunderdome.SketchboardScope,
) ([]*thunderdome.WikiMentionable, error) {
	return o.s.WikiDataSvc.Mentionable(ctx, thunderdome.WikiScope(scope))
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
