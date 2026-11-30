import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemHistory from './ItemHistory.svelte';

const respond = (data: unknown, count: number) =>
  Promise.resolve({ json: () => Promise.resolve({ data, meta: { count } }) } as Response);

const user = (id: string, name: string) => ({ id, name, avatar: '', gravatarHash: '', pictureUrl: '' });

const entry = (id: number, field: string, from: any[], to: any[], who: any = user('u1', 'Sam'), time = '10') => ({
  id,
  field,
  from,
  to,
  user: who,
  createdAt: `2026-11-30T${time}:00:00Z`,
});

const status = (key: string) => ({ id: key, name: key, key, isGlobal: true });

describe('ItemHistory', () => {
  const setup = (entries: any[], count = entries.length) => {
    const xfetch = vi.fn((_: string) => respond(entries, count));
    const danger = vi.fn();
    const view = render(ItemHistory, {
      xfetch,
      notifications: { danger } as any,
      projectPrefix: '/api/projects/p1',
      itemId: 'i1',
      version: 'v1',
    });

    return { xfetch, danger, view, toggle: page.getByRole('button', { name: 'History' }) };
  };
  const changes = () => page.getByTestId('history-change');

  it('reads nothing until opened', async () => {
    const { xfetch, toggle } = setup([]);

    await expect.element(toggle).toHaveAttribute('aria-expanded', 'false');
    expect(xfetch).not.toHaveBeenCalled();

    await userEvent.click(toggle);
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/history?limit=50&offset=0');
  });

  it('shows fields saved together as one change', async () => {
    const { toggle } = setup([
      entry(4, 'title', [{ name: 'Old' }], [{ name: 'New' }]),
      entry(3, 'status', [status('to-do')], [status('done')]),
      entry(2, 'description', [], [], null, '09'),
      entry(1, 'created', [], [status('to-do')], user('u2', 'Alex'), '08'),
    ]);
    await userEvent.click(toggle);

    await expect.element(changes().nth(2)).toHaveTextContent('Created the item (To do)');
    expect(changes().elements()).toHaveLength(3);
    await expect.element(changes().nth(0)).toHaveTextContent(/Sam.*Status: To do\s*to\s*Done.*Title: Old\s*to\s*New/s);
    await expect.element(changes().nth(1)).toHaveTextContent(/Deleted user.*Description updated/s);
  });

  it('says what was added to and removed from lists, and None for empty values', async () => {
    const { toggle } = setup([
      entry(3, 'labels', [{ name: 'api' }, { name: 'ui' }], [{ name: 'api' }, { name: 'db' }]),
      entry(2, 'assignees', [], [{ id: 'u3', name: 'Kim' }, { id: 'u4' }]),
      entry(1, 'parent', [{ id: 'i0', name: 'BAS-1' }], []),
    ]);
    await userEvent.click(toggle);

    await expect.element(changes()).toHaveTextContent(/Labels:\s*added db\s*removed ui/);
    await expect.element(changes()).toHaveTextContent('Assignees: added Kim, Deleted user');
    await expect.element(changes()).toHaveTextContent(/Parent: BAS-1\s*to\s*None/);
  });

  it('tells of archiving and restoring, naming what took the item along', async () => {
    const { toggle } = setup([
      entry(2, 'restored', [], [], user('u1', 'Sam'), '11'),
      entry(1, 'archived', [], [{ id: 'e1', name: 'BAS-1' }]),
    ]);
    await userEvent.click(toggle);

    await expect.element(changes().nth(0)).toHaveTextContent('Restored the item');
    await expect.element(changes().nth(1)).toHaveTextContent('Archived the item (with BAS-1)');
  });

  it('shows earlier changes on request', async () => {
    const { xfetch, toggle } = setup([entry(2, 'description', [], [])], 2);
    await userEvent.click(toggle);
    await expect.element(changes()).toBeVisible();
    xfetch.mockImplementation(() => respond([entry(1, 'created', [], [], user('u1', 'Sam'), '08')], 2));

    await userEvent.click(page.getByRole('button', { name: 'Show earlier changes' }));

    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items/i1/history?limit=50&offset=1');
    await expect.element(changes().nth(1)).toHaveTextContent('Created the item');
    expect(page.getByRole('button', { name: 'Show earlier changes' }).query()).toBeNull();
  });

  it('reads again when the item changes', async () => {
    const { xfetch, view, toggle } = setup([entry(1, 'description', [], [])]);
    await userEvent.click(toggle);
    await expect.element(changes()).toBeVisible();

    await view.rerender({ version: 'v2' });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(2));
  });

  it('reports a failure', async () => {
    const { xfetch, danger, toggle } = setup([]);
    xfetch.mockImplementation(() => Promise.reject([new Error('no'), {}]));

    await userEvent.click(toggle);

    await vi.waitFor(() => expect(danger).toHaveBeenCalledWith("Couldn't load the history."));
  });

  it('shows links added and removed', async () => {
    const { toggle } = setup([
      entry(2, 'links', [{ id: 'i2', name: 'CORE-7', key: 'blockedBy' }], []),
      entry(1, 'links', [], [{ id: 'i3', name: 'APP-3', key: 'blocks' }], user('u1', 'Sam'), '09'),
    ]);
    await userEvent.click(toggle);

    await expect.element(changes().nth(0)).toHaveTextContent(/Removed link:\s*Blocked by\s*CORE-7/);
    await expect.element(changes().nth(1)).toHaveTextContent(/Linked:\s*Blocks\s*APP-3/);
  });
});
