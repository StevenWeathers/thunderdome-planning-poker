package thunderdome

import (
	"errors"
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Limits of contact details
const (
	ContactFieldMaxPerOrganization = 30
	ContactFieldNameMaxLength      = 64
	ContactValueMaxLength          = 256
	ExternalIDMaxLength            = 128
)

// What a contact field holds
const (
	ContactFieldText  = "text"
	ContactFieldPhone = "phone"
	ContactFieldEmail = "email"
	ContactFieldLink  = "link"
)

// Who sees a contact field: the organization's members, or only its admins and the person
const (
	ContactVisibleMembers = "members"
	ContactVisibleAdmins  = "admins"
)

var (
	ErrDuplicateContactField = errors.New("DUPLICATE_CONTACT_FIELD")
	ErrContactFieldNotFound  = errors.New("CONTACT_FIELD_NOT_FOUND")
	ErrContactFieldLimit     = errors.New("CONTACT_FIELD_LIMIT")
	// ErrContactFieldReserved is a name the CSV file uses for a column of its own
	ErrContactFieldReserved = errors.New("CONTACT_FIELD_RESERVED")
	// ErrContactFieldLocked is returned to a member changing a field only admins may
	ErrContactFieldLocked  = errors.New("CONTACT_FIELD_LOCKED")
	ErrContactValueInvalid = errors.New("CONTACT_VALUE_INVALID")
	ErrDuplicateExternalID = errors.New("DUPLICATE_EXTERNAL_ID")
)

// ContactField is a kind of contact detail an organization holds for its members
type ContactField struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organizationId"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Position       int    `json:"position"`
	Visibility     string `json:"visibility"`
	// MemberEditable lets members change their own value and hide it
	MemberEditable bool `json:"memberEditable"`
}

// DirectoryContact is a contact detail shown in the directory
type DirectoryContact struct {
	FieldID string `json:"fieldId"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Value   string `json:"value"`
}

// MemberContact is a field as it stands for one member
type MemberContact struct {
	ContactField
	Value  string `json:"value"`
	Hidden bool   `json:"hidden"`
	// Editable is whether the person looking may change it
	Editable      bool       `json:"editable"`
	UpdatedByName string     `json:"updatedByName"`
	UpdatedAt     *time.Time `json:"updatedAt"`
}

// MemberContacts are a member's contact details as one person may see them
type MemberContacts struct {
	Fields []MemberContact `json:"fields"`
	// ExternalID is only given to organization admins
	ExternalID string `json:"externalId"`
	// IsAdmin is whether the person looking administers the organization
	IsAdmin bool `json:"isAdmin"`
}

// MemberContactChange sets one field of a member
type MemberContactChange struct {
	FieldID string `json:"fieldId" validate:"required,uuid"`
	Value   string `json:"value"`
	Hidden  bool   `json:"hidden"`
}

// MemberContactUpdate changes a member's contact details, fields not listed are left as they are
type MemberContactUpdate struct {
	Fields []MemberContactChange `json:"fields" validate:"max=30,dive"`
	// ExternalID is left as it is when not given
	ExternalID *string `json:"externalId"`
}

var phonePattern = regexp.MustCompile(`^[0-9 ().+\-/]*[0-9][0-9 ().+\-/]*(\s*(x|ext\.?)\s*[0-9]+)?$`)

// ValidContactValue is whether the value suits a field of the type, an empty one always does
func ValidContactValue(fieldType string, value string) bool {
	if value == "" {
		return true
	}
	if utf8.RuneCountInString(value) > ContactValueMaxLength || strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return false
	}
	switch fieldType {
	case ContactFieldEmail:
		address, err := mail.ParseAddress(value)
		return err == nil && address.Address == value
	case ContactFieldPhone:
		return phonePattern.MatchString(value)
	case ContactFieldLink:
		u, err := url.Parse(value)
		return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
	}

	return true
}

// ReservedContactFieldName is whether the CSV file already has a column by this name
func ReservedContactFieldName(name string) bool {
	letters := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)

	return slices.Contains([]string{"email", "name", "roles", "leademail", "leadrole", "primary", "externalid"}, letters)
}
