package thunderdome

// The kinds of file the app keeps, which storage use is broken down by
const (
	StorageProjectImage    = "project_image"
	StorageWikiImage       = "wiki_image"
	StorageWikiFile        = "wiki_file"
	StorageItemAttachment  = "item_attachment"
	StorageStoryAttachment = "story_attachment"
	StorageRiskAttachment  = "risk_attachment"
	StorageTestAttachment  = "test_attachment"
	StoragePokerImage      = "poker_image"
	StorageEntityLogo      = "entity_logo"
	StorageUserAvatar      = "user_avatar"
)

// StorageKinds is every kind of file, in the order they are shown
var StorageKinds = []string{
	StorageProjectImage, StorageWikiImage, StorageWikiFile, StorageItemAttachment, StorageStoryAttachment,
	StorageRiskAttachment, StorageTestAttachment,
	StoragePokerImage, StorageEntityLogo, StorageUserAvatar,
}

// Who storage is attributed to. An organization has the files of its departments, teams and projects, a team is one
// outside of any organization, and a user has their avatar and what is in their games and storyboards that have no team
// and are linked to no project.
const (
	StorageOwnerOrganization = "organization"
	StorageOwnerTeam         = "team"
	StorageOwnerUser         = "user"
)

const (
	// StorageSortTotal sorts owners by all they use, the default
	StorageSortTotal = "total"
	// StorageSortName sorts owners by name. Owners are otherwise sorted by one of the StorageKinds.
	StorageSortName = "name"
)

// What a limit is on
const (
	StorageMeasureImages      = "images"
	StorageMeasureAttachments = "attachments"
)

// StorageNearLimitPercent is how much of a limit has to be used to be flagged
const StorageNearLimitPercent = 80

// StorageTotals is how many bytes each kind of file takes up across the instance
type StorageTotals struct {
	TotalBytes int64            `json:"totalBytes"`
	ByKind     map[string]int64 `json:"byKind"`
}

// StorageOwner is how much an organization, team or user keeps
type StorageOwner struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	TotalBytes int64            `json:"totalBytes"`
	ByKind     map[string]int64 `json:"byKind"`
}

// StorageLimits are the limits the instance enforces on what a project or wiki owner keeps
type StorageLimits struct {
	// SubscriptionsEnabled is whether those without a subscription get ImagesFreeBytes rather than ImagesBytes
	SubscriptionsEnabled bool
	ImagesBytes          int64
	ImagesFreeBytes      int64
	// AttachmentsBytes is the most a project's attachments may take up
	AttachmentsBytes int64
}

// StorageLimitUse is how much of one limit a project or wiki owner has used
type StorageLimitUse struct {
	// Type is project, organization, department or team
	Type string `json:"type"`
	ID   string `json:"id"`
	Name string `json:"name"`
	// OrganizationID is that of a department, to link to it
	OrganizationID string `json:"organizationId,omitempty"`
	Measure        string `json:"measure"`
	UsedBytes      int64  `json:"usedBytes"`
	LimitBytes     int64  `json:"limitBytes"`
	Percent        int    `json:"percent"`
	NearLimit      bool   `json:"nearLimit"`
}
