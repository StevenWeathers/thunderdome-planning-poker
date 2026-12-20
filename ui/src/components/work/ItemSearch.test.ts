import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ItemSearch from './ItemSearch.svelte';
import { user } from '../../stores';
import { registerAction } from './shortcuts';

const result = (id: string, matchedIn: string, snippet = '') => ({
  id,
  projectId: 'p1',
  projectName: 'Web checkout',
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  type: { name: 'story', key: 'story', isGlobal: true, color: '' },
  status: { name: 'to_do', key: 'to-do', isGlobal: true, color: '', category: 'todo' },
  priority: null,
  sprintName: '',
  endDate: '',
  archived: false,
  matchedIn,
  snippet,
});

function setup({
  results = [result('1', 'title'), result('2', 'comment', '…the zebra herd')],
  count = results.length,
  favorites = [] as { id: string; name: string }[],
} = {}) {
  const xfetch = vi.fn((url: string) =>
    Promise.resolve({
      json: () =>
        Promise.resolve(url.includes('favorites=true') ? { data: favorites } : { data: results, meta: { count } }),
    } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const router = { route: vi.fn() };
  const toggleClose = vi.fn();
  render(ItemSearch, { xfetch, notifications, router, toggleClose });
  const input = page.getByRole('combobox', { name: 'Search work items' });

  return { xfetch, router, toggleClose, input };
}

describe('ItemSearch', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('searches as typed, saying why each was found', async () => {
    const { xfetch, input } = setup({ count: 45 });

    await userEvent.fill(input, 'zebra');

    await expect.element(page.getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();
    await expect.element(page.getByText('In a comment:')).toBeVisible();
    await expect.element(page.getByText('…the zebra herd')).toBeVisible();
    await expect.element(page.getByText('Showing 2 of 45. Add words to narrow the results.')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/item-search?q=zebra&limit=20');
  });

  it('shows the external reference that matched', async () => {
    const { input } = setup({ results: [result('3', 'reference', 'JIRA-4821')] });

    await userEvent.fill(input, '4821');

    await expect.element(page.getByText('External reference:')).toBeVisible();
    await expect.element(page.getByText('JIRA-4821')).toBeVisible();
  });

  it('opens the highlighted result from the keyboard', async () => {
    const { router, toggleClose, input } = setup();
    await userEvent.fill(input, 'zebra');
    await expect.element(page.getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();

    await userEvent.keyboard('{ArrowDown}{Enter}');

    // over the page being looked at, which stays
    expect(new URLSearchParams(window.location.search).get('item')).toBe('p1:2');
    expect(router.route).not.toHaveBeenCalled();
    expect(toggleClose).toHaveBeenCalled();
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('says when nothing matches, and asks nothing for blank text', async () => {
    const { xfetch, input } = setup({ results: [] });

    await userEvent.fill(input, '   ');
    await new Promise(resolve => setTimeout(resolve, 300));
    expect(xfetch).not.toHaveBeenCalledWith(expect.stringContaining('item-search'));

    await userEvent.fill(input, 'giraffe');
    await expect.element(page.getByText('No matching work items.')).toBeVisible();
  });

  it('offers commands, from the page and for going places, that run from the keyboard', async () => {
    const run = vi.fn();
    const remove = registerAction({ id: 'create-item', label: 'Create work item', key: 'c', run });
    const { router, toggleClose, input } = setup();

    await expect.element(page.getByRole('option', { name: 'Create work item' })).toBeVisible();
    await expect.element(page.getByRole('option', { name: 'Go to my work' })).toBeVisible();

    await userEvent.fill(input, 'projects');
    await expect.element(page.getByRole('option', { name: 'Go to projects' })).toBeVisible();
    await expect.element(page.getByRole('option', { name: 'Create work item' })).not.toBeInTheDocument();
    await userEvent.keyboard('{Enter}');
    expect(router.route).toHaveBeenCalledWith('/projects');
    expect(toggleClose).toHaveBeenCalled();

    await userEvent.fill(input, 'create');
    await userEvent.keyboard('{Enter}');
    expect(run).toHaveBeenCalledTimes(1);
    remove();
  });

  it('goes to My Growth, and by name to each page under it', async () => {
    const { router, input } = setup();

    await expect.element(page.getByRole('option', { name: 'Go to My Growth' })).toBeVisible();
    // the pages under it show once asked for, leaving room for what was last looked at
    expect(page.getByRole('option', { name: 'Go to Shoutouts' }).query()).toBeNull();

    for (const [typed, option, path] of [
      ['shoutouts', 'Go to Shoutouts', '/shoutouts'],
      ['private', 'Go to Private feedback', '/private-feedback'],
      ['review res', 'Go to Review results', '/review-results'],
      ['1:1', 'Go to 1:1s', '/one-on-ones'],
      ['goals', 'Go to Goals', '/goals'],
      ['to growth', 'Go to Growth', '/growth'],
      ['competencies', 'Go to Competencies', '/competencies'],
    ]) {
      await userEvent.fill(input, typed);
      await expect.element(page.getByRole('option', { name: option })).toBeVisible();
      await userEvent.keyboard('{Enter}');
      expect(router.route).toHaveBeenLastCalledWith(path);
    }
  });

  it('offers favorite projects by name', async () => {
    const { xfetch, router, input } = setup({ favorites: [{ id: 'p9', name: 'Mobile app' }] });

    await expect.element(page.getByRole('option', { name: 'Go to Mobile app' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/projects?favorites=true&limit=20');

    await userEvent.fill(input, 'mobile');
    await userEvent.keyboard('{Enter}');
    expect(router.route).toHaveBeenCalledWith('/projects/p9');
  });
});
