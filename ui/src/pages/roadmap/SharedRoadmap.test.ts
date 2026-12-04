import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SharedRoadmap from './SharedRoadmap.svelte';

const ok = (data: any) => Promise.resolve({ json: () => Promise.resolve(data) });

const item = (id: string, extra: Record<string, any> = {}) => ({
  id,
  kind: 'item',
  position: 1,
  itemKey: 'APP-1',
  title: 'Login page',
  startDate: '2027-01-01',
  endDate: '2027-02-01',
  statusCategory: 'todo',
  archived: false,
  canEdit: false,
  restricted: true,
  ...extra,
});

describe('SharedRoadmap', () => {
  it('shows the roadmap from its link, as text with no way to change it', async () => {
    const xfetch = vi.fn(() =>
      ok({
        data: {
          name: '2027 plan',
          description: 'What we do',
          health: 'at_risk',
          latestUpdate: { id: 'u1', health: 'at_risk', body: 'Behind on login', authorName: '', createdAt: '' },
          items: [item('a'), item('b', { itemKey: 'APP-2', title: 'Signup', statusCategory: 'done' })],
        },
      }),
    );
    render(SharedRoadmap, { xfetch: xfetch as any, token: 'abc' });

    await expect.element(page.getByRole('heading', { name: /2027 plan/ })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/shared/roadmaps/abc');
    await expect.element(page.getByTestId('roadmap-health')).toHaveTextContent('At risk');
    await expect.element(page.getByTestId('shared-roadmap-update')).toHaveTextContent('Behind on login');
    await expect.element(page.getByTestId('shared-roadmap-timeline')).toBeInTheDocument();
    await expect.element(page.getByTestId('timeline-bar')).toHaveLength(2);
    expect(page.getByTestId('timeline-handle-start').query()).toBeNull();
    await expect.element(page.getByTestId('shared-roadmap-print')).toBeInTheDocument();
    expect(page.getByRole('link', { name: /APP-1/ }).query()).toBeNull();
  });

  it('says so when the link does not work', async () => {
    const xfetch = vi.fn(() => Promise.reject([new Error('not found'), { status: 404 }]));
    render(SharedRoadmap, { xfetch: xfetch as any, token: 'nope' });

    await expect.element(page.getByTestId('shared-roadmap-missing')).toBeInTheDocument();
  });
});
