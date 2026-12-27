// Package sprintreview runs live Sprint Reviews over websockets
package sprintreview

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Config is how the Sprint Review rooms are run
type Config struct {
	wshub.Transport
	// ConfirmParticipant returns thunderdome.ErrViewerReadOnly for those who may only give feedback, and another
	// error for those who may not take part at all. Nobody is limited when it is nil.
	ConfirmParticipant func(ctx context.Context, roomID string, userID string) error
	// IsDisabled reports whether the user is disabled where the review belongs, so may not even give feedback
	IsDisabled func(ctx context.Context, roomID string, userID string) (bool, error)
}

// AuthDataSvc reads who a session cookie is of
type AuthDataSvc interface {
	GetSessionUserByID(ctx context.Context, sessionID string) (*thunderdome.User, error)
}

// UserDataSvc reads guests
type UserDataSvc interface {
	GetGuestUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// DataSvc keeps Sprint Reviews
type DataSvc interface {
	Get(ctx context.Context, reviewID string, userID string) (*thunderdome.SprintReview, error)
	Edit(ctx context.Context, reviewID string, name string, joinCode string, facilitatorCode string) error
	SetNotes(ctx context.Context, reviewID string, userID string, notes string) error
	Complete(ctx context.Context, reviewID string) error
	Reopen(ctx context.Context, reviewID string) error
	Delete(ctx context.Context, reviewID string) error
	AddItems(ctx context.Context, reviewID string, userID string, in thunderdome.SprintReviewAddItems) error
	RemoveItem(ctx context.Context, reviewID string, itemID string) error
	OrderItems(ctx context.Context, reviewID string, itemIDs []string) error
	SetItemDetails(ctx context.Context, reviewID string, itemID string, in thunderdome.SprintReviewItemDetails) error
	SetItemStatus(ctx context.Context, reviewID string, itemID string, status string) error
	SetCurrentItem(ctx context.Context, reviewID string, itemID string) error
	AddFeedback(ctx context.Context, reviewID string, itemID string, userID string, content string, parentID string) error
	EditFeedback(ctx context.Context, reviewID string, feedbackID string, userID string, content string) error
	DeleteFeedback(ctx context.Context, reviewID string, feedbackID string, userID string) error
	AddReaction(ctx context.Context, reviewID string, feedbackID string, userID string, reaction string) error
	RemoveReaction(ctx context.Context, reviewID string, reactionID string, userID string) error
	AddUser(ctx context.Context, reviewID string, userID string) error
	RetreatUser(ctx context.Context, reviewID string, userID string, abandon bool) error
	ActiveStatus(ctx context.Context, reviewID string, userID string) error
	GetUsers(ctx context.Context, reviewID string) ([]*thunderdome.SprintReviewUser, error)
	CompletedEmailUsers(ctx context.Context, reviewID string) ([]*thunderdome.SprintReviewUser, error)
	ConfirmFacilitator(ctx context.Context, reviewID string, userID string) error
	AddFacilitator(ctx context.Context, reviewID string, userID string) ([]string, error)
	RemoveFacilitator(ctx context.Context, reviewID string, userID string) ([]string, error)
	FacilitatorCode(ctx context.Context, reviewID string) (string, error)
}

// EmailSvc sends the summary of a completed review
type EmailSvc interface {
	SendSprintReviewSummary(review *thunderdome.SprintReview, userName string, userEmail string) error
}

// Service runs Sprint Review rooms
type Service struct {
	config                Config
	logger                *otelzap.Logger
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error)
	validateUserCookie    func(w http.ResponseWriter, r *http.Request) (string, error)
	users                 UserDataSvc
	auth                  AuthDataSvc
	data                  DataSvc
	email                 EmailSvc
	hub                   *wshub.Hub
}

// New makes the service and starts its hub
func New(
	config Config,
	logger *otelzap.Logger,
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	validateUserCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	users UserDataSvc, auth AuthDataSvc, data DataSvc, email EmailSvc,
) *Service {
	s := &Service{
		config: config, logger: logger,
		validateSessionCookie: validateSessionCookie, validateUserCookie: validateUserCookie,
		users: users, auth: auth, data: data, email: email,
	}

	facilitators := wshub.Facilitation{
		Event: "facilitators_updated", WrongCode: errors.New("INCORRECT_FACILITATOR_CODE"),
		Add: func(id string, userID string) (any, error) {
			return s.data.AddFacilitator(context.Background(), id, userID)
		},
		Remove: func(id string, userID string) (any, error) {
			return s.data.RemoveFacilitator(context.Background(), id, userID)
		},
		Code: func(id string) (string, error) { return s.data.FacilitatorCode(context.Background(), id) },
	}
	events, facilitatorEvents := s.events(facilitators)

	s.hub = wshub.NewHub(logger, wshub.RoomType{
		Config:            config.Room("sprint_review").ReportingEventErrors(),
		Events:            events,
		FacilitatorEvents: facilitatorEvents,
		ConfirmFacilitator: func(roomID string, userID string) error {
			return s.data.ConfirmFacilitator(context.Background(), roomID, userID)
		},
		RetreatUser:        s.retreatUser,
		RequireParticipant: s.requireMember,
		Guard:              s.guard,
	})
	go s.hub.Run()

	return s
}

// feedbackEvents are all that those who may only give feedback, the viewers of a team, can send
var feedbackEvents = map[string]bool{
	"feedback_add": true, "feedback_edit": true, "feedback_delete": true, "reaction_add": true, "reaction_remove": true,
}

// requireMember refuses those disabled where the review belongs. Viewers join, and the guard limits what they send.
func (s *Service) requireMember(ctx context.Context, roomID string, userID string) error {
	if s.config.IsDisabled == nil {
		return nil
	}
	disabled, err := s.config.IsDisabled(ctx, roomID, userID)
	if err != nil {
		return err
	}
	if disabled {
		return s.config.ConfirmParticipant(ctx, roomID, userID)
	}

	return nil
}

func (s *Service) guard(ctx context.Context, roomID string, userID string, eventType string) error {
	if s.config.ConfirmParticipant == nil {
		return nil
	}
	err := s.config.ConfirmParticipant(ctx, roomID, userID)
	if errors.Is(err, thunderdome.ErrViewerReadOnly) && feedbackEvents[eventType] {
		return nil
	}

	return err
}

// Hub is the room hub, which closes the connections of users who may no longer be there
func (s *Service) Hub() *wshub.Hub {
	return s.hub
}

// ServeWs handles websocket requests
func (s *Service) ServeWs() http.HandlerFunc {
	identity := wshub.Identity{
		SessionCookie: s.validateSessionCookie, UserCookie: s.validateUserCookie, Sessions: s.auth, Guests: s.users,
	}

	return wshub.JoinHandler(s.hub, "reviewId", identity, wshub.Game[*thunderdome.SprintReview]{
		Name: "sprint_review", NotFound: "sprint review not found", DuplicateError: "DUPLICATE_SPRINT_REVIEW_USER",
		JoinCodeEvent: "auth_sprint_review",
		Open: func(roomID string, user *thunderdome.User) (*thunderdome.SprintReview, string, error) {
			review, err := s.data.Get(context.Background(), roomID, user.ID)
			if err != nil {
				return nil, "", err
			}

			return review, review.JoinCode, nil
		},
		ActiveStatus: func(roomID string, userID string) error {
			return s.data.ActiveStatus(context.Background(), roomID, userID)
		},
		Enter: s.enter,
	})
}

// enter adds the user to the review and gives what they and the others are told of it
func (s *Service) enter(ctx context.Context, review *thunderdome.SprintReview, roomID string,
	user *thunderdome.User, watching bool,
) (string, string) {
	var joined []byte
	if !watching {
		if err := s.data.AddUser(ctx, roomID, user.ID); err != nil {
			s.logger.Ctx(ctx).Error("add sprint review user error", zap.Error(err), zap.String("sprint_review_id", roomID))
		}
		users, err := s.data.GetUsers(ctx, roomID)
		if err != nil {
			s.logger.Ctx(ctx).Error("get sprint review users error", zap.Error(err),
				zap.String("sprint_review_id", roomID))
		} else {
			review.Users = users
		}
		joined, _ = json.Marshal(review.Users)
	}
	init, _ := json.Marshal(review)

	return string(init), string(joined)
}

func (s *Service) retreatUser(roomID string, userID string) string {
	ctx := context.Background()
	if err := s.data.RetreatUser(ctx, roomID, userID, false); err != nil {
		s.logger.Error("retreat sprint review user error", zap.Error(err), zap.String("sprint_review_id", roomID))
	}
	users, err := s.data.GetUsers(ctx, roomID)
	if err != nil {
		s.logger.Error("get sprint review users error", zap.Error(err), zap.String("sprint_review_id", roomID))
		return ""
	}
	value, _ := json.Marshal(users)

	return string(value)
}

// CanImport refuses those who may not import into the review, before another tool is called for them
func (s *Service) CanImport(ctx context.Context, reviewID string, userID string) error {
	if err := s.data.ConfirmFacilitator(ctx, reviewID, userID); err != nil {
		return err
	}
	review, err := s.data.Get(ctx, reviewID, "")
	if err != nil {
		return err
	}
	if review.CompletedAt != nil {
		return thunderdome.ErrSprintReviewCompleted
	}

	return nil
}

// Refresh tells those in a review how it stands, after a change made through the API
func (s *Service) Refresh(ctx context.Context, reviewID string) {
	_, msg, err, _ := s.updated(ctx, reviewID, nil)
	if err != nil {
		s.logger.Ctx(ctx).Warn("refresh sprint review error", zap.Error(err), zap.String("sprint_review_id", reviewID))
		return
	}
	s.hub.Broadcast(wshub.Message{Data: msg, Room: reviewID})
}

// IssueLinksChanged tells everyone in the review to read its issues again
func (s *Service) IssueLinksChanged(reviewID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("issue_links_changed", "", ""), Room: reviewID})
}

// SessionWorkItemsChanged tells everyone in the review to read its work items again
func (s *Service) SessionWorkItemsChanged(reviewID string) {
	s.hub.Broadcast(wshub.Message{
		Data: wshub.CreateSocketEvent("session_work_items_changed", "", ""), Room: reviewID,
	})
}

// Deleted tells those in a review that it is gone
func (s *Service) Deleted(reviewID string) {
	s.hub.Broadcast(wshub.Message{Data: wshub.CreateSocketEvent("conceded", "", ""), Room: reviewID})
}

// APIEvent handles events the API sends into a review
func (s *Service) APIEvent(ctx context.Context, reviewID string, userID string, eventType string, value string,
) (any, error) {
	return s.hub.ProcessAPIEventHandler(ctx, userID, reviewID, eventType, value)
}
