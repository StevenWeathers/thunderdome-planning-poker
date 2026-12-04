package http

import (
	"context"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// pokerImporter is what importing needs of the poker websocket service
type pokerImporter interface {
	CanAddStories(ctx context.Context, pokerID string, userID string) error
	AddImportedStories(ctx context.Context, pokerID string, userID string, stories []thunderdome.ImportedStory) error
}

type issueSearchRequestBody struct {
	Query string `json:"query" validate:"required,max=4000"`
	// Cursor is the previous page's nextCursor, empty for the first page
	Cursor string `json:"cursor" validate:"max=4000"`
}

type pokerImportRequestBody struct {
	ConnectionID string   `json:"connectionId" validate:"required,uuid"`
	IssueKeys    []string `json:"issueKeys" validate:"required,min=1,max=100,dive,required,max=250"`
	// IncludeImages copies the images of the descriptions into the game, which everyone in it can then see
	IncludeImages bool `json:"includeImages"`
}

// handleSearchConnectionIssues searches another tool with the user's own connection
//
//	@Summary		Search Connection Issues
//	@Description	search another tool's issues in its own query language, JQL for Jira, the issue search syntax for GitHub and a query string of filters for GitLab (such as project=group/project&state=opened), Forgejo (such as repo=owner/name&state=open) and Linear (such as team=ENG&state=open). API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string					true	"the user ID"
//	@Param			connectionId	path	string					true	"the connection ID"
//	@Param			search			body	issueSearchRequestBody	true	"search"
//	@Success		200				object	standardJsonResponse{data=thunderdome.IssuePage}
//	@Failure		400				object	standardJsonResponse{}
//	@Failure		404				object	standardJsonResponse{}
//	@Failure		500				object	standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/search [post]
func (s *Service) handleSearchConnectionIssues() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body issueSearchRequestBody
		if !s.validIDs(w, r, "userId", "connectionId") || !s.readConnectionBody(w, r, &body) {
			return
		}
		allowSlowCall(w)

		page, err := s.IntegrationSvc.Search(r.Context(), integrationActor(r.Context()), r.PathValue("connectionId"),
			body.Query, body.Cursor)
		if err != nil {
			s.connectionFailure(w, r, "handleSearchConnectionIssues", err)
			return
		}

		s.Success(w, r, http.StatusOK, page, nil)
	}
}

// handlePokerImport adds stories from issues of another tool to a game
//
//	@Summary		Import Poker Stories
//	@Description	add stories from another tool's issues, which are fetched with the facilitator's own connection.
//	@Description	API keys can't be used.
//	@Tags			poker
//	@Produce		json
//	@Param			battleId	path	string					true	"the poker game ID"
//	@Param			import		body	pokerImportRequestBody	true	"the connection and issue keys"
//	@Success		200			object	standardJsonResponse{}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		403			object	standardJsonResponse{}
//	@Failure		500			object	standardJsonResponse{}
//	@Router			/battles/{battleId}/imports [post]
func (s *Service) handlePokerImport(games pokerImporter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var body pokerImportRequestBody
		if !s.validIDs(w, r, "battleId") || !s.readConnectionBody(w, r, &body) {
			return
		}
		gameID := r.PathValue("battleId")
		actor := integrationActor(ctx)

		// before the other tool is called
		if err := games.CanAddStories(ctx, gameID, actor.UserID); err != nil {
			s.Logger.Ctx(ctx).Warn("handlePokerImport refused", zap.Error(err), zap.String("poker_id", gameID),
				zap.String("session_user_id", actor.UserID))
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
			return
		}
		allowSlowCall(w)

		conn, issues, err := s.IntegrationSvc.Issues(ctx, actor, body.ConnectionID, body.IssueKeys)
		if err != nil {
			s.connectionFailure(w, r, "handlePokerImport", err)
			return
		}

		copyImages := body.IncludeImages && s.Config.FeatureStoryImageImport
		stories := importedStories(conn, issues, actor.UserID, copyImages)
		if err := games.AddImportedStories(ctx, gameID, actor.UserID, stories); err != nil {
			s.Logger.Ctx(ctx).Error("handlePokerImport error", zap.Error(err), zap.String("poker_id", gameID),
				zap.String("session_user_id", actor.UserID), zap.String("connection_id", conn.ID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		if copyImages {
			s.IntegrationSvc.WakeJobs()
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// importedStories turns fetched issues into stories, noting the site each came from. Images are copied for those that
// have some, once the story is made.
func importedStories(conn thunderdome.Connection, issues []thunderdome.ExternalIssue, userID string, copyImages bool,
) []thunderdome.ImportedStory {
	// connections moved from jira-instances hold the address as it was typed
	site, err := integration.NormalizeAddress(conn.BaseURL, false)
	if err != nil {
		site = strings.TrimRight(conn.BaseURL, "/")
	}

	stories := make([]thunderdome.ImportedStory, 0, len(issues))
	for _, issue := range issues {
		story := thunderdome.ImportedStory{
			Name: issue.Title, Type: pokerStoryType(issue.Type), Priority: pokerStoryPriority(issue.Priority),
			Description: issue.DescriptionHTML,
			Source: thunderdome.ExternalRef{
				Provider: conn.Provider, BaseURL: site, ContainerKey: issue.ContainerKey,
				ExternalID: issue.ID, ExternalKey: issue.Key, URL: issue.URL,
			},
		}
		if copyImages && issue.ImageHTML != "" {
			story.Images = &thunderdome.StoryImageCopy{UserID: userID, ConnectionID: conn.ID, HTML: issue.ImageHTML}
		}
		stories = append(stories, story)
	}

	return stories
}

// pokerStoryType is the Poker Planning type matching a tool's, Story when there is none
func pokerStoryType(name string) string {
	if matched, ok := map[string]string{
		"story": "Story", "bug": "Bug", "spike": "Spike", "epic": "Epic", "task": "Task",
		"sub-task": "Subtask", "subtask": "Subtask",
	}[strings.ToLower(name)]; ok {
		return matched
	}

	return "Story"
}

// pokerStoryPriority is the Poker Planning priority matching a tool's, 99 for none
func pokerStoryPriority(name string) int32 {
	if priority, ok := map[string]int32{
		"blocker": 1, "highest": 2, "high": 3, "medium": 4, "low": 5, "lowest": 6,
	}[strings.ToLower(name)]; ok {
		return priority
	}

	return 99
}
