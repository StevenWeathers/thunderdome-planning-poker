package azuredevops

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// the token as it is sent: a personal access token is the password of basic authentication, with no user name
	basicToken = "Basic OnNlY3JldA=="
	fileGUID   = "11111111-2222-3333-4444-555555555555"
)

// serve starts an organization that answers each path with what is given for it, at the address a person gives for it
func serve(t *testing.T, answers map[string]http.HandlerFunc) (*client, *httptest.Server) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, basicToken, r.Header.Get("Authorization"), r.URL.Path)
		assert.Empty(t, r.URL.Query().Get("access_token"), "the token is never part of an address")
		assert.NotEmpty(t, r.URL.Query().Get("api-version"), r.URL.Path)
		if answer, ok := answers[r.URL.Path]; ok {
			answer(w, r)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)

	opened, err := Provider{RateWait: time.Millisecond}.Open(
		thunderdome.Connection{BaseURL: server.URL + "/acme"}, integration.StaticToken("secret"), server.Client())
	require.NoError(t, err)

	return opened.(*client), server
}

func answer(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}
}

func TestOpenTakesTheAddressOfAnOrganization(t *testing.T) {
	for _, address := range []string{
		"https://dev.azure.com/acme", "https://dev.azure.com/acme/", "https://acme.visualstudio.com",
		"http://tfs.internal/tfs/DefaultCollection", "https://dev.azure.com/acme/_apis",
	} {
		_, err := Provider{}.Open(thunderdome.Connection{BaseURL: address}, integration.StaticToken("t"), http.DefaultClient)
		assert.NoError(t, err, address)
	}
	for _, address := range []string{
		"", "dev.azure.com/acme", "ftp://dev.azure.com/acme", "https://user:pw@dev.azure.com/acme",
		"https://dev.azure.com/acme?x=1", "https://dev.azure.com/acme#top",
	} {
		_, err := Provider{}.Open(thunderdome.Connection{BaseURL: address}, integration.StaticToken("t"), http.DefaultClient)
		assert.ErrorIs(t, err, thunderdome.ErrConnectionAddressInvalid, address)
	}
}

func TestDescriptorIsReadOnly(t *testing.T) {
	d := Provider{}.Descriptor()
	assert.Equal(t, "azure_devops", d.ID)
	assert.True(t, d.ReadOnly)
	assert.False(t, d.RequiresHTTPS, "a Server may be served over HTTP")
}

func TestTokensThatCannotBeSent(t *testing.T) {
	for _, token := range []string{"", "has space", "has\nline", `has"quote`} {
		c := &client{site: &url.URL{Scheme: "https", Host: "x"}, credentials: integration.StaticToken(token)}
		_, err := c.authorization(context.Background())
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized, token)
	}
}

func TestVerify(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/acme/_apis/connectionData": answer(`{"authenticatedUser": {"id": "abc-1", "providerDisplayName": "Ada Lovelace"}}`),
	})
	account, err := c.Verify(context.Background())
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ExternalAccount{ID: "abc-1", Name: "Ada Lovelace"}, account)
}

func TestVerifyRefusesWhatIsNotAcceptedAsAToken(t *testing.T) {
	signIn := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusNonAuthoritativeInfo)
		_, _ = w.Write([]byte("<html>Sign in</html>"))
	}
	for name, handler := range map[string]http.HandlerFunc{
		"a sign in page":    signIn,
		"nobody":            answer(`{"authenticatedUser": {"id": "00000000-0000-0000-0000-000000000000"}}`),
		"a refusal":         func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) },
		"a web page as 200": func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Content-Type", "text/html") },
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := serve(t, map[string]http.HandlerFunc{"/acme/_apis/connectionData": handler})
			_, err := c.Verify(context.Background())
			assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
		})
	}
}

func TestProjectsOfferTheAreasUnderThem(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/acme/_apis/projects": answer(`{"value": [{"name": "Web"}, {"name": "Bad;Name"}, {"name": "Api"}]}`),
		"/acme/Web/_apis/wit/classificationnodes/areas": answer(`{"name": "Web", "children": [
			{"name": "Checkout"}, {"name": "Account"}]}`),
		"/acme/Api/_apis/wit/classificationnodes/areas": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		},
	})

	found, err := c.Projects(context.Background(), "")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{
		{Key: "Api", Name: "Api"},
		{Key: "Web", Name: "Web"},
		{Key: `Web\Account`, Name: "Web / Account"},
		{Key: `Web\Checkout`, Name: "Web / Checkout"},
	}, found)

	found, err = c.Projects(context.Background(), "we")
	require.NoError(t, err)
	assert.Len(t, found, 3, "only what the name has in it")
}

func TestValidContainerKey(t *testing.T) {
	c := &client{}
	for _, key := range []string{"Web", "My Project", `Web\Checkout`, `Web\Checkout\Cart (new)`, "Équipe 2"} {
		assert.True(t, c.ValidContainerKey(key), key)
	}
	for _, key := range []string{
		"", `\`, `Web\`, `Web\\Checkout`, "Web' OR 1=1 --", "Web;Drop", "a/b", "Web\nx", "../x", strings.Repeat("a", 65),
		`Web\Checkout"`, `Web\<script>`,
	} {
		assert.False(t, c.ValidContainerKey(key), key)
	}
}

const firstItem = `{
	"id": 7, "_links": {"html": {"href": "https://dev.azure.com/acme/Web/_workitems/edit/7"}},
	"fields": {
		"System.TeamProject": "Web", "System.WorkItemType": "User Story", "System.State": "Active",
		"System.Title": "  Pay by card ", "System.CreatedDate": "2024-03-01T10:00:00Z", "System.ChangedDate": "2024-03-05T10:00:00Z",
		"System.CreatedBy": {"id": "u-1", "displayName": "Grace", "uniqueName": "grace@example.com"},
		"System.AssignedTo": {"id": "u-2", "displayName": "Ada", "uniqueName": "ada@example.com"},
		"System.Tags": "payments; Q2 ; payments",
		"System.AreaPath": "Web\\Checkout", "System.IterationPath": "Web\\Sprint 1",
		"System.Description": "<div>As a buyer</div><img src=\"https://dev.azure.com/acme/pid/_apis/wit/attachments/` + fileGUID + `?fileName=a.png\">",
		"Microsoft.VSTS.Common.AcceptanceCriteria": "<ul><li>It charges</li></ul>",
		"Microsoft.VSTS.Common.Priority": 2, "Microsoft.VSTS.Scheduling.StoryPoints": 5,
		"Microsoft.VSTS.Scheduling.StartDate": "2024-03-02T00:00:00Z", "Microsoft.VSTS.Scheduling.TargetDate": "2024-03-20T00:00:00Z",
		"Microsoft.VSTS.Scheduling.OriginalEstimate": 8, "Custom.CustomerImpact": "<p>High</p>", "Custom.Flagged": true,
		"System.CommentCount": 2
	},
	"relations": [
		{"rel": "System.LinkTypes.Hierarchy-Reverse", "url": "https://dev.azure.com/acme/_apis/wit/workItems/3"},
		{"rel": "System.LinkTypes.Hierarchy-Forward", "url": "https://dev.azure.com/acme/_apis/wit/workItems/8"},
		{"rel": "System.LinkTypes.Related", "url": "https://dev.azure.com/acme/_apis/wit/workItems/9"},
		{"rel": "System.LinkTypes.Dependency-Forward", "url": "https://dev.azure.com/acme/_apis/wit/workItems/10"},
		{"rel": "System.LinkTypes.Dependency-Reverse", "url": "https://dev.azure.com/acme/_apis/wit/workItems/11"},
		{"rel": "System.LinkTypes.Duplicate-Forward", "url": "https://dev.azure.com/acme/_apis/wit/workItems/12"},
		{"rel": "ArtifactLink", "url": "vstfs:///Git/PullRequestId/x", "attributes": {"name": "Pull Request"}},
		{"rel": "Hyperlink", "url": "https://example.com/spec", "attributes": {"comment": "Spec"}},
		{"rel": "AttachedFile", "url": "https://dev.azure.com/acme/pid/_apis/wit/attachments/` + fileGUID + `",
			"attributes": {"name": "design.pdf", "resourceSize": 2048, "resourceCreatedDate": "2024-03-02T09:00:00Z"}},
		{"rel": "AttachedFile", "url": "https://evil.example/_apis/wit/attachments/` + fileGUID + `", "attributes": {"name": "x.pdf"}}
	]
}`

const secondItem = `{
	"id": 9, "fields": {
		"System.TeamProject": "Web", "System.WorkItemType": "Bug", "System.State": "Removed", "System.Title": "Gone",
		"System.CreatedDate": "2024-03-01T10:00:00Z", "System.ChangedDate": "2024-03-06T10:00:00Z",
		"System.AssignedTo": "Linus <linus@example.com>", "System.AreaPath": "Web",
		"System.IterationPath": "Web", "Microsoft.VSTS.TCM.ReproSteps": "Open it\n<b>crash</b>"
	}
}`

func wiql(t *testing.T, ids ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		var body struct{ Query string }
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Contains(t, body.Query, "[System.TeamProject] = 'Web'")
		assert.Contains(t, body.Query, "NOT IN ('Test Case'")
		items := make([]string, len(ids))
		for i, id := range ids {
			items[i] = `{"id": ` + id + `}`
		}
		answer(`{"workItems": [`+strings.Join(items, ",")+`]}`)(w, r)
	}
}

// the process's own states, and the iterations of the project with the dates of one in the past
func processAnswers() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"/acme/Web/_apis/wit/workitemtypes/User Story/states": answer(`{"value": [
			{"name": "New", "category": "Proposed"}, {"name": "Active", "category": "InProgress"},
			{"name": "Closed", "category": "Completed"}]}`),
		"/acme/Web/_apis/wit/workitemtypes/Bug/states": answer(`{"value": [
			{"name": "Resolved", "category": "Resolved"}, {"name": "Removed", "category": "Removed"}]}`),
		"/acme/Web/_apis/wit/classificationnodes/iterations": answer(`{"name": "Web", "children": [
			{"name": "Sprint 1", "identifier": "it-1", "attributes": {"startDate": "2024-03-01T00:00:00Z", "finishDate": "2024-03-14T00:00:00Z"}},
			{"name": "Sprint 2", "identifier": "it-2", "attributes": {"startDate": "2999-01-01T00:00:00Z", "finishDate": "2999-01-14T00:00:00Z"}}]}`),
		"/acme/_apis/wit/fields": answer(`{"value": [
			{"referenceName": "Custom.CustomerImpact", "name": "Customer Impact"},
			{"referenceName": "Microsoft.VSTS.Scheduling.OriginalEstimate", "name": "Original Estimate"}]}`),
	}
}

func TestExport(t *testing.T) {
	answers := processAnswers()
	answers["/acme/Web/_apis/wit/wiql"] = wiql(t, "7", "9")
	answers["/acme/_apis/wit/workitems"] = func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "7,9", r.URL.Query().Get("ids"))
		assert.Equal(t, "all", r.URL.Query().Get("$expand"))
		// the second is returned first, and a third was deleted
		own := strings.NewReplacer("https://dev.azure.com/acme", "https://"+r.Host+"/acme")
		answer(own.Replace(`{"value": [`+secondItem+`, null, `+firstItem+`]}`))(w, r)
	}
	answers["/acme/Web/_apis/wit/workItems/7/comments"] = func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, commentsVersion, r.URL.Query().Get("api-version"))
		answer(`{"comments": [
			{"id": 1, "text": "<div>Looks <a href=\"#\" data-vss-mention=\"x\">@Ada</a></div>", "createdBy": {"id": "u-2", "displayName": "Ada", "uniqueName": "ada@example.com"},
				"createdDate": "2024-03-02T10:00:00Z", "modifiedDate": "2024-03-03T10:00:00Z"},
			{"id": 2, "text": "<div></div>", "createdBy": {"id": "u-2"}, "createdDate": "2024-03-02T11:00:00Z"},
			{"id": 3, "text": "gone", "isDeleted": true}]}`)(w, r)
	}
	c, server := serve(t, answers)

	page, err := c.Export(context.Background(), "Web", "")
	require.NoError(t, err)
	assert.Empty(t, page.NextCursor, "fewer than a page")
	require.Len(t, page.Items, 2)

	story := page.Items[0]
	assert.Equal(t, "7", story.Key)
	assert.Equal(t, "7", story.ID)
	assert.Equal(t, server.URL+"/acme/Web/_workitems/edit/7", story.URL, "the address Azure DevOps gives")
	assert.Equal(t, "Pay by card", story.Title)
	assert.Equal(t, "User Story", story.Type)
	assert.False(t, story.IsSubTask)
	assert.Equal(t, "Active", story.Status)
	assert.Equal(t, thunderdome.ItemCategoryInProgress, story.StatusCategory)
	assert.Equal(t, "Priority 2", story.Priority)
	assert.Equal(t, 2, story.PriorityRank)
	assert.Equal(t, "5", story.StoryPoints)
	assert.Equal(t, []string{"payments", "Q2", "Checkout"}, story.Labels, "tags, then the area under the project")
	assert.Equal(t, "3", story.ParentKey)
	assert.Equal(t, &thunderdome.ImportPerson{ID: "u-2", Name: "Ada", Email: "ada@example.com"}, story.Assignee)
	assert.Equal(t, &thunderdome.ImportPerson{ID: "u-1", Name: "Grace", Email: "grace@example.com"}, story.Reporter)
	assert.Equal(t, time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC), story.StartDate)
	assert.Equal(t, time.Date(2024, 3, 20, 0, 0, 0, 0, time.UTC), story.DueDate)

	assert.Contains(t, story.DescriptionHTML, "<h3>Description</h3>")
	assert.Contains(t, story.DescriptionHTML, "<h3>Acceptance Criteria</h3>")
	assert.Contains(t, story.DescriptionHTML, "It charges")
	assert.NotContains(t, story.DescriptionHTML, "<img", "pictures are links, until they are copied")
	assert.Contains(t, story.DescriptionImagesHTML, "<img")
	assert.Equal(t, 1, story.Pictures)

	assert.Equal(t, []thunderdome.ImportLink{
		{Kind: "Related", Key: "9", Outward: true},
		{Kind: "Blocks", Key: "10", Outward: true},
		{Kind: "Blocks", Key: "11", Outward: false},
		{Kind: "Duplicate", Key: "12", Outward: true},
	}, story.Links)
	assert.Equal(t, []thunderdome.ImportWebLink{{URL: "https://example.com/spec", Title: "Spec"}}, story.WebLinks)
	require.Len(t, story.Attachments, 1, "an address of another site is not a file of this one")
	assert.Equal(t, fileGUID, story.Attachments[0].ID)
	assert.Equal(t, "design.pdf", story.Attachments[0].Name)
	assert.EqualValues(t, 2048, story.Attachments[0].Size)

	require.Len(t, story.Sprints, 1)
	assert.Equal(t, thunderdome.ImportSprint{
		ID: "it-1", Name: "Sprint 1", State: thunderdome.ImportSprintClosed,
		StartDate: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2024, 3, 14, 0, 0, 0, 0, time.UTC),
		CompleteDate: time.Date(2024, 3, 14, 0, 0, 0, 0, time.UTC),
	}, story.Sprints[0])

	assert.Equal(t, []thunderdome.ImportField{
		{Name: "Original Estimate", Value: "8"}, {Name: "Customer Impact", Value: "High"}, {Name: "Flagged", Value: "Yes"},
	}, story.Fields)

	require.Len(t, story.Comments, 1, "the empty one is counted, the deleted one is not")
	assert.Equal(t, 1, story.CommentsOver)
	assert.Equal(t, 1, story.CommentCount)
	assert.Contains(t, story.Comments[0].BodyHTML, "Looks")
	assert.NotContains(t, story.Comments[0].BodyHTML, `href="#"`)
	assert.Equal(t, "ada@example.com", story.Comments[0].Author.Email)
	assert.Equal(t, time.Date(2024, 3, 3, 10, 0, 0, 0, time.UTC), story.Comments[0].UpdatedAt)
	assert.Len(t, story.CommentAuthors, 1)

	bug := page.Items[1]
	assert.Equal(t, "Removed", bug.Status)
	assert.Equal(t, thunderdome.ItemCategoryDone, bug.StatusCategory)
	assert.True(t, thunderdome.StatusNameNotDelivered(bug.Status), "removed work was not delivered")
	assert.Equal(t, time.Date(2024, 3, 6, 10, 0, 0, 0, time.UTC), bug.ResolvedAt)
	assert.Empty(t, bug.Labels, "the project's own area is no label")
	assert.Empty(t, bug.Sprints)
	assert.Equal(t, "Linus", bug.Assignee.Name)
	assert.Equal(t, "linus@example.com", bug.Assignee.Email)
	assert.Contains(t, bug.DescriptionHTML, "<b>crash</b>")
	assert.NotContains(t, bug.DescriptionHTML, "<h3>", "one part has no heading")
	assert.Empty(t, bug.Fields)
}

func TestExportOfAnAreaAndOfLaterPages(t *testing.T) {
	var query string
	var queries atomic.Int32
	answers := processAnswers()
	answers["/acme/Web/_apis/wit/wiql"] = func(w http.ResponseWriter, r *http.Request) {
		queries.Add(1)
		var body struct{ Query string }
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		query = body.Query
		assert.Equal(t, "50", r.URL.Query().Get("$top"))
		ids := make([]string, 50)
		for i := range ids {
			ids[i] = `{"id": ` + string(rune('0'+i/10+1)) + string(rune('0'+i%10)) + `}`
		}
		answer(`{"workItems": [`+strings.Join(ids, ",")+`]}`)(w, r)
	}
	answers["/acme/_apis/wit/workitems"] = answer(`{"value": []}`)
	c, _ := serve(t, answers)

	page, err := c.Export(context.Background(), `Web\Checkout`, "40")
	require.NoError(t, err)
	assert.Contains(t, query, "[System.Id] > 40")
	assert.Contains(t, query, `[System.AreaPath] UNDER 'Web\Checkout'`)
	assert.Equal(t, "59", page.NextCursor, "a whole page has more after it, from the last ID")
}

func TestExportOfNothing(t *testing.T) {
	answers := processAnswers()
	answers["/acme/Web/_apis/wit/wiql"] = answer(`{"workItems": []}`)
	c, _ := serve(t, answers)

	page, err := c.Export(context.Background(), "Web", "99")
	require.NoError(t, err)
	assert.Empty(t, page.Items)
	assert.NotNil(t, page.Items)
	assert.Empty(t, page.NextCursor)
}

func TestExportRefusesWhatIsNotAProject(t *testing.T) {
	c, _ := serve(t, nil)
	for _, key := range []string{"", "Web' OR 1=1 --", "a/b"} {
		_, err := c.Export(context.Background(), key, "")
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, key)
	}
	for _, cursor := range []string{"x", "1; DROP", "-1", "12345678901234"} {
		_, err := c.Export(context.Background(), "Web", cursor)
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, cursor)
	}

	// a project there isn't, or none the token can see
	_, err := c.Export(context.Background(), "Web", "")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
}

func TestSubTasksAreTheSmallestKinds(t *testing.T) {
	assert.True(t, isSubTask("Task"))
	assert.True(t, isSubTask("Sub-task"))
	assert.False(t, isSubTask("Bug"))
	assert.False(t, isSubTask("Epic"))
}

func TestStateCategoryFallsBackToTheName(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{})
	// the process says nothing of the kind of work item
	category, err := c.stateCategory(context.Background(), "Web", "Odd", "Done")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ItemCategoryDone, category)
}

func TestWaitsOutTheRateLimit(t *testing.T) {
	var calls atomic.Int32
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/acme/_apis/connectionData": func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			answer(`{"authenticatedUser": {"id": "abc-1"}}`)(w, r)
		},
	})
	_, err := c.Verify(context.Background())
	require.NoError(t, err)
	assert.EqualValues(t, 2, calls.Load())
}

func TestGivesUpOnTheRateLimit(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/acme/_apis/connectionData": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "3600")
			w.WriteHeader(http.StatusTooManyRequests)
		},
	})
	_, err := c.Verify(context.Background())
	var limited *thunderdome.RateLimitedError
	require.ErrorAs(t, err, &limited)
	assert.Equal(t, time.Hour, limited.After)
}

func TestFetch(t *testing.T) {
	c, server := serve(t, map[string]http.HandlerFunc{
		"/acme/pid/_apis/wit/attachments/" + fileGUID: func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "true", r.URL.Query().Get("download"))
			assert.Empty(t, r.URL.Query().Get("fileName"), "only what is known to be needed is asked")
			_, _ = w.Write([]byte("filedata"))
		},
	})
	data, err := c.Fetch(context.Background(), server.URL+"/acme/pid/_apis/wit/attachments/"+fileGUID+"?fileName=a.png", 100)
	require.NoError(t, err)
	assert.Equal(t, "filedata", string(data))

	_, err = c.Fetch(context.Background(), server.URL+"/acme/pid/_apis/wit/attachments/"+fileGUID, 4)
	assert.ErrorIs(t, err, thunderdome.ErrFetchTooLarge)
}

func TestFetchOnlyFromTheOrganization(t *testing.T) {
	c, server := serve(t, nil)
	for _, address := range []string{
		"https://evil.example/acme/pid/_apis/wit/attachments/" + fileGUID,
		server.URL + "/other/pid/_apis/wit/attachments/" + fileGUID,
		server.URL + "/acme/pid/_apis/wit/workitems/7",
		server.URL + "/acme/pid/_apis/wit/attachments/not-a-guid",
		server.URL + "/acme/a/b/_apis/wit/attachments/" + fileGUID,
		strings.Replace(server.URL, "https://", "https://user@", 1) + "/acme/pid/_apis/wit/attachments/" + fileGUID,
	} {
		_, err := c.Fetch(context.Background(), address, 100)
		assert.ErrorIs(t, err, thunderdome.ErrFetchForeign, address)
	}
}

func TestFetchSaysWhatWentWrong(t *testing.T) {
	status := http.StatusOK
	contentType := "application/octet-stream"
	c, server := serve(t, map[string]http.HandlerFunc{
		"/acme/pid/_apis/wit/attachments/" + fileGUID: func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", contentType)
			w.WriteHeader(status)
			_, _ = io.WriteString(w, "x")
		},
	})
	address := server.URL + "/acme/pid/_apis/wit/attachments/" + fileGUID

	for name, tt := range map[string]struct {
		status      int
		contentType string
		want        error
	}{
		"gone":         {http.StatusNotFound, "text/plain", thunderdome.ErrFetchUnavailable},
		"sign in page": {http.StatusNonAuthoritativeInfo, "text/html", thunderdome.ErrConnectionUnauthorized},
		"html as 200":  {http.StatusOK, "text/html", thunderdome.ErrConnectionUnauthorized},
		"refused":      {http.StatusUnauthorized, "text/plain", thunderdome.ErrConnectionUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			status, contentType = tt.status, tt.contentType
			_, err := c.Fetch(context.Background(), address, 100)
			assert.ErrorIs(t, err, tt.want)
		})
	}

	status, contentType = http.StatusServiceUnavailable, "text/plain"
	_, err := c.Fetch(context.Background(), address, 100)
	assert.True(t, c.IsTemporary(err), "a busy server may be asked again")
	assert.False(t, c.IsTemporary(thunderdome.ErrFetchUnavailable))
	assert.True(t, c.IsTemporary(io.ErrUnexpectedEOF), "not reaching it at all may pass")
}

func TestPortableHTML(t *testing.T) {
	site, _ := url.Parse("https://dev.azure.com/acme")
	rendered := `<div>See <a href="/acme/Web/_workitems/edit/3">#3</a> and <a href="#top">top</a>` +
		`<script>alert(1)</script><img src="https://dev.azure.com/acme/p/_apis/wit/attachments/` + fileGUID + `" alt="shot">` +
		`<img src="https://elsewhere.example/x.png" alt="far"></div>`

	plain := portableHTML(rendered, site)
	assert.Contains(t, plain, `href="https://dev.azure.com/acme/Web/_workitems/edit/3"`)
	assert.NotContains(t, plain, "script")
	assert.NotContains(t, plain, "<img")
	assert.NotContains(t, plain, `href="#top"`)
	assert.Contains(t, plain, "and top")
	assert.Contains(t, plain, ">far</a>")

	withImages, n := imagesOf(rendered, site)
	assert.Equal(t, 1, n, "only a picture of the organization's own is copied")
	assert.Contains(t, withImages, `<img src="https://dev.azure.com/acme/p/_apis/wit/attachments/`+fileGUID+`" alt="shot"/>`)

	none, n := imagesOf("<p>no pictures</p>", site)
	assert.Empty(t, none)
	assert.Zero(t, n)
}
