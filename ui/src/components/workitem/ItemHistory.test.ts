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

    return { xfetch, danger, view };
  };
  const changes = () => page.getByTestId('history-change');

  it('reads as soon as it is shown', async () => {
    const { xfetch } = setup([]);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/history?limit=50&offset=0'));
  });

  it('shows fields saved together as one change', async () => {
    setup([
      entry(4, 'title', [{ name: 'Old' }], [{ name: 'New' }]),
      entry(3, 'status', [status('to-do')], [status('done')]),
      entry(2, 'description', [], [], null, '09'),
      entry(1, 'created', [], [status('to-do')], user('u2', 'Alex'), '08'),
    ]);

    await expect.element(changes().nth(2)).toHaveTextContent('Created the item (To do)');
    expect(changes().elements()).toHaveLength(3);
    await expect.element(changes().nth(0)).toHaveTextContent(/Sam.*Status: To do\s*to\s*Done.*Title: Old\s*to\s*New/s);
    await expect.element(changes().nth(1)).toHaveTextContent(/Deleted user.*Description updated/s);
  });

  it('says what was added to and removed from lists, and None for empty values', async () => {
    setup([
      entry(3, 'labels', [{ name: 'api' }, { name: 'ui' }], [{ name: 'api' }, { name: 'db' }]),
      entry(2, 'assignees', [], [{ id: 'u3', name: 'Kim' }, { id: 'u4' }]),
      entry(1, 'parent', [{ id: 'i0', name: 'BAS-1' }], []),
    ]);

    await expect.element(changes()).toHaveTextContent(/Labels:\s*added db\s*removed ui/);
    await expect.element(changes()).toHaveTextContent('Assignees: added Kim, Deleted user');
    await expect.element(changes()).toHaveTextContent(/Parent: BAS-1\s*to\s*None/);
  });

  it('says where an imported item came from', async () => {
    setup([entry(1, 'imported', [], [{ name: 'ABC-12' }])]);

    await expect.element(changes()).toHaveTextContent('Imported from ABC-12');
  });

  it('tells of archiving and restoring, naming what took the item along', async () => {
    setup([
      entry(2, 'restored', [], [], user('u1', 'Sam'), '11'),
      entry(1, 'archived', [], [{ id: 'e1', name: 'BAS-1' }]),
    ]);

    await expect.element(changes().nth(0)).toHaveTextContent('Restored the item');
    await expect.element(changes().nth(1)).toHaveTextContent('Archived the item (with BAS-1)');
  });

  it('shows earlier changes on request', async () => {
    const { xfetch } = setup([entry(2, 'description', [], [])], 2);
    await expect.element(changes()).toBeVisible();
    xfetch.mockImplementation(() => respond([entry(1, 'created', [], [], user('u1', 'Sam'), '08')], 2));

    await userEvent.click(page.getByRole('button', { name: 'Show earlier changes' }));

    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p1/items/i1/history?limit=50&offset=1');
    await expect.element(changes().nth(1)).toHaveTextContent('Created the item');
    expect(page.getByRole('button', { name: 'Show earlier changes' }).query()).toBeNull();
  });

  it('reads again when the item changes', async () => {
    const { xfetch, view } = setup([entry(1, 'description', [], [])]);
    await expect.element(changes()).toBeVisible();

    await view.rerender({ version: 'v2' });

    // the custom fields, which name what changed, are read once
    await vi.waitFor(() =>
      expect(xfetch.mock.calls.filter(([url]) => String(url).includes('/history'))).toHaveLength(2),
    );
  });

  it('reports a failure', async () => {
    const { xfetch, danger, view } = setup([]);
    xfetch.mockImplementation(() => Promise.reject([new Error('no'), {}]));
    await view.rerender({ version: 'v2' });

    await vi.waitFor(() => expect(danger).toHaveBeenCalledWith("Couldn't load the history."));
  });

  it('shows links added and removed', async () => {
    setup([
      entry(2, 'links', [{ id: 'i2', name: 'CORE-7', key: 'blockedBy' }], []),
      entry(1, 'links', [], [{ id: 'i3', name: 'APP-3', key: 'blocks' }], user('u1', 'Sam'), '09'),
    ]);

    await expect.element(changes().nth(0)).toHaveTextContent(/Removed link:\s*Blocked by\s*CORE-7/);
    await expect.element(changes().nth(1)).toHaveTextContent(/Linked:\s*Blocks\s*APP-3/);
  });

  it('shows a commit or pull request linked by a code host as the code host, not a deleted user', async () => {
    setup([entry(1, 'codeLinks', [], [{ name: 'TD-1 fix the vote' }], null)]);

    await expect.element(changes()).toHaveTextContent('Code host');
    await expect.element(changes()).toHaveTextContent('Linked commit or pull request: TD-1 fix the vote');
    await expect.element(changes()).not.toHaveTextContent('Deleted user');
  });

  it('names what moved an item when it was not a person', async () => {
    setup([
      { ...entry(2, 'status', [status('to-do')], [status('done')], null, '11'), source: 'codeHost' },
      { ...entry(1, 'status', [status('done')], [status('to-do')], null, '09'), source: 'automation' },
    ]);

    await expect.element(changes().nth(0)).toHaveTextContent('Code host');
    await expect.element(changes().nth(1)).toHaveTextContent('Automation');
    await expect.element(page.getByTestId('item-history')).not.toHaveTextContent('Deleted user');
  });

  it('says when a pull request could not move an item, with the status it wanted and the pull request', async () => {
    setup([
      {
        ...entry(1, 'statusSkipped', [{ name: 'Add votes (TD-1)' }], [status('done')], null),
        source: 'codeHost',
      },
    ]);

    await expect.element(changes()).toHaveTextContent(/could not move the item to .* because of its workflow/);
    await expect.element(changes()).toHaveTextContent('(Add votes (TD-1))');
    await expect.element(changes()).toHaveTextContent('Code host');
  });

  it('says when automation could not close a parent, with the item that was done', async () => {
    setup([
      {
        ...entry(1, 'statusSkipped', [{ name: 'TD-2' }], [status('done')], null),
        source: 'automation',
      },
    ]);

    await expect
      .element(changes())
      .toHaveTextContent(/Automation could not move the item to .* because of its workflow/);
    await expect.element(changes()).toHaveTextContent('(TD-2)');
    expect(changes().element().textContent).not.toContain('pull request');
  });

  it('shows a flag with its reason, and one without a reason without a dangling colon', async () => {
    setup([
      entry(3, 'flag', [{ name: 'Waiting' }], [], user('u1', 'Sam'), '11'),
      entry(2, 'flag', [], [{ name: '' }], user('u1', 'Sam'), '10'),
      entry(1, 'flag', [], [{ name: 'Waiting' }], user('u1', 'Sam'), '09'),
    ]);

    await expect.element(changes().nth(0)).toHaveTextContent(/Cleared flag:\s*Waiting/);
    await expect.element(changes().nth(2)).toHaveTextContent(/Flagged:\s*Waiting/);
    const bare = changes().nth(1).element().textContent ?? '';
    expect(bare).toContain('Flagged');
    expect(bare).not.toContain('Flagged:');
  });

  it('says why a flag was cleared, when it was said, and not when it was not', async () => {
    setup([
      entry(4, 'flagCleared', [{ name: 'Waiting' }], [], user('u1', 'Sam'), '12'),
      entry(3, 'flagCleared', [{ name: 'Waiting' }], [{ name: 'Legal agreed' }], user('u1', 'Sam'), '11'),
      entry(2, 'flag', [{ name: 'Waiting' }], [], user('u1', 'Sam'), '10'),
      entry(1, 'flag', [], [{ name: 'Waiting' }], user('u1', 'Sam'), '09'),
    ]);

    await expect.element(changes().nth(1)).toHaveTextContent(/Cleared flag:\s*Legal agreed/);
    const bare = changes().nth(0).element().textContent ?? '';
    expect(bare).toContain('Cleared flag');
    expect(bare).not.toContain('Cleared flag:');
    // flags cleared before reasons were asked for keep reading as they did
    await expect.element(changes().nth(2)).toHaveTextContent(/Cleared flag:\s*Waiting/);
  });
});

describe('ItemHistory custom fields', () => {
  const fields = [
    { id: 'abc', name: 'Severity', type: 'select', options: ['Low', 'High'], sortOrder: 0, createdAt: '' },
    { id: 'dne', name: 'Urgent', type: 'checkbox', options: [], sortOrder: 1, createdAt: '' },
  ];

  const setup = (entries: any[]) => {
    const xfetch = vi.fn((url: string) =>
      url.endsWith('/custom-fields')
        ? Promise.resolve({ json: () => Promise.resolve({ data: fields }) } as Response)
        : respond(entries, entries.length),
    );
    render(ItemHistory, {
      xfetch,
      notifications: { danger: vi.fn() } as any,
      projectPrefix: '/api/projects/p1',
      itemId: 'i1',
      version: 'v1',
    });
  };

  it('names the field, shows checkboxes as yes and no, and a field since deleted as such', async () => {
    setup([
      entry(3, 'cf.gone', [{ name: 'a' }], [{ name: 'b' }]),
      entry(2, 'cf.dne', [], [{ name: 'true' }]),
      entry(1, 'cf.abc', [{ name: 'Low' }], [{ name: 'High' }]),
    ]);

    const changes = page.getByTestId('history-change');
    await expect.element(changes.nth(0)).toHaveTextContent(/Deleted custom field: a\s*to\s*b/);
    await expect.element(changes.nth(0)).toHaveTextContent(/Urgent: None\s*to\s*Yes/);
    await expect.element(changes.nth(0)).toHaveTextContent(/Severity: Low\s*to\s*High/);
  });
});
