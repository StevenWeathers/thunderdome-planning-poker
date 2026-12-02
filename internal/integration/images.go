package integration

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ImageStore keeps the images copied into games
type ImageStore interface {
	// StoreImportedImage returns thunderdome.ErrImageQuotaReached when the game has all it may take, and
	// thunderdome.ErrIssueTargetNotFound when the story is gone
	StoreImportedImage(ctx context.Context, pokerID string, storyID string, sourceURL string,
		image thunderdome.ProjectImage) (string, error)
	// ReplaceImportedDescription changes a story's description only while it is still the expected one
	ReplaceImportedDescription(ctx context.Context, pokerID string, storyID string, expected string,
		description string) (bool, error)
}

// copyStoryImages fetches the images of an imported story's description with the importer's connection, keeps them
// and has the story show those. Each that can't be copied stays a link to the tool, as the story was made.
func (s *Service) copyStoryImages(ctx context.Context, job thunderdome.Job) (outcome, error) {
	var payload thunderdome.StoryImagesPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return failed(thunderdome.SendReasonFailed, ""), nil
	}
	if job.ConnectionID == "" {
		return skipped(thunderdome.SendReasonNoConnection), nil
	}
	conn, err := s.Store.GetConnection(ctx, job.ConnectionID)
	if errors.Is(err, thunderdome.ErrConnectionNotFound) || (err == nil && conn.UserID != job.UserID) {
		return skipped(thunderdome.SendReasonNoConnection), nil
	} else if err != nil {
		return outcome{}, err
	}
	actor, err := s.actor(ctx, job.UserID)
	if err != nil {
		return outcome{}, err
	}
	switch {
	case s.checkSubscribed(ctx, actor) != nil:
		return skipped(thunderdome.SendReasonSubscription), nil
	case conn.Status == thunderdome.ConnectionStatusReconnect:
		return failed(thunderdome.SendReasonReconnect, ""), nil
	}

	client, err := s.openClient(ctx, conn)
	if err != nil {
		return writeOutcome(ctx, s, conn, err)
	}
	fetcher, ok := client.(Fetcher)
	if !ok {
		return skipped(thunderdome.SendReasonUnsupportedTool), nil
	}

	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(payload.HTML), body)
	if err != nil {
		return failed(thunderdome.SendReasonFailed, ""), nil
	}
	for _, node := range nodes {
		body.AppendChild(node)
	}

	copier := imageCopy{
		service: s, fetcher: fetcher, bound: map[string]string{},
		keep: func(ctx context.Context, address string, image thunderdome.ProjectImage) (string, error) {
			id, err := s.Images.StoreImportedImage(ctx, payload.PokerID, job.StoryID, address, image)
			if err != nil {
				return "", err
			}

			return "/api/battles/" + payload.PokerID + "/images/" + id, nil
		},
	}
	res, err := copier.run(ctx, body)
	switch {
	case errors.Is(err, thunderdome.ErrConnectionUnauthorized):
		s.Rejected(ctx, conn.ID)
		return failed(thunderdome.SendReasonReconnect, ""), nil
	case err != nil:
		return outcome{}, err
	case res != nil:
		return *res, nil
	}

	var rendered strings.Builder
	for node := body.FirstChild; node != nil; node = node.NextSibling {
		if err := html.Render(&rendered, node); err != nil {
			return failed(thunderdome.SendReasonFailed, ""), nil
		}
	}
	applied, err := s.Images.ReplaceImportedDescription(ctx, payload.PokerID, job.StoryID, payload.Expected,
		rendered.String())
	if err != nil {
		return outcome{}, err
	}
	if !applied {
		// edited or removed meanwhile, which is left as it is
		return skipped(thunderdome.SendReasonStoryChanged), nil
	}
	s.storiesChanged(payload.PokerID)

	return outcome{state: thunderdome.JobStateSent}, nil
}

// imageCopy is one story's images being copied
type imageCopy struct {
	service *Service
	fetcher Fetcher
	// keep stores an image where the text it is in belongs, returning the address it can be read at without the prefix
	keep func(ctx context.Context, sourceURL string, image thunderdome.ProjectImage) (string, error)
	// bound is where each address fetched has been kept, so that one used twice is fetched once
	bound  map[string]string
	copied int
	// left is how many stayed links
	left    int
	stopped bool
}

// run replaces the images under a node, returning an outcome only when the job is over
func (c *imageCopy) run(ctx context.Context, node *html.Node) (*outcome, error) {
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		switch {
		case child.Type == html.ElementNode && child.DataAtom == atom.Img:
			res, err := c.image(ctx, node, child)
			if err != nil || res != nil {
				return res, err
			}
		default:
			if res, err := c.run(ctx, child); err != nil || res != nil {
				return res, err
			}
		}
		child = next
	}

	return nil, nil
}

func (c *imageCopy) image(ctx context.Context, parent *html.Node, img *html.Node) (*outcome, error) {
	var candidates []string
	for _, key := range []string{"data-full", "src"} {
		if address := attr(img, key); address != "" && !slices.Contains(candidates, address) {
			candidates = append(candidates, address)
		}
	}

	if !c.stopped && c.copied < thunderdome.StoryImagesMaxPerStory {
		for _, address := range candidates {
			stored, res, err := c.fetch(ctx, address)
			if err != nil || res != nil {
				return res, err
			}
			if stored != "" {
				c.copied++
				img.Attr = []html.Attribute{{Key: "src", Val: c.service.PathPrefix + stored}, {Key: "alt", Val: attr(img, "alt")}}
				return nil, nil
			}
			if c.stopped {
				break
			}
		}
	}

	// it stays a link, to the larger one where there is one
	c.left++
	label := attr(img, "alt")
	if label == "" {
		label = "image"
	}
	text := &html.Node{Type: html.TextNode, Data: label}
	if inLink(parent) || len(candidates) == 0 {
		parent.InsertBefore(text, img)
	} else {
		link := &html.Node{Type: html.ElementNode, Data: "a", DataAtom: atom.A, Attr: []html.Attribute{{Key: "href", Val: candidates[0]}}}
		link.AppendChild(text)
		parent.InsertBefore(link, img)
	}
	parent.RemoveChild(img)

	return nil, nil
}

// fetch keeps the image at an address, returning where it can now be read. It returns nothing for one that can't be
// used, an outcome when the job is over, and an error when asking again later may work.
func (c *imageCopy) fetch(ctx context.Context, address string) (string, *outcome, error) {
	if stored, ok := c.bound[address]; ok {
		return stored, nil, nil
	}
	data, err := c.fetcher.Fetch(ctx, address, thunderdome.ProjectImageMaxBytes)
	switch {
	case errors.Is(err, thunderdome.ErrConnectionUnauthorized):
		return "", nil, err
	case err != nil && c.fetcher.IsTemporary(err):
		return "", nil, err
	case err != nil:
		return "", nil, nil
	}

	// the bytes decide whether it is an image, and of what kind
	image, err := thunderdome.NewProjectImage(data)
	if err != nil {
		return "", nil, nil
	}
	stored, err := c.keep(ctx, address, image)
	switch {
	case errors.Is(err, thunderdome.ErrImageQuotaReached):
		c.stopped = true
		return "", nil, nil
	case errors.Is(err, thunderdome.ErrIssueTargetNotFound), errors.Is(err, thunderdome.ErrItemNotFound),
		errors.Is(err, thunderdome.ErrProjectNotFound):
		res := skipped(thunderdome.SendReasonStoryChanged)
		return "", &res, nil
	case err != nil:
		return "", nil, err
	}
	c.bound[address] = stored

	return stored, nil, nil
}

func attr(node *html.Node, key string) string {
	for _, a := range node.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}

// inLink reports whether a node is, or is within, a link
func inLink(node *html.Node) bool {
	for n := node; n != nil; n = n.Parent {
		if n.Type == html.ElementNode && n.DataAtom == atom.A {
			return true
		}
	}

	return false
}

// SetStoriesNotifier gives what is told when a background job changes a game's stories
func (s *Service) SetStoriesNotifier(notify func(pokerID string)) {
	s.notifyMu.Lock()
	defer s.notifyMu.Unlock()
	s.OnStoriesChanged = notify
}

// WakeJobs has the queued jobs run now, rather than when next looked for
func (s *Service) WakeJobs() {
	s.wake()
}

// storiesChanged tells those in a game that its stories have
func (s *Service) storiesChanged(pokerID string) {
	s.notifyMu.Lock()
	notify := s.OnStoriesChanged
	s.notifyMu.Unlock()
	if notify != nil {
		notify(pokerID)
	}
}
