package reviews

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ReviewCycleDataSvc keeps review cycles, and checks who they may pair
type ReviewCycleDataSvc interface {
	ReviewCycles(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, readerID string) ([]*thunderdome.ReviewCycle, error)
	ReviewCycle(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, readerID string) (*thunderdome.ReviewCycleDetail, error)
	ReviewCycleCreate(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, userID string, settings thunderdome.ReviewCycleSettings, content thunderdome.ReviewTemplateContent, templateID string, templateVersion int) (string, error)
	ReviewCycleDelete(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string) error
	ReviewCycleAddPairings(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, keys []thunderdome.ReviewPairingKey) error
	ReviewCycleRemovePairing(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, pairingID string) error
	ReviewParticipations(ctx context.Context, userID string) ([]*thunderdome.ReviewParticipation, error)
	ReviewCycleSetClosed(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, closed bool) error
	ReviewCycleReassign(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, pairingID string, reviewerID string) error
	Review(ctx context.Context, userID string, pairingID string) (*thunderdome.ReviewForm, error)
	ReviewSave(ctx context.Context, userID string, pairingID string, answers thunderdome.ReviewAnswers, submit bool, revision int) (int, error)
	ReviewPeers(ctx context.Context, userID string, cycleID string) (*thunderdome.ReviewPeers, error)
	ReviewPeerName(ctx context.Context, userID string, cycleID string, peerID string) error
	ReviewPeersApprove(ctx context.Context, userID string, cycleID string, subjectID string, peerIDs []string) error
	ReviewPeerWithdraw(ctx context.Context, userID string, cycleID string, subjectID string, peerID string) error
	ReviewResultsList(ctx context.Context, userID string) ([]*thunderdome.ReviewResultCycle, error)
	ReviewExport(ctx context.Context, userID string) ([]*thunderdome.ReviewExport, error)
	ReviewRatings(ctx context.Context, readerID string, cycleID string) (*thunderdome.ReviewRatings, error)
	ReviewResults(ctx context.Context, readerID string, cycleID string, subjectID string) (*thunderdome.ReviewResults, error)
	ReviewShare(ctx context.Context, userID string, cycleID string, subjectID string) error
	ReviewAcknowledge(ctx context.Context, userID string, cycleID string, response string) error
	ReviewCycleRelease(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string) error
	ReviewCycleReopen(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, pairingID string) error
	ProjectReviewParticipants(ctx context.Context, projectID string) (int, error)
	ProjectReviews(ctx context.Context, projectID string, readerID string) ([]*thunderdome.ReviewCycle, error)
	ProjectReview(ctx context.Context, projectID string, cycleID string, readerID string) (*thunderdome.ReviewCycleDetail, error)
	ProjectReviewCreate(ctx context.Context, projectID string, userID string, settings thunderdome.ReviewCycleSettings, anonymous bool, content thunderdome.ReviewTemplateContent, templateID string, templateVersion int) (string, error)
	ProjectReviewAddPairings(ctx context.Context, projectID string, cycleID string, actorID string, keys []thunderdome.ReviewPairingKey) error
	ReviewCycleSetHRReviewers(ctx context.Context, organizationID string, cycleID string, userIDs []string) error
}

// ReviewTemplateDataSvc keeps the review templates of organizations, departments and teams
type ReviewTemplateDataSvc interface {
	ReviewTemplates(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string) ([]*thunderdome.ReviewTemplate, error)
	ReviewTemplateCreate(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, userID string, content thunderdome.ReviewTemplateContent) (string, error)
	ReviewTemplateUpdate(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, templateID string, userID string, content thunderdome.ReviewTemplateContent) error
	ReviewTemplateDelete(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, templateID string) error
}

// CompetencyDataSvc keeps what organizations expect of the people in their roles
type CompetencyDataSvc interface {
	Organizations(ctx context.Context, userID string) ([]*thunderdome.CompetencyOrganization, error)
	Library(ctx context.Context, userID string, orgID string) (*thunderdome.CompetencyLibrary, error)
	Save(ctx context.Context, actorID string, orgID string, competencyID string, input thunderdome.CompetencyInput) error
	Delete(ctx context.Context, actorID string, orgID string, competencyID string) error
	SetExpected(ctx context.Context, actorID string, orgID string, departmentID string, roleID string,
		expected []thunderdome.CompetencyExpectation) error
}

// GrowthDataSvc keeps ratings and growth plans, deciding who sees and changes each
type GrowthDataSvc interface {
	Organizations(ctx context.Context, userID string) ([]*thunderdome.GrowthOrganization, error)
	People(ctx context.Context, readerID string, orgID string) ([]*thunderdome.GrowthPerson, error)
	Profile(ctx context.Context, readerID string, orgID string, userID string) (*thunderdome.GrowthProfile, error)
	Rate(ctx context.Context, actorID string, orgID string, userID string, competencyID string, level int) error
	AddAction(ctx context.Context, actorID string, orgID string, userID string,
		input thunderdome.GrowthActionInput) error
	SetActionDone(ctx context.Context, actorID string, orgID string, userID string, actionID string, done bool) error
	DeleteAction(ctx context.Context, actorID string, orgID string, userID string, actionID string) error
}

// OneOnOneDataSvc keeps the 1:1s between two people, which only those two reach
type OneOnOneDataSvc interface {
	Organizations(ctx context.Context, userID string) ([]*thunderdome.OneOnOneOrganization, error)
	People(ctx context.Context, userID string, orgID string) ([]*thunderdome.OneOnOnePerson, error)
	List(ctx context.Context, userID string) ([]*thunderdome.OneOnOne, error)
	Get(ctx context.Context, userID string, id string) (*thunderdome.OneOnOneDetail, error)
	Create(ctx context.Context, userID string, orgID string, otherID string, frequency string, date string) (string, error)
	Accept(ctx context.Context, userID string, id string) error
	Refuse(ctx context.Context, userID string, id string) error
	SetFrequency(ctx context.Context, userID string, id string, frequency string) error
	AddMeeting(ctx context.Context, userID string, id string, date string) error
	SetMeetingDate(ctx context.Context, userID string, id string, meetingID string, date string) error
	CloseMeeting(ctx context.Context, userID string, id string, meetingID string) error
	AddItem(ctx context.Context, userID string, id string, meetingID string, input thunderdome.OneOnOneItemInput) error
	SetItemDone(ctx context.Context, userID string, id string, meetingID string, itemID string, done bool) error
	DeleteItem(ctx context.Context, userID string, id string, meetingID string, itemID string) error
	SaveNote(ctx context.Context, userID string, id string, meetingID string, content string) error
	TalkingPoints(ctx context.Context, userID string, id string) ([]*thunderdome.OneOnOneTalkingPoint, error)
}

// PrivateFeedbackDataSvc keeps private feedback and requests for it, and checks who may send and see them
type PrivateFeedbackDataSvc interface {
	PrivateFeedbackPeople(ctx context.Context, userID string) ([]*thunderdome.PrivateFeedbackUser, error)
	PrivateFeedbackSubjects(ctx context.Context, userID string) ([]*thunderdome.PrivateFeedbackSubject, error)
	PrivateFeedbackSend(ctx context.Context, userID string, recipientID string, message string, requestID string, share bool) (string, error)
	PrivateFeedbackList(ctx context.Context, userID string, box string, limit int, offset int) ([]*thunderdome.PrivateFeedback, int, error)
	PrivateFeedbackRead(ctx context.Context, userID string, feedbackID string) (*thunderdome.PrivateFeedback, error)
	PrivateFeedbackWithdraw(ctx context.Context, userID string, feedbackID string) error
	PrivateFeedbackRequestCreate(ctx context.Context, userID string, responderIDs []string, message string, aboutID string, organizationID string) error
	PrivateFeedbackRequests(ctx context.Context, userID string) (*thunderdome.PrivateFeedbackRequests, error)
	PrivateFeedbackRequestRemove(ctx context.Context, userID string, requestID string) error
}
