package thunderdome

// CheckinReminderSetting is when a team is reminded to check in
type CheckinReminderSetting struct {
	Enabled bool `json:"enabled"`
	// SendTime is the time of day, HH:MM, in the time zone
	SendTime string `json:"sendTime"`
	// TimeZone is the team's check-in time zone, UTC when it has none
	TimeZone string `json:"timeZone"`
}

// CheckinReminderPreference is whether a person is reminded to check in
type CheckinReminderPreference struct {
	Reminders bool `json:"reminders"`
}

// CheckinReminderTeam is a team whose reminder is due, for a day in its time zone
type CheckinReminderTeam struct {
	ID   string
	Name string
	Date string
}

// CheckinReminderRecipient is a member to remind. Email is empty unless they verified it.
type CheckinReminderRecipient struct {
	UserID string
	Name   string
	Email  string
}
