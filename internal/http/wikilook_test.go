package http

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *wikiStub) SetPageLook(_ context.Context, _ string, _ string, look thunderdome.WikiPageLook) error {
	s.calls++
	s.look = look
	return s.err
}
