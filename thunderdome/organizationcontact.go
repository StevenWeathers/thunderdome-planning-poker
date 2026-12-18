package thunderdome

import (
	"errors"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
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

// Where a field belongs on a profile
const (
	ContactSectionContact = "contact"
	ContactSectionAbout   = "about"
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
	// Section is contact or about. Saving without one keeps what a field has, a new field being a contact one.
	Section string `json:"section"`
}

// DirectoryContact is a contact detail shown in the directory
type DirectoryContact struct {
	FieldID string `json:"fieldId"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Value   string `json:"value"`
	Section string `json:"section"`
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

// The UI checks values with the same rules, testdata/contact_values.json holds the cases both must pass
var (
	// an optional +, then digits with separators between them, and an optional extension
	phonePattern = regexp.MustCompile(`^(\+ ?)?[(0-9]([0-9 ()./\-]*[0-9])?( ?(x|ext\.?|#) ?[0-9]{1,8})?$`)
	// one level of brackets, around something that holds a digit
	phoneBracketPattern = regexp.MustCompile(`^[^()]*(\([^()0-9]*[0-9][^()]*\)[^()]*)*$`)
	phoneExtension      = regexp.MustCompile(`(x|ext\.?|#) ?[0-9]+$`)
	emailLocalPattern   = regexp.MustCompile("^[\\p{L}\\p{M}\\p{N}!#$%&'*+/=?^_`{|}~-]+(\\.[\\p{L}\\p{M}\\p{N}!#$%&'*+/=?^_`{|}~-]+)*$")
	hostLabelPattern    = regexp.MustCompile(`^[\p{L}\p{N}]([\p{L}\p{M}\p{N}-]{0,61}[\p{L}\p{M}\p{N}])?$`)
	topLevelPattern     = regexp.MustCompile(`^(\p{L}[\p{L}\p{M}]+|xn--[a-zA-Z0-9-]{2,})$`)
	linkSchemePattern   = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	// a port, not a scheme, follows the colon of "example.com:8080"
	hostPortPattern = regexp.MustCompile(`^[^/:.]+\.[^/:]+:[0-9]+(/|$)`)
)

// unsafeContactRune is a control character, or one that reorders the text around it
func unsafeContactRune(r rune) bool {
	return unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control) && r != '\u200e' && r != '\u200f' ||
		r == '\u2028' || r == '\u2029'
}

// phoneRune writes digits of any script, and the punctuation that comes with them, in ASCII
func phoneRune(r rune) rune {
	switch {
	case unicode.In(r, unicode.Bidi_Control):
		return -1
	case unicode.IsDigit(r):
		// decimal digits are encoded in runs of ten starting at zero
		for _, block := range unicode.Digit.R16 {
			if r >= rune(block.Lo) && r <= rune(block.Hi) {
				return '0' + (r-rune(block.Lo))%10
			}
		}
		for _, block := range unicode.Digit.R32 {
			if r >= rune(block.Lo) && r <= rune(block.Hi) {
				return '0' + (r-rune(block.Lo))%10
			}
		}
	case unicode.IsSpace(r):
		return ' '
	case unicode.Is(unicode.Dash, r) || r == '\u2212':
		return '-'
	case r >= '\uff01' && r <= '\uff5e':
		// full width forms
		return r - '\uff01' + '!'
	}

	return r
}

// NormalizeContactValue tidies a value as it is stored
func NormalizeContactValue(fieldType string, value string) string {
	value = strings.TrimSpace(value)
	switch fieldType {
	case ContactFieldPhone:
		return strings.TrimSpace(strings.Map(phoneRune, value))
	case ContactFieldLink:
		if value != "" && (!linkSchemePattern.MatchString(value) || hostPortPattern.MatchString(value)) {
			return "https://" + value
		}
	}

	return value
}

// ValidContactValue is whether the normalized value suits a field of the type, an empty one always does
func ValidContactValue(fieldType string, value string) bool {
	if value == "" {
		return true
	}
	if utf8.RuneCountInString(value) > ContactValueMaxLength || strings.IndexFunc(value, unsafeContactRune) >= 0 {
		return false
	}
	switch fieldType {
	case ContactFieldEmail:
		return validContactEmail(value)
	case ContactFieldPhone:
		return validContactPhone(value)
	case ContactFieldLink:
		return validContactLink(value)
	}

	return true
}

func validContactPhone(value string) bool {
	if !phonePattern.MatchString(value) || !phoneBracketPattern.MatchString(value) {
		return false
	}
	number := phoneExtension.ReplaceAllString(value, "")
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, number)
	// E.164 allows fifteen digits and no country code starts with zero. Without the + it may be an internal
	// number, or one dialled with a 00 prefix.
	if strings.HasPrefix(number, "+") {
		return len(digits) >= 7 && len(digits) <= 15 && digits[0] != '0'
	}

	return len(digits) >= 3 && len(digits) <= 17
}

// validHost is whether the name has at least two well formed labels, the last one not a number
func validHost(host string) bool {
	labels := strings.Split(host, ".")
	if len(labels) < 2 || len(host) > 253 {
		return false
	}
	for _, label := range labels {
		if !hostLabelPattern.MatchString(label) {
			return false
		}
	}

	return topLevelPattern.MatchString(labels[len(labels)-1])
}

func validContactEmail(value string) bool {
	local, domain, found := strings.Cut(value, "@")

	return found && len(value) <= 254 && len(local) <= 64 && emailLocalPattern.MatchString(local) && validHost(domain)
}

func validContactLink(value string) bool {
	if strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return false
	}
	u, err := url.Parse(value)
	// a name before @ makes a link look like it goes somewhere else
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return false
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return false
		}
	}

	return net.ParseIP(u.Hostname()) != nil || validHost(u.Hostname())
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
