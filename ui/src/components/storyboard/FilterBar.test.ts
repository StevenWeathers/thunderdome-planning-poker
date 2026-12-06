import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import FilterBar from './FilterBar.svelte';
import BoardViewHarness from './BoardViewHarness.test.svelte';
import { BoardView } from './boardView.svelte';

const colorLegend = [
  { color: 'red', legend: 'Risky' },
  { color: 'blue', legend: '' },
];
const personas = [
  { id: 'p1', name: 'Shopper' },
  { id: 'p2', name: 'Admin' },
];
const releases = [{ id: 'r1', name: 'MVP', description: '', targetDate: '', sortOrder: 'a' }];

function renderBar(over: object = {}, view = new BoardView('board')) {
  const onJump = vi.fn();
  const onToggleFilters = vi.fn();
  render(BoardViewHarness, {
    view,
    component: FilterBar,
    componentProps: { colorLegend, personas, releases, hits: [], onJump, filtersOpen: true, onToggleFilters, ...over },
  });
  return { view, onJump, onToggleFilters };
}

describe('FilterBar', () => {
  beforeEach(() => {
    // the filter is kept in the URL, which a test must not leave for the next
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('filters by color, status and persona', async () => {
    const { view } = renderBar();

    await userEvent.click(page.getByRole('button', { name: 'red - Risky' }));
    await userEvent.click(page.getByTestId('filter-status').nth(2));
    await userEvent.click(page.getByRole('button', { name: 'Shopper' }));

    expect(view.filter.colors).toEqual(['red']);
    expect(view.filter.statuses).toEqual(['done']);
    expect(view.filter.personas).toEqual(['p1']);
    await expect.element(page.getByTestId('filters-count')).toHaveTextContent('3');
  });

  it('filters to the stories with no persona', async () => {
    const { view } = renderBar();

    await userEvent.click(page.getByTestId('filter-persona-none'));

    expect(view.filter.personas).toEqual(['none']);
  });

  it('takes a color, status or persona back out of the filter', async () => {
    const { view } = renderBar();

    await userEvent.click(page.getByRole('button', { name: 'blue' }));
    await userEvent.click(page.getByRole('button', { name: 'blue' }));

    expect(view.filter.colors).toEqual([]);
    expect(page.getByTestId('filters-count').query()).toBeNull();
  });

  it('filters by points, link, open or closed and release', async () => {
    const { view } = renderBar();

    await userEvent.selectOptions(page.getByLabelText('Story Points'), 'set');
    await userEvent.selectOptions(page.getByLabelText('Story Link'), 'unlinked');
    await userEvent.selectOptions(page.getByLabelText('Open or closed'), 'closed');
    await userEvent.selectOptions(page.getByLabelText('Release'), 'unscheduled');

    expect(view.filter).toMatchObject({ points: 'set', link: 'unlinked', closed: 'closed', release: 'unscheduled' });
  });

  it('only offers the personas and releases there are', async () => {
    renderBar({ personas: [], releases: [] });

    expect(page.getByTestId('filter-persona').query()).toBeNull();
    expect(page.getByLabelText('Release').query()).toBeNull();
  });

  it('hides the closed stories and shows them again', async () => {
    const { view } = renderBar({ filtersOpen: false });

    await userEvent.click(page.getByTestId('hide-closed'));
    expect(view.filter.closed).toBe('open');
    await expect.element(page.getByTestId('hide-closed')).toHaveAttribute('aria-pressed', 'true');

    await userEvent.click(page.getByTestId('hide-closed'));
    expect(view.filter.closed).toBe('all');
  });

  it('clears the filters, and says why stories can not be dragged while there are some', async () => {
    const view = new BoardView('board');
    view.setFilter({ ...view.filter, colors: ['red'] });
    renderBar({ filtersOpen: false }, view);

    await expect.element(page.getByTestId('filter-drag-notice')).toBeVisible();
    await userEvent.click(page.getByTestId('filters-clear'));

    expect(view.filtering).toBe(false);
    expect(page.getByTestId('filters-clear').query()).toBeNull();
    expect(page.getByTestId('filter-drag-notice').query()).toBeNull();
  });

  it('opens and closes the filters', async () => {
    const { onToggleFilters } = renderBar({ filtersOpen: false });

    expect(page.getByTestId('story-filter-panel').query()).toBeNull();
    await userEvent.click(page.getByTestId('filters-toggle'));

    expect(onToggleFilters).toHaveBeenCalledOnce();
  });

  describe('search', () => {
    it('searches as it is typed', async () => {
      const { view } = renderBar({ filtersOpen: false });

      await userEvent.fill(page.getByTestId('story-search'), 'login');

      expect(view.search).toBe('login');
    });

    it('counts the matches and says when there are none', async () => {
      const { view } = renderBar({ filtersOpen: false, hits: ['a', 'b'] });
      await userEvent.fill(page.getByTestId('story-search'), 'login');
      await expect.element(page.getByTestId('search-count')).toHaveTextContent('2 stories');

      view.activeHit = 'b';
      await expect.element(page.getByTestId('search-count')).toHaveTextContent('2 of 2');
    });

    it('says when nothing matches', async () => {
      renderBar({ filtersOpen: false, hits: [] });

      await userEvent.fill(page.getByTestId('story-search'), 'zzz');

      await expect.element(page.getByTestId('search-count')).toHaveTextContent('No matches');
      await expect.element(page.getByTestId('search-next')).toBeDisabled();
    });

    it('jumps to the next match with Enter and the previous with Shift+Enter', async () => {
      const { onJump } = renderBar({ filtersOpen: false, hits: ['a'] });
      await userEvent.fill(page.getByTestId('story-search'), 'login');

      await userEvent.keyboard('{Enter}');
      expect(onJump).toHaveBeenLastCalledWith(1);
      await userEvent.keyboard('{Shift>}{Enter}{/Shift}');
      expect(onJump).toHaveBeenLastCalledWith(-1);
      await userEvent.click(page.getByTestId('search-next'));
      expect(onJump).toHaveBeenLastCalledWith(1);
      await userEvent.click(page.getByTestId('search-previous'));
      expect(onJump).toHaveBeenLastCalledWith(-1);
    });

    it('clears the search with Escape', async () => {
      const { view } = renderBar({ filtersOpen: false });
      await userEvent.fill(page.getByTestId('story-search'), 'login');

      await userEvent.keyboard('{Escape}');

      expect(view.search).toBe('');
    });
  });
});
