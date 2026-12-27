package mcpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The people tools only read. They ask the routes the app uses, so visibility, the organization's switches, hidden
// profile sections and disabled members follow the app, and they pass on only the fields named here, which leaves out
// contact details and anything derived from an email address.

// mcpMaxSourceBytes is the most read from a route whose response is narrowed down before the agent gets it
const mcpMaxSourceBytes = 16 << 20

type mcpFindPeopleInput struct {
	OrganizationID string `json:"organizationId" jsonschema:"the organization ID, from list_organizations"`
	Search         string `json:"search,omitempty" jsonschema:"words in the name, title, role or skills"`
	Skill          string `json:"skill,omitempty" jsonschema:"only people with exactly this skill"`
	Level          string `json:"level,omitempty" jsonschema:"only people at beginner, intermediate, advanced or expert level or higher, in skill when given"`
	Mentor         bool   `json:"mentor,omitempty" jsonschema:"only people happy to mentor, in skill when given"`
	RoleID         string `json:"roleId,omitempty" jsonschema:"only people with this role, from get_people_filters"`
	DepartmentID   string `json:"departmentId,omitempty" jsonschema:"only people in this department"`
	TeamID         string `json:"teamId,omitempty" jsonschema:"only people on this team"`
	Limit          int    `json:"limit,omitempty" jsonschema:"most people to return, defaults to 20"`
	Offset         int    `json:"offset,omitempty" jsonschema:"people to skip"`
}

type mcpPersonInput struct {
	OrganizationID string `json:"organizationId" jsonschema:"the organization ID, from list_organizations"`
	UserID         string `json:"userId" jsonschema:"the person's user ID, from find_people"`
}

type mcpPerson struct {
	UserID           string                      `json:"userId"`
	Name             string                      `json:"name"`
	Title            string                      `json:"title,omitempty"`
	OrganizationRole string                      `json:"organizationRole,omitempty"`
	Skills           []string                    `json:"skills"`
	Teams            []thunderdome.DirectoryTeam `json:"teams"`
}

type mcpPersonLink struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	Role   string `json:"role,omitempty"`
	// Kind is reporting or support
	Kind    string `json:"kind"`
	Primary bool   `json:"primary"`
}

type mcpPersonSkill struct {
	Name     string `json:"name"`
	Category string `json:"category,omitempty"`
	Level    string `json:"level,omitempty"`
	Mentor   bool   `json:"mentor"`
	// Learning is a skill they want to learn rather than one they have
	Learning bool `json:"learning"`
	// Pending awaits an admin's approval, Retired is no longer in the catalog
	Pending bool `json:"pending,omitempty"`
	Retired bool `json:"retired,omitempty"`
}

type mcpPersonDetail struct {
	UserID string                      `json:"userId"`
	Name   string                      `json:"name"`
	Title  string                      `json:"title,omitempty"`
	Teams  []thunderdome.DirectoryTeam `json:"teams"`
	// Roles, Leads and Reports are left out while the organization has roles and reporting lines switched off
	Roles   *[]string        `json:"roles,omitempty"`
	Leads   *[]mcpPersonLink `json:"leads,omitempty"`
	Reports *[]mcpPersonLink `json:"reports,omitempty"`
	// Skills is left out while the organization has profiles switched off, and for someone on one of its teams who
	// doesn't belong to it
	Skills *[]mcpPersonSkill `json:"skills,omitempty"`
}

// getData reads a route into the data of its response
func (c *mcpCaller) getData(ctx context.Context, path string, query url.Values, data any) (*web.Pagination, error) {
	return c.getDataUpTo(ctx, mcpMaxSourceBytes, path, query, data)
}

// getDataUpTo is getData for a route that may answer with more
func (c *mcpCaller) getDataUpTo(
	ctx context.Context, limit int, path string, query url.Values, data any,
) (*web.Pagination, error) {
	response, err := c.callUpTo(ctx, limit, http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	envelope := struct {
		Data any             `json:"data"`
		Meta *web.Pagination `json:"meta"`
	}{Data: data}
	if err := json.Unmarshal([]byte(response), &envelope); err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return envelope.Meta, nil
}

// mcpRefused reports whether a route refused with this error code
func mcpRefused(err error, code error) bool {
	return err != nil && strings.HasPrefix(err.Error(), code.Error()+" ")
}

func mcpJSON(value any) (*mcp.CallToolResult, any, error) {
	response, err := json.Marshal(value)
	if err == nil && len(response) > mcpMaxResponseBytes {
		err = errMCPTooLarge
	}

	return mcpText(string(response), err)
}

func (c *mcpCaller) findPeople(ctx context.Context, in mcpFindPeopleInput) (*mcp.CallToolResult, any, error) {
	query := pageQuery(in.Limit, in.Offset)
	for name, value := range map[string]string{
		"search": strings.TrimSpace(in.Search), "skill": strings.TrimSpace(in.Skill), "level": in.Level,
		"role": in.RoleID, "department": in.DepartmentID, "team": in.TeamID,
	} {
		if value != "" {
			query.Set(name, value)
		}
	}
	if in.Mentor {
		query.Set("mentor", "true")
	}

	var entries []*thunderdome.DirectoryEntry
	meta, err := c.getData(ctx, "/organizations/"+url.PathEscape(in.OrganizationID)+"/directory", query, &entries)
	if err != nil {
		return nil, nil, err
	}
	result := struct {
		People []mcpPerson `json:"people"`
		Total  int         `json:"total"`
	}{People: make([]mcpPerson, 0, len(entries))}
	for _, e := range entries {
		result.People = append(result.People, mcpPerson{
			UserID: e.ID, Name: e.Name, Title: e.Title, OrganizationRole: e.OrgRole, Skills: e.Skills, Teams: e.Teams,
		})
	}
	if meta != nil {
		result.Total = meta.Count
	}

	return mcpJSON(result)
}

func (c *mcpCaller) getPerson(ctx context.Context, in mcpPersonInput) (*mcp.CallToolResult, any, error) {
	if in.UserID == "" {
		return nil, nil, errors.New("userId is needed")
	}
	orgPath := "/organizations/" + url.PathEscape(in.OrganizationID)

	// the directory lists only active members, so it settles who may be shown at all
	var entries []*thunderdome.DirectoryEntry
	if _, err := c.getData(ctx, orgPath+"/directory", url.Values{"user": {in.UserID}}, &entries); err != nil {
		return nil, nil, err
	}
	if len(entries) != 1 || entries[0].ID != in.UserID {
		return nil, nil, errors.New("PERSON_NOT_FOUND")
	}
	person := mcpPersonDetail{
		UserID: entries[0].ID, Name: entries[0].Name, Title: entries[0].Title, Teams: entries[0].Teams,
	}

	var links []*thunderdome.OrganizationReportingLink
	_, err := c.getData(ctx, orgPath+"/reporting-links", nil, &links)
	switch {
	case mcpRefused(err, thunderdome.ErrOrganizationStructureDisabled):
	case err != nil:
		return nil, nil, err
	default:
		leads, reports := make([]mcpPersonLink, 0), make([]mcpPersonLink, 0)
		for _, l := range links {
			// those who manage members are also given the lines of disabled ones
			if l.UserDisabled || l.LeadDisabled {
				continue
			}
			link := mcpPersonLink{Role: l.RoleName, Kind: l.RoleKind, Primary: l.IsPrimary}
			switch in.UserID {
			case l.UserID:
				link.UserID, link.Name = l.LeadID, l.LeadName
				leads = append(leads, link)
			case l.LeadID:
				link.UserID, link.Name = l.UserID, l.UserName
				reports = append(reports, link)
			}
		}

		var held []*thunderdome.OrganizationUserRole
		if _, err := c.getData(ctx, orgPath+"/user-roles", nil, &held); err != nil {
			return nil, nil, err
		}
		roles := make([]string, 0)
		for _, r := range held {
			if r.UserID != in.UserID {
				continue
			}
			if r.IsPrimary {
				roles = append([]string{r.Name}, roles...)
			} else {
				roles = append(roles, r.Name)
			}
		}
		person.Roles, person.Leads, person.Reports = &roles, &leads, &reports
	}

	var profile thunderdome.MemberProfile
	_, err = c.getData(ctx, orgPath+"/users/"+url.PathEscape(in.UserID)+"/profile", nil, &profile)
	switch {
	case mcpRefused(err, thunderdome.ErrOrganizationProfilesDisabled),
		mcpRefused(err, thunderdome.ErrOrganizationMemberNotFound):
	case err != nil:
		return nil, nil, err
	default:
		skills := make([]mcpPersonSkill, 0, len(profile.SkillEntries))
		for _, s := range profile.SkillEntries {
			skills = append(skills, mcpPersonSkill{
				Name: s.Name, Category: s.Category, Level: s.Level, Mentor: s.Mentor, Learning: s.Learning,
				Pending: s.Pending, Retired: s.Retired,
			})
		}
		person.Skills = &skills
	}

	return mcpJSON(person)
}

// getPeopleFilters passes on what find_people can be narrowed by, not the certifications the app also filters by
func (c *mcpCaller) getPeopleFilters(ctx context.Context, in mcpOrganizationInput) (*mcp.CallToolResult, any, error) {
	var options thunderdome.DirectoryFilterOptions
	path := "/organizations/" + url.PathEscape(in.OrganizationID) + "/directory/filters"
	if _, err := c.getData(ctx, path, nil, &options); err != nil {
		return nil, nil, err
	}

	return mcpJSON(map[string][]thunderdome.DirectoryTeam{
		"roles": options.Roles, "departments": options.Departments, "teams": options.Teams,
	})
}

// addPeopleTools adds the read only tools for the people of an organization
func (c *mcpCaller) addPeopleTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_people_filters",
		Description: "Get an organization's roles, departments and teams with their IDs, to narrow find_people by",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpOrganizationInput) (*mcp.CallToolResult, any, error) {
		return c.getPeopleFilters(ctx, in)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "find_people",
		Description: "Find people in an organization by name, skill, skill level or role, such as who knows Kubernetes " +
			"or who could mentor in it",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpFindPeopleInput) (*mcp.CallToolResult, any, error) {
		return c.findPeople(ctx, in)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_person",
		Description: "Get one person of an organization: title, roles, who leads them, who reports to them and their " +
			"skills. The organization may limit whose reporting lines the person can see, so an empty list doesn't " +
			"mean there are none",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpPersonInput) (*mcp.CallToolResult, any, error) {
		return c.getPerson(ctx, in)
	})
}
