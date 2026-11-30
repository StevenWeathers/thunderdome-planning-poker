import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import CreateGameFromItems from './CreateGameFromItems.svelte';
import ImportFromWorkItems from '../poker/ImportFromWorkItems.svelte';
import { gameMaxItems, itemsToEstimate } from './gameItems';
import { user } from '../../stores';
import type { WorkItem } from '../../types/workitem';

const item = (id: string, storyPoints = '') =>
  ({ id, itemKey: id.toUpperCase(), title: `Item ${id}`, storyPoints }) as WorkItem;

const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;

const respond = (data: unknown, meta: unknown = {}) =>
  Promise.resolve({ json: () => Promise.resolve({ data, meta }) } as Response);

beforeEach(() => {
  user.create({ id: 'user-1', name: 'Alex Doe', rank: 'REGISTERED', locale: 'en' } as any);
});

afterEach(() => {
  user.delete();
  vi.clearAllMocks();
});

describe('itemsToEstimate', () => {
  it('chooses those without points, or all when each has some', () => {
    expect(itemsToEstimate([item('a', '3'), item('b'), item('c')])).toEqual(['b', 'c']);
    expect(itemsToEstimate([item('a', '3'), item('b', '5')])).toEqual(['a', 'b']);
    expect(itemsToEstimate(Array.from({ length: gameMaxItems + 5 }, (_, i) => item(`i${i}`)))).toHaveLength(
      gameMaxItems,
    );
  });
});

describe('CreateGameFromItems', () => {
  function setup() {
    const xfetch = vi.fn((url: string, config?: any) => {
      if (url === '/api/estimation-scales/public') {
        return respond([{ id: 'scale-1', name: 'Fibonacci', values: ['1', '2'], defaultScale: true }]);
      }
      if (config?.body) {
        return respond({ id: 'game-1' });
      }

      return respond(url === '/api/projects/p1' ? { teamId: 't1' } : []);
    });
    const router = { route: vi.fn() };
    render(CreateGameFromItems, {
      items: [item('a'), item('b', '2')],
      initial: ['a'],
      gameName: 'Sprint 1',
      projectId: 'p1',
      toggleClose: vi.fn(),
      router,
      xfetch: xfetch as any,
      notifications,
    });

    return { xfetch, router };
  }

  it('makes a game from the chosen work items', async () => {
    const { xfetch, router } = setup();
    const dialog = page.getByRole('dialog');
    await expect.element(dialog.getByRole('textbox', { name: 'Game Name' })).toHaveValue('Sprint 1');
    await expect.element(dialog.getByRole('checkbox', { name: 'A Item a' })).toBeChecked();
    await expect.element(dialog.getByText('1', { exact: true })).toBeVisible();

    await userEvent.click(dialog.getByRole('checkbox', { name: 'B Item b Story points: 2' }));
    await userEvent.click(dialog.getByRole('button', { name: 'Create Game' }));

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/game/game-1'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/poker', {
      body: expect.objectContaining({ name: 'Sprint 1', workItemIds: ['a', 'b'] }),
    });
  });
});

describe('ImportFromWorkItems', () => {
  it('imports the items chosen from a project', async () => {
    const xfetch = vi.fn((url: string) =>
      url.startsWith('/api/users/')
        ? respond([
            { id: 'p1', name: 'Website' },
            { id: 'p2', name: 'Platform' },
          ])
        : respond([item('a'), item('b')], { count: 2 }),
    );
    const handleImport = vi.fn();
    render(ImportFromWorkItems, { handleImport, xfetch: xfetch as any, notifications });

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Project' }), 'Platform');
    await userEvent.click(page.getByRole('checkbox', { name: 'B Item b' }));
    await userEvent.click(page.getByRole('button', { name: 'Import 1 selected' }));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p2/items?search=&limit=100');
    expect(handleImport).toHaveBeenCalledWith(['b']);
  });
});
