import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import RetroFollowThrough from './RetroFollowThrough.svelte';
import type { RetroFollowThrough as Report } from '../../types/retro';

const person = (id: string, name: string) => ({ id, name, avatar: 'identicon', gravatarHash: id });

const report = (over: Partial<Report> = {}): Report => ({
  retros: [
    {
      retroId: 'r1',
      name: 'Sprint 1',
      date: '2026-01-10T10:00:00Z',
      created: 4,
      completed: 3,
      carriedOver: 1,
      overdue: 0,
    },
    {
      retroId: 'r2',
      name: 'Sprint 2',
      date: '2026-01-24T10:00:00Z',
      created: 0,
      completed: 0,
      carriedOver: 0,
      overdue: 0,
    },
  ],
  summary: { created: 4, completed: 3, open: 2, carriedOver: 1, overdue: 1 },
  open: [
    {
      id: 'a1',
      retroId: 'r1',
      retroName: 'Sprint 1',
      content: 'Write the runbook',
      dueDate: '2000-01-01',
      overdue: true,
      ageDays: 21,
      carriedOver: true,
      assignees: [person('u1', 'Avery')],
    },
    {
      id: 'a2',
      retroId: 'r2',
      retroName: 'Sprint 2',
      content: 'Fix the flaky build',
      dueDate: '',
      overdue: false,
      ageDays: 7,
      carriedOver: false,
      assignees: [],
    },
  ],
  openTotal: 2,
  people: [person('u1', 'Avery')],
  openRetros: [
    { id: 'r1', name: 'Sprint 1' },
    { id: 'r2', name: 'Sprint 2' },
  ],
  ...over,
});

const setup = (data: Report, props: { workItems?: boolean } = {}) => {
  const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data }) }));
  const notifications = { danger: vi.fn(), success: vi.fn(), warning: vi.fn(), info: vi.fn() };
  render(RetroFollowThrough, {
    xfetch: xfetch as any,
    notifications: notifications as any,
    teamPrefix: '/api/teams/t1',
    ...props,
  });

  return { xfetch, notifications };
};

describe('RetroFollowThrough', () => {
  it('shows the totals and the completion rate of each retro', async () => {
    setup(report());

    await expect.element(page.getByTestId('follow-through-completed')).toHaveTextContent('3 (75%)');
    await expect.element(page.getByTestId('follow-through-overdue')).toHaveTextContent('1');
    await expect.element(page.getByTestId('follow-through-carried')).toHaveTextContent('1');
    await expect.element(page.getByTestId('follow-through-rate').first()).toHaveTextContent('75%');
    await expect.element(page.getByTestId('follow-through-retro').nth(1)).toHaveTextContent('–');
  });

  it('lists the open actions with their age, due date and assignees', async () => {
    setup(report());

    const first = page.getByTestId('follow-through-action').first();
    await expect.element(first).toHaveTextContent('Write the runbook');
    await expect.element(first).toHaveTextContent('Open for 21 days');
    await expect.element(first.getByTestId('follow-through-due')).toHaveTextContent('Overdue');
    await expect.element(page.getByTestId('follow-through-action').nth(1)).toHaveTextContent('Unassigned');
  });

  it('asks again with the assignee and retro that were picked', async () => {
    const { xfetch } = setup(report());
    await expect.element(page.getByTestId('follow-through-assignee')).toBeVisible();

    await page.getByTestId('follow-through-assignee').selectOptions('u1');
    await page.getByTestId('follow-through-retro-filter').selectOptions('r2');

    await vi.waitFor(() => {
      const urls = xfetch.mock.calls.map(call => (call as unknown as string[])[0]);
      expect(urls.at(-1)).toBe('/api/teams/t1/retro-follow-through?assigneeId=u1&retroId=r2');
    });
  });

  it('only offers to count work items where projects are on', async () => {
    const { xfetch } = setup(report(), { workItems: true });
    await expect.element(page.getByTestId('follow-through-work-items')).toBeVisible();

    await page.getByTestId('follow-through-work-items').click();

    await vi.waitFor(() => {
      const urls = xfetch.mock.calls.map(call => (call as unknown as string[])[0]);
      expect(urls.at(-1)).toBe('/api/teams/t1/retro-follow-through?workItems=true');
    });
  });

  it('has no work item option by default', async () => {
    setup(report());
    await expect.element(page.getByTestId('retro-follow-through')).toBeVisible();

    expect(page.getByTestId('follow-through-work-items').elements()).toHaveLength(0);
  });

  it('says so when no open action matches', async () => {
    setup(report({ open: [], openTotal: 0 }));

    await expect.element(page.getByTestId('follow-through-none')).toBeVisible();
  });

  it('shows nothing for a team without retro actions', async () => {
    const { xfetch } = setup(
      report({
        retros: [],
        open: [],
        openTotal: 0,
        summary: { created: 0, completed: 0, open: 0, carriedOver: 0, overdue: 0 },
      }),
    );
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());

    expect(page.getByTestId('retro-follow-through').elements()).toHaveLength(0);
  });
});

describe('RetroFollowThrough with an unexpected response', () => {
  it('shows nothing and does not fail', async () => {
    const { xfetch } = setup({} as Report);
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());

    expect(page.getByTestId('retro-follow-through').elements()).toHaveLength(0);
  });
});
