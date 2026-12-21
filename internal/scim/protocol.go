package scim

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Schemas of SCIM 2.0 resources and messages
const (
	SchemaUser           = "urn:ietf:params:scim:schemas:core:2.0:User"
	SchemaEnterpriseUser = "urn:ietf:params:scim:schemas:extension:enterprise:2.0:User"
	SchemaList           = "urn:ietf:params:scim:api:messages:2.0:ListResponse"
	SchemaError          = "urn:ietf:params:scim:api:messages:2.0:Error"
)

// Email is one of a user's addresses
type Email struct {
	Value   string `json:"value"`
	Type    string `json:"type,omitempty"`
	Primary bool   `json:"primary,omitempty"`
} //	@name	scim.Email

// Name is a user's name
type Name struct {
	GivenName  string `json:"givenName,omitempty"`
	FamilyName string `json:"familyName,omitempty"`
	Formatted  string `json:"formatted,omitempty"`
} //	@name	scim.Name

// Manager references the SCIM user someone reports to
type Manager struct {
	Value string `json:"value"`
} //	@name	scim.Manager

// UnmarshalJSON takes a manager given as their ID alone, as some providers patch it
func (m *Manager) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &m.Value); err == nil {
		return nil
	}
	type object Manager

	return json.Unmarshal(data, (*object)(m))
}

// Enterprise is the enterprise extension of a user
type Enterprise struct {
	Department string   `json:"department,omitempty"`
	Manager    *Manager `json:"manager,omitempty"`
} //	@name	scim.Enterprise

// Meta describes a resource
type Meta struct {
	ResourceType string     `json:"resourceType"`
	Created      *time.Time `json:"created,omitempty"`
	LastModified *time.Time `json:"lastModified,omitempty"`
	Location     string     `json:"location,omitempty"`
} //	@name	scim.Meta

// boolean is a flag some providers send as a string
type boolean bool

func (b *boolean) UnmarshalJSON(data []byte) error {
	switch strings.ToLower(strings.Trim(string(data), `"`)) {
	case "true":
		*b = true
	case "false":
		*b = false
	default:
		return fmt.Errorf("%w: %s is not a boolean", thunderdome.ErrSCIMInvalidValue, data)
	}

	return nil
}

// User is a SCIM user resource
type User struct {
	Schemas     []string    `json:"schemas"`
	ID          string      `json:"id,omitempty"`
	ExternalID  string      `json:"externalId,omitempty"`
	UserName    string      `json:"userName"`
	DisplayName string      `json:"displayName,omitempty"`
	Name        *Name       `json:"name,omitempty"`
	Emails      []Email     `json:"emails,omitempty"`
	Active      *boolean    `json:"active,omitempty" swaggertype:"boolean"`
	Title       string      `json:"title,omitempty"`
	Enterprise  *Enterprise `json:"urn:ietf:params:scim:schemas:extension:enterprise:2.0:User,omitempty"`
	Meta        *Meta       `json:"meta,omitempty"`
} //	@name	scim.User

// ListResponse is a page of resources
type ListResponse struct {
	Schemas      []string `json:"schemas"`
	TotalResults int      `json:"totalResults"`
	StartIndex   int      `json:"startIndex"`
	ItemsPerPage int      `json:"itemsPerPage"`
	Resources    []any    `json:"Resources"`
} //	@name	scim.ListResponse

// Error is a SCIM error response
type Error struct {
	Schemas  []string `json:"schemas"`
	Status   string   `json:"status"`
	ScimType string   `json:"scimType,omitempty"`
	Detail   string   `json:"detail,omitempty"`
} //	@name	scim.Error

func clean(value string, limit int) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\x00", ""))
	if runes := []rune(value); len(runes) > limit {
		return string(runes[:limit])
	}

	return value
}

// primaryEmail is the primary address, else the work one, else the first
func primaryEmail(emails []Email) string {
	var work, first string
	for _, e := range emails {
		switch {
		case e.Value == "":
		case e.Primary:
			return e.Value
		case work == "" && strings.EqualFold(e.Type, "work"):
			work = e.Value
		case first == "":
			first = e.Value
		}
	}
	if work != "" {
		return work
	}

	return first
}

// normalize cleans what was sent, and gives it an email and a display name when it has none
func normalize(r *thunderdome.OrgSCIMUser) error {
	r.UserName = clean(r.UserName, thunderdome.SCIMMaxAttribute)
	r.ExternalID = clean(r.ExternalID, thunderdome.ExternalIDMaxLength)
	r.Email = strings.ToLower(clean(r.Email, thunderdome.SCIMMaxAttribute))
	r.GivenName = clean(r.GivenName, thunderdome.SCIMMaxAttribute)
	r.FamilyName = clean(r.FamilyName, thunderdome.SCIMMaxAttribute)
	r.DisplayName = clean(r.DisplayName, thunderdome.SCIMMaxAttribute)
	r.Title = clean(r.Title, thunderdome.SCIMMaxTitle)
	r.Department = clean(r.Department, thunderdome.SCIMMaxAttribute)
	r.ManagerID = clean(r.ManagerID, thunderdome.SCIMMaxAttribute)
	if r.UserName == "" {
		return fmt.Errorf("%w: userName is required", thunderdome.ErrSCIMInvalidValue)
	}
	if r.Email == "" && strings.Contains(r.UserName, "@") {
		r.Email = strings.ToLower(r.UserName)
	}
	if r.DisplayName == "" {
		r.DisplayName = strings.TrimSpace(r.GivenName + " " + r.FamilyName)
	}

	return nil
}

// ParseUser reads a user as sent to be created or to replace one
func ParseUser(body []byte) (*thunderdome.OrgSCIMUser, error) {
	var u User
	if err := json.Unmarshal(body, &u); err != nil {
		return nil, fmt.Errorf("%w: %v", thunderdome.ErrSCIMInvalidValue, err)
	}

	r := &thunderdome.OrgSCIMUser{
		UserName: u.UserName, ExternalID: u.ExternalID, DisplayName: u.DisplayName, Title: u.Title,
		Email: primaryEmail(u.Emails), Active: u.Active == nil || bool(*u.Active),
	}
	if u.Name != nil {
		r.GivenName, r.FamilyName = u.Name.GivenName, u.Name.FamilyName
		if r.DisplayName == "" {
			r.DisplayName = u.Name.Formatted
		}
	}
	if e := u.Enterprise; e != nil {
		r.Department = e.Department
		if e.Manager != nil {
			r.ManagerID = e.Manager.Value
		}
	}

	return r, normalize(r)
}

type patchOp struct {
	Op    string          `json:"op"`
	Path  string          `json:"path"`
	Value json.RawMessage `json:"value"`
}

// PatchRequest is a SCIM PATCH message
type PatchRequest struct {
	Schemas    []string  `json:"schemas"`
	Operations []patchOp `json:"Operations"`
} //	@name	scim.PatchRequest

// PatchUser makes a PATCH's operations on the user. Attributes that aren't kept are ignored, as providers send many.
func PatchUser(r *thunderdome.OrgSCIMUser, body []byte) error {
	var patch PatchRequest
	if err := json.Unmarshal(body, &patch); err != nil {
		return fmt.Errorf("%w: %v", thunderdome.ErrSCIMInvalidValue, err)
	}
	for _, op := range patch.Operations {
		var remove bool
		switch strings.ToLower(op.Op) {
		case "add", "replace":
		case "remove":
			remove = true
		default:
			return fmt.Errorf("%w: unknown operation %q", thunderdome.ErrSCIMInvalidValue, op.Op)
		}
		if err := setAttribute(r, op.Path, op.Value, remove); err != nil {
			return err
		}
	}

	return normalize(r)
}

var emailPath = regexp.MustCompile(`^emails\[\s*(type|primary)\s+eq\s+"?([a-z]+)"?\s*\]\.value$`)

func setAttribute(r *thunderdome.OrgSCIMUser, path string, value json.RawMessage, remove bool) error {
	attribute := strings.ToLower(strings.TrimSpace(path))
	attribute = strings.TrimPrefix(attribute, strings.ToLower(SchemaUser)+":")
	if rest, ok := strings.CutPrefix(attribute, strings.ToLower(SchemaEnterpriseUser)); ok {
		attribute = strings.TrimPrefix(rest, ":")
		if attribute == "" {
			return setObject(r, "", value)
		}
	}

	text := func(field *string) error {
		if remove {
			*field = ""
			return nil
		}
		if err := json.Unmarshal(value, field); err != nil {
			return fmt.Errorf("%w: %s", thunderdome.ErrSCIMInvalidValue, attribute)
		}
		return nil
	}

	switch attribute {
	case "":
		return setObject(r, "", value)
	case "username":
		return text(&r.UserName)
	case "externalid":
		return text(&r.ExternalID)
	case "displayname":
		return text(&r.DisplayName)
	case "title":
		return text(&r.Title)
	case "department":
		return text(&r.Department)
	case "name":
		return setObject(r, "name.", value)
	case "name.givenname":
		return text(&r.GivenName)
	case "name.familyname":
		return text(&r.FamilyName)
	case "active":
		if remove {
			return nil
		}
		var active boolean
		if err := json.Unmarshal(value, &active); err != nil {
			return fmt.Errorf("%w: active", thunderdome.ErrSCIMInvalidValue)
		}
		r.Active = bool(active)
	case "manager", "manager.value":
		if remove {
			r.ManagerID = ""
			return nil
		}
		var manager Manager
		if err := json.Unmarshal(value, &manager); err != nil {
			return fmt.Errorf("%w: manager", thunderdome.ErrSCIMInvalidValue)
		}
		r.ManagerID = manager.Value
	case "emails":
		if remove {
			return nil
		}
		var emails []Email
		if err := json.Unmarshal(value, &emails); err != nil {
			return fmt.Errorf("%w: emails", thunderdome.ErrSCIMInvalidValue)
		}
		if email := primaryEmail(emails); email != "" {
			r.Email = email
		}
	default:
		if m := emailPath.FindStringSubmatch(attribute); m != nil && !remove &&
			((m[1] == "type" && m[2] == "work") || (m[1] == "primary" && m[2] == "true")) {
			return text(&r.Email)
		}
	}

	return nil
}

// setObject sets each attribute of an object value
func setObject(r *thunderdome.OrgSCIMUser, prefix string, value json.RawMessage) error {
	var attributes map[string]json.RawMessage
	if err := json.Unmarshal(value, &attributes); err != nil {
		return fmt.Errorf("%w: value must be an object", thunderdome.ErrSCIMInvalidValue)
	}
	for name, v := range attributes {
		if err := setAttribute(r, prefix+name, v, false); err != nil {
			return err
		}
	}

	return nil
}

var filterExpression = regexp.MustCompile(
	`(?i)^\s*(userName|externalId|id|emails(?:\[type eq "work"\])?\.value)\s+eq\s+("(?:[^"\\]|\\.)*")\s*$`)

// ParseFilter reads the only filters providers look users up with, an equality on userName, externalId, id or email
func ParseFilter(filter string) (attribute string, value string, err error) {
	if strings.TrimSpace(filter) == "" {
		return "", "", nil
	}
	m := filterExpression.FindStringSubmatch(filter)
	if m == nil {
		return "", "", thunderdome.ErrSCIMInvalidFilter
	}
	if err := json.Unmarshal([]byte(m[2]), &value); err != nil {
		return "", "", thunderdome.ErrSCIMInvalidFilter
	}

	switch strings.ToLower(m[1]) {
	case "username":
		return "userName", value, nil
	case "externalid":
		return "externalId", value, nil
	case "id":
		return "id", value, nil
	default:
		return "email", value, nil
	}
}

// UserResource renders a user for the identity provider, base being the SCIM address
func UserResource(r *thunderdome.OrgSCIMUser, base string) User {
	active := boolean(r.Active)
	u := User{
		Schemas: []string{SchemaUser, SchemaEnterpriseUser}, ID: r.ID, ExternalID: r.ExternalID, UserName: r.UserName,
		DisplayName: r.DisplayName, Active: &active, Title: r.Title,
		Meta: &Meta{ResourceType: "User", Location: base + "/Users/" + r.ID},
	}
	if !r.Created.IsZero() {
		u.Meta.Created, u.Meta.LastModified = &r.Created, &r.Updated
	}
	if r.GivenName != "" || r.FamilyName != "" {
		u.Name = &Name{GivenName: r.GivenName, FamilyName: r.FamilyName, Formatted: r.DisplayName}
	}
	if r.Email != "" {
		u.Emails = []Email{{Value: r.Email, Type: "work", Primary: true}}
	}
	if r.Department != "" || r.ManagerID != "" {
		u.Enterprise = &Enterprise{Department: r.Department}
		if r.ManagerID != "" {
			u.Enterprise.Manager = &Manager{Value: r.ManagerID}
		}
	}

	return u
}
