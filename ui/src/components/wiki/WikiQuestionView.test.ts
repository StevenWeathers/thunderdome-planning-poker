import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiQuestionView from './WikiQuestionView.svelte';
import { user } from '../../stores';

import type { WikiAnswer, WikiQuestion } from '../../types/wiki';

const wiki = '/api/teams/1/wiki';

const answer = (overrides: Partial<WikiAnswer> = {}): WikiAnswer => ({
  id: 'a1',
  userId: 'u2',
  userName: 'Bob',
  avatar: '',
  gravatarHash: '',
  pictureUrl: '',
  bodyHtml: '<p>Run the pipeline</p>',
  votes: 1,
  voted: false,
  accepted: false,
  promotedPageId: '',
  promotedPageTitle: '',
  createdDate: '2026-12-02T10:00:00Z',
  updatedDate: '2026-12-02T10:00:00Z',
  ...overrides,
});

const question = (overrides: Partial<WikiQuestion> = {}): WikiQuestion => ({
  id: 'q1',
  title: 'How do we deploy?',
  askerId: 'u1',
  askerName: 'Alice',
  pageId: 'p1',
  pageTitle: 'Runbook',
  labelIds: [],
  answerCount: 1,
  accepted: false,
  closed: false,
  watching: false,
  createdDate: '2026-12-01T10:00:00Z',
  updatedDate: '2026-12-01T10:00:00Z',
  bodyHtml: '<p>Steps please</p>',
  acceptedAnswerId: '',
  closedByName: '',
  answers: [answer()],
  ...overrides,
});

const ok = (data: unknown = {}) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup(found: WikiQuestion, options: { canWrite?: boolean; isAdmin?: boolean; userId?: string } = {}) {
  user.create({ id: options.userId ?? 'u1', name: 'Me', rank: 'REGISTERED' });
  const xfetch = vi.fn((url: string) => (url === `${wiki}/questions/q1` ? ok(found) : ok()));
  const notifications = { danger: vi.fn(), success: vi.fn() };
  const onBack = vi.fn();
  render(WikiQuestionView, {
    wikiPath: wiki,
    basePath: '/team/1/wiki',
    questionId: 'q1',
    canWrite: options.canWrite ?? true,
    isAdmin: options.isAdmin ?? false,
    pages: [],
    labels: [],
    xfetch: xfetch as any,
    notifications: notifications as any,
    onBack,
  });

  return { xfetch, notifications, onBack };
}

describe('a question of a wiki', () => {
  it('shows the question, the page it is about and its answers', async () => {
    setup(question());

    await expect.element(page.getByTestId('wiki-question-heading')).toHaveTextContent('How do we deploy?');
    await expect.element(page.getByTestId('wiki-question-body')).toHaveTextContent('Steps please');
    await expect.element(page.getByTestId('wiki-question-page-link')).toHaveAttribute('href', '/team/1/wiki/p1');
    await expect.element(page.getByTestId('wiki-answer')).toHaveTextContent('Run the pipeline');
    await expect.element(page.getByTestId('wiki-answer-votes')).toHaveTextContent('1');
  });

  it('votes an answer up, and reads the question again', async () => {
    const { xfetch } = setup(question(), { userId: 'u1' });

    await page.getByTestId('wiki-answer-vote').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${wiki}/questions/q1/answers/a1/vote`, {
        method: 'PUT',
        body: { voted: true },
      }),
    );
  });

  it('does not let a writer vote for their own answer', async () => {
    setup(question(), { userId: 'u2' });

    await expect.element(page.getByTestId('wiki-answer-vote')).toBeDisabled();
  });

  it('accepts an answer, which can then be put in the wiki', async () => {
    const { xfetch } = setup(
      question({ accepted: true, acceptedAnswerId: 'a1', answers: [answer({ accepted: true })] }),
    );

    await expect.element(page.getByTestId('wiki-answer-accept')).toHaveTextContent('Remove acceptance');
    await expect.element(page.getByTestId('wiki-answer-promote')).toBeVisible();
    await page.getByTestId('wiki-answer-accept').click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${wiki}/questions/q1/accepted`, { method: 'PUT', body: { answerId: '' } }),
    );
  });

  it('offers putting only an accepted answer in the wiki', async () => {
    setup(question());

    await expect.element(page.getByTestId('wiki-answer')).toBeVisible();
    await expect.element(page.getByTestId('wiki-answer-promote')).not.toBeInTheDocument();
  });

  it('makes an accepted answer a page under the chosen title', async () => {
    const { xfetch, notifications } = setup(
      question({ accepted: true, acceptedAnswerId: 'a1', answers: [answer({ accepted: true })] }),
    );

    await page.getByTestId('wiki-answer-promote').click();
    await page.getByTestId('wiki-promote-title').fill('Deploying');
    await page.getByTestId('wiki-promote-submit').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${wiki}/questions/q1/answers/a1/promote`, {
        method: 'POST',
        body: { parentId: undefined, title: 'Deploying' },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('The answer is in the wiki.'));
  });

  it('leaves viewers with nothing to change', async () => {
    setup(question(), { canWrite: false });

    await expect.element(page.getByTestId('wiki-answer')).toBeVisible();
    await expect.element(page.getByTestId('wiki-answer-form')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('wiki-question-edit')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('wiki-answer-accept')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('wiki-question-watch')).toBeVisible();
  });

  it('says a closed question takes no answers', async () => {
    setup(question({ closed: true }));

    await expect.element(page.getByText('This question is closed to new answers.')).toBeVisible();
    await expect.element(page.getByTestId('wiki-answer-form')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('wiki-question-close')).toHaveTextContent('Reopen question');
  });

  it('deletes only for the asker or an admin', async () => {
    setup(question(), { userId: 'u3' });

    await expect.element(page.getByTestId('wiki-question-edit')).toBeVisible();
    await expect.element(page.getByTestId('wiki-question-delete')).not.toBeInTheDocument();
  });

  it('follows the answers', async () => {
    const { xfetch } = setup(question());

    await page.getByTestId('wiki-question-watch').click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/users/u1/wiki-question-watches/q1', { method: 'PUT' }),
    );
  });

  it('says so when the question is gone', async () => {
    user.create({ id: 'u1', name: 'Me', rank: 'REGISTERED' });
    const xfetch = vi.fn(() => Promise.reject([null, { status: 404 }]));
    render(WikiQuestionView, {
      wikiPath: wiki,
      basePath: '/team/1/wiki',
      questionId: 'q1',
      canWrite: true,
      isAdmin: false,
      pages: [],
      labels: [],
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      onBack: vi.fn(),
    });

    await expect.element(page.getByTestId('wiki-question-missing')).toBeVisible();
  });
});
