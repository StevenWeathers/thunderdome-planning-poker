import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { get } from 'svelte/store';
import Roadmaps from './Roadmaps.svelte';
import { pageActions, setSingleKeys, showShortcutHelp } from '../../components/work/shortcuts';
import { user } from '../../stores';

vi.mock('../../components/project/projectLive', () => ({ watchProject: vi.fn(() => () => {}) }));

const item = (id: string, extra: Record<string, any> = {}) => ({
  id,
  kind: 'item',
  position: 1,
  itemId: `item-${id}`,
  projectId: 'p1',
  projectName: 'App',
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  startDate: '2027-01-01',
  endDate: '2027-02-01',
  statusCategory: 'todo',
  archived: false,
  canEdit: true,
  restricted: false,
  ...extra,
});

const all = [item('1'), item('2'), item('3', { startDate: '', endDate: '' }), item('4', { canEdit: false })];

const ok = (body: any) => Promise.resolve({ json: () => Promise.resolve(body) } as Response);

function setup(teamRole = 'ADMIN', items = all) {
  const xfetch = vi.fn((url: string, config?: any) => {
    const responses: Record<string, any> = {
      '/api/teams/t1': { data: { team: { name: 'Core' }, teamRole } },
      '/api/teams/t1/roadmaps/r1': { data: { id: 'r1', name: 'Plan', description: '', teamId: 't1' } },
      '/api/teams/t1/roadmaps/r1/items': { data: items },
      '/api/teams/t1/roadmaps/r1/updates': { data: [] },
      '/api/teams/t1/roadmaps/r1/views': { data: [] },
    };

    return ok(config?.method ? { data: {} } : (responses[url] ?? { data: [], meta: { count: 0 } }));
  });
  const view = render(Roadmaps, {
    xfetch: xfetch as any,
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    router: { route: vi.fn() },
    teamId: 't1',
    roadmapId: 'r1',
  });

  return { ...view, xfetch };
}

const press = (keys: string) => userEvent.keyboard(keys);
const loaded = () => expect.element(page.getByTestId('roadmap-item').first()).toBeVisible();
const focusedItem = () => (document.activeElement as HTMLElement)?.dataset.itemId;
const focusedRow = () => (document.activeElement as HTMLElement)?.dataset.rowId;
const ids = () => get(pageActions).map(action => action.id);
const dialog = () => document.querySelector('[role="dialog"]:not([data-popover])');

describe('Roadmap shortcuts', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  afterEach(() => {
    setSingleKeys(true);
    window.history.replaceState({}, '', window.location.pathname);
    user.delete();
  });

  it('moves between the items and opens the focused one', async () => {
    setup();
    await loaded();
    const opened = vi.fn((event: Event) => event.preventDefault());

    await press('j');
    expect(focusedItem()).toBe('1');
    await press('{ArrowDown}j');
    expect(focusedItem()).toBe('3');
    await press('k');
    expect(focusedItem()).toBe('2');

    document.activeElement!.querySelector('a')!.addEventListener('click', opened);
    await press('{Enter}');
    expect(opened).toHaveBeenCalled();
  });

  it('switches between the ways of showing it', async () => {
    setup();
    await loaded();

    await press('2');
    await expect.element(page.getByTestId('roadmap-calendar')).toBeVisible();
    await press('3');
    await expect.element(page.getByTestId('roadmap-board')).toBeVisible();
    await press('4');
    await expect.element(page.getByTestId('roadmap-table')).toBeVisible();
    await press('1');
    await expect.element(page.getByTestId('roadmap-timeline')).toBeVisible();
  });

  it('goes to the bar of an item to change its dates, and back', async () => {
    const { xfetch } = setup();
    await loaded();

    await press('3jje');
    await vi.waitFor(() => expect(focusedRow()).toBe('2'));
    await expect.element(page.getByTestId('roadmap-timeline')).toBeVisible();

    await press('{ArrowRight}');
    await vi.waitFor(() =>
      expect(xfetch.mock.calls.some(([, config]) => config?.method === 'PATCH' || config?.method === 'PUT')).toBe(true),
    );
    await press('{Escape}');
    expect(focusedItem()).toBe('2');
  });

  it('goes to the date field of an item without dates', async () => {
    setup();
    await loaded();

    await press('jjje');

    await vi.waitFor(() => expect(focusedRow()).toBe('3'));
    expect(document.activeElement?.getAttribute('type')).toBe('date');
  });

  it('leaves alone the dates of an item the person may not change', async () => {
    setup();
    await loaded();

    await press('jjjje');

    expect(focusedItem()).toBe('4');
  });

  it('adds existing items and creates a work item', async () => {
    setup();
    await loaded();

    await press('n');
    await vi.waitFor(() => expect(dialog()).not.toBeNull());
    await press('{Escape}');
    await vi.waitFor(() => expect(dialog()).toBeNull());

    await press('c');
    await vi.waitFor(() => expect(dialog()).not.toBeNull());
  });

  it('offers a member no adding', async () => {
    setup('MEMBER', [item('1', { canEdit: false })]);
    await loaded();

    expect(ids()).not.toContain('roadmap-add');
    expect(ids()).not.toContain('roadmap-create-work-item');
    expect(ids()).not.toContain('roadmap-dates');
    expect(ids()).toContain('roadmap-next');
    await press('nc');
    expect(dialog()).toBeNull();
  });

  it('lists the shortcuts from the button, and drops them on leaving', async () => {
    const view = setup();
    await loaded();

    await page.getByTestId('roadmap-shortcuts').click();
    expect(get(showShortcutHelp)).toBe(true);
    expect(get(pageActions).map(action => action.label)).toContain('Show as: Board');

    view.unmount();
    expect(get(showShortcutHelp)).toBe(false);
    expect(ids()).toEqual([]);
  });

  it('leaves single keys alone when they are turned off', async () => {
    setSingleKeys(false);
    setup();
    await loaded();

    await press('j2n?');

    expect(focusedItem()).toBeUndefined();
    expect(dialog()).toBeNull();
    expect(get(showShortcutHelp)).toBe(false);
    expect(page.getByTestId('roadmap-calendar').query()).toBeNull();
  });
});
