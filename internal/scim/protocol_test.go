package scim

import (
	"encoding/json"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const userBody = `{
	"schemas": ["urn:ietf:params:scim:schemas:core:2.0:User",
		"urn:ietf:params:scim:schemas:extension:enterprise:2.0:User"],
	"userName": "Ann@Example.org",
	"externalId": "E1",
	"name": {"givenName": "Ann", "familyName": "Lee"},
	"emails": [{"value": "home@other.com", "type": "home"}, {"value": "Ann@Example.org", "type": "work", "primary": true}],
	"active": true,
	"title": "Engineer",
	"urn:ietf:params:scim:schemas:extension:enterprise:2.0:User": {"department": "Sales", "manager": {"value": "m1"}}
}`

func TestParseUser(t *testing.T) {
	r, err := ParseUser([]byte(userBody))
	require.NoError(t, err)

	assert.Equal(t, &thunderdome.OrgSCIMUser{
		UserName: "Ann@Example.org", ExternalID: "E1", Email: "ann@example.org", DisplayName: "Ann Lee",
		GivenName: "Ann", FamilyName: "Lee", Title: "Engineer", Department: "Sales", ManagerID: "m1", Active: true,
	}, r)
}

func TestParseUserDefaults(t *testing.T) {
	r, err := ParseUser([]byte(`{"userName": "bo@example.org", "displayName": "Bo"}`))
	require.NoError(t, err)
	assert.True(t, r.Active, "a user is active unless said otherwise")
	assert.Equal(t, "bo@example.org", r.Email, "the user name is the email when none is sent")

	_, err = ParseUser([]byte(`{"displayName": "Bo"}`))
	assert.ErrorIs(t, err, thunderdome.ErrSCIMInvalidValue, "a user name is required")
}

func TestPatchUser(t *testing.T) {
	tests := []struct {
		name string
		ops  string
		want func(*thunderdome.OrgSCIMUser)
	}{
		{"Entra deactivates with a capitalised op and a string", `[{"op": "Replace", "path": "active", "value": "False"}]`,
			func(r *thunderdome.OrgSCIMUser) { r.Active = false }},
		{"Okta deactivates without a path", `[{"op": "replace", "value": {"active": false}}]`,
			func(r *thunderdome.OrgSCIMUser) { r.Active = false }},
		{"title and name", `[{"op": "add", "path": "title", "value": "Lead"}, {"op": "replace", "path": "name.familyName", "value": "Ray"}]`,
			func(r *thunderdome.OrgSCIMUser) { r.Title, r.FamilyName = "Lead", "Ray" }},
		{"work email", `[{"op": "replace", "path": "emails[type eq \"work\"].value", "value": "New@example.org"}]`,
			func(r *thunderdome.OrgSCIMUser) { r.Email = "new@example.org" }},
		{"another kind of email is left", `[{"op": "replace", "path": "emails[type eq \"home\"].value", "value": "h@x.com"}]`,
			func(*thunderdome.OrgSCIMUser) {}},
		{"enterprise attributes by their full path", `[
			{"op": "Add", "path": "urn:ietf:params:scim:schemas:extension:enterprise:2.0:User:department", "value": "Legal"},
			{"op": "Add", "path": "urn:ietf:params:scim:schemas:extension:enterprise:2.0:User:manager", "value": "m2"}]`,
			func(r *thunderdome.OrgSCIMUser) { r.Department, r.ManagerID = "Legal", "m2" }},
		{"enterprise attributes without a path", `[{"op": "replace", "value": {
			"urn:ietf:params:scim:schemas:extension:enterprise:2.0:User": {"manager": {"value": "m3"}},
			"urn:ietf:params:scim:schemas:extension:enterprise:2.0:User:department": "Legal"}}]`,
			func(r *thunderdome.OrgSCIMUser) { r.Department, r.ManagerID = "Legal", "m3" }},
		{"removing the manager", `[{"op": "remove", "path": "urn:ietf:params:scim:schemas:extension:enterprise:2.0:User:manager"}]`,
			func(r *thunderdome.OrgSCIMUser) { r.ManagerID = "" }},
		{"attributes not kept are ignored", `[{"op": "replace", "path": "phoneNumbers[type eq \"work\"].value", "value": "1"}]`,
			func(*thunderdome.OrgSCIMUser) {}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseUser([]byte(userBody))
			require.NoError(t, err)
			want := *got
			tc.want(&want)

			require.NoError(t, PatchUser(got, []byte(`{"schemas": ["urn:ietf:params:scim:api:messages:2.0:PatchOp"],
				"Operations": `+tc.ops+`}`)))
			assert.Equal(t, &want, got)
		})
	}

	r := &thunderdome.OrgSCIMUser{UserName: "a"}
	assert.ErrorIs(t, PatchUser(r, []byte(`{"Operations": [{"op": "move"}]}`)), thunderdome.ErrSCIMInvalidValue)
	assert.ErrorIs(t, PatchUser(r, []byte(`{"Operations": [{"op": "replace", "path": "active", "value": "perhaps"}]}`)), thunderdome.ErrSCIMInvalidValue)
	assert.ErrorIs(t, PatchUser(r, []byte(`{"Operations": [{"op": "replace", "path": "userName", "value": ""}]}`)), thunderdome.ErrSCIMInvalidValue)
}

func TestParseFilter(t *testing.T) {
	tests := []struct {
		filter, attribute, value string
		fails                    bool
	}{
		{"", "", "", false},
		{`userName eq "Ann@example.org"`, "userName", "Ann@example.org", false},
		{`externalId Eq "E\"1"`, "externalId", `E"1`, false},
		{`emails[type eq "work"].value eq "a@b.co"`, "email", "a@b.co", false},
		{`emails.value eq "a@b.co"`, "email", "a@b.co", false},
		{`id eq "x"`, "id", "x", false},
		{`title eq "x"`, "", "", true},
		{`userName co "x"`, "", "", true},
		{`userName eq "x" and active eq true`, "", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.filter, func(t *testing.T) {
			attribute, value, err := ParseFilter(tc.filter)
			if tc.fails {
				assert.ErrorIs(t, err, thunderdome.ErrSCIMInvalidFilter)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.attribute, attribute)
			assert.Equal(t, tc.value, value)
		})
	}
}

func TestUserResource(t *testing.T) {
	r, err := ParseUser([]byte(userBody))
	require.NoError(t, err)
	r.ID = "s1"

	body, err := json.Marshal(UserResource(r, "https://td.example/scim/v2"))
	require.NoError(t, err)
	again, err := ParseUser(body)
	require.NoError(t, err)
	again.ID = r.ID
	assert.Equal(t, r, again, "what is returned reads back the same")
	assert.Contains(t, string(body), `"location":"https://td.example/scim/v2/Users/s1"`)
}
