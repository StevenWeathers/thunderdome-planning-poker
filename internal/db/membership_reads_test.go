package db_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Who is a member is read from the views active_organization_user, active_department_user, active_team_user and
// active_project_user, so that a disabled membership grants
// nothing. It does not lift restrictions either. Anything reading the tables behind them is listed here with why.

// membershipName matches the name of a membership table, and what comes before it when it is being written to
var membershipName = regexp.MustCompile(
	`(?i)(\b(?:INSERT\s+INTO|UPDATE|DELETE\s+FROM)\s+)?(?:\bthunderdome\.|\b)(?:organization|department|team|project)_user\b`)

type directReads struct {
	count  int
	reason string
}

const (
	listsMembers      = "lists or counts every member for those who manage them, disabled ones included"
	tellsChanges      = "compares every member with an earlier look, so being disabled or enabled is seen"
	managesMember     = "the member being changed, by themselves or an admin, may be disabled; routes decide who may ask"
	movesMembers      = "imports and exports cover every member, disabled ones included"
	showsHistory      = "a department admin sees what changed about their people, including who was disabled"
	showsMember       = "the profile being looked at, not who may look"
	countsDisabled    = "the admin dashboard totals disabled people, naming nobody"
	keepsRestriction  = "a feature turned off where someone is disabled stays off for them"
	provisionsMembers = "provisioning covers every member the identity provider names, disabled ones included"
	supportsUser      = "app admins helping a user see all they belong to, disabled memberships included"
)

// keyed by the file, from the root of the repository, and the function or declaration reading the tables
var allowedDirectReads = map[string]directReads{
	"internal/db/admin/featurestats.go:addFeatureStats":                      {3, countsDisabled},
	"internal/db/admin/statsarea.go:areaCounts":                              {3, countsDisabled},
	"internal/db/admin/user.go:ListUserMemberships":                          {4, supportsUser},
	"internal/db/team/memberdisable.go:organizationMembers":                  {1, managesMember},
	"internal/db/team/memberdisable.go:departmentMembers":                    {1, managesMember},
	"internal/db/team/memberdisable.go:teamMembers":                          {1, managesMember},
	"internal/db/team/memberdisable.go:refuseDisabledInDepartment":           {1, keepsRestriction},
	"internal/db/team/memberdisable.go:refuseDisabledInTeam":                 {1, keepsRestriction},
	"internal/db/session_disabled.go:disabledIn":                             {3, keepsRestriction},
	"internal/db/review_audience.go:ReviewMember":                            {2, keepsRestriction},
	"internal/db/workitem/projectexport.go:exportQueries":                    {2, movesMembers},
	"internal/db/project/user.go:GetProjectUsers":                            {2, listsMembers},
	"internal/db/project/team.go:GetProjectAvailableUsers":                   {1, listsMembers},
	"internal/db/orgscim/store.go:Directory":                                 {2, provisionsMembers},
	"internal/db/orgscim/store.go:Link":                                      {1, provisionsMembers},
	"internal/db/orgscim/store.go:SetDepartment":                             {2, provisionsMembers},
	"internal/db/member_feature.go:MemberHasFeature":                         {2, keepsRestriction},
	"internal/db/review_audience.go:ReviewWriterCurrent":                     {1, keepsRestriction},
	"internal/db/reviewcycle/reviewcycle.go:candidates":                      {1, keepsRestriction},
	"internal/db/team/organization.go:OrganizationUserList":                  {1, listsMembers},
	"internal/db/team/department.go:DepartmentUserList":                      {2, listsMembers},
	"internal/db/team/user.go:TeamUserList":                                  {4, listsMembers},
	"internal/db/team/metrics.go:GetOrganizationMetrics":                     {1, listsMembers},
	"internal/db/team/metrics.go:GetTeamMetrics":                             {1, listsMembers},
	"internal/db/team/organizationuserrole.go:OrganizationUserRoleList":      {1, listsMembers},
	"internal/db/team/organizationuserrole.go:OrganizationUserRoleSet":       {2, managesMember},
	"internal/db/team/organizationdepartmentrole.go:DepartmentUserRoleSet":   {2, managesMember},
	"internal/db/team/organizationrole.go:OrganizationRoleList":              {1, managesMember},
	"internal/db/team/organizationcontact.go:OrganizationMemberContacts":     {1, managesMember},
	"internal/db/team/organizationcontact.go:OrganizationMemberContactsSave": {1, managesMember},
	"internal/db/team/credential.go:MemberCredentialAdd":                     {1, managesMember},
	"internal/db/team/memberprofile.go:MemberProfileStartDateSet":            {1, managesMember},
	"internal/db/team/memberprofile.go:MemberProfileGet":                     {1, showsMember},
	"internal/db/team/credentialbulk.go:credentialExport":                    {1, movesMembers},
	"internal/db/team/credentialbulk.go:OrganizationCredentialImport":        {1, movesMembers},
	"internal/db/team/organizationimport.go:importRoleLookup":                {1, movesMembers},
	"internal/db/team/organizationimport.go:OrganizationReportingImport":     {1, movesMembers},
	"internal/db/team/organizationimport.go:matchRows":                       {1, movesMembers},
	"internal/db/team/organizationimport.go:OrganizationReportingExport":     {1, movesMembers},
	"internal/db/team/organizationstructure.go:OrganizationStructureLog":     {2, showsHistory},
	"internal/db/team/organizationexport.go:exportMembers":                   {1, movesMembers},
	"internal/db/team/organizationexport.go:exportTeams":                     {3, movesMembers},
	"internal/db/orgwebhook/changes.go:membersSQL":                           {1, tellsChanges},
}

func TestMembershipIsReadThroughActiveViews(t *testing.T) {
	root := filepath.Join("..", "..")
	found := map[string]int{}

	for _, dir := range []string{"cmd", "internal", "thunderdome"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				// migrations define the views, and what they leave in the database is checked against it
				if entry.Name() == "migrations" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}

			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			relative, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}

			for _, decl := range file.Decls {
				key := filepath.ToSlash(relative) + ":" + declName(decl)
				ast.Inspect(decl, func(node ast.Node) bool {
					literal, ok := node.(*ast.BasicLit)
					if !ok || literal.Kind != token.STRING {
						return true
					}
					value, err := strconv.Unquote(literal.Value)
					require.NoError(t, err)
					for _, match := range membershipName.FindAllStringSubmatch(value, -1) {
						if match[1] == "" {
							found[key]++
						}
					}
					return true
				})
			}

			return nil
		})
		require.NoError(t, err)
	}

	for key, count := range found {
		assert.Equal(t, allowedDirectReads[key].count, count,
			"%s reads a membership table directly: use the active_ view, or list the reason", key)
	}
	for key, allowed := range allowedDirectReads {
		assert.NotEmpty(t, allowed.reason, key)
		assert.Contains(t, found, key, "%s no longer reads a membership table, remove it from the list", key)
	}
}

func declName(decl ast.Decl) string {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return d.Name.Name
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			if value, ok := spec.(*ast.ValueSpec); ok {
				return value.Names[0].Name
			}
		}
	}

	return ""
}
