package wikiapi

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *wikiStub) CreateImage(_ context.Context, _ thunderdome.WikiScope, _ string, _ string, image thunderdome.ProjectImage,
	maxTotal int64,
) (string, error) {
	s.calls++
	s.image, s.maxTotal = image, maxTotal
	return testPageID, s.err
}

func (s *wikiStub) GetImage(context.Context, string, string) (*thunderdome.ProjectImage, error) {
	return &thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}, s.err
}
