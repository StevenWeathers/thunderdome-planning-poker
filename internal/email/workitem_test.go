package email

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestItemEmailSummary(t *testing.T) {
	tests := []struct {
		name string
		in   thunderdome.QueuedItemEmail
		want string
	}{
		{"assigned", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeItemAssigned, Actor: "Thor"},
			"Thor assigned you to a work item."},
		{"status", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeItemStatus, Actor: "Thor", Status: "Done"},
			"Thor changed the status of a work item you watch to Done."},
		{"sign-off asked", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeItemApprovalRequested, Actor: "Thor"},
			"Thor asked you to sign off a requirement."},
		{"sign-off decided", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeItemApprovalDecided, Actor: "Thor"},
			"Thor made a decision on the sign off of a requirement."},
		{"no actor", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeItemMentioned},
			"Someone mentioned you in a work item."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, itemEmailSummary(tt.in))
		})
	}
}

func TestRoadmapPath(t *testing.T) {
	tests := []struct {
		name string
		in   thunderdome.QueuedItemEmail
		want string
	}{
		{"project", thunderdome.QueuedItemEmail{RoadmapID: "r", OwnerProjectID: "p"}, "projects/p/roadmaps/r"},
		{"team of a department", thunderdome.QueuedItemEmail{RoadmapID: "r", OwnerTeamID: "t", OwnerDepartmentID: "d",
			OwnerOrgID: "o"}, "organization/o/department/d/team/t/roadmaps/r"},
		{"team of an organization", thunderdome.QueuedItemEmail{RoadmapID: "r", OwnerTeamID: "t", OwnerOrgID: "o"},
			"organization/o/team/t/roadmaps/r"},
		{"team", thunderdome.QueuedItemEmail{RoadmapID: "r", OwnerTeamID: "t"}, "team/t/roadmaps/r"},
		{"department", thunderdome.QueuedItemEmail{RoadmapID: "r", OwnerDepartmentID: "d", OwnerOrgID: "o"},
			"organization/o/department/d/roadmaps/r"},
		{"organization", thunderdome.QueuedItemEmail{RoadmapID: "r", OwnerOrgID: "o"}, "organization/o/roadmaps/r"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, roadmapPath(tt.in))
		})
	}
}

func TestWikiPagePath(t *testing.T) {
	tests := []struct {
		name string
		in   thunderdome.QueuedItemEmail
		want string
	}{
		{"project", thunderdome.QueuedItemEmail{PageID: "g", OwnerProjectID: "p"}, "projects/p/wiki/g"},
		{"team of a department", thunderdome.QueuedItemEmail{PageID: "g", OwnerTeamID: "t", OwnerDepartmentID: "d",
			OwnerOrgID: "o"}, "organization/o/department/d/team/t/wiki/g"},
		{"team of an organization", thunderdome.QueuedItemEmail{PageID: "g", OwnerTeamID: "t", OwnerOrgID: "o"},
			"organization/o/team/t/wiki/g"},
		{"team", thunderdome.QueuedItemEmail{PageID: "g", OwnerTeamID: "t"}, "team/t/wiki/g"},
		{"department", thunderdome.QueuedItemEmail{PageID: "g", OwnerDepartmentID: "d", OwnerOrgID: "o"},
			"organization/o/department/d/wiki/g"},
		{"organization", thunderdome.QueuedItemEmail{PageID: "g", OwnerOrgID: "o"}, "organization/o/wiki/g"},
		{"a question", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeWikiQuestionAnswered, PageID: "q",
			OwnerTeamID: "t"}, "team/t/wiki/questions?question=q"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, wikiPagePath(tt.in))
		})
	}
}

func TestStoryboardEmail(t *testing.T) {
	mention := thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeStoryboardMentioned, Actor: "Thor"}
	reply := thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeStoryboardReply}

	assert.Equal(t, "Thor mentioned you in a storyboard story comment.", storyboardEmailSummary(mention))
	assert.Equal(t, "Someone replied to your comment on a storyboard story.", storyboardEmailSummary(reply))

	assert.Equal(t, "storyboard/b?story=s", storyboardPath(thunderdome.QueuedItemEmail{StoryboardID: "b", StoryID: "s"}))
	assert.Equal(t, "storyboard/b", storyboardPath(thunderdome.QueuedItemEmail{StoryboardID: "b"}))
}

func TestRetroPath(t *testing.T) {
	tests := []struct {
		name string
		in   thunderdome.QueuedItemEmail
		want string
	}{
		{"feedback item", thunderdome.QueuedItemEmail{RetroID: "r", RetroItemID: "i"}, "retro/r?item=i"},
		{"action item", thunderdome.QueuedItemEmail{RetroID: "r", RetroActionID: "a"}, "retro/r?action=a"},
		{"an old notification", thunderdome.QueuedItemEmail{RetroID: "r"}, "retro/r"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, retroPath(tt.in))
		})
	}
}

func TestCheckinPath(t *testing.T) {
	tests := []struct {
		name string
		in   thunderdome.QueuedItemEmail
		want string
	}{
		{"team", thunderdome.QueuedItemEmail{CheckinTeamID: "t", CheckinID: "c", CheckinDate: "2026-12-01"},
			"team/t/checkin?checkin=c&date=2026-12-01"},
		{"team of an organization",
			thunderdome.QueuedItemEmail{CheckinTeamID: "t", OwnerOrgID: "o", CheckinID: "c", CheckinDate: "2026-12-01"},
			"organization/o/team/t/checkin?checkin=c&date=2026-12-01"},
		{"team of a department",
			thunderdome.QueuedItemEmail{
				CheckinTeamID: "t", OwnerOrgID: "o", OwnerDepartmentID: "d", CheckinID: "c", CheckinDate: "2026-12-01",
			},
			"organization/o/department/d/team/t/checkin?checkin=c&date=2026-12-01"},
		{"an old notification", thunderdome.QueuedItemEmail{CheckinTeamID: "t"}, "team/t/checkin"},
		{"without the day", thunderdome.QueuedItemEmail{CheckinTeamID: "t", CheckinID: "c"}, "team/t/checkin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, checkinPath(tt.in))
		})
	}
}

func TestCheckinEmailSummary(t *testing.T) {
	tests := []struct {
		name string
		in   thunderdome.QueuedItemEmail
		want string
	}{
		{"a mention", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeCheckinMentioned, Actor: "Ana"},
			"Ana mentioned you in a team check-in comment."},
		{"a reply", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeCheckinReply, Actor: "Ana"},
			"Ana replied to your comment on a team check-in."},
		{"an offer of help", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeCheckinHelpOffered, Actor: "Ana"},
			"Ana offered to help with your blocker on a team check-in."},
		{"an assigned parking lot item", thunderdome.QueuedItemEmail{
			Type: thunderdome.NotificationTypeCheckinParkingAssigned, Actor: "Ana"},
			"Ana assigned you a parking lot item on a team check-in page."},
		{"an unknown actor", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeCheckinParkingAssigned},
			"Someone assigned you a parking lot item on a team check-in page."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, checkinEmailSummary(tt.in))
		})
	}
}

func TestWikiWatchEmail(t *testing.T) {
	s := &Service{Config: &Config{AppURL: "https://example.com/"}}
	for _, kind := range []string{
		thunderdome.NotificationTypeWikiPageUpdated, thunderdome.NotificationTypeWikiPageCommented,
		thunderdome.NotificationTypeWikiPageMoved, thunderdome.NotificationTypeWikiPageDeleted,
		thunderdome.NotificationTypeWikiPageReviewDue, thunderdome.NotificationTypeWikiPageVerifyExpiring,
		thunderdome.NotificationTypeWikiPageVerifyExpired,
	} {
		t.Run(kind, func(t *testing.T) {
			// with mail turned off the email is built and nothing is sent
			err := s.sendWikiNotification(thunderdome.QueuedItemEmail{
				Type: kind, UserName: "A", UserEmail: "a@example.com", PageID: "g", PageTitle: "Plans", OwnerOrgID: "o",
			})
			assert.NoError(t, err)
		})
	}
}
