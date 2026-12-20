package ritualapi

import (
	"context"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// CheckinDataSvc is what team rituals need of it
type CheckinDataSvc interface {
	CheckinList(ctx context.Context, teamID string, Date string) ([]*thunderdome.TeamCheckin, error)
	CheckinLastByUser(ctx context.Context, teamID string, userId string, date string) (*thunderdome.TeamCheckin, error)
	StandupGet(ctx context.Context, teamID string) (*thunderdome.Standup, error)
	StandupStart(ctx context.Context, teamID string, date string, userIDs []string, timerSeconds int) error
	StandupStep(ctx context.Context, teamID string, position int) error
	StandupEnd(ctx context.Context, teamID string) error
	CheckinReminderGet(ctx context.Context, teamID string) (*thunderdome.CheckinReminderSetting, error)
	CheckinReminderSave(ctx context.Context, teamID string, enabled bool, sendTime string, now time.Time) (*thunderdome.CheckinReminderSetting, error)
	KudoList(ctx context.Context, teamID string, date string) ([]*thunderdome.TeamKudo, error)
	KudoGet(ctx context.Context, teamID string, kudoID string) (*thunderdome.TeamKudo, error)
	ParkingLotList(ctx context.Context, teamID string, history bool, limit int, offset int) ([]*thunderdome.ParkingLotItem, int, error)
	ParkingLotSummary(ctx context.Context, teamID string) (*thunderdome.ParkingLotSummary, error)
}

// HealthCheckDataSvc is what team rituals need of it
type HealthCheckDataSvc interface {
	HealthCheckList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.HealthCheck, int, error)
	HealthCheckGet(ctx context.Context, teamID string, healthCheckID string) (*thunderdome.HealthCheck, error)
	HealthCheckCreate(ctx context.Context, teamID string, templateID string, name string, deadline time.Time, createdBy string) (string, error)
	HealthCheckUpdate(ctx context.Context, teamID string, healthCheckID string, name string, deadline time.Time) error
	HealthCheckClose(ctx context.Context, teamID string, healthCheckID string) error
	HealthCheckDelete(ctx context.Context, teamID string, healthCheckID string) error
	HealthCheckResponseSubmit(ctx context.Context, teamID string, healthCheckID string, userID string, answers []*thunderdome.HealthCheckAnswer) error
	HealthCheckUserResponse(ctx context.Context, healthCheckID string, userID string) ([]*thunderdome.HealthCheckAnswer, error)
	HealthCheckResponses(ctx context.Context, healthCheckID string) ([][]*thunderdome.HealthCheckAnswer, error)
	HealthCheckPendingUsers(ctx context.Context, teamID string, healthCheckID string) ([]*thunderdome.HealthCheckParticipant, error)
	HealthCheckTemplateList(ctx context.Context, organizationID string, teamID string) ([]*thunderdome.HealthCheckTemplate, error)
	HealthCheckTemplatesAvailable(ctx context.Context, teamID string) ([]*thunderdome.HealthCheckTemplate, error)
	HealthCheckTemplateCreate(ctx context.Context, template *thunderdome.HealthCheckTemplate) error
	HealthCheckTemplateUpdate(ctx context.Context, template *thunderdome.HealthCheckTemplate) error
	HealthCheckTemplateDelete(ctx context.Context, organizationID string, teamID string, templateID string) error
}

// ShoutoutDataSvc is what team rituals need of it
type ShoutoutDataSvc interface {
	ShoutoutAudiences(ctx context.Context, userID string) ([]*thunderdome.ShoutoutAudience, error)
	ShoutoutPeople(ctx context.Context, userID string, audienceType string, audienceID string) ([]*thunderdome.ShoutoutUser, error)
	ShoutoutFeed(ctx context.Context, userID string, audienceType string, audienceID string, valueID string, aboutMe bool, limit int, offset int) ([]*thunderdome.Shoutout, int, error)
	ShoutoutCreate(ctx context.Context, userID string, audienceType string, audienceID string, recipientIDs []string, message string, valueIDs []string) (string, error)
	CompanyValues(ctx context.Context, orgID string) ([]*thunderdome.CompanyValue, error)
	CompanyValueCreate(ctx context.Context, orgID string, name string) (*thunderdome.CompanyValue, error)
	CompanyValueUpdate(ctx context.Context, orgID string, valueID string, name string) error
	CompanyValueDelete(ctx context.Context, orgID string, valueID string) error
	ShoutoutDelete(ctx context.Context, userID string, shoutoutID string) error
	ShoutoutSetHidden(ctx context.Context, userID string, shoutoutID string, hidden bool) error
	ShoutoutReact(ctx context.Context, userID string, shoutoutID string, reaction string) error
	ShoutoutUnreact(ctx context.Context, userID string, shoutoutID string, reactionID string) error
}

// AgreementDataSvc is what team rituals need of it
type AgreementDataSvc interface {
	AgreementGet(ctx context.Context, teamID string) (*thunderdome.TeamAgreement, error)
	AgreementVersions(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.AgreementVersion, int, error)
	AgreementSave(ctx context.Context, teamID string, userID string, in thunderdome.AgreementInput) (*thunderdome.TeamAgreement, error)
	AgreementAcknowledge(ctx context.Context, teamID string, userID string, version int) error
	AgreementSetSettings(ctx context.Context, teamID string, settings thunderdome.AgreementSettings) error
	AgreementReview(ctx context.Context, teamID string, userID string) error
}

// TeamDataSvc is what team rituals need of it
type TeamDataSvc interface {
	TeamGetByID(ctx context.Context, teamID string) (*thunderdome.Team, error)
	TeamActiveUserList(ctx context.Context, teamID string, limit int) ([]*thunderdome.TeamUser, error)
}

// WorkItemDataSvc is what team rituals need of it
type WorkItemDataSvc interface {
	TeamSprintSummaries(ctx context.Context, viewer thunderdome.ItemViewer, teamID string) ([]*thunderdome.TeamSprintSummary, error)
	GetLinkedItems(ctx context.Context, viewer thunderdome.ItemViewer, itemIDs []string) (map[string]*thunderdome.LinkedItem, error)
}

// EmailService is what team rituals need of it
type EmailService interface {
	SendHealthCheckInvite(userName string, userEmail string, teamName string, healthCheckName string, deadline time.Time, teamID string, healthCheckID string) error
}
