package feedbackapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The checks that keep bots out of the public feedback portals without asking people to prove anything. A post or
// vote that fails one is turned away, or for a link or content check held for a moderator, and counted by reason.

// FeedbackContentHold and FeedbackContentReject are what a post that fails a link or content check is given
const (
	FeedbackContentHold   = "hold"
	FeedbackContentReject = "reject"
)

// FeedbackGuardConfig is how the portals turn bots away. The honeypot and the form token can't cost a person
// anything, so they are on unless turned off, and the rest is off until set.
type FeedbackGuardConfig struct {
	// Key signs form tokens. It is the instance's key, so tokens need no storage.
	Key string
	// Honeypot drops posts and votes that fill in the field people don't see
	Honeypot bool
	// Token asks every post and vote to carry the signed token the portal gave when it loaded
	Token bool
	// MinSeconds is how soon after the portal loaded a post may be sent, TokenMaxHours how long a token is good for
	MinSeconds    int
	TokenMaxHours int
	// MaxLinks is the most links a post may have, 0 for any number
	MaxLinks int
	// BlockedTerms are texts, in any case, that a post may not have
	BlockedTerms []string
	// ContentAction is what happens to a post with too many links or a blocked term: FeedbackContentReject (the
	// default) or FeedbackContentHold, which waits for a moderator
	ContentAction string
	// DuplicateWindowMinutes is how long a client may not post the same text again, 0 for no check
	DuplicateWindowMinutes int
}

const feedbackTokenVersion = "v1"

var feedbackLinkPattern = regexp.MustCompile(`(?i)\b(?:https?://|ftp://|www\.)[^\s]+`)

func (c FeedbackGuardConfig) sign(payload string) []byte {
	mac := hmac.New(sha256.New, []byte("thunderdome-feedback-form|"+c.Key))
	mac.Write([]byte(payload))

	return mac.Sum(nil)
}

// IssueToken signs the time the portal of the project was loaded
func (c FeedbackGuardConfig) IssueToken(projectID string, now time.Time) string {
	payload := feedbackTokenVersion + "." + projectID + "." + strconv.FormatInt(now.Unix(), 10)

	return strconv.FormatInt(now.Unix(), 10) + "." + base64.RawURLEncoding.EncodeToString(c.sign(payload))
}

// checkToken says whether a token was issued for the project, and not too long ago. A post is also asked to wait
// MinSeconds, a vote isn't.
func (c FeedbackGuardConfig) checkToken(token string, projectID string, now time.Time, isPost bool) error {
	stamp, sig, ok := strings.Cut(token, ".")
	if !ok || len(token) > 100 {
		return thunderdome.ErrFeedbackTokenInvalid
	}
	issued, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return thunderdome.ErrFeedbackTokenInvalid
	}
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, c.sign(feedbackTokenVersion+"."+projectID+"."+stamp)) {
		return thunderdome.ErrFeedbackTokenInvalid
	}

	age := now.Sub(time.Unix(issued, 0))
	if age < 0 || age > time.Duration(c.TokenMaxHours)*time.Hour {
		return thunderdome.ErrFeedbackTokenInvalid
	}
	if isPost && age < time.Duration(c.MinSeconds)*time.Second {
		return thunderdome.ErrFeedbackTooFast
	}

	return nil
}

// checkContent gives the reason a post's text fails, or an empty one. It looks at links and blocked terms only.
func (c FeedbackGuardConfig) checkContent(texts ...string) string {
	text := strings.Join(texts, "\n")
	if c.MaxLinks > 0 && len(feedbackLinkPattern.FindAllStringIndex(text, c.MaxLinks+1)) > c.MaxLinks {
		return thunderdome.FeedbackBlockLinks
	}
	lower := strings.ToLower(text)
	for _, term := range c.BlockedTerms {
		if term = strings.ToLower(strings.TrimSpace(term)); term != "" && strings.Contains(lower, term) {
			return thunderdome.FeedbackBlockTerms
		}
	}

	return ""
}

// DuplicateGuard remembers what each client posted, in memory per instance, to turn away the same text sent again
// inside the window. Like the limiters it bounds a flood and isn't a precise record.
type DuplicateGuard struct {
	mu        sync.Mutex
	window    time.Duration
	seen      map[[32]byte]time.Time
	nextSweep time.Time
}

func NewDuplicateGuard(window time.Duration) *DuplicateGuard {
	return &DuplicateGuard{window: window, seen: make(map[[32]byte]time.Time)}
}

// repeated reports whether the client already posted this text in the window, and remembers it when it didn't
func (d *DuplicateGuard) repeated(addr string, projectID string, texts []string, now time.Time) bool {
	if d == nil || d.window <= 0 {
		return false
	}
	key := sha256.Sum256([]byte(addr + "|" + projectID + "|" + strings.ToLower(strings.Join(strings.Fields(strings.Join(texts, " ")), " "))))

	d.mu.Lock()
	defer d.mu.Unlock()

	if now.After(d.nextSweep) {
		for k, at := range d.seen {
			if now.Sub(at) > d.window {
				delete(d.seen, k)
			}
		}
		d.nextSweep = now.Add(d.window)
	}
	if at, ok := d.seen[key]; ok && now.Sub(at) <= d.window {
		return true
	}
	if len(d.seen) < ratelimit.MaxTrackedClients {
		d.seen[key] = now
	}

	return false
}

// feedbackTurnedAway counts a post or vote a check refused and says why at debug level, never what it said. It
// writes the failure response unless there is none to write, as for the honeypot.
func (s *Service) feedbackTurnedAway(w http.ResponseWriter, r *http.Request, projectID string, reason string, err error) {
	ctx := r.Context()
	s.Logger.Ctx(ctx).Debug("feedback turned away", zap.String("reason", reason), zap.String("project_id", projectID))
	if recordErr := s.FeedbackDataSvc.RecordFeedbackBlocked(ctx, projectID, reason); recordErr != nil {
		s.Logger.Ctx(ctx).Error("record feedback blocked error", zap.Error(recordErr), zap.String("project_id", projectID))
	}
	if err == nil {
		return
	}
	status := http.StatusBadRequest
	if reason == thunderdome.FeedbackBlockVoter {
		status = http.StatusTooManyRequests
	}
	web.Failure(w, status, web.Errorf(web.EINVALID, err.Error()))
}
