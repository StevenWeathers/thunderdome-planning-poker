import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import FeedbackPortal from './FeedbackPortal.svelte';
import { user } from '../../stores';

const ok = (data: any) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const portal = (extra: Record<string, any> = {}) => ({
  slug: 'acme',
  projectName: 'Acme',
  title: 'Acme ideas',
  description: 'Tell us what you need',
  moderated: false,
  categories: [{ id: 'c1', name: 'Reports', position: 0 }],
  ...extra,
});

const post = (id: string, extra: Record<string, any> = {}) => ({
  id,
  title: `Idea ${id}`,
  body: 'Because it helps',
  status: 'under_review',
  closed: false,
  categoryId: '',
  categoryName: '',
  authorName: 'Ana',
  voteCount: 3,
  voted: false,
  createdAt: '2027-01-02T10:00:00Z',
  ...extra,
});

function fetcher(posts: any[], options: { portal?: any; onPost?: (body: any) => any } = {}) {
  return vi.fn((url: string, init?: any) => {
    if (url === '/api/shared/feedback/acme') {
      return ok(options.portal ?? portal());
    }
    if (url.includes('/posts') && init?.method === 'POST') {
      return ok(options.onPost?.(init.body) ?? { pending: false, post: post('new') });
    }
    if (url.includes('/vote')) {
      const voted = init.method === 'PUT';
      return ok(post('a', { voted, voteCount: voted ? 4 : 3 }));
    }
    return ok({ posts, total: posts.length });
  });
}

const notifications = () => ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() });

describe('FeedbackPortal', () => {
  beforeEach(() => localStorage.clear());

  it('shows the portal, its ideas with votes and status, and nothing internal', async () => {
    const xfetch = fetcher([post('a', { status: 'planned' }), post('b', { closed: true })]);
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: notifications() as any, slug: 'acme' });

    await expect.element(page.getByRole('heading', { name: 'Acme ideas', level: 1 })).toBeVisible();
    await expect.element(page.getByText('Tell us what you need')).toBeVisible();
    await expect.element(page.getByTestId('feedback-post')).toHaveLength(2);
    await expect.element(page.getByTestId('feedback-status').first()).toHaveTextContent('Planned');
    expect(String(xfetch.mock.calls[1][0])).toContain('/posts?sort=votes');
    expect(String(xfetch.mock.calls[1][0])).toContain('voterId=');
  });

  it('says so when the portal does not exist', async () => {
    const xfetch = vi.fn(() => Promise.reject([new Error('nope'), { status: 404 }]));
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: notifications() as any, slug: 'acme' });

    await expect.element(page.getByTestId('feedback-missing')).toBeVisible();
  });

  it("links a shipped idea to what shipped, and shows What's new once something is published", async () => {
    const xfetch = fetcher([post('a', { status: 'shipped', releaseNotesId: 'r1' })], {
      portal: portal({ hasReleaseNotes: true }),
    });
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: notifications() as any, slug: 'acme' });

    await expect
      .element(page.getByTestId('feedback-shipped-link'))
      .toHaveAttribute('href', expect.stringContaining('/feedback/acme/whats-new/r1'));
    await expect.element(page.getByRole('link', { name: "What's new" })).toBeVisible();
  });

  it('votes, and takes the vote back', async () => {
    const xfetch = fetcher([post('a')]);
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: notifications() as any, slug: 'acme' });

    const vote = page.getByTestId('feedback-vote');
    await expect.element(vote).toHaveAttribute('aria-pressed', 'false');
    await vote.click();
    await expect.element(page.getByTestId('feedback-vote-count')).toHaveTextContent('4');
    await expect.element(vote).toHaveAttribute('aria-pressed', 'true');
    expect(xfetch).toHaveBeenCalledWith(
      '/api/shared/feedback/acme/posts/a/vote',
      expect.objectContaining({ method: 'PUT', body: expect.objectContaining({ voterId: expect.any(String) }) }),
    );

    await vote.click();
    await expect.element(page.getByTestId('feedback-vote-count')).toHaveTextContent('3');
    expect(xfetch).toHaveBeenCalledWith(
      '/api/shared/feedback/acme/posts/a/vote',
      expect.objectContaining({ method: 'DELETE' }),
    );
  });

  it('keeps the same ID for the browser, so a vote counts once', async () => {
    const xfetch = fetcher([post('a')]);
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: notifications() as any, slug: 'acme' });
    await expect.element(page.getByTestId('feedback-vote')).toBeVisible();
    await page.getByTestId('feedback-vote').click();

    const first = (xfetch.mock.calls.at(-1) as any)[1].body.voterId;
    expect(localStorage.getItem('thunderdome-feedback-voter')).toBe(first);
  });

  it('does not let a closed idea be voted on', async () => {
    render(FeedbackPortal, {
      xfetch: fetcher([post('a', { closed: true })]) as any,
      notifications: notifications() as any,
      slug: 'acme',
    });

    await expect.element(page.getByTestId('feedback-vote')).toBeDisabled();
  });

  it('posts an idea with the address to be told, and says when it waits for a moderator', async () => {
    const xfetch = fetcher([], {
      portal: portal({ moderated: true }),
      onPost: () => ({ pending: true, post: null }),
    });
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: notifications() as any, slug: 'acme' });

    await expect.element(page.getByText('New ideas are reviewed before they are shown.')).toBeVisible();
    await page.getByTestId('feedback-title').fill('Dark mode');
    await page.getByTestId('feedback-email').fill('ana@example.com');
    await page.getByTestId('feedback-submit').click();

    await expect.element(page.getByTestId('feedback-submitted')).toHaveTextContent('A moderator will review');
    expect(xfetch).toHaveBeenCalledWith(
      '/api/shared/feedback/acme/posts',
      expect.objectContaining({
        method: 'POST',
        body: expect.objectContaining({ title: 'Dark mode', authorEmail: 'ana@example.com', website: '' }),
      }),
    );
    expect(localStorage.getItem('thunderdome-feedback-email')).toBe('ana@example.com');
  });

  it('keeps the field that only programs fill in out of sight', async () => {
    render(FeedbackPortal, {
      xfetch: fetcher([]) as any,
      notifications: notifications() as any,
      slug: 'acme',
    });

    await expect.element(page.getByTestId('feedback-form')).toBeVisible();
    const field = document.getElementById('feedback-website')!;
    expect(field.closest('[aria-hidden="true"]')).not.toBeNull();
    expect(field.tabIndex).toBe(-1);
  });

  it('keeps the hidden field from the keyboard and from screen readers', async () => {
    render(FeedbackPortal, {
      xfetch: fetcher([]) as any,
      notifications: notifications() as any,
      slug: 'acme',
    });

    await expect.element(page.getByTestId('feedback-form')).toBeVisible();
    const field = document.getElementById('feedback-website') as HTMLInputElement;
    expect(field.matches(':focus-visible, :focus')).toBe(false);
    expect(field.closest('[inert]')).not.toBeNull();
    expect(field.autocomplete).toBe('off');

    // tabbing through the whole form never lands on it
    (document.activeElement as HTMLElement | null)?.blur();
    const visited = new Set<Element | null>();
    for (let i = 0; i < 30; i++) {
      await userEvent.tab();
      visited.add(document.activeElement);
    }
    expect(visited.has(field)).toBe(false);

    // and it has no place in what assistive technology reads
    expect(page.getByRole('textbox', { name: 'Website' }).query()).toBeNull();
  });

  it('sends the token the portal gave with a post and a vote', async () => {
    const xfetch = fetcher([post('a')], { portal: portal({ formToken: '1700000000.signed' }) });
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: notifications() as any, slug: 'acme' });

    await page.getByTestId('feedback-vote').click();
    expect(xfetch).toHaveBeenCalledWith(
      '/api/shared/feedback/acme/posts/a/vote',
      expect.objectContaining({ body: expect.objectContaining({ token: '1700000000.signed' }) }),
    );

    await page.getByTestId('feedback-title').fill('Dark mode');
    await page.getByTestId('feedback-submit').click();
    await expect.poll(() => xfetch.mock.calls.some(([, init]) => init?.method === 'POST')).toBe(true);
    expect(xfetch).toHaveBeenCalledWith(
      '/api/shared/feedback/acme/posts',
      expect.objectContaining({ body: expect.objectContaining({ token: '1700000000.signed' }) }),
    );
  });

  it('searches and sorts on the server', async () => {
    const xfetch = fetcher([post('a')]);
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: notifications() as any, slug: 'acme' });
    await expect.element(page.getByTestId('feedback-post')).toBeVisible();

    await userEvent.selectOptions(page.getByTestId('feedback-sort'), 'recent');
    await expect.poll(() => String(xfetch.mock.calls.at(-1)![0])).toContain('sort=recent');

    await page.getByTestId('feedback-search').fill('dark');
    await expect.poll(() => String(xfetch.mock.calls.at(-1)![0])).toContain('search=dark');
  });

  it('tells the visitor when they are asked to slow down', async () => {
    const toasts = notifications();
    const xfetch = vi.fn((url: string, init?: any) =>
      init?.method === 'POST' ? Promise.reject([new Error('slow down'), { status: 429 }]) : fetcher([])(url, init),
    );
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: toasts as any, slug: 'acme' });

    await page.getByTestId('feedback-title').fill('Dark mode');
    await page.getByTestId('feedback-submit').click();

    await expect.poll(() => toasts.danger).toHaveBeenCalledWith(expect.stringContaining('too often'));
  });
});

describe('FeedbackPortal sign in', () => {
  beforeEach(() => localStorage.clear());
  afterEach(() => user.delete());

  const signIn = () =>
    user.create({
      id: 'u1',
      name: 'Thor',
      email: 'thor@example.org',
      rank: 'REGISTERED',
      createdDate: '',
      lastActive: '',
      locale: 'en',
    } as any);
  const asking = portal({ requireLogin: true });

  it('lets a signed out visitor read, and asks them to sign in instead of showing the form', async () => {
    render(FeedbackPortal, {
      xfetch: fetcher([post('a')], { portal: asking }) as any,
      notifications: notifications() as any,
      slug: 'acme',
    });

    await expect.element(page.getByTestId('feedback-sign-in')).toBeVisible();
    await expect.element(page.getByTestId('feedback-sign-in-link')).toHaveAttribute('href', '/login/feedback/acme');
    await expect.element(page.getByText('Idea a')).toBeVisible();
    await expect.element(page.getByTestId('feedback-vote-sign-in')).toHaveAttribute('href', '/login/feedback/acme');
    expect(page.getByTestId('feedback-form').query()).toBeNull();
    expect(page.getByTestId('feedback-vote').query()).toBeNull();
  });

  it('shows the form to a signed out visitor when the portal does not ask for an account', async () => {
    render(FeedbackPortal, {
      xfetch: fetcher([post('a')], { portal: portal({ requireLogin: false }) }) as any,
      notifications: notifications() as any,
      slug: 'acme',
    });

    await expect.element(page.getByTestId('feedback-form')).toBeVisible();
    await expect.element(page.getByTestId('feedback-vote')).toBeVisible();
    expect(page.getByTestId('feedback-sign-in').query()).toBeNull();
  });

  it('fills in the name and email of a signed in person, and asks for the address once', async () => {
    signIn();
    const xfetch = fetcher([], { portal: asking });
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: notifications() as any, slug: 'acme' });

    await expect.element(page.getByTestId('feedback-posting-as')).toBeVisible();
    await expect.element(page.getByLabelText('Your name')).toHaveValue('Thor');
    await expect.element(page.getByTestId('feedback-email')).toHaveValue('thor@example.org');
    await expect.element(page.getByTestId('feedback-email')).toHaveAttribute('readonly');
    expect(page.getByTestId('feedback-sign-in').query()).toBeNull();

    await page.getByTestId('feedback-title').fill('Offline mode');
    await page.getByTestId('feedback-submit').click();

    await expect.element(page.getByTestId('feedback-submitted')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(
      '/api/shared/feedback/acme/posts',
      expect.objectContaining({
        method: 'POST',
        body: expect.objectContaining({ authorName: 'Thor', authorEmail: 'thor@example.org' }),
      }),
    );
  });

  it('says to sign in when the server refuses a post, without leaving the page', async () => {
    signIn();
    const toasts = notifications();
    const xfetch = vi.fn((url: string, init?: any) =>
      init?.method === 'POST'
        ? Promise.reject([new Error('FEEDBACK_LOGIN_REQUIRED'), { status: 401 }])
        : fetcher([], { portal: asking })(url, init),
    );
    render(FeedbackPortal, { xfetch: xfetch as any, notifications: toasts as any, slug: 'acme' });

    await page.getByTestId('feedback-title').fill('Offline mode');
    await page.getByTestId('feedback-submit').click();

    await expect.poll(() => toasts.danger).toHaveBeenCalledWith(expect.stringContaining('Sign in'));
    expect(xfetch).toHaveBeenCalledWith(
      '/api/shared/feedback/acme/posts',
      expect.objectContaining({ skip401Redirect: true }),
    );
  });

  it('lets a signed in person vote when the portal asks for an account', async () => {
    signIn();
    render(FeedbackPortal, {
      xfetch: fetcher([post('a')], { portal: asking }) as any,
      notifications: notifications() as any,
      slug: 'acme',
    });

    await page.getByTestId('feedback-vote').click();

    await expect.element(page.getByTestId('feedback-vote-count')).toHaveTextContent('4');
  });
});
