// Package embed turns the link of a supported service into the address its player or viewer is shown from, so that
// a page can hold only embeds of an allowlist and never an arbitrary frame.
package embed

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Language is the language of the fenced code block that holds an embed's link
const Language = "embed"

// MaxLinkLength is the longest link an embed holds
const MaxLinkLength = 2048

// Result is a link along with where it is shown from
type Result struct {
	// Service is the key of the service, such as youtube
	Service string `json:"service"`
	// Name is what the service is called
	Name string `json:"name"`
	// URL is the link as the page holds it
	URL string `json:"url"`
	// EmbedURL is the address the frame loads, always on an origin the service names
	EmbedURL string `json:"embedUrl"`
}

// Service is a site whose links can be embedded
type Service struct {
	Key  string
	Name string
	// Origins are the only addresses a frame of it loads from, which the content security policy allows
	Origins []string
	// hosts are the names a link of it may have
	hosts   []string
	resolve func(link *url.URL) (string, bool)
}

// Policy is the services an instance allows. The zero value, and nil, allow none.
type Policy struct {
	services []Service
}

var (
	youtubeID    = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	digits       = regexp.MustCompile(`^[0-9]{1,20}$`)
	vimeoHash    = regexp.MustCompile(`^[0-9a-f]{6,32}$`)
	loomID       = regexp.MustCompile(`^[0-9a-f]{32}$`)
	miroID       = regexp.MustCompile(`^[A-Za-z0-9_=-]{8,64}$`)
	googleID     = regexp.MustCompile(`^[A-Za-z0-9_-]{20,100}$`)
	uuid         = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	codepenID    = regexp.MustCompile(`^[A-Za-z0-9]{4,20}$`)
	codepenUser  = regexp.MustCompile(`^[A-Za-z0-9_-]{1,60}$`)
	spotifyID    = regexp.MustCompile(`^[A-Za-z0-9]{10,30}$`)
	spotifyKinds = []string{"track", "album", "playlist", "episode", "show", "artist"}
)

// all are the services that can be allowed, in the order they are listed
var all = []Service{
	{
		Key: "youtube", Name: "YouTube",
		// the player that sets no cookies until it is played
		Origins: []string{"https://www.youtube-nocookie.com"},
		hosts:   []string{"youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be", "www.youtube-nocookie.com"},
		resolve: resolveYouTube,
	},
	{
		Key: "vimeo", Name: "Vimeo",
		Origins: []string{"https://player.vimeo.com"},
		hosts:   []string{"vimeo.com", "www.vimeo.com", "player.vimeo.com"},
		resolve: resolveVimeo,
	},
	{
		Key: "loom", Name: "Loom",
		Origins: []string{"https://www.loom.com"},
		hosts:   []string{"loom.com", "www.loom.com"},
		resolve: resolveLoom,
	},
	{
		Key: "figma", Name: "Figma",
		Origins: []string{"https://www.figma.com"},
		hosts:   []string{"figma.com", "www.figma.com"},
		resolve: resolveFigma,
	},
	{
		Key: "miro", Name: "Miro",
		Origins: []string{"https://miro.com"},
		hosts:   []string{"miro.com", "www.miro.com"},
		resolve: resolveMiro,
	},
	{
		Key: "google", Name: "Google Docs, Sheets and Slides",
		Origins: []string{"https://docs.google.com"},
		hosts:   []string{"docs.google.com"},
		resolve: resolveGoogle,
	},
	{
		Key: "lucid", Name: "Lucid",
		Origins: []string{"https://lucid.app"},
		hosts:   []string{"lucid.app", "www.lucid.app"},
		resolve: resolveLucid,
	},
	{
		Key: "codepen", Name: "CodePen",
		Origins: []string{"https://codepen.io"},
		hosts:   []string{"codepen.io", "www.codepen.io"},
		resolve: resolveCodePen,
	},
	{
		Key: "spotify", Name: "Spotify",
		Origins: []string{"https://open.spotify.com"},
		hosts:   []string{"open.spotify.com"},
		resolve: resolveSpotify,
	},
}

// Keys lists the services that can be allowed
func Keys() []string {
	keys := make([]string, len(all))
	for i, service := range all {
		keys[i] = service.Key
	}

	return keys
}

// New allows the services keys name, or every one when none are named. It reports a key that is no service.
func New(keys []string) (*Policy, error) {
	if len(keys) == 0 {
		return &Policy{services: slices.Clone(all)}, nil
	}
	policy := &Policy{}
	for _, key := range keys {
		key = strings.ToLower(strings.TrimSpace(key))
		if key == "" {
			continue
		}
		i := slices.IndexFunc(all, func(s Service) bool { return s.Key == key })
		if i < 0 {
			return nil, fmt.Errorf("unknown embed service %q, known are %s", key, strings.Join(Keys(), ", "))
		}
		if !slices.ContainsFunc(policy.services, func(s Service) bool { return s.Key == key }) {
			policy.services = append(policy.services, all[i])
		}
	}

	return policy, nil
}

// Enabled is whether any service is allowed
func (p *Policy) Enabled() bool {
	return p != nil && len(p.services) > 0
}

// Services lists the allowed services
func (p *Policy) Services() []Service {
	if p == nil {
		return nil
	}

	return p.services
}

// FrameOrigins are the origins a frame may load from, for the content security policy. They are never more than the
// allowed services' own.
func (p *Policy) FrameOrigins() []string {
	origins := make([]string, 0)
	for _, service := range p.Services() {
		origins = append(origins, service.Origins...)
	}

	return origins
}

// Resolve gives where a link is shown from, false when it isn't a link of an allowed service. Only plain https links
// are, with no sign-in details or port.
func (p *Policy) Resolve(raw string) (Result, bool) {
	raw = strings.TrimSpace(raw)
	if !p.Enabled() || raw == "" || len(raw) > MaxLinkLength {
		return Result{}, false
	}
	link, err := url.Parse(raw)
	if err != nil || link.Scheme != "https" || link.User != nil || link.Port() != "" || link.Opaque != "" {
		return Result{}, false
	}
	host := strings.ToLower(link.Hostname())
	for _, service := range p.services {
		if !slices.Contains(service.hosts, host) {
			continue
		}
		if embedURL, ok := service.resolve(link); ok {
			return Result{Service: service.Key, Name: service.Name, URL: raw, EmbedURL: embedURL}, true
		}
	}

	return Result{}, false
}

func segments(link *url.URL) []string {
	return strings.FieldsFunc(link.EscapedPath(), func(r rune) bool { return r == '/' })
}

func resolveYouTube(link *url.URL) (string, bool) {
	var id string
	parts := segments(link)
	switch strings.ToLower(link.Hostname()) {
	case "youtu.be":
		if len(parts) == 1 {
			id = parts[0]
		}
	default:
		switch {
		case len(parts) == 1 && parts[0] == "watch":
			id = link.Query().Get("v")
		case len(parts) == 2 && slices.Contains([]string{"embed", "shorts", "live", "v"}, parts[0]):
			id = parts[1]
		}
	}
	if !youtubeID.MatchString(id) {
		return "", false
	}

	return "https://www.youtube-nocookie.com/embed/" + id, true
}

func resolveVimeo(link *url.URL) (string, bool) {
	parts := segments(link)
	if strings.ToLower(link.Hostname()) == "player.vimeo.com" {
		if len(parts) != 2 || parts[0] != "video" {
			return "", false
		}
		parts = parts[1:]
	}
	if len(parts) == 0 || len(parts) > 2 || !digits.MatchString(parts[0]) {
		return "", false
	}
	// do not track, and a private video's hash
	embedURL := "https://player.vimeo.com/video/" + parts[0] + "?dnt=1"
	hash := link.Query().Get("h")
	if len(parts) == 2 {
		hash = parts[1]
	}
	if hash != "" {
		if !vimeoHash.MatchString(hash) {
			return "", false
		}
		embedURL += "&h=" + hash
	}

	return embedURL, true
}

func resolveLoom(link *url.URL) (string, bool) {
	parts := segments(link)
	if len(parts) != 2 || (parts[0] != "share" && parts[0] != "embed") || !loomID.MatchString(parts[1]) {
		return "", false
	}

	return "https://www.loom.com/embed/" + parts[1], true
}

func resolveFigma(link *url.URL) (string, bool) {
	parts := segments(link)
	if len(parts) < 2 || !slices.Contains([]string{"file", "design", "proto", "board", "slides", "deck"}, parts[0]) {
		return "", false
	}
	// Figma's embed takes the link to the file as it is
	shown := url.URL{Scheme: "https", Host: "www.figma.com", Path: link.Path, RawQuery: link.RawQuery}
	query := url.Values{"embed_host": {"thunderdome"}, "url": {shown.String()}}

	return "https://www.figma.com/embed?" + query.Encode(), true
}

func resolveMiro(link *url.URL) (string, bool) {
	parts := segments(link)
	if len(parts) < 3 || parts[0] != "app" || parts[1] != "board" || !miroID.MatchString(parts[2]) {
		return "", false
	}

	return "https://miro.com/app/live-embed/" + url.PathEscape(parts[2]) + "/", true
}

func resolveGoogle(link *url.URL) (string, bool) {
	parts := segments(link)
	if len(parts) < 3 || parts[1] != "d" || !googleID.MatchString(parts[2]) {
		return "", false
	}
	var tail string
	switch parts[0] {
	case "document", "spreadsheets":
		tail = "/preview"
	case "presentation":
		tail = "/embed"
	default:
		return "", false
	}

	return "https://docs.google.com/" + parts[0] + "/d/" + parts[2] + tail, true
}

func resolveLucid(link *url.URL) (string, bool) {
	parts := segments(link)
	if len(parts) < 2 || parts[0] != "lucidchart" || !uuid.MatchString(parts[1]) {
		return "", false
	}

	return "https://lucid.app/documents/embedded/" + parts[1], true
}

func resolveCodePen(link *url.URL) (string, bool) {
	parts := segments(link)
	if len(parts) != 3 || !slices.Contains([]string{"pen", "full", "embed"}, parts[1]) ||
		!codepenUser.MatchString(parts[0]) || !codepenID.MatchString(parts[2]) {
		return "", false
	}

	return "https://codepen.io/" + parts[0] + "/embed/" + parts[2] + "?default-tab=result", true
}

func resolveSpotify(link *url.URL) (string, bool) {
	parts := segments(link)
	// a link may begin with the language, as intl-de
	if len(parts) > 0 && strings.HasPrefix(parts[0], "intl-") {
		parts = parts[1:]
	}
	if len(parts) != 2 || !slices.Contains(spotifyKinds, parts[0]) || !spotifyID.MatchString(parts[1]) {
		return "", false
	}

	return "https://open.spotify.com/embed/" + parts[0] + "/" + parts[1], true
}

// Catalog lists the allowed services and the names a link of each has, which the editor knows a pasted link to embed
// by. The server still decides what is shown.
func (p *Policy) Catalog() []thunderdome.WikiEmbedService {
	listing := make([]thunderdome.WikiEmbedService, 0)
	for _, service := range p.Services() {
		listing = append(listing, thunderdome.WikiEmbedService{Key: service.Key, Name: service.Name, Hosts: slices.Clone(service.hosts)})
	}

	return listing
}
