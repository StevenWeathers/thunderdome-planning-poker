package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// longer than a job's calls can take, after which another instance may run it
	jobLease = 2 * time.Minute
	// how long to wait for new work when there is none, covering jobs queued by other instances and retries
	jobPoll        = 5 * time.Second
	jobMaxAttempts = 5
	retryBase      = 30 * time.Second
	retryMax       = time.Hour
)

// EstimateStore keeps what games send to other tools
type EstimateStore interface {
	SendEstimates(ctx context.Context, pokerID string) (bool, error)
	SetSendEstimates(ctx context.Context, pokerID string, enabled bool) error
	// EstimateSource returns thunderdome.ErrEstimateStoryNotLinked for a story not of the game or not from a tool
	EstimateSource(ctx context.Context, pokerID string, storyID string) (string, thunderdome.ExternalRef, error)
	GameEstimates(ctx context.Context, pokerID string) ([]*thunderdome.StoryEstimate, error)
	EstimateField(ctx context.Context, pokerID string, ref thunderdome.ExternalRef) (string, error)
	SetEstimateField(ctx context.Context, pokerID string, ref thunderdome.ExternalRef, fieldID string) error
	UserIsAdmin(ctx context.Context, userID string) (bool, error)
	Enqueue(ctx context.Context, job thunderdome.Job) error
	Claim(ctx context.Context, lease time.Duration) (thunderdome.Job, bool, error)
	Finish(ctx context.Context, job thunderdome.Job, state string, reason string, detail string, runAfter time.Duration) error
}

// GameEstimates returns what a game has sent to the tools its stories came from
func (s *Service) GameEstimates(ctx context.Context, pokerID string) (thunderdome.GameEstimates, error) {
	var estimates thunderdome.GameEstimates
	var err error
	if estimates.Enabled, err = s.Estimates.SendEstimates(ctx, pokerID); err != nil {
		return estimates, err
	}
	estimates.Stories, err = s.Estimates.GameEstimates(ctx, pokerID)

	return estimates, err
}

// SetSendEstimates turns a game's sending of estimates on or off
func (s *Service) SetSendEstimates(ctx context.Context, pokerID string, enabled bool) error {
	return s.Estimates.SetSendEstimates(ctx, pokerID, enabled)
}

// QueueEstimate asks for a story's points to be sent to the issue it came from, with the connection of the person who
// saved them. It only touches the database, so saving points never waits on the other tool. Nothing happens for a game
// that doesn't send estimates, a story from no tool, or points that aren't an estimate.
func (s *Service) QueueEstimate(ctx context.Context, pokerID string, userID string, storyID string) error {
	enabled, err := s.Estimates.SendEstimates(ctx, pokerID)
	if err != nil || !enabled {
		return err
	}
	points, ref, err := s.Estimates.EstimateSource(ctx, pokerID, storyID)
	if errors.Is(err, thunderdome.ErrEstimateStoryNotLinked) {
		return nil
	} else if err != nil {
		return err
	}
	if slices.Contains(thunderdome.NonEstimates, points) {
		return nil
	}

	actor, err := s.actor(ctx, userID)
	if err != nil {
		return err
	}
	conn, reason, err := s.writingConnection(ctx, actor, ref)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(thunderdome.EstimatePayload{PokerID: pokerID, Value: points})
	if err != nil {
		return fmt.Errorf("marshal estimate payload: %w", err)
	}
	job := thunderdome.Job{
		Kind: thunderdome.JobKindEstimate, StoryID: storyID, UserID: userID, ConnectionID: conn.ID,
		Payload: payload,
		State:   thunderdome.JobStatePending, Reason: reason,
	}
	if reason != "" {
		job.State = thunderdome.JobStateSkipped
	}
	if err := s.Estimates.Enqueue(ctx, job); err != nil {
		return err
	}
	s.wake()

	return nil
}

// EstimateFields lists where the actor could write a story's estimate, and the field the game has chosen
func (s *Service) EstimateFields(ctx context.Context, actor Actor, pokerID string, storyID string,
) ([]thunderdome.EstimateField, string, error) {
	_, ref, err := s.Estimates.EstimateSource(ctx, pokerID, storyID)
	if err != nil {
		return nil, "", err
	}
	writer, conn, err := s.estimateWriterFor(ctx, actor, ref)
	if err != nil {
		return nil, "", err
	}
	fields, err := writer.EstimateFields(ctx, ref.ExternalID)
	if err != nil {
		return nil, "", s.writeError(ctx, conn, err)
	}
	if fields == nil {
		fields = []thunderdome.EstimateField{}
	}
	chosen, err := s.Estimates.EstimateField(ctx, pokerID, ref)

	return fields, chosen, err
}

// SetEstimateField chooses the field for a game's estimates to the story's project, from those the tool offers
func (s *Service) SetEstimateField(ctx context.Context, actor Actor, pokerID string, storyID string, fieldID string,
) error {
	fields, _, err := s.EstimateFields(ctx, actor, pokerID, storyID)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(fields, func(f thunderdome.EstimateField) bool { return f.ID == fieldID }) {
		return thunderdome.ErrEstimateFieldInvalid
	}
	_, ref, err := s.Estimates.EstimateSource(ctx, pokerID, storyID)
	if err != nil {
		return err
	}

	return s.Estimates.SetEstimateField(ctx, pokerID, ref, fieldID)
}

// estimateWriterFor opens the actor's own connection to a story's site for writing
func (s *Service) estimateWriterFor(ctx context.Context, actor Actor, ref thunderdome.ExternalRef,
) (EstimateWriter, thunderdome.Connection, error) {
	conn, reason, err := s.writingConnection(ctx, actor, ref)
	if err != nil {
		return nil, conn, err
	}
	switch reason {
	case thunderdome.SendReasonSubscription:
		return nil, conn, thunderdome.ErrConnectionSubscriptionNeeded
	case thunderdome.SendReasonReconnect:
		return nil, conn, thunderdome.ErrConnectionReconnectRequired
	case thunderdome.SendReasonNoConnection:
		return nil, conn, thunderdome.ErrConnectionNotFound
	case thunderdome.SendReasonReadOnly:
		return nil, conn, thunderdome.ErrConnectionReadOnly
	}
	writer, err := s.openWriter(ctx, conn)

	return writer, conn, err
}

// writingConnection finds the actor's connection to a story's site that may write, or the reason there is none
func (s *Service) writingConnection(ctx context.Context, actor Actor, ref thunderdome.ExternalRef,
) (thunderdome.Connection, string, error) {
	var none thunderdome.Connection
	if err := s.checkSubscribed(ctx, actor); err != nil {
		return none, thunderdome.SendReasonSubscription, nil
	}
	connections, err := s.Store.ListConnections(ctx, actor.UserID)
	if err != nil {
		return none, "", err
	}

	reason := thunderdome.SendReasonNoConnection
	for _, conn := range connections {
		if conn.Provider != ref.Provider || !sameSite(conn.BaseURL, ref.BaseURL) {
			continue
		}
		switch {
		case conn.Access != thunderdome.ConnectionAccessWrite:
			if reason == thunderdome.SendReasonNoConnection {
				reason = thunderdome.SendReasonReadOnly
			}
		case conn.Status == thunderdome.ConnectionStatusReconnect:
			reason = thunderdome.SendReasonReconnect
		default:
			return conn, "", nil
		}
	}

	return none, reason, nil
}

func sameSite(a string, b string) bool {
	normalize := func(address string) string {
		if normalized, err := NormalizeAddress(address, false); err == nil {
			return normalized
		}
		return strings.TrimRight(address, "/")
	}

	return normalize(a) == normalize(b)
}

func (s *Service) openWriter(ctx context.Context, conn thunderdome.Connection) (EstimateWriter, error) {
	client, err := s.openClient(ctx, conn)
	if err != nil {
		return nil, err
	}
	writer, ok := client.(EstimateWriter)
	if !ok {
		return nil, thunderdome.ErrConnectionUnsupported
	}

	return writer, nil
}

// openClient opens a connection with its stored token, which is marked as needing to be replaced when it can't be read
func (s *Service) openClient(ctx context.Context, conn thunderdome.Connection) (Client, error) {
	provider, err := s.Registry.Provider(conn.Provider)
	if err != nil {
		return nil, err
	}
	secret, err := s.Store.GetSecret(ctx, conn.ID)
	if errors.Is(err, thunderdome.ErrConnectionReconnectRequired) {
		s.record(ctx, conn.ID, s.Store.RecordFailure(ctx, conn.ID, err.Error(), true))
		return nil, err
	} else if err != nil {
		return nil, err
	}
	client, err := provider.Open(conn, StaticToken(secret.Token), s.HTTPClient)
	if err != nil {
		return nil, fmt.Errorf("open connection: %w", err)
	}

	return client, nil
}

// writeError turns an error from calling a tool for a person into one that is safe to show
func (s *Service) writeError(ctx context.Context, conn thunderdome.Connection, err error) error {
	var refused *thunderdome.WriteRefusedError
	switch {
	case errors.Is(err, thunderdome.ErrConnectionUnauthorized):
		s.Rejected(ctx, conn.ID)
		return thunderdome.ErrConnectionUnauthorized
	case errors.Is(err, httpx.ErrAddressNotAllowed):
		return thunderdome.ErrConnectionAddressNotAllowed
	case errors.As(err, &refused):
		return refused
	case errors.Is(err, thunderdome.ErrPageInvalid):
		return thunderdome.ErrPageInvalid
	default:
		s.Logger.Ctx(ctx).Warn("connection write failed", zap.Error(err), zap.String("connection_id", conn.ID))
		return thunderdome.ErrConnectionFailed
	}
}

func (s *Service) actor(ctx context.Context, userID string) (Actor, error) {
	admin, err := s.Estimates.UserIsAdmin(ctx, userID)

	return Actor{UserID: userID, IsAdmin: admin}, err
}

// wake tells the worker there is something to do, without waiting for it
func (s *Service) wake() {
	select {
	case s.Wake <- struct{}{}:
	default:
	}
}

// RunJobs sends what is queued until the context ends. Each instance of the app runs one.
func (s *Service) RunJobs(ctx context.Context) {
	ticker := time.NewTicker(jobPoll)
	defer ticker.Stop()

	for {
		for {
			ran, err := s.RunNextJob(ctx)
			if !ran && err == nil && s.Imports != nil {
				ran, err = s.RunNextImport(ctx)
			}
			if err != nil {
				s.Logger.Ctx(ctx).Error("integration job error", zap.Error(err))
			}
			if !ran || err != nil {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-s.Wake:
		case <-ticker.C:
		}
	}
}

// outcome is how a job ended
type outcome struct {
	state    string
	reason   string
	detail   string
	runAfter time.Duration
}

func skipped(reason string) outcome {
	return outcome{state: thunderdome.JobStateSkipped, reason: reason}
}

func failed(reason string, detail string) outcome {
	return outcome{state: thunderdome.JobStateFailed, reason: reason, detail: detail}
}

// RunNextJob runs one job that is due, reporting whether there was one
func (s *Service) RunNextJob(ctx context.Context) (bool, error) {
	job, ok, err := s.Estimates.Claim(ctx, jobLease)
	if err != nil || !ok {
		return false, err
	}

	var result outcome
	switch {
	case job.Kind != thunderdome.JobKindEstimate && job.Kind != thunderdome.JobKindStoryImages:
		result = failed(thunderdome.SendReasonFailed, "")
	// claimed this often without finishing, something about it stops the app
	case job.Attempts > jobMaxAttempts:
		result = failed(thunderdome.SendReasonFailed, "")
	default:
		if job.Kind == thunderdome.JobKindStoryImages {
			result, err = s.copyStoryImages(ctx, job)
		} else {
			result, err = s.sendEstimate(ctx, job)
		}
		if err != nil {
			s.Logger.Ctx(ctx).Warn("job error", zap.Error(err), zap.String("job_id", job.ID),
				zap.String("kind", job.Kind), zap.String("connection_id", job.ConnectionID))
			result = retry(job, err)
		}
	}

	return true, s.Estimates.Finish(ctx, job, result.state, result.reason, result.detail, result.runAfter)
}

// retry waits longer after each failure, or as long as the tool asks, until giving up
func retry(job thunderdome.Job, err error) outcome {
	if job.Attempts >= jobMaxAttempts {
		return failed(thunderdome.SendReasonFailed, "")
	}
	wait := retryBase << (2 * (job.Attempts - 1))
	var limited *thunderdome.RateLimitedError
	if errors.As(err, &limited) {
		wait = max(limited.After, retryBase)
	}

	return outcome{state: thunderdome.JobStatePending, runAfter: min(wait, retryMax)}
}

// sendEstimate sends one estimate, checking again that it should be, since time has passed since it was asked for. An
// error is something that may pass, anything else is how the job ended. Setting an estimate twice does no harm.
func (s *Service) sendEstimate(ctx context.Context, job thunderdome.Job) (outcome, error) {
	var payload thunderdome.EstimatePayload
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
	enabled, err := s.Estimates.SendEstimates(ctx, payload.PokerID)
	if err != nil {
		return outcome{}, err
	}
	if !enabled {
		return skipped(thunderdome.SendReasonDisabled), nil
	}
	_, ref, err := s.Estimates.EstimateSource(ctx, payload.PokerID, job.StoryID)
	if err != nil {
		return outcome{}, err
	}

	actor, err := s.actor(ctx, job.UserID)
	if err != nil {
		return outcome{}, err
	}
	switch {
	case s.checkSubscribed(ctx, actor) != nil:
		return skipped(thunderdome.SendReasonSubscription), nil
	case conn.Access != thunderdome.ConnectionAccessWrite:
		return skipped(thunderdome.SendReasonReadOnly), nil
	case conn.Status == thunderdome.ConnectionStatusReconnect:
		return failed(thunderdome.SendReasonReconnect, ""), nil
	// the connection's address may have changed since, and the issue is only that site's
	case conn.Provider != ref.Provider || !sameSite(conn.BaseURL, ref.BaseURL):
		return skipped(thunderdome.SendReasonNoConnection), nil
	}

	writer, err := s.openWriter(ctx, conn)
	if err != nil {
		return writeOutcome(ctx, s, conn, err)
	}
	fieldID, err := s.Estimates.EstimateField(ctx, payload.PokerID, ref)
	if err != nil {
		return outcome{}, err
	}
	if fieldID == "" {
		fields, err := writer.EstimateFields(ctx, ref.ExternalID)
		if err != nil {
			return writeOutcome(ctx, s, conn, err)
		}
		// only a field that is clearly for estimates is written without being chosen
		recommended := slices.DeleteFunc(slices.Clone(fields), func(f thunderdome.EstimateField) bool { return !f.Recommended })
		switch {
		case len(recommended) == 1:
			fieldID = recommended[0].ID
		case len(fields) == 0:
			return failed(thunderdome.SendReasonNoField, ""), nil
		default:
			return failed(thunderdome.SendReasonNeedsField, ""), nil
		}
	}

	if err := writer.SetEstimate(ctx, ref.ExternalID, fieldID, payload.Value); err != nil {
		return writeOutcome(ctx, s, conn, err)
	}
	s.Used(ctx, conn.ID, UsedForEstimate)

	return outcome{state: thunderdome.JobStateSent}, nil
}

// writeOutcome decides how a job ends after a failed call, returning the error when it is worth trying again
func writeOutcome(ctx context.Context, s *Service, conn thunderdome.Connection, err error) (outcome, error) {
	var refused *thunderdome.WriteRefusedError
	switch {
	case errors.Is(err, thunderdome.ErrConnectionUnauthorized):
		s.Rejected(ctx, conn.ID)
		return failed(thunderdome.SendReasonReconnect, ""), nil
	case errors.Is(err, thunderdome.ErrConnectionReconnectRequired):
		return failed(thunderdome.SendReasonReconnect, ""), nil
	case errors.Is(err, thunderdome.ErrConnectionUnsupported):
		return skipped(thunderdome.SendReasonUnsupportedTool), nil
	case errors.Is(err, thunderdome.ErrEstimateValueUnsupported):
		return skipped(thunderdome.SendReasonUnsupportedValue), nil
	case errors.Is(err, httpx.ErrAddressNotAllowed):
		return failed(thunderdome.SendReasonAddressNotAllowed, ""), nil
	case errors.As(err, &refused):
		return failed(thunderdome.SendReasonRefused, refused.Message), nil
	default:
		return outcome{}, err
	}
}
