-- +goose Up
-- +goose StatementBegin
-- A question asked in a wiki, which isn't a page yet. It may name the page it is about, and is held to the access rules
-- of that page. accepted_answer_id is the answer its asker or an editor chose, and closed_at when it was closed to
-- more answers. The search vector is what a search of the wiki finds questions by.
CREATE TABLE thunderdome.wiki_question (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wiki_id UUID NOT NULL REFERENCES thunderdome.wiki(id) ON DELETE CASCADE,
    page_id UUID REFERENCES thunderdome.wiki_page(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    body_html TEXT NOT NULL DEFAULT '',
    asked_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    accepted_answer_id UUID,
    accepted_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    accepted_at TIMESTAMPTZ,
    closed_at TIMESTAMPTZ,
    closed_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    search_vector TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', title), 'A') ||
        setweight(to_tsvector('english', title), 'A') ||
        setweight(to_tsvector('simple', left(thunderdome.plain_text(body_html), 100000)), 'D') ||
        setweight(to_tsvector('english', left(thunderdome.plain_text(body_html), 100000)), 'D')
    ) STORED
);

CREATE INDEX wiki_question_wiki_idx ON thunderdome.wiki_question (wiki_id, updated_at DESC);
CREATE INDEX wiki_question_page_idx ON thunderdome.wiki_question (page_id) WHERE page_id IS NOT NULL;
CREATE INDEX wiki_question_search_vector_idx ON thunderdome.wiki_question USING GIN (search_vector);

CREATE TABLE thunderdome.wiki_question_label (
    question_id UUID NOT NULL REFERENCES thunderdome.wiki_question(id) ON DELETE CASCADE,
    label_id UUID NOT NULL REFERENCES thunderdome.wiki_label(id) ON DELETE CASCADE,
    PRIMARY KEY (question_id, label_id)
);

CREATE INDEX wiki_question_label_label_idx ON thunderdome.wiki_question_label (label_id);

-- An answer, which may later be promoted to a wiki page, the one it became or was added to
CREATE TABLE thunderdome.wiki_question_answer (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID NOT NULL REFERENCES thunderdome.wiki_question(id) ON DELETE CASCADE,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    body_html TEXT NOT NULL,
    promoted_page_id UUID REFERENCES thunderdome.wiki_page(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX wiki_question_answer_question_idx ON thunderdome.wiki_question_answer (question_id, created_at);

ALTER TABLE thunderdome.wiki_question
    ADD CONSTRAINT wiki_question_accepted_answer_fk FOREIGN KEY (accepted_answer_id)
    REFERENCES thunderdome.wiki_question_answer(id) ON DELETE SET NULL;

-- one vote for an answer by a person
CREATE TABLE thunderdome.wiki_question_vote (
    answer_id UUID NOT NULL REFERENCES thunderdome.wiki_question_answer(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (answer_id, user_id)
);

-- who is told of the answers to a question, as for the pages a person watches. A person who stops watching stays
-- stopped.
CREATE TABLE thunderdome.wiki_question_watcher (
    question_id UUID NOT NULL REFERENCES thunderdome.wiki_question(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    watching BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (question_id, user_id)
);

CREATE INDEX wiki_question_watcher_user_idx ON thunderdome.wiki_question_watcher (user_id);
-- +goose StatementEnd

-- +goose Down
DROP TABLE thunderdome.wiki_question_watcher;
DROP TABLE thunderdome.wiki_question_vote;
ALTER TABLE thunderdome.wiki_question DROP CONSTRAINT wiki_question_accepted_answer_fk;
DROP TABLE thunderdome.wiki_question_answer;
DROP TABLE thunderdome.wiki_question_label;
DROP TABLE thunderdome.wiki_question;
