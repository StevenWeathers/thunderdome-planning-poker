package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// questionFrom is the questions of a wiki, as q, with the page each is about, as lp, which is none once that is in the
// trash. A question is held to the access rules of its page.
const questionFrom = `FROM thunderdome.wiki_question q
	LEFT JOIN thunderdome.users asker ON asker.id = q.asked_by
	LEFT JOIN thunderdome.wiki_page lp ON lp.id = q.page_id AND lp.deleted_at IS NULL`

// questionReadable is the condition on the questions, from questionFrom, that the context's viewer can read the page
// one is about, with the arguments it needs, numbered from next. It is true when the context has no viewer.
func questionReadable(ctx context.Context, next int) (string, []any) {
	condition, args := accessOf(ctx).can("lp", false, next)

	return `(lp.id IS NULL OR ` + condition + `)`, args
}

// readableQuestions is a query's FROM and WHERE for the questions, as q, that the viewer the parameter names can read
// in any wiki, who is a global admin when it is empty. Those of archived projects, and of projects with the wiki turned
// off, are left out.
func readableQuestions(viewer string) string {
	return `FROM thunderdome.wiki_question q
		JOIN thunderdome.wiki r ON r.id = q.wiki_id
		LEFT JOIN thunderdome.project ON project.id = r.project_id
		LEFT JOIN thunderdome.wiki_page lp ON lp.id = q.page_id AND lp.deleted_at IS NULL
		WHERE (` + viewer + `::text = '' OR ` + notification.OwnerReader("NULLIF("+viewer+"::text, '')::uuid") + `)
			AND (lp.id IS NULL OR ` + canAs("lp", false, "NULLIF("+viewer+"::text, '')::uuid", "FALSE") + `)
			AND ` + project.Active + `
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = r.project_id AND f.feature = '` + thunderdome.ProjectFeatureWiki + `')`
}

// questionSummaryColumns are what scanQuestionSummary reads, from questionFrom, for the user $1
const questionSummaryColumns = `q.id, q.title, COALESCE(q.asked_by::text, ''), COALESCE(asker.name, ''),
	COALESCE(lp.id::text, ''), COALESCE(lp.title, ''),
	(SELECT COUNT(*) FROM thunderdome.wiki_question_answer a WHERE a.question_id = q.id),
	q.accepted_answer_id IS NOT NULL, q.closed_at IS NOT NULL,
	COALESCE((SELECT w.watching FROM thunderdome.wiki_question_watcher w
		WHERE w.question_id = q.id AND w.user_id = NULLIF($1, '')::uuid), FALSE),
	q.created_at, q.updated_at`

func scanQuestionSummary(row interface{ Scan(dest ...any) error }) (*thunderdome.WikiQuestionSummary, error) {
	q := &thunderdome.WikiQuestionSummary{LabelIDs: make([]string, 0)}
	dest := []any{&q.ID, &q.Title, &q.AskerID, &q.AskerName, &q.PageID, &q.PageTitle, &q.AnswerCount,
		&q.Accepted, &q.Closed, &q.Watching, &q.CreatedDate, &q.UpdatedDate}
	if err := row.Scan(dest...); err != nil {
		return nil, err
	}

	return q, nil
}

// ListQuestions gets a page of the questions of a wiki that the person asking can read, the most lately active first,
// and how many there are. They can be narrowed to those without answers, those with some, and those the user asked,
// to those about a page, and to those holding all the words searched for, in the title or text, each as written, by its
// stem or by its start, where a word that starts with # is a label. When searching, the best match comes first.
func (s *Service) ListQuestions(ctx context.Context, wikiID string, userID string, params thunderdome.WikiQuestionParams,
) ([]*thunderdome.WikiQuestionSummary, int, error) {
	labels, words := labelTerms(params.Search)
	terms := searchWords(words)
	readable, accessArgs := questionReadable(ctx, 7)

	from := questionFrom + `
		WHERE q.wiki_id = $2 AND ` + readable + `
			AND ($3::text IN ('', 'all')
				OR ($3 = 'unanswered' AND NOT EXISTS (SELECT 1 FROM thunderdome.wiki_question_answer a WHERE a.question_id = q.id))
				OR ($3 = 'answered' AND EXISTS (SELECT 1 FROM thunderdome.wiki_question_answer a WHERE a.question_id = q.id))
				OR ($3 = 'mine' AND q.asked_by = NULLIF($1, '')::uuid))
			AND ($4::text = '' OR q.page_id = NULLIF($4, '')::uuid)
			AND NOT EXISTS (SELECT 1 FROM unnest($5::text[]) AS term WHERE NOT (q.search_vector @@ ` + termQuery + `))
			AND NOT EXISTS (SELECT 1 FROM unnest($6::text[]) AS label
				WHERE NOT EXISTS (SELECT 1 FROM thunderdome.wiki_question_label ql
					JOIN thunderdome.wiki_label l ON l.id = ql.label_id
					WHERE ql.question_id = q.id AND lower(replace(l.name, ' ', '-')) = label))`
	args := append([]any{userID, wikiID, params.Filter, params.PageID, terms, labels}, accessArgs...)

	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) `+from, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count wiki questions error: %w", err)
	}

	// the ranking is empty when nothing is searched for
	rank := ""
	if len(terms) > 0 {
		rank = strings.Join(terms, ":* | ") + ":*"
	}
	rankArg := fmt.Sprintf("$%d", len(args)+1)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+questionSummaryColumns+` `+from+`
		ORDER BY CASE WHEN `+rankArg+`::text = '' THEN 0 ELSE
				ts_rank_cd(q.search_vector, to_tsquery('simple', `+rankArg+`)) +
				ts_rank_cd(q.search_vector, to_tsquery('english', `+rankArg+`)) END DESC,
			q.updated_at DESC, q.id
		LIMIT `+fmt.Sprintf("$%d OFFSET $%d", len(args)+2, len(args)+3), append(args, rank, params.Limit, params.Offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list wiki questions error: %w", err)
	}
	defer rows.Close()

	questions := make([]*thunderdome.WikiQuestionSummary, 0)
	byID := make(map[string]*thunderdome.WikiQuestionSummary)
	ids := make([]string, 0)
	for rows.Next() {
		q, err := scanQuestionSummary(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan wiki question error: %w", err)
		}
		questions = append(questions, q)
		byID[q.ID] = q
		ids = append(ids, q.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list wiki questions error: %w", err)
	}
	if err := s.addQuestionLabels(ctx, byID, ids); err != nil {
		return nil, 0, err
	}

	return questions, count, nil
}

// addQuestionLabels gives each question the IDs of its labels
func (s *Service) addQuestionLabels(ctx context.Context, byID map[string]*thunderdome.WikiQuestionSummary,
	ids []string,
) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT ql.question_id, ql.label_id FROM thunderdome.wiki_question_label ql
		JOIN thunderdome.wiki_label l ON l.id = ql.label_id
		WHERE ql.question_id = ANY($1::uuid[]) ORDER BY lower(l.name), l.id`, ids)
	if err != nil {
		return fmt.Errorf("list wiki question labels error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var questionID, labelID string
		if err := rows.Scan(&questionID, &labelID); err != nil {
			return fmt.Errorf("scan wiki question label error: %w", err)
		}
		if q, ok := byID[questionID]; ok {
			q.LabelIDs = append(q.LabelIDs, labelID)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list wiki question labels error: %w", err)
	}

	return nil
}

// GetQuestion gets a question of the wiki with its answers, as the user sees it. One the person can't read is not found,
// so that its being there isn't told.
func (s *Service) GetQuestion(ctx context.Context, wikiID string, questionID string, userID string,
) (*thunderdome.WikiQuestion, error) {
	if _, err := uuid.Parse(questionID); err != nil {
		return nil, thunderdome.ErrWikiQuestionNotFound
	}
	readable, accessArgs := questionReadable(ctx, 4)
	summary, err := scanQuestionSummary(s.DB.QueryRowContext(ctx,
		`SELECT `+questionSummaryColumns+` `+questionFrom+` WHERE q.wiki_id = $2 AND q.id = $3 AND `+readable,
		append([]any{userID, wikiID, questionID}, accessArgs...)...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiQuestionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get wiki question error: %w", err)
	}
	question := &thunderdome.WikiQuestion{WikiQuestionSummary: *summary, Answers: make([]*thunderdome.WikiAnswer, 0)}
	if err := s.DB.QueryRowContext(ctx,
		`SELECT q.body_html, COALESCE(q.accepted_answer_id::text, ''), COALESCE(cb.name, '')
		FROM thunderdome.wiki_question q LEFT JOIN thunderdome.users cb ON cb.id = q.closed_by WHERE q.id = $1`,
		questionID).Scan(&question.BodyHTML, &question.AcceptedAnswerID, &question.ClosedByName); err != nil {
		return nil, fmt.Errorf("get wiki question body error: %w", err)
	}
	if err := s.addQuestionLabels(ctx, map[string]*thunderdome.WikiQuestionSummary{questionID: &question.WikiQuestionSummary},
		[]string{questionID}); err != nil {
		return nil, err
	}

	promotedCondition, promotedArgs := accessOf(ctx).can("pp", false, 3)
	promotedReadable := promotedCondition
	rows, err := s.DB.QueryContext(ctx,
		`SELECT a.id, COALESCE(a.user_id::text, ''), COALESCE(u.name, ''), COALESCE(u.email, ''), COALESCE(u.avatar, ''),
			COALESCE(u.picture, ''), a.body_html,
			(SELECT COUNT(*) FROM thunderdome.wiki_question_vote v WHERE v.answer_id = a.id),
			EXISTS (SELECT 1 FROM thunderdome.wiki_question_vote v
				WHERE v.answer_id = a.id AND v.user_id = NULLIF($2, '')::uuid),
			COALESCE(q.accepted_answer_id = a.id, FALSE), COALESCE(pp.id::text, ''), COALESCE(pp.title, ''), a.created_at, a.updated_at
		FROM thunderdome.wiki_question_answer a
		JOIN thunderdome.wiki_question q ON q.id = a.question_id
		LEFT JOIN thunderdome.users u ON u.id = a.user_id
		LEFT JOIN thunderdome.wiki_page pp ON pp.id = a.promoted_page_id AND pp.deleted_at IS NULL
			AND `+promotedReadable+`
		WHERE a.question_id = $1
		ORDER BY (q.accepted_answer_id = a.id) DESC NULLS LAST,
			(SELECT COUNT(*) FROM thunderdome.wiki_question_vote v WHERE v.answer_id = a.id) DESC,
			a.created_at, a.id`, append([]any{questionID, userID}, promotedArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("list wiki answers error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		a := &thunderdome.WikiAnswer{}
		var email string
		if err := rows.Scan(&a.ID, &a.UserID, &a.UserName, &email, &a.Avatar, &a.PictureURL, &a.BodyHTML, &a.Votes,
			&a.Voted, &a.Accepted, &a.PromotedPageID, &a.PromotedPageTitle, &a.CreatedDate, &a.UpdatedDate); err != nil {
			return nil, fmt.Errorf("scan wiki answer error: %w", err)
		}
		a.GravatarHash = db.CreateGravatarHash(email)
		question.Answers = append(question.Answers, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki answers error: %w", err)
	}

	return question, nil
}

// questionRow is the part of a question that changes to it are decided by
type questionRow struct {
	askerID string
	pageID  string
	closed  bool
	body    string
}

// requireQuestion gets the question of the wiki that the context's viewer can read, which is not found for one that
// can't, so that its being there isn't told.
func (s *Service) requireQuestion(ctx context.Context, wikiID string, questionID string) (*questionRow, error) {
	if _, err := uuid.Parse(questionID); err != nil {
		return nil, thunderdome.ErrWikiQuestionNotFound
	}
	readable, accessArgs := questionReadable(ctx, 3)
	q := &questionRow{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(q.asked_by::text, ''), COALESCE(lp.id::text, ''), q.closed_at IS NOT NULL, q.body_html `+
			questionFrom+` WHERE q.wiki_id = $1 AND q.id = $2 AND `+readable,
		append([]any{wikiID, questionID}, accessArgs...)...).Scan(&q.askerID, &q.pageID, &q.closed, &q.body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiQuestionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find wiki question error: %w", err)
	}

	return q, nil
}

// requireModerator is the check that the user may change a question that isn't their own: they are an admin, or they
// can change the page it is about, when it is about one
func (s *Service) requireModerator(ctx context.Context, wikiID string, q *questionRow, userID string, admin bool) error {
	if admin || (userID != "" && q.askerID == userID) || q.pageID == "" {
		return nil
	}
	if err := s.requirePage(ctx, wikiID, q.pageID, true); err != nil {
		if errors.Is(err, thunderdome.ErrWikiPageForbidden) {
			return thunderdome.ErrWikiQuestionForbidden
		}

		return err
	}

	return nil
}

// checkQuestionLinks is the check that the page a question is about is one the person can read, and that its labels are
// the wiki's
func (s *Service) checkQuestionLinks(ctx context.Context, wikiID string, input thunderdome.WikiQuestionInput) error {
	if input.PageID != "" {
		if _, err := uuid.Parse(input.PageID); err != nil {
			return thunderdome.ErrWikiQuestionInvalid
		}
		if err := s.requirePage(ctx, wikiID, input.PageID, false); err != nil {
			if errors.Is(err, thunderdome.ErrWikiPageNotFound) {
				return thunderdome.ErrWikiQuestionInvalid
			}

			return err
		}
		var live bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL)`,
			wikiID, input.PageID).Scan(&live); err != nil {
			return fmt.Errorf("find wiki question page error: %w", err)
		}
		if !live {
			return thunderdome.ErrWikiQuestionInvalid
		}
	}
	if len(input.LabelIDs) > 0 {
		for _, id := range input.LabelIDs {
			if _, err := uuid.Parse(id); err != nil {
				return thunderdome.ErrWikiQuestionInvalid
			}
		}
		var found int
		if err := s.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.wiki_label WHERE wiki_id = $1 AND id = ANY($2::uuid[])`,
			wikiID, input.LabelIDs).Scan(&found); err != nil {
			return fmt.Errorf("find wiki question labels error: %w", err)
		}
		if found != len(input.LabelIDs) {
			return thunderdome.ErrWikiQuestionInvalid
		}
	}

	return nil
}

// CreateQuestion asks a question in the wiki, which its asker is told the answers to. Those mentioned are told of it.
// The input must be normalized.
func (s *Service) CreateQuestion(ctx context.Context, wikiID string, userID string, input thunderdome.WikiQuestionInput,
) (string, error) {
	if err := s.checkQuestionLinks(ctx, wikiID, input); err != nil {
		return "", err
	}
	body := s.HTMLSanitizerPolicy.Sanitize(input.BodyHTML)

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin wiki question error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM thunderdome.wiki_question WHERE wiki_id = $1`, wikiID).Scan(&count); err != nil {
		return "", fmt.Errorf("count wiki questions error: %w", err)
	}
	if count >= thunderdome.WikiQuestionsMax {
		return "", thunderdome.ErrWikiQuestionFull
	}
	var id string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.wiki_question (wiki_id, page_id, title, body_html, asked_by)
		VALUES ($1, NULLIF($2, '')::uuid, $3, $4, NULLIF($5, '')::uuid) RETURNING id`,
		wikiID, input.PageID, input.Title, body, userID).Scan(&id); err != nil {
		return "", fmt.Errorf("create wiki question error: %w", err)
	}
	if err := setQuestionLabels(ctx, tx, id, input.LabelIDs); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit wiki question error: %w", err)
	}

	mentioned := notification.Mentioned(body, thunderdome.WikiMaxMentions)
	s.watchQuestion(ctx, id, []string{userID}, true)
	s.watchQuestion(ctx, id, mentioned, false)
	s.tellMentioned(ctx, id, userID, mentioned)

	return id, nil
}

func setQuestionLabels(ctx context.Context, tx *sql.Tx, questionID string, labelIDs []string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.wiki_question_label WHERE question_id = $1`, questionID); err != nil {
		return fmt.Errorf("clear wiki question labels error: %w", err)
	}
	if len(labelIDs) == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_question_label (question_id, label_id)
		SELECT $1, unnest($2::uuid[]) ON CONFLICT DO NOTHING`, questionID, labelIDs); err != nil {
		return fmt.Errorf("set wiki question labels error: %w", err)
	}

	return nil
}

// UpdateQuestion changes a question's title, text, page and labels, for its asker, an admin or one who can change the
// page it is about. Those it newly mentions are told. The input must be normalized.
func (s *Service) UpdateQuestion(ctx context.Context, wikiID string, questionID string, userID string, admin bool,
	input thunderdome.WikiQuestionInput,
) error {
	current, err := s.requireQuestion(ctx, wikiID, questionID)
	if err != nil {
		return err
	}
	if err := s.requireModerator(ctx, wikiID, current, userID, admin); err != nil {
		return err
	}
	if err := s.checkQuestionLinks(ctx, wikiID, input); err != nil {
		return err
	}
	body := s.HTMLSanitizerPolicy.Sanitize(input.BodyHTML)

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin wiki question update error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.wiki_question SET title = $3, body_html = $4, page_id = NULLIF($5, '')::uuid,
			updated_at = CURRENT_TIMESTAMP WHERE wiki_id = $1 AND id = $2`,
		wikiID, questionID, input.Title, body, input.PageID); err != nil {
		return fmt.Errorf("update wiki question error: %w", err)
	}
	if err := setQuestionLabels(ctx, tx, questionID, input.LabelIDs); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit wiki question update error: %w", err)
	}

	mentioned := notification.NewlyMentioned(body, current.body, thunderdome.WikiMaxMentions)
	s.watchQuestion(ctx, questionID, mentioned, false)
	s.tellMentioned(ctx, questionID, userID, mentioned)

	return nil
}

// DeleteQuestion removes a question, with its answers, for its asker or an admin
func (s *Service) DeleteQuestion(ctx context.Context, wikiID string, questionID string, userID string, admin bool,
) error {
	current, err := s.requireQuestion(ctx, wikiID, questionID)
	if err != nil {
		return err
	}
	if !admin && (userID == "" || current.askerID != userID) {
		return thunderdome.ErrWikiQuestionForbidden
	}
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.wiki_question WHERE wiki_id = $1 AND id = $2`, wikiID, questionID); err != nil {
		return fmt.Errorf("delete wiki question error: %w", err)
	}

	return nil
}

// SetQuestionClosed closes a question to more answers, or opens it again, for its asker, an admin or one who can change
// the page it is about
func (s *Service) SetQuestionClosed(ctx context.Context, wikiID string, questionID string, userID string, admin bool,
	closed bool,
) error {
	current, err := s.requireQuestion(ctx, wikiID, questionID)
	if err != nil {
		return err
	}
	if err := s.requireModerator(ctx, wikiID, current, userID, admin); err != nil {
		return err
	}
	if closed {
		_, err = s.DB.ExecContext(ctx,
			`UPDATE thunderdome.wiki_question SET closed_at = COALESCE(closed_at, CURRENT_TIMESTAMP),
				closed_by = CASE WHEN closed_at IS NULL THEN NULLIF($3, '')::uuid ELSE closed_by END
			WHERE wiki_id = $1 AND id = $2`, wikiID, questionID, userID)
	} else {
		_, err = s.DB.ExecContext(ctx,
			`UPDATE thunderdome.wiki_question SET closed_at = NULL, closed_by = NULL WHERE wiki_id = $1 AND id = $2`,
			wikiID, questionID)
	}
	if err != nil {
		return fmt.Errorf("close wiki question error: %w", err)
	}

	return nil
}

// AddAnswer answers a question that isn't closed, which the asker and those who answered are told of, and those
// mentioned
func (s *Service) AddAnswer(ctx context.Context, wikiID string, questionID string, userID string, html string,
) (string, error) {
	html, err := thunderdome.NormalizeWikiAnswer(html)
	if err != nil {
		return "", err
	}
	current, err := s.requireQuestion(ctx, wikiID, questionID)
	if err != nil {
		return "", err
	}
	if current.closed {
		return "", thunderdome.ErrWikiQuestionClosed
	}
	body := s.HTMLSanitizerPolicy.Sanitize(html)

	var id string
	err = s.DB.QueryRowContext(ctx,
		`WITH asked AS (
			SELECT id FROM thunderdome.wiki_question WHERE wiki_id = $1 AND id = $2 AND closed_at IS NULL
				AND (SELECT COUNT(*) FROM thunderdome.wiki_question_answer WHERE question_id = $2) < $5
		), touched AS (
			UPDATE thunderdome.wiki_question SET updated_at = CURRENT_TIMESTAMP WHERE id IN (SELECT id FROM asked)
		)
		INSERT INTO thunderdome.wiki_question_answer (question_id, user_id, body_html)
		SELECT id, NULLIF($3, '')::uuid, $4 FROM asked RETURNING id`,
		wikiID, questionID, userID, body, thunderdome.WikiAnswersMax).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrWikiQuestionFull
	}
	if err != nil {
		return "", fmt.Errorf("create wiki answer error: %w", err)
	}

	mentioned := notification.Mentioned(body, thunderdome.WikiMaxMentions)
	s.watchQuestion(ctx, questionID, []string{userID}, false)
	s.watchQuestion(ctx, questionID, mentioned, false)
	s.tellMentioned(ctx, questionID, userID, mentioned)
	// those mentioned were told of that already
	s.tellQuestionWatchers(ctx, thunderdome.NotificationTypeWikiQuestionAnswered, questionID, userID, mentioned)

	return id, nil
}

// answerRow is the part of an answer that changes to it are decided by
type answerRow struct {
	questionID string
	userID     string
	body       string
}

// requireAnswer gets an answer of the wiki, whose question the context's viewer must be able to read
func (s *Service) requireAnswer(ctx context.Context, wikiID string, answerID string) (*answerRow, error) {
	if _, err := uuid.Parse(answerID); err != nil {
		return nil, thunderdome.ErrWikiAnswerNotFound
	}
	a := &answerRow{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT a.question_id, COALESCE(a.user_id::text, ''), a.body_html FROM thunderdome.wiki_question_answer a
		JOIN thunderdome.wiki_question q ON q.id = a.question_id WHERE q.wiki_id = $1 AND a.id = $2`,
		wikiID, answerID).Scan(&a.questionID, &a.userID, &a.body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiAnswerNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find wiki answer error: %w", err)
	}
	if _, err := s.requireQuestion(ctx, wikiID, a.questionID); err != nil {
		if errors.Is(err, thunderdome.ErrWikiQuestionNotFound) {
			return nil, thunderdome.ErrWikiAnswerNotFound
		}

		return nil, err
	}

	return a, nil
}

// EditAnswer changes an answer, for who wrote it or an admin. Those it newly mentions are told.
func (s *Service) EditAnswer(ctx context.Context, wikiID string, answerID string, userID string, admin bool,
	html string,
) error {
	html, err := thunderdome.NormalizeWikiAnswer(html)
	if err != nil {
		return err
	}
	current, err := s.requireAnswer(ctx, wikiID, answerID)
	if err != nil {
		return err
	}
	if !admin && (userID == "" || current.userID != userID) {
		return thunderdome.ErrWikiQuestionForbidden
	}
	body := s.HTMLSanitizerPolicy.Sanitize(html)
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_question_answer SET body_html = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1`,
		answerID, body); err != nil {
		return fmt.Errorf("update wiki answer error: %w", err)
	}

	mentioned := notification.NewlyMentioned(body, current.body, thunderdome.WikiMaxMentions)
	s.watchQuestion(ctx, current.questionID, mentioned, false)
	s.tellMentioned(ctx, current.questionID, userID, mentioned)

	return nil
}

// DeleteAnswer removes an answer, for who wrote it or an admin
func (s *Service) DeleteAnswer(ctx context.Context, wikiID string, answerID string, userID string, admin bool) error {
	current, err := s.requireAnswer(ctx, wikiID, answerID)
	if err != nil {
		return err
	}
	if !admin && (userID == "" || current.userID != userID) {
		return thunderdome.ErrWikiQuestionForbidden
	}
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM thunderdome.wiki_question_answer WHERE id = $1`, answerID); err != nil {
		return fmt.Errorf("delete wiki answer error: %w", err)
	}

	return nil
}

// VoteAnswer votes an answer up for the user, or takes their vote back. A vote already given is as good as done, and
// one's own answer can't be voted for.
func (s *Service) VoteAnswer(ctx context.Context, wikiID string, answerID string, userID string, vote bool) error {
	current, err := s.requireAnswer(ctx, wikiID, answerID)
	if err != nil {
		return err
	}
	if vote {
		if current.userID == userID {
			return thunderdome.ErrWikiAnswerOwnVote
		}
		_, err = s.DB.ExecContext(ctx,
			`INSERT INTO thunderdome.wiki_question_vote (answer_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			answerID, userID)
	} else {
		_, err = s.DB.ExecContext(ctx,
			`DELETE FROM thunderdome.wiki_question_vote WHERE answer_id = $1 AND user_id = $2`, answerID, userID)
	}
	if err != nil {
		return fmt.Errorf("vote wiki answer error: %w", err)
	}

	return nil
}

// AcceptAnswer chooses the answer of a question, or with an empty answer ID takes the choice back, for its asker, an
// admin or one who can change the page it is about. Who wrote the answer chosen is told.
func (s *Service) AcceptAnswer(ctx context.Context, wikiID string, questionID string, answerID string, userID string,
	admin bool,
) error {
	current, err := s.requireQuestion(ctx, wikiID, questionID)
	if err != nil {
		return err
	}
	if err := s.requireModerator(ctx, wikiID, current, userID, admin); err != nil {
		return err
	}
	if answerID == "" {
		if _, err := s.DB.ExecContext(ctx,
			`UPDATE thunderdome.wiki_question SET accepted_answer_id = NULL, accepted_by = NULL, accepted_at = NULL
			WHERE wiki_id = $1 AND id = $2`, wikiID, questionID); err != nil {
			return fmt.Errorf("clear wiki accepted answer error: %w", err)
		}

		return nil
	}

	var writer string
	var already bool
	if _, err := uuid.Parse(answerID); err != nil {
		return thunderdome.ErrWikiAnswerNotFound
	}
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(a.user_id::text, ''), COALESCE(q.accepted_answer_id = a.id, FALSE)
		FROM thunderdome.wiki_question_answer a JOIN thunderdome.wiki_question q ON q.id = a.question_id
		WHERE a.id = $1 AND q.id = $2 AND q.wiki_id = $3`, answerID, questionID, wikiID).Scan(&writer, &already); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrWikiAnswerNotFound
		}

		return fmt.Errorf("find wiki answer error: %w", err)
	}
	if already {
		return nil
	}
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_question SET accepted_answer_id = $3, accepted_by = NULLIF($4, '')::uuid,
			accepted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE wiki_id = $1 AND id = $2`,
		wikiID, questionID, answerID, userID); err != nil {
		return fmt.Errorf("accept wiki answer error: %w", err)
	}
	if writer != "" {
		s.tellQuestionUsers(ctx, thunderdome.NotificationTypeWikiAnswerAccepted, questionID, userID, []string{writer})
	}

	return nil
}

// PromoteAnswer makes the accepted answer of a question a wiki page, under the parent or at the top, or adds it to the
// end of a page, with the question as its heading. It gets the ID of the page. The person must be able to change what
// it goes in, as for any save.
func (s *Service) PromoteAnswer(ctx context.Context, wikiID string, questionID string, answerID string, userID string,
	target thunderdome.WikiPromoteTarget,
) (string, error) {
	if _, err := s.requireQuestion(ctx, wikiID, questionID); err != nil {
		return "", err
	}
	if _, err := uuid.Parse(answerID); err != nil {
		return "", thunderdome.ErrWikiAnswerNotFound
	}
	var title, answer string
	var accepted bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT q.title, a.body_html, COALESCE(q.accepted_answer_id = a.id, FALSE)
		FROM thunderdome.wiki_question_answer a JOIN thunderdome.wiki_question q ON q.id = a.question_id
		WHERE a.id = $1 AND q.id = $2 AND q.wiki_id = $3`, answerID, questionID, wikiID).Scan(&title, &answer, &accepted); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", thunderdome.ErrWikiAnswerNotFound
		}

		return "", fmt.Errorf("find wiki answer error: %w", err)
	}
	if !accepted {
		return "", thunderdome.ErrWikiQuestionInvalid
	}

	var pageID string
	if target.PageID != "" {
		if err := s.appendAnswer(ctx, wikiID, target.PageID, userID, title, answer); err != nil {
			return "", err
		}
		pageID = target.PageID
	} else {
		input := thunderdome.WikiPageInput{Title: title, BodyHTML: answer}
		if target.Title != "" {
			input.Title = target.Title
		}
		if err := input.Normalize(); err != nil {
			return "", err
		}
		var parent *string
		if target.ParentID != "" {
			parent = &target.ParentID
		}
		id, err := s.CreatePage(ctx, wikiID, userID, parent, input)
		if err != nil {
			return "", err
		}
		pageID = id
	}
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_question_answer SET promoted_page_id = $2 WHERE id = $1`, answerID, pageID); err != nil {
		return "", fmt.Errorf("keep wiki answer page error: %w", err)
	}

	return pageID, nil
}

// appendAnswer adds an answer to the end of a page under the question as its heading, as a save of the page
func (s *Service) appendAnswer(ctx context.Context, wikiID string, pageID string, userID string, question string,
	answer string,
) error {
	if _, err := uuid.Parse(pageID); err != nil {
		return thunderdome.ErrWikiPageNotFound
	}
	page, err := s.GetPage(ctx, wikiID, pageID)
	if err != nil {
		return err
	}
	input := thunderdome.WikiPageInput{Title: page.Title, Format: page.Format}
	if page.Format == thunderdome.WikiFormatMarkdown {
		converted, _, err := s.ToMarkdown(answer)
		if err != nil {
			return err
		}
		input.Markdown = strings.TrimRight(page.Markdown, "\n") + "\n\n## " + strings.Join(strings.Fields(question), " ") +
			"\n\n" + strings.TrimSpace(converted) + "\n"
	} else {
		input.BodyHTML = page.BodyHTML + "<h2>" + htmlEscape(question) + "</h2>" + s.HTMLSanitizerPolicy.Sanitize(answer)
	}
	if err := input.Normalize(); err != nil {
		return err
	}

	return s.UpdatePage(ctx, wikiID, pageID, userID, page.Version, input)
}

func htmlEscape(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "'", "&#39;").Replace(text)
}

// SetQuestionWatch starts or stops the user being told of the answers to a question, which they must be able to read.
// The viewer is the user, or empty when they are a global admin. Stopping is kept, so that writing there or being
// mentioned doesn't start it again.
func (s *Service) SetQuestionWatch(ctx context.Context, userID string, viewerID string, questionID string,
	watching bool,
) error {
	if _, err := uuid.Parse(questionID); err != nil {
		return thunderdome.ErrWikiQuestionNotFound
	}
	var readable bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 `+readableQuestions("$1")+` AND q.id = $2)`, viewerID, questionID,
	).Scan(&readable); err != nil {
		return fmt.Errorf("check wiki question watch error: %w", err)
	}
	if !readable {
		return thunderdome.ErrWikiQuestionNotFound
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_question_watcher (question_id, user_id, watching) VALUES ($1, $2, $3)
		ON CONFLICT (question_id, user_id) DO UPDATE SET watching = EXCLUDED.watching, updated_at = NOW()`,
		questionID, userID, watching,
	); err != nil {
		return fmt.Errorf("set wiki question watch error: %w", err)
	}

	return nil
}

// watchQuestion starts people watching a question they asked, answered or were mentioned in, those who haven't turned
// that off in their notification settings, or with force whatever they chose. One who stopped watching it stays stopped.
func (s *Service) watchQuestion(ctx context.Context, questionID string, userIDs []string, force bool) {
	userIDs = slices.DeleteFunc(slices.Clone(userIDs), func(id string) bool { return id == "" })
	if len(userIDs) == 0 {
		return
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_question_watcher (question_id, user_id)
		SELECT $1, u.id FROM thunderdome.users u
		WHERE u.id = ANY($2::text[]::uuid[]) AND u.type <> 'GUEST'
			AND ($3::boolean OR COALESCE((SELECT p.wiki_auto_watch FROM thunderdome.user_item_email_preference p
				WHERE p.user_id = u.id), true))
		ON CONFLICT (question_id, user_id) DO NOTHING`, questionID, userIDs, force,
	); err != nil {
		s.Logger.Ctx(ctx).Error("watch wiki question error", zap.Error(err), zap.String("wiki_question_id", questionID))
	}
}

// questionNotice is a notification about a question, its type and actor left to be filled. It carries the question's
// owner and everything above it, which say where the wiki is in the app.
func (s *Service) questionNotice(ctx context.Context, questionID string) (notification.Notice, error) {
	var title, projectID, teamID, departmentID, organizationID string
	if err := s.DB.QueryRowContext(ctx,
		`SELECT q.title, COALESCE(w.project_id::text, ''), COALESCE(w.team_id::text, ''),
			COALESCE(w.department_id::text, t.department_id::text, ''),
			COALESCE(w.organization_id::text, od.organization_id::text, t.organization_id::text, td.organization_id::text, '')
		FROM thunderdome.wiki_question q
		JOIN thunderdome.wiki w ON w.id = q.wiki_id
		LEFT JOIN thunderdome.team t ON t.id = w.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = w.department_id
		LEFT JOIN thunderdome.organization_department td ON td.id = t.department_id
		WHERE q.id = $1`, questionID,
	).Scan(&title, &projectID, &teamID, &departmentID, &organizationID); err != nil {
		return notification.Notice{}, fmt.Errorf("get notifying wiki question error: %w", err)
	}

	data := map[string]string{"name": title}
	for key, value := range map[string]string{
		"projectId": projectID, "teamId": teamID, "departmentId": departmentID, "organizationId": organizationID,
	} {
		if value != "" {
			data[key] = value
		}
	}

	return notification.Notice{ReferenceID: questionID, Data: data}, nil
}

// tellQuestionUsers tells the people named, never the one who did it, of a change to a question. The change is saved by
// then, so a failure is logged rather than returned.
func (s *Service) tellQuestionUsers(ctx context.Context, kind string, questionID string, actorID string, ids []string) {
	ctx = context.WithoutCancel(ctx)
	err := func() error {
		if len(ids) == 0 {
			return nil
		}
		notice, err := s.questionNotice(ctx, questionID)
		if err != nil {
			return err
		}
		notice.Type, notice.ActorID = kind, actorID

		return notification.Notify(ctx, s.DB, notice, ids)
	}()
	if err != nil {
		s.Logger.Ctx(ctx).Error("notify wiki question error", zap.Error(err), zap.String("type", kind),
			zap.String("wiki_question_id", questionID))
	}
}

// tellMentioned tells the people mentioned in a question or answer
func (s *Service) tellMentioned(ctx context.Context, questionID string, actorID string, mentioned []string) {
	s.tellQuestionUsers(ctx, thunderdome.NotificationTypeWikiQuestionMentioned, questionID, actorID, mentioned)
}

// tellQuestionWatchers tells those watching a question, other than those named, of a change to it, never the one who
// made it
func (s *Service) tellQuestionWatchers(ctx context.Context, kind string, questionID string, actorID string,
	told ...[]string,
) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT user_id FROM thunderdome.wiki_question_watcher WHERE question_id = $1 AND watching`, questionID)
	if err != nil {
		s.Logger.Ctx(ctx).Error("list wiki question watchers error", zap.Error(err),
			zap.String("wiki_question_id", questionID))
		return
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			s.Logger.Ctx(ctx).Error("scan wiki question watcher error", zap.Error(err))
			return
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		s.Logger.Ctx(ctx).Error("list wiki question watchers error", zap.Error(err))
		return
	}

	s.tellQuestionUsers(ctx, kind, questionID, actorID, notification.Without(ids, told...))
}
