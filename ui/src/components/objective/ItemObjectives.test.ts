import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemObjectives from './ItemObjectives.svelte';

const objective = (id: string, title: string, extra: Record<string, any> = {}) => ({
  id,
  title,
  description: '',
  periodKind: 'quarter',
  periodStart: '2027-01-01',
  periodEnd: '2027-03-31',
  status: 'at_risk',
  statusNote: '',
  progress: 0.4,
  teamId: 't1',
  scopeName: 'Core',
  keyResultCount: 1,
  childCount: 0,
  context: false,
  ...extra,
});

function setup(data: unknown[], fail = false) {
  const xfetch = vi.fn((_: string) =>
    fail ? Promise.reject(new Error('down')) : Promise.resolve({ json: () => Promise.resolve({ data }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemObjectives, { xfetch, notifications, projectPrefix: '/api/projects/p1', itemId: 'i1' });

  return { xfetch, notifications };
}

describe('ItemObjectives', () => {
  it('shows the objectives that count the work item, each on the page of the scope that owns it', async () => {
    const { xfetch } = setup([
      objective('o1', 'Grow the squad'),
      objective('o2', 'Grow the company', { teamId: undefined, organizationId: 'org1', scopeName: 'Acme' }),
    ]);

    await expect
      .element(page.getByRole('link', { name: 'Grow the squad' }))
      .toHaveAttribute('href', '/team/t1/objectives/o1');
    await expect
      .element(page.getByRole('link', { name: 'Grow the company' }))
      .toHaveAttribute('href', '/organization/org1/objectives/o2');
    await expect
      .element(page.getByRole('progressbar', { name: 'Grow the squad' }))
      .toHaveAttribute('aria-valuenow', '40');
    expect(page.getByTestId('item-objective').elements()).toHaveLength(2);
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/objectives');
  });

  it('is not there for work no objective counts', async () => {
    const { xfetch } = setup([]);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('item-objectives').query()).toBeNull();
  });

  it('says when the objectives could not be read', async () => {
    const { notifications } = setup([], true);

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to load objectives.'));
  });
});
