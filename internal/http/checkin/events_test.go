package checkin

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type actorStub struct {
	CheckinDataSvc
	actor  string
	parent string
}

func (s *actorStub) CheckinCreate(_ context.Context, _ string, userID string, _, _, _, _, _ string, _ bool, _ *thunderdome.CheckinWorkItemRefs) error {
	s.actor = userID
	return nil
}

func (s *actorStub) CheckinUpdate(_ context.Context, _ string, userID string, _, _, _, _, _ string, _ bool, _ *thunderdome.CheckinWorkItemRefs) error {
	s.actor = userID
	return nil
}

func (s *actorStub) CheckinDelete(_ context.Context, _ string, userID string, _ string) error {
	s.actor = userID
	return nil
}

func (s *actorStub) CheckinComment(_ context.Context, _ string, _ string, userID string, _ string, parentID string) error {
	s.actor = userID
	s.parent = parentID
	return nil
}

func (s *actorStub) CheckinCommentReactionAdd(_ context.Context, _ string, _ string, userID string, _ string) error {
	s.actor = userID
	return nil
}

func (s *actorStub) CheckinCommentReactionDelete(_ context.Context, _ string, userID string, _ string) error {
	s.actor = userID
	return nil
}

func (s *actorStub) CheckinCommentEdit(_ context.Context, _ string, userID string, _ string, _ string) error {
	s.actor = userID
	return nil
}

func (s *actorStub) CheckinCommentDelete(_ context.Context, _ string, userID string, _ string) error {
	s.actor = userID
	return nil
}

func (s *actorStub) CheckinHelpOffer(_ context.Context, _ string, _ string, userID string) error {
	s.actor = userID
	return nil
}

func (s *actorStub) CheckinHelpWithdraw(_ context.Context, _ string, _ string, userID string) error {
	s.actor = userID
	return nil
}

func (s *actorStub) KudoUpdate(_ context.Context, _ string, userID string, _, _, _, _ string) (*thunderdome.TeamKudo, error) {
	s.actor = userID
	return nil, nil
}

func (s *actorStub) KudoDelete(_ context.Context, _ string, userID string, _ string) error {
	s.actor = userID
	return nil
}

func TestEventsActAsTheSender(t *testing.T) {
	stub := &actorStub{}
	s := &Service{CheckinService: stub}

	events := map[string]func(context.Context, string, string, string) (any, []byte, error, bool){
		"checkin_create":  s.CheckinCreate,
		"checkin_update":  s.CheckinUpdate,
		"checkin_delete":  s.CheckinDelete,
		"comment_create":  s.CommentCreate,
		"comment_update":  s.CommentUpdate,
		"comment_delete":  s.CommentDelete,
		"reaction_add":    s.CommentReactionAdd,
		"reaction_delete": s.CommentReactionDelete,
		"help_offer":      s.HelpOffer,
		"help_withdraw":   s.HelpWithdraw,
		"kudo_update":     s.KudoUpdate,
		"kudo_delete":     s.KudoDelete,
	}

	for name, event := range events {
		t.Run(name, func(t *testing.T) {
			stub.actor = ""

			_, _, err, _ := event(context.Background(), "team", "sender", `{"userId":"someone-else"}`)

			assert.NoError(t, err)
			assert.Equal(t, "sender", stub.actor)
		})
	}
}

func TestCommentCreateCarriesTheParent(t *testing.T) {
	stub := &actorStub{}
	s := &Service{CheckinService: stub}

	_, _, err, _ := s.CommentCreate(context.Background(), "team", "sender", `{"checkinId":"c","comment":"<p>hi</p>","parentId":"p1"}`)
	assert.NoError(t, err)
	assert.Equal(t, "p1", stub.parent)

	_, _, err, _ = s.CommentCreate(context.Background(), "team", "sender", `{"checkinId":"c","comment":"<p>hi</p>"}`)
	assert.NoError(t, err)
	assert.Equal(t, "", stub.parent)
}

func (s *actorStub) ParkingLotCreate(_ context.Context, _ string, userID string, in thunderdome.ParkingLotItemInput) (*thunderdome.ParkingLotItem, error) {
	s.actor = userID
	return &thunderdome.ParkingLotItem{Title: in.Title}, nil
}

func (s *actorStub) ParkingLotUpdate(_ context.Context, _ string, userID string, _ string, _ thunderdome.ParkingLotItemInput) (*thunderdome.ParkingLotItem, error) {
	s.actor = userID
	return &thunderdome.ParkingLotItem{}, nil
}

func (s *actorStub) ParkingLotSetStatus(_ context.Context, _ string, userID string, _ string, _ string, _ string) (*thunderdome.ParkingLotItem, error) {
	s.actor = userID
	return &thunderdome.ParkingLotItem{}, nil
}

func (s *actorStub) ParkingLotDelete(_ context.Context, _ string, userID string, _ string) error {
	s.actor = userID
	return nil
}

func TestParkingLotEventsActAsTheSender(t *testing.T) {
	stub := &actorStub{}
	s := &Service{CheckinService: stub}

	events := map[string]func(context.Context, string, string, string) (any, []byte, error, bool){
		"parking_lot_create": s.ParkingLotCreate,
		"parking_lot_update": s.ParkingLotUpdate,
		"parking_lot_status": s.ParkingLotStatus,
		"parking_lot_delete": s.ParkingLotDelete,
	}

	for name, event := range events {
		t.Run(name, func(t *testing.T) {
			stub.actor = ""

			_, msg, err, _ := event(context.Background(), "team", "sender", `{"title":"x","reporterId":"someone-else"}`)

			assert.NoError(t, err)
			assert.NotEmpty(t, msg)
			assert.Equal(t, "sender", stub.actor)
		})
	}
}

type parkingLotRecorder struct {
	CheckinDataSvc
	itemID string
	input  thunderdome.ParkingLotItemInput
	status string
	note   string
}

func (s *parkingLotRecorder) ParkingLotUpdate(_ context.Context, _ string, _ string, itemID string, in thunderdome.ParkingLotItemInput) (*thunderdome.ParkingLotItem, error) {
	s.itemID, s.input = itemID, in
	return &thunderdome.ParkingLotItem{}, nil
}

func (s *parkingLotRecorder) ParkingLotSetStatus(_ context.Context, _ string, _ string, itemID string, status string, note string) (*thunderdome.ParkingLotItem, error) {
	s.itemID, s.status, s.note = itemID, status, note
	return &thunderdome.ParkingLotItem{}, nil
}

func TestParkingLotEventsCarryTheRequest(t *testing.T) {
	stub := &parkingLotRecorder{}
	s := &Service{CheckinService: stub}

	_, _, err, _ := s.ParkingLotUpdate(context.Background(), "team", "sender",
		`{"itemId":"i1","title":"T","description":"<p>d</p>","ownerId":"o1","severity":"high","workItemId":"w1"}`)
	assert.NoError(t, err)
	assert.Equal(t, "i1", stub.itemID)
	assert.Equal(t, "T", stub.input.Title)
	assert.Equal(t, "<p>d</p>", stub.input.Description)
	assert.Equal(t, "o1", stub.input.OwnerID)
	assert.Equal(t, "high", stub.input.Severity)
	assert.Equal(t, "w1", *stub.input.WorkItemID)

	// a work item that isn't named is kept, which is not the same as one named empty
	_, _, err, _ = s.ParkingLotUpdate(context.Background(), "team", "sender", `{"itemId":"i1","title":"T"}`)
	assert.NoError(t, err)
	assert.Nil(t, stub.input.WorkItemID)
	_, _, err, _ = s.ParkingLotUpdate(context.Background(), "team", "sender", `{"itemId":"i1","title":"T","workItemId":""}`)
	assert.NoError(t, err)
	assert.Equal(t, "", *stub.input.WorkItemID)

	_, _, err, _ = s.ParkingLotStatus(context.Background(), "team", "sender", `{"itemId":"i2","status":"dropped","resolution":"no"}`)
	assert.NoError(t, err)
	assert.Equal(t, []string{"i2", "dropped", "no"}, []string{stub.itemID, stub.status, stub.note})
}
