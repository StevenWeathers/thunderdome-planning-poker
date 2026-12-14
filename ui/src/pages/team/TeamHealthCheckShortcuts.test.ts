import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { get } from 'svelte/store';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import TeamHealthCheck from './TeamHealthCheck.svelte';
import { user } from '../../stores';
import { pageActions, setSingleKeys, showShortcutHelp } from '../../components/work/shortcuts';
import type { HealthCheckDetail } from '../../types/healthcheck';

const areas = ['Fun', 'Speed', 'Teamwork'].map(name => ({ name, healthy: '', unhealthy: '' }));

const detail = (overrides: Partial<HealthCheckDetail> = {}, closed = false): HealthCheckDetail => ({
  healthCheck: {
    id: 'check-1',
    teamId: 'team-1',
    name: 'Sprint 12',
    areas,
    deadline: '2030-01-01T00:00:00Z',
    closed,
    createdBy: 'user-1',
    responseCount: 3,
    createdAt: '2029-01-01T00:00:00Z',
    updatedAt: '2029-01-01T00:00:00Z',
  },
  canRespond: true,
  canManage: false,
  minResponses: 3,
  myAnswers: [],
  pending: null,
  results: null,
  ...overrides,
});

function renderPage(data: HealthCheckDetail = detail()) {
  const xfetch = vi.fn().mockImplementation(() => Promise.resolve(new Response(JSON.stringify({ data }))));
  const view = render(TeamHealthCheck, {
    xfetch: xfetch as any,
    router: { route: vi.fn() },
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    teamId: 'team-1',
    healthCheckId: 'check-1',
  });
  const sent = () => xfetch.mock.calls.find(([, options]) => options?.method === 'PUT')?.[1].body.answers;

  return { ...view, sent };
}

const press = (keys: string) => userEvent.keyboard(keys);
const loaded = () => expect.element(page.getByTestId('health-check-shortcuts')).toBeVisible();
const focusedQuestion = () =>
  document.activeElement?.matches('[data-healthcheck-stop]')
    ? document.activeElement.querySelector('legend, h3')?.textContent
    : undefined;
const rating = (question: number, value: string) =>
  document.querySelector<HTMLInputElement>(`input[name="rating-${question}"][value="${value}"]`)!;

beforeEach(() => {
  user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
});

afterEach(() => {
  setSingleKeys(true);
  user.delete();
});

describe('Team health check shortcuts', () => {
  it('answers and submits from the keyboard', async () => {
    const { sent } = renderPage();
    await loaded();

    await press('j1');
    expect(focusedQuestion()).toBe('Fun');
    await press('j2');
    expect(focusedQuestion()).toBe('Speed');
    await press('j3m');
    expect(document.activeElement?.getAttribute('aria-label')).toContain('Teamwork');
    // typed in the comment, not taken as a rating
    await press('slow 1');
    await press('{Control>}{Enter}{/Control}');

    await vi.waitFor(() => expect(sent()).toBeDefined());
    expect(sent().map((answer: any) => answer.rating)).toEqual(['green', 'yellow', 'red']);
    expect(sent()[2].comment).toBe('slow 1');
  });

  it('does not submit until every question is rated', async () => {
    const { sent } = renderPage();
    await loaded();

    await press('j1{Meta>}{Enter}{/Meta}');

    expect(sent()).toBeUndefined();
  });

  it('keeps its keys on a chosen radio button, leaving it the arrows', async () => {
    renderPage();
    await loaded();
    await page.getByRole('radio', { name: 'Good' }).first().click();

    // the arrow moves to the next rating, as it does for any radio buttons
    await press('{ArrowRight}');
    expect(rating(0, 'yellow').checked).toBe(true);

    await press('3');
    expect(rating(0, 'red').checked).toBe(true);
    await press('j');
    expect(focusedQuestion()).toBe('Speed');
  });

  it('returns from a comment to its question with Escape', async () => {
    renderPage();
    await loaded();

    await press('jjm{Escape}');
    expect(focusedQuestion()).toBe('Speed');
    await press('k');
    expect(focusedQuestion()).toBe('Fun');
  });

  it('rates by the number row where it types other characters', async () => {
    renderPage();
    await loaded();
    await press('j');

    // the second key of the number row, unshifted, on a French keyboard
    document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key: 'é', code: 'Digit2', bubbles: true }));

    expect(rating(0, 'yellow').checked).toBe(true);
  });

  it('moves between the results once closed, and offers no way to answer', async () => {
    const result = (name: string) => ({
      name,
      healthy: '',
      unhealthy: '',
      ratings: { green: 3, yellow: 0, red: 0 },
      trends: { improving: 0, stable: 3, declining: 0 },
      comments: [],
    });
    renderPage(detail({ results: [result('Fun'), result('Speed')] }, true));
    await loaded();

    await press('jj');

    expect(focusedQuestion()).toBe('Speed');
    const ids = get(pageActions).map(action => action.id);
    expect(ids).not.toContain('healthcheck-rate-1');
    expect(ids).not.toContain('healthcheck-comment');
    expect(ids).not.toContain('healthcheck-submit');
  });

  it('offers someone who cannot respond nothing but the list', async () => {
    renderPage(detail({ canRespond: false }));
    await loaded();

    expect(get(pageActions).map(action => action.id)).not.toContain('healthcheck-comment');
    await press('?');
    expect(get(showShortcutHelp)).toBe(true);
  });

  it('lists the shortcuts from the button, and drops them on leaving', async () => {
    const view = renderPage();
    await loaded();

    await page.getByTestId('health-check-shortcuts').click();
    expect(get(showShortcutHelp)).toBe(true);
    expect(get(pageActions).map(action => action.label)).toContain('Rate the question: Some concerns');

    view.unmount();
    expect(get(showShortcutHelp)).toBe(false);
    expect(get(pageActions)).toEqual([]);
  });

  it('leaves single keys alone when they are turned off', async () => {
    setSingleKeys(false);
    renderPage();
    await loaded();

    await press('j1?');

    expect(focusedQuestion()).toBeUndefined();
    expect(rating(0, 'green').checked).toBe(false);
    expect(get(showShortcutHelp)).toBe(false);
  });
});
