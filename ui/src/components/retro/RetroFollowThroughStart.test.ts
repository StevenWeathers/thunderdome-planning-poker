import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import RetroFollowThroughStart from './RetroFollowThroughStart.svelte';

const setup = (summary: { open: number; overdue: number }, team = { id: 't1' } as Record<string, string>) => {
  const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: { summary } }) }));
  render(RetroFollowThroughStart, { xfetch: xfetch as any, team: team as any, retroId: 'r9' });

  return xfetch;
};

describe('RetroFollowThroughStart', () => {
  it('sums up what is open and overdue from earlier retros', async () => {
    const xfetch = setup({ open: 5, overdue: 2 });

    await expect.element(page.getByTestId('follow-through-start-open')).toHaveTextContent('5 open from earlier retros');
    await expect.element(page.getByTestId('follow-through-start-overdue')).toHaveTextContent('2 overdue');
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/retro-follow-through?limit=1&excludeRetroId=r9');
  });

  it('asks through the organization and department of the team', async () => {
    const xfetch = setup({ open: 1, overdue: 0 }, { id: 't1', organization_id: 'o1', department_id: 'd1' });

    await expect.element(page.getByTestId('follow-through-start')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(
      '/api/organizations/o1/departments/d1/teams/t1/retro-follow-through?limit=1&excludeRetroId=r9',
    );
  });

  it('shows nothing when nothing is open', async () => {
    const xfetch = setup({ open: 0, overdue: 0 });
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());

    expect(page.getByTestId('follow-through-start').elements()).toHaveLength(0);
  });
});
