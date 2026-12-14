import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ItemSearch from './ItemSearch.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';

const found = {
  id: 'g1',
  title: 'Release checklist',
  ownerName: 'Platform',
  projectId: '',
  teamId: 't1',
  departmentId: '',
  organizationId: '',
  snippet: '…tag nothing yet',
};

function setup(wikiFails = false) {
  const xfetch = vi.fn((url: string) =>
    wikiFails && url.includes('wiki-search')
      ? Promise.reject([new Error('nope')])
      : Promise.resolve({
          json: () => Promise.resolve({ data: url.includes('wiki-search') ? [found] : [], meta: { count: 1 } }),
        } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const router = { route: vi.fn() };
  const toggleClose = vi.fn();
  render(ItemSearch, { xfetch, notifications, router, toggleClose });
  const input = page.getByRole('combobox', { name: 'Search work items and wiki pages' });

  return { xfetch, router, toggleClose, notifications, input };
}

describe('wiki pages in the search', () => {
  const had = AppConfig.FeatureWiki;
  beforeEach(() => {
    AppConfig.FeatureWiki = true;
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });
  afterEach(() => {
    AppConfig.FeatureWiki = had;
  });

  it('are found with their owner, and opened', async () => {
    const { xfetch, router, toggleClose, input } = setup();

    await userEvent.fill(input, 'tag');

    const result = page.getByTestId('search-wiki-page');
    await expect.element(result).toHaveTextContent('Release checklist');
    await expect.element(result).toHaveTextContent('Platform');
    await expect.element(result).toHaveTextContent('…tag nothing yet');
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/wiki-search?q=tag&limit=20');

    await result.click();

    expect(toggleClose).toHaveBeenCalled();
    expect(router.route).toHaveBeenCalledWith('/team/t1/wiki/g1');
  });

  it('failing to be searched says so, without losing the rest', async () => {
    const { notifications, input } = setup(true);

    await userEvent.fill(input, 'tag');

    await expect.element(page.getByText('No matching work items or wiki pages.')).toBeVisible();
    expect(notifications.danger).toHaveBeenCalled();
  });
});
