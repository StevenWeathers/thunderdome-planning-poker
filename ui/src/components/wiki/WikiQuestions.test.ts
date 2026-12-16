import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import WikiQuestions from './WikiQuestions.svelte';

import type { WikiQuestionSummary } from '../../types/wiki';

const wiki = '/api/teams/1/wiki';

const summary = (overrides: Partial<WikiQuestionSummary> = {}): WikiQuestionSummary => ({
  id: 'q1',
  title: 'How do we deploy?',
  askerId: 'u1',
  askerName: 'Alice',
  pageId: '',
  pageTitle: '',
  labelIds: [],
  answerCount: 0,
  accepted: false,
  closed: false,
  watching: false,
  createdDate: '2026-12-01T10:00:00Z',
  updatedDate: '2026-12-01T10:00:00Z',
  ...overrides,
});

const ok = (data: unknown = {}) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup(rows: WikiQuestionSummary[], options: { canWrite?: boolean } = {}) {
  const xfetch = vi.fn((url: string) => {
    if (url.startsWith(`${wiki}/questions/`)) {
      return ok({ ...summary({ id: 'q9' }), bodyHtml: '', acceptedAnswerId: '', closedByName: '', answers: [] });
    }

    return url.startsWith(`${wiki}/questions`) ? ok(rows) : ok();
  });
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(WikiQuestions, {
    wikiPath: wiki,
    basePath: '/team/1/wiki',
    canWrite: options.canWrite ?? true,
    isAdmin: false,
    pages: [],
    labels: [{ id: 'l1', name: 'Ops' }],
    xfetch: xfetch as any,
    notifications: notifications as any,
  });

  return { xfetch, notifications };
}

afterEach(() => window.history.replaceState(null, '', '/'));

describe('the questions of a wiki', () => {
  it('lists the questions with their answers and what became of them', async () => {
    setup([
      summary({ answerCount: 2, accepted: true }),
      summary({ id: 'q2', title: 'Where are the logs?', closed: true }),
    ]);

    const rows = page.getByTestId('wiki-question-row');
    await expect.element(rows.first()).toHaveTextContent('How do we deploy?');
    await expect.element(rows.first()).toHaveTextContent('Answers: 2');
    await expect.element(rows.first()).toHaveTextContent('Accepted answer');
    await expect.element(rows.nth(1)).toHaveTextContent('Closed');
    await expect
      .element(page.getByRole('link', { name: /How do we deploy/ }))
      .toHaveAttribute('href', '/team/1/wiki/questions?question=q1');
  });

  it('says so when none were asked', async () => {
    setup([]);

    await expect
      .element(page.getByTestId('wiki-questions-none'))
      .toHaveTextContent('No questions have been asked yet.');
  });

  it('asks for the filter, the search and the label that were chosen', async () => {
    const { xfetch } = setup([summary()]);

    await expect.element(page.getByTestId('wiki-question-row')).toBeVisible();
    await page.getByTestId('wiki-question-filter-unanswered').click();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${wiki}/questions?limit=100&filter=unanswered`));
    await page.getByTestId('wiki-question-label-filter').selectOptions('Ops');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${wiki}/questions?limit=100&filter=unanswered&q=%23ops`),
    );
    await page.getByTestId('wiki-question-search').fill('deploy');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${wiki}/questions?limit=100&filter=unanswered&q=deploy+%23ops`),
    );
  });

  it('offers asking only to those who can write', async () => {
    setup([summary()], { canWrite: false });

    await expect.element(page.getByTestId('wiki-question-row')).toBeVisible();
    await expect.element(page.getByTestId('wiki-question-ask')).not.toBeInTheDocument();
  });

  it('posts a question and opens it', async () => {
    const { xfetch } = setup([]);

    await page.getByTestId('wiki-question-ask').click();
    await page.getByTestId('wiki-question-title').fill('How do we deploy?');
    await page.getByTestId('wiki-question-submit').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${wiki}/questions`, {
        method: 'POST',
        body: { title: 'How do we deploy?', bodyHtml: '', pageId: '', labelIds: [] },
      }),
    );
  });

  it('opens the question the address names', async () => {
    window.history.replaceState(null, '', '/team/1/wiki/questions?question=q9');
    const { xfetch } = setup([]);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${wiki}/questions/q9`));
  });
});
