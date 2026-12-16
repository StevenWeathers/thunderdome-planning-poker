package email

import (
	"fmt"
	"html"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/matcornic/hermes/v2"
	"github.com/microcosm-cc/bluemonday"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// digestTextLimit is the most of a check-in answer an email shows, which people can read whole in the app
const digestTextLimit = 280

// digestText puts an answer on one line and cuts it short. It goes into a table, which the template escapes.
func digestText(text string) string {
	text = htmlToText(text)
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) > digestTextLimit {
		text = string([]rune(text)[:digestTextLimit]) + "…"
	}
	if text == "" {
		return "-"
	}

	return text
}

// DigestSubject is the subject of a team's digest email
func DigestSubject(d *thunderdome.TeamDigest) string {
	return "Team digest for " + d.TeamName
}

// digestRows are the rows of the digest's table, a section's name, what it is about and the details. What people
// wrote goes into table cells, which the template escapes.
func digestRows(d *thunderdome.TeamDigest) ([][]hermes.Entry, []string) {
	var rows [][]hermes.Entry
	var more []string
	row := func(section string, what string, details string) {
		rows = append(rows, []hermes.Entry{
			{Key: "Section", Value: section}, {Key: "What", Value: what}, {Key: "Details", Value: details},
		})
	}

	for _, c := range d.Checkins {
		goals := "no"
		if c.GoalsMet {
			goals = "yes"
		}
		row("Check-in", c.Name+", "+c.CheckinDate, fmt.Sprintf("Yesterday: %s · Today: %s · Blockers: %s · Goals met: %s",
			digestText(c.Yesterday), digestText(c.Today), digestText(c.Blockers), goals))
	}
	if d.CheckinTotal > len(d.Checkins) {
		more = append(more, fmt.Sprintf("Check-ins: %d more in the app.", d.CheckinTotal-len(d.Checkins)))
	}
	for _, kind := range []struct {
		title string
		items thunderdome.DigestItems
	}{
		{"Completed", d.ItemsCompleted}, {"Started", d.ItemsStarted},
		{"Blocked", d.ItemsBlocked}, {"Added", d.ItemsAdded},
	} {
		for _, item := range kind.items.Items {
			row(kind.title, item.Key+" "+digestText(item.Title), item.ProjectName+", "+item.Status)
		}
		if kind.items.Total > len(kind.items.Items) {
			more = append(more, fmt.Sprintf("%s work items: %d more in the app.", kind.title,
				kind.items.Total-len(kind.items.Items)))
		}
	}

	return rows, more
}

// SendTeamDigest emails a member what happened in their team
func (s *Service) SendTeamDigest(d *thunderdome.TeamDigest, userName string, userEmail string) error {
	intros := []string{fmt.Sprintf("Here is what happened in %s since %s.", d.TeamName, digestDate(d.Since))}
	if d.CheckinTotal > 0 {
		intros = append(intros, fmt.Sprintf("%d check-ins, %d with goals met and %d with blockers.",
			d.CheckinTotal, d.GoalsMetTotal, d.BlockerTotal))
	}
	rows, more := digestRows(d)

	emailBody, err := s.generateBody(hermes.Body{
		Name:   userName,
		Intros: intros,
		Table:  hermes.Table{Data: rows},
		Actions: []hermes.Action{{
			Instructions: "Open the team to see the digest in the app.",
			Button: hermes.Button{
				Color: "#22BC66", Text: "View Team", Link: s.Config.AppURL + "team/" + d.TeamID,
			},
		}},
		Outros: append(more,
			"You get this email because of your Thunderdome team digest settings. Choose what you are emailed about on your profile: "+
				s.Config.AppURL+notificationSettingsPath),
	})
	if err != nil {
		return fmt.Errorf("generate team digest email error: %w", err)
	}

	return s.send(userName, userEmail, DigestSubject(d), emailBody)
}

func digestDate(value string) string {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return value
	}

	return t.UTC().Format("Mon Jan 2, 15:04 UTC")
}

var (
	digestStripPolicy = bluemonday.StrictPolicy()
	digestBreaks      = strings.NewReplacer("</p>", " ", "</li>", " ", "<br>", " ", "<br/>", " ", "<br />", " ")
)

// htmlToText turns the rich text of a check-in answer into plain text
func htmlToText(text string) string {
	return html.UnescapeString(digestStripPolicy.Sanitize(digestBreaks.Replace(text)))
}
