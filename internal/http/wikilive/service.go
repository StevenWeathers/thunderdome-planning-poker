// Package wikilive lets several people write a wiki page at once. Each writer's editor holds the page as a shared
// document, and this relays the changes between them. The changes are kept only while someone is writing, and nothing
// is saved to the page until one of them saves it.
package wikilive

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

const (
	// maxMessageBytes is the largest change one message may carry, which the whole document is when it is sent
	maxMessageBytes = 8 << 20
	// maxRoomBytes is the most the changes kept for one page may take up
	maxRoomBytes = 16 << 20
	// rejoinEvery is how often everyone is made to connect again, so that what they may do is checked again
	rejoinEvery = 10 * time.Minute
	// rejoinGrace is how long their changes are kept for them to come back
	rejoinGrace = 30 * time.Second
)

// errRoomFull refuses changes beyond what is kept for a page
var errRoomFull = errors.New("WIKI_LIVE_FULL")

// room is a page being written
type room struct {
	// epoch says which shared document this is, changes to one mean nothing to another
	epoch string
	// version of the page that what is written was made from
	version int
	// log are the changes, as the editors encode them, the first numbered first
	log     []string
	first   int
	bytes   int
	members int
	// resumed rooms were made by someone connecting again, whose document is the one to carry on from
	resumed bool
	// keepUntil keeps a room with nobody in it, when it was the server that sent them away
	keepUntil time.Time
}

// Store keeps the changes of the pages being written in one place for every node, when there are several. Without
// one each node keeps its own, which is right for a single node.
type Store interface {
	// Enter counts a writer into the page's room, making it when they are the first
	Enter(ctx context.Context, pageID string, version int, epoch string) (Joined, error)
	// Leave counts a writer out
	Leave(ctx context.Context, pageID string) error
	// Keep adds a change and returns its number, kept false when it was not taken. ErrRoomFull when it is too much.
	Keep(ctx context.Context, pageID string, update string, onlyFirst bool) (n int, kept bool, err error)
	// Compact replaces the changes before upTo with the state
	Compact(ctx context.Context, pageID string, upTo int, state string) error
	// Saved notes the version the page was saved as
	Saved(ctx context.Context, pageID string, version int) error
	// Hold keeps the rooms this node has writers in for a while after they are sent away
	Hold(ctx context.Context, grace time.Duration) error
}

// ErrRoomFull refuses changes beyond what is kept for a page
var ErrRoomFull = errRoomFull

// MaxRoomBytes is the most the changes kept for one page may take up
const MaxRoomBytes = maxRoomBytes

// Joined is what a writer is told on connecting
type Joined struct {
	Epoch   string `json:"epoch"`
	Version int    `json:"version"`
	// Updates are the changes so far, and Next the number of the one after them
	Updates []string `json:"updates"`
	Next    int      `json:"next"`
	// Seed is whether whoever is told may start the document from the saved page
	Seed bool `json:"seed"`
}

type change struct {
	N int    `json:"n"`
	U string `json:"u"`
}

type compaction struct {
	UpTo  int    `json:"upTo"`
	State string `json:"state"`
}

// Service relays the changes of the pages being written
type Service struct {
	hub    *wshub.Hub
	logger *otelzap.Logger
	mu     sync.Mutex
	rooms  map[string]*room
	store  Store
}

// New makes a service, whose config says where connections may come from
func New(config wshub.Config, logger *otelzap.Logger, store Store) *Service {
	s := &Service{logger: logger, rooms: make(map[string]*room), store: store}
	config.MaxMessageBytes = maxMessageBytes
	config.Namespace = "wikilive"
	s.hub = wshub.NewHub(logger, config, map[string]func(context.Context, string, string, string) (any, []byte, error, bool){
		"update":    s.update,
		"seed":      s.seed,
		"compact":   s.compact,
		"awareness": s.awareness,
		"saved":     s.saved,
	}, map[string]struct{}{}, nil, nil)
	go s.hub.Run()
	go func() {
		for range time.Tick(rejoinEvery) {
			s.disconnectAll()
		}
	}()

	return s
}

// Join connects a writer to a page, which they must already be known to be able to write. The version is that of the
// saved page, and the epoch that of the document they hold, empty when they hold none.
func (s *Service) Join(w http.ResponseWriter, r *http.Request, pageID string, userID string, version int,
	epoch string,
) {
	upgrader := s.hub.CreateWebsocketUpgrader()
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Ctx(r.Context()).Warn("websocket upgrade error", zap.Error(err), zap.String("page_id", pageID))
		return
	}

	// registered first, so that no change made meanwhile is missed. One told twice is harmless.
	sub := s.hub.NewSubscriber(ws, userID, pageID)
	joinedRoom, err := s.join(r.Context(), pageID, version, epoch)
	if err != nil {
		s.logger.Ctx(r.Context()).Error("wiki live join failed", zap.Error(err), zap.String("page_id", pageID))
		_ = ws.Close()
		return
	}
	value, _ := json.Marshal(joinedRoom)
	_ = sub.Conn.Write(websocket.TextMessage, wshub.CreateSocketEvent("init", string(value), userID))

	go sub.WritePump()
	ctx := context.WithoutCancel(r.Context())
	go func() {
		sub.ReadPump(ctx, s.hub)
		s.depart(ctx, pageID)
	}()
}

func (s *Service) join(ctx context.Context, pageID string, version int, epoch string) (Joined, error) {
	if s.store != nil {
		return s.store.Enter(ctx, pageID, version, epoch)
	}

	return s.enter(pageID, version, epoch), nil
}

func (s *Service) depart(ctx context.Context, pageID string) {
	if s.store == nil {
		s.leave(pageID)
		return
	}
	if err := s.store.Leave(ctx, pageID); err != nil {
		s.logger.Ctx(ctx).Error("wiki live leave failed", zap.Error(err), zap.String("page_id", pageID))
	}
}

// enter counts a writer into the page's room, making it when they are the first
func (s *Service) enter(pageID string, version int, epoch string) Joined {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sweep()
	r := s.rooms[pageID]
	if r == nil {
		r = &room{epoch: uuid.NewString(), version: version}
		if _, err := uuid.Parse(epoch); err == nil {
			r.epoch, r.resumed = epoch, true
		}
		s.rooms[pageID] = r
	}
	r.members++

	return Joined{
		Epoch: r.epoch, Version: r.version, Updates: append([]string{}, r.log...), Next: r.first + len(r.log),
		Seed: len(r.log) == 0 && !r.resumed,
	}
}

// leave counts a writer out, and forgets the page's changes with the last
func (s *Service) leave(pageID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if r := s.rooms[pageID]; r != nil {
		r.members--
	}
	s.sweep()
}

// sweep forgets the pages nobody is writing
func (s *Service) sweep() {
	for pageID, r := range s.rooms {
		if r.members <= 0 && time.Now().After(r.keepUntil) {
			delete(s.rooms, pageID)
		}
	}
}

// keepChange keeps the change where the service keeps its logs
func (s *Service) keepChange(ctx context.Context, pageID string, userID string, update string, onlyFirst bool,
) ([]byte, error) {
	if s.store == nil {
		return s.keep(pageID, userID, update, onlyFirst)
	}
	if update == "" {
		return nil, nil
	}
	n, kept, err := s.store.Keep(ctx, pageID, update, onlyFirst)
	if err != nil || !kept {
		return nil, err
	}
	value, _ := json.Marshal(change{N: n, U: update})

	return wshub.CreateSocketEvent("update", string(value), userID), nil
}

// keep adds a change to the page's log and says what to tell its writers
func (s *Service) keep(pageID string, userID string, update string, onlyFirst bool) ([]byte, error) {
	if update == "" {
		return nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	r := s.rooms[pageID]
	if r == nil || (onlyFirst && (len(r.log) > 0 || r.first > 0 || r.resumed)) {
		return nil, nil
	}
	if r.bytes+len(update) > maxRoomBytes {
		return nil, errRoomFull
	}
	n := r.first + len(r.log)
	r.log = append(r.log, update)
	r.bytes += len(update)
	value, _ := json.Marshal(change{N: n, U: update})

	return wshub.CreateSocketEvent("update", string(value), userID), nil
}

func (s *Service) update(ctx context.Context, pageID string, userID string, value string) (any, []byte, error, bool) {
	msg, err := s.keepChange(ctx, pageID, userID, value, false)

	return nil, msg, err, false
}

// seed starts a document from the saved page. Only the first is taken, as two starts would show the page twice.
func (s *Service) seed(ctx context.Context, pageID string, userID string, value string) (any, []byte, error, bool) {
	msg, err := s.keepChange(ctx, pageID, userID, value, true)

	return nil, msg, err, false
}

// compact replaces the changes a writer has had with the one document they make
func (s *Service) compact(ctx context.Context, pageID string, _ string, value string) (any, []byte, error, bool) {
	var c compaction
	if err := json.Unmarshal([]byte(value), &c); err != nil || c.State == "" {
		return nil, nil, nil, false
	}
	if s.store != nil {
		if err := s.store.Compact(ctx, pageID, c.UpTo, c.State); err != nil {
			s.logger.Ctx(ctx).Error("wiki live compact failed", zap.Error(err), zap.String("page_id", pageID))
		}

		return nil, nil, nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	r := s.rooms[pageID]
	// changes made since they had them stay after it
	if r == nil || c.UpTo <= r.first+1 || c.UpTo > r.first+len(r.log) {
		return nil, nil, nil, false
	}
	r.log = append([]string{c.State}, r.log[c.UpTo-r.first:]...)
	r.first = c.UpTo - 1
	r.bytes = 0
	for _, update := range r.log {
		r.bytes += len(update)
	}

	return nil, nil, nil, false
}

// awareness passes on where a writer's cursor is, which is not kept
func (s *Service) awareness(_ context.Context, _ string, userID string, value string) (any, []byte, error, bool) {
	return nil, wshub.CreateSocketEvent("awareness", value, userID), nil, false
}

// saved tells the other writers that the page was saved, and as which version
func (s *Service) saved(ctx context.Context, pageID string, userID string, value string) (any, []byte, error, bool) {
	var save struct {
		Version int    `json:"version"`
		Title   string `json:"title"`
	}
	if err := json.Unmarshal([]byte(value), &save); err != nil || save.Version < 1 {
		return nil, nil, nil, false
	}
	if s.store != nil {
		if err := s.store.Saved(ctx, pageID, save.Version); err != nil {
			s.logger.Ctx(ctx).Error("wiki live saved failed", zap.Error(err), zap.String("page_id", pageID))
		}

		return nil, wshub.CreateSocketEvent("saved", value, userID), nil, false
	}
	s.mu.Lock()
	if r := s.rooms[pageID]; r != nil && save.Version > r.version {

		r.version = save.Version
	}
	s.mu.Unlock()

	return nil, wshub.CreateSocketEvent("saved", value, userID), nil, false
}

// disconnectAll sends every writer away to connect again, keeping what they have written meanwhile
func (s *Service) disconnectAll() {
	if s.store != nil {
		if err := s.store.Hold(context.Background(), rejoinGrace); err != nil {
			s.logger.Ctx(context.Background()).Error("wiki live hold failed", zap.Error(err))
		}
		s.hub.RevokeAll()

		return
	}
	s.mu.Lock()

	for _, r := range s.rooms {
		r.keepUntil = time.Now().Add(rejoinGrace)
	}
	s.mu.Unlock()
	s.hub.RevokeAll()
}

// DisconnectUser closes a user's connections, used once they may no longer sign in
func (s *Service) DisconnectUser(userID string) {
	s.hub.RevokeUser(userID)
}

// DisconnectNonMembers makes everyone connect again, when who may write what has changed. Their documents are kept and
// sent again by those who still may.
func (s *Service) DisconnectNonMembers(context.Context) {
	s.disconnectAll()
}
