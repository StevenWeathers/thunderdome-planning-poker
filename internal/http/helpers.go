package http

import (
	"context"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The helpers features share live in web, failure, connection and access, these names serve the handlers still in
// this package

const imageTransferTimeout = web.ImageTransferTimeout

func readImageUpload(w http.ResponseWriter, r *http.Request) (thunderdome.ProjectImage, error) {
	return web.ReadImageUpload(w, r)
}

func serveImage(w http.ResponseWriter, image *thunderdome.ProjectImage) { web.ServeImage(w, image) }

func (s *Service) readAttachmentUpload(w http.ResponseWriter, r *http.Request) (thunderdome.ItemAttachmentFile, error) {
	return web.ReadAttachmentUpload(w, r, s.Config.AttachmentMaxBytes)
}

func serveDownload(w http.ResponseWriter, name string, contentType string, data []byte) {
	web.ServeDownload(w, name, contentType, data)
}

func (s *Service) failures() failure.Reporter { return failure.Reporter{Logger: s.Logger} }

func (s *Service) workItemFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	s.failures().WorkItem(w, r, action, err)
}

func (s *Service) projectFailure(w http.ResponseWriter, r *http.Request, action string, err error, fields ...zap.Field) {
	s.failures().Project(w, r, action, err, fields...)
}

func (s *Service) memberFailure(w http.ResponseWriter, r *http.Request, err error) {
	s.failures().Member(w, r, err)
}

func (s *Service) connectionFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	connection.Failure(s.Logger, w, r, action, err)
}

func (s *Service) readConnectionBody(w http.ResponseWriter, r *http.Request, into any) bool {
	return connection.ReadBody(w, r, into)
}

func integrationActor(ctx context.Context) integration.Actor { return connection.Actor(ctx) }

func allowSlowCall(w http.ResponseWriter) { connection.AllowSlowCall(w) }

func itemViewer(r *http.Request) thunderdome.ItemViewer { return access.ItemViewer(r) }

func (s *Service) userViewer(r *http.Request, userID string) thunderdome.ItemViewer {
	return access.UserViewer(r, userID)
}
