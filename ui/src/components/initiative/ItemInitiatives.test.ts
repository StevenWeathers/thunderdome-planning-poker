import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemInitiatives from './ItemInitiatives.svelte';

const initiative = (id: string, title: string, extra: Record<string, any> = {}) => ({
  id,
  title,
  description: '',
  startDate: '2027-01-01',
  endDate: '2027-03-31',
  status: 'at_risk',
  workTotal: 5,
  workDone: 2,
  progress: 0.4,
  itemCount: 2,
  teamIds: [],
  teamId: 't1',
  scopeName: 'Core',
  ...extra,
});

function setup(data: unknown[], fail = false) {
  const xfetch = vi.fn((_: string) =>
    fail ? Promise.reject(new Error('down')) : Promise.resolve({ json: () => Promise.resolve({ data }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemInitiatives, { xfetch, notifications, projectPrefix: '/api/projects/p1', itemId: 'i1' });

  return { xfetch, notifications };
}

describe('ItemInitiatives', () => {
  it('shows the initiatives that group the work item, each on the page of the scope that owns it', async () => {
    const { xfetch } = setup([
      initiative('n1', 'Launch payments'),
      initiative('n2', 'Move platform', { teamId: undefined, organizationId: 'org1', scopeName: 'Acme' }),
    ]);

    await expect
      .element(page.getByRole('link', { name: 'Launch payments' }))
      .toHaveAttribute('href', '/team/t1/initiatives/n1');
    await expect
      .element(page.getByRole('link', { name: 'Move platform' }))
      .toHaveAttribute('href', '/organization/org1/initiatives/n2');
    await expect
      .element(page.getByRole('progressbar', { name: 'Launch payments' }))
      .toHaveAttribute('aria-valuenow', '40');
    expect(page.getByTestId('item-initiative').elements()).toHaveLength(2);
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/initiatives');
  });

  it('is not there for work no initiative groups', async () => {
    const { xfetch } = setup([]);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('item-initiatives').query()).toBeNull();
  });

  it('says when the initiatives could not be read', async () => {
    const { notifications } = setup([], true);

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to load initiatives.'));
  });
});
