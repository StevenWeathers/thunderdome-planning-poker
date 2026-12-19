package reviewcycle

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// loadOf is how many peer reviews the user, named by an SQL expression, is named or set to write in the cycle c
func loadOf(user string) string {
	return `((SELECT COUNT(*) FROM thunderdome.review_pairing lp
			WHERE lp.cycle_id = c.id AND lp.review_type = 'peer' AND lp.reviewer_id = ` + user + `)
		+ (SELECT COUNT(*) FROM thunderdome.review_peer_nomination ln WHERE ln.cycle_id = c.id AND ln.peer_id = ` + user + `
			AND ` + db.ReviewPeerPending("c", "ln.subject_id", "ln.peer_id") + `))`
}

// named is true where the subject already has the user, both named by SQL expressions, as a peer in the cycle c
func named(subject string, user string) string {
	return `(EXISTS (SELECT 1 FROM thunderdome.review_pairing np WHERE np.cycle_id = c.id AND np.review_type = 'peer'
			AND np.subject_id = ` + subject + ` AND np.reviewer_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.review_peer_nomination nn
			WHERE nn.cycle_id = c.id AND nn.subject_id = ` + subject + ` AND nn.peer_id = ` + user + `))`
}

// choosable is true of an organization member ou of the cycle c that the subject could name, the cap aside
func choosable(subject string) string {
	return db.ReviewPeerEligible("c", "ou.user_id") + ` AND ou.user_id <> ` + subject + `
		AND NOT ` + db.ReviewPeerApprover("c", "ou.user_id", subject) + ` AND NOT ` + named(subject, "ou.user_id")
}

const members = ` FROM thunderdome.review_cycle c
	JOIN thunderdome.active_organization_user ou ON ou.organization_id = c.organization_id
	JOIN thunderdome.users u ON u.id = ou.user_id`

func peers(ctx context.Context, q querier, query string, args ...any) ([]*thunderdome.ReviewPeer, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("review peers error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.ReviewPeer, 0)
	for rows.Next() {
		p := &thunderdome.ReviewPeer{}
		if err := rows.Scan(&p.ID, &p.Name, &p.Load, &p.Approved); err != nil {
			return nil, fmt.Errorf("review peers scan error: %w", err)
		}
		found = append(found, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("review peers rows error: %w", err)
	}

	return found, nil
}

// ReviewPeers is what someone sees of naming peers in a cycle: their own, and those awaiting their approval. It is
// not found for anyone with neither.
func (s *Service) ReviewPeers(ctx context.Context, userID string, cycleID string) (*thunderdome.ReviewPeers, error) {
	view := &thunderdome.ReviewPeers{
		Named: make([]*thunderdome.ReviewPeer, 0), Choices: make([]*thunderdome.ReviewPeer, 0),
		ToApprove: make([]*thunderdome.ReviewPeerList, 0),
	}
	err := s.DB.QueryRowContext(ctx, `SELECT c.name, c.closed_date IS NOT NULL, c.peer_count, c.peer_cap,
			`+db.ReviewPeerSubject("c", "$2")+`
		FROM thunderdome.review_cycle c WHERE c.id = $1 AND c.due_dates ? 'peer'
			AND `+db.ReviewWriterCurrent("c", "$2"), cycleID, userID,
	).Scan(&view.CycleName, &view.Closed, &view.Count, &view.Cap, &view.CanName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrReviewCycleNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get review peers error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx, `SELECT su.id, su.name, u.id, u.name, `+loadOf("u.id")+`
		FROM thunderdome.review_peer_nomination n
		JOIN thunderdome.review_cycle c ON c.id = n.cycle_id
		JOIN thunderdome.users su ON su.id = n.subject_id
		JOIN thunderdome.users u ON u.id = n.peer_id
		WHERE c.id = $1 AND `+db.ReviewPeerApprover("c", "$2", "n.subject_id")+`
			AND `+db.ReviewPeerPending("c", "n.subject_id", "n.peer_id")+`
		ORDER BY lower(su.name), su.id, lower(u.name), u.id`, cycleID, userID)
	if err != nil {
		return nil, fmt.Errorf("list peers to approve error: %w", err)
	}
	defer rows.Close()

	var list *thunderdome.ReviewPeerList
	for rows.Next() {
		subject, peer := thunderdome.ReviewPerson{}, &thunderdome.ReviewPeer{}
		if err := rows.Scan(&subject.ID, &subject.Name, &peer.ID, &peer.Name, &peer.Load); err != nil {
			return nil, fmt.Errorf("list peers to approve scan error: %w", err)
		}
		if list == nil || list.Subject.ID != subject.ID {
			list = &thunderdome.ReviewPeerList{Subject: subject}
			view.ToApprove = append(view.ToApprove, list)
		}
		list.Peers = append(list.Peers, peer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list peers to approve rows error: %w", err)
	}

	if !view.CanName {
		if len(view.ToApprove) == 0 {
			return nil, thunderdome.ErrReviewCycleNotFound
		}

		return view, nil
	}

	view.Named, err = peers(ctx, s.DB, `SELECT u.id, u.name, `+loadOf("u.id")+`, mine.approved
		FROM (
			SELECT reviewer_id AS peer_id, TRUE AS approved FROM thunderdome.review_pairing
				WHERE cycle_id = $1 AND review_type = 'peer' AND subject_id = $2 AND reviewer_id IS NOT NULL
			UNION ALL
			SELECT n.peer_id, FALSE FROM thunderdome.review_peer_nomination n
				JOIN thunderdome.review_cycle c ON c.id = n.cycle_id
				WHERE n.cycle_id = $1 AND n.subject_id = $2 AND `+db.ReviewPeerPending("c", "n.subject_id", "n.peer_id")+`
		) mine
		JOIN thunderdome.users u ON u.id = mine.peer_id
		JOIN thunderdome.review_cycle c ON c.id = $1
		ORDER BY lower(u.name), u.id`, cycleID, userID)
	if err != nil {
		return nil, err
	}
	view.Choices, err = peers(ctx, s.DB, `SELECT u.id, u.name, `+loadOf("u.id")+`, FALSE`+members+`
		WHERE c.id = $1 AND `+choosable("$2")+` ORDER BY lower(u.name), u.id`, cycleID, userID)
	if err != nil {
		return nil, err
	}

	return view, nil
}

// lockPeerCycle holds off other changes to an open peer review cycle, so that the limits are counted rightly
func lockPeerCycle(ctx context.Context, tx *sql.Tx, cycleID string, userID string) error {
	var closed bool
	err := tx.QueryRowContext(ctx, `SELECT c.closed_date IS NOT NULL FROM thunderdome.review_cycle c
		WHERE c.id = $1 AND c.due_dates ? 'peer' AND `+db.ReviewWriterCurrent("c", "$2")+` FOR UPDATE`,
		cycleID, userID).Scan(&closed)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrReviewCycleNotFound
	}
	if err != nil {
		return fmt.Errorf("lock review cycle error: %w", err)
	}
	if closed {
		return thunderdome.ErrReviewCycleClosed
	}

	return nil
}

// ReviewPeerName names a peer to review oneself, to be approved by one's reporting lead. With no lead there is no one
// to ask, so it is approved at once.
func (s *Service) ReviewPeerName(ctx context.Context, userID string, cycleID string, peerID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("name peer begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockPeerCycle(ctx, tx, cycleID, userID); err != nil {
		return err
	}
	var subject, full bool
	if err := tx.QueryRowContext(ctx, `SELECT `+db.ReviewPeerSubject("c", "$2")+`,
			(SELECT COUNT(*) FROM thunderdome.review_pairing p
				WHERE p.cycle_id = c.id AND p.review_type = 'peer' AND p.subject_id = $2 AND p.reviewer_id IS NOT NULL)
			+ (SELECT COUNT(*) FROM thunderdome.review_peer_nomination n WHERE n.cycle_id = c.id AND n.subject_id = $2
				AND `+db.ReviewPeerPending("c", "n.subject_id", "n.peer_id")+`)
			>= c.peer_count
		FROM thunderdome.review_cycle c WHERE c.id = $1`, cycleID, userID).Scan(&subject, &full); err != nil {
		return fmt.Errorf("name peer error: %w", err)
	}
	if !subject {
		return thunderdome.ErrReviewCycleNotFound
	}
	if full {
		return thunderdome.ErrReviewPeerLimit
	}

	result, err := tx.ExecContext(ctx, `INSERT INTO thunderdome.review_peer_nomination (cycle_id, subject_id, peer_id)
		SELECT c.id, $2, ou.user_id`+members+`
		WHERE c.id = $1 AND ou.user_id = $3 AND `+choosable("$2")+` AND `+loadOf("ou.user_id")+` < c.peer_cap`,
		cycleID, userID, peerID)
	if err != nil {
		return fmt.Errorf("name peer error: %w", err)
	}
	if err := affected(result, thunderdome.ErrReviewPeerUnavailable); err != nil {
		return err
	}

	// tells the lead, or where there is none, leaves nothing to wait for
	told, err := tellPeerLead(ctx, tx, cycleID, userID)
	if err != nil {
		return fmt.Errorf("name peer notification error: %w", err)
	}
	leads, err := told.RowsAffected()
	if err != nil {
		return fmt.Errorf("name peer result error: %w", err)
	}
	if leads == 0 {
		if err := approve(ctx, tx, cycleID, userID, []string{peerID}); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("name peer commit error: %w", err)
	}

	return nil
}

// approve turns nominations into reviews to write. All must be awaiting it.
func approve(ctx context.Context, q querier, cycleID string, subjectID string, peerIDs []string) error {
	for _, peerID := range peerIDs {
		result, err := q.ExecContext(ctx, `WITH taken AS (
				DELETE FROM thunderdome.review_peer_nomination n USING thunderdome.review_cycle c
				WHERE c.id = n.cycle_id AND n.cycle_id = $1 AND n.subject_id = $2 AND n.peer_id = $3
					AND `+db.ReviewPeerPending("c", "n.subject_id", "n.peer_id")+`
				RETURNING n.cycle_id, n.subject_id, n.peer_id
			)
			INSERT INTO thunderdome.review_pairing (cycle_id, review_type, reviewer_id, subject_id)
			SELECT cycle_id, 'peer', peer_id, subject_id FROM taken`, cycleID, subjectID, peerID)
		if err != nil {
			return fmt.Errorf("approve peer error: %w", err)
		}
		if err := affected(result, thunderdome.ErrReviewPeerUnavailable); err != nil {
			return err
		}
	}

	return nil
}

// ReviewPeersApprove is the reporting lead agreeing to peers someone named. All are approved or none.
func (s *Service) ReviewPeersApprove(ctx context.Context, userID string, cycleID string, subjectID string,
	peerIDs []string,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("approve peers begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockPeerCycle(ctx, tx, cycleID, userID); err != nil {
		return err
	}
	if err := mayApprove(ctx, tx, userID, cycleID, subjectID); err != nil {
		return err
	}
	if err := approve(ctx, tx, cycleID, subjectID, peerIDs); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("approve peers commit error: %w", err)
	}

	return nil
}

// mayApprove fails as not found unless the user approves the subject's peers
func mayApprove(ctx context.Context, q querier, userID string, cycleID string, subjectID string) error {
	var may bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.review_cycle c
		WHERE c.id = $1 AND `+db.ReviewPeerApprover("c", "$2", "$3")+`)`, cycleID, userID, subjectID).Scan(&may); err != nil {
		return fmt.Errorf("check peer approver error: %w", err)
	}
	if !may {
		return thunderdome.ErrReviewCycleNotFound
	}

	return nil
}

// ReviewPeerWithdraw takes back a peer not yet approved: the subject their own naming, or their lead turning it down
func (s *Service) ReviewPeerWithdraw(ctx context.Context, userID string, cycleID string, subjectID string,
	peerID string,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("withdraw peer begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockPeerCycle(ctx, tx, cycleID, userID); err != nil {
		return err
	}
	if userID != subjectID {
		if err := mayApprove(ctx, tx, userID, cycleID, subjectID); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.review_peer_nomination
		WHERE cycle_id = $1 AND subject_id = $2 AND peer_id = $3`, cycleID, subjectID, peerID)
	if err != nil {
		return fmt.Errorf("withdraw peer error: %w", err)
	}
	if err := affected(result, thunderdome.ErrReviewCycleNotFound); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("withdraw peer commit error: %w", err)
	}

	return nil
}

// addPeer is the cycle owner giving someone a peer reviewer, whatever the limits say
func addPeer(ctx context.Context, q querier, cycleID string, reviewerID string, subjectID string) error {
	var allowed bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.review_cycle c
		WHERE c.id = $1 AND `+db.ReviewPeerSubject("c", "$3")+` AND `+db.ReviewPeerEligible("c", "$2")+`
			AND $2::uuid <> $3::uuid)`, cycleID, reviewerID, subjectID).Scan(&allowed); err != nil {
		return fmt.Errorf("add peer review error: %w", err)
	}
	if !allowed {
		return thunderdome.ErrReviewCyclePairingInvalid
	}
	if _, err := q.ExecContext(ctx, `WITH named AS (
			DELETE FROM thunderdome.review_peer_nomination WHERE cycle_id = $1 AND peer_id = $2 AND subject_id = $3)
		INSERT INTO thunderdome.review_pairing (cycle_id, review_type, reviewer_id, subject_id)
		VALUES ($1, 'peer', $2, $3) ON CONFLICT DO NOTHING`, cycleID, reviewerID, subjectID); err != nil {
		return fmt.Errorf("add peer review error: %w", err)
	}

	return nil
}

// peerOptions lists who a cycle owner can give a peer reviewer, the reader aside, and who can be one
func (s *Service) peerOptions(ctx context.Context, cycleID string, readerID string,
	detail *thunderdome.ReviewCycleDetail,
) error {
	choices, err := peers(ctx, s.DB, `SELECT u.id, u.name, `+loadOf("u.id")+`, FALSE`+members+`
		WHERE c.id = $1 AND `+db.ReviewPeerEligible("c", "ou.user_id")+` ORDER BY lower(u.name), u.id`, cycleID)
	if err != nil {
		return err
	}
	subjects, err := peers(ctx, s.DB, `SELECT u.id, u.name, 0, FALSE`+members+`
		WHERE c.id = $1 AND ou.user_id <> $2 AND `+db.ReviewPeerSubject("c", "ou.user_id")+`
		ORDER BY lower(u.name), u.id`, cycleID, readerID)
	if err != nil {
		return err
	}
	detail.PeerChoices = choices
	for _, subject := range subjects {
		detail.PeerSubjects = append(detail.PeerSubjects, &subject.ReviewPerson)
	}

	return nil
}

// pendingPeers lists the named peers still awaiting approval, those of the reader aside, for the cycle owner
func (s *Service) pendingPeers(ctx context.Context, cycleID string, readerID string) ([]*thunderdome.ReviewPairing, error) {
	return pairings(ctx, s.DB, `SELECT '', 'peer', rv.id::text, rv.name, su.id, su.name, '', FALSE
		FROM thunderdome.review_peer_nomination p
		JOIN thunderdome.review_cycle c ON c.id = p.cycle_id
		JOIN thunderdome.users rv ON rv.id = p.peer_id
		JOIN thunderdome.users su ON su.id = p.subject_id
		WHERE p.cycle_id = $1 AND p.subject_id <> $2
			AND `+db.ReviewPeerPending("c", "p.subject_id", "p.peer_id")+`
		ORDER BY lower(su.name), su.id, lower(rv.name), rv.id`, cycleID, readerID)
}

// tellPeerLead tells whoever now approves the subject's named peers that some are waiting
func tellPeerLead(ctx context.Context, q querier, cycleID string, subjectID string) (sql.Result, error) {
	return q.ExecContext(ctx, `INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
		SELECT ou.user_id, $3::text, c.id, jsonb_build_object('name', c.name)`+members+`
		WHERE c.id = $1 AND `+db.ReviewPeerApprover("c", "ou.user_id", "$2")+`
			AND EXISTS (SELECT 1 FROM thunderdome.review_peer_nomination n WHERE n.cycle_id = c.id AND n.subject_id = $2
				AND `+db.ReviewPeerPending("c", "n.subject_id", "n.peer_id")+`)
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL`,
		cycleID, subjectID, thunderdome.NotificationTypeReviewPeers)
}
