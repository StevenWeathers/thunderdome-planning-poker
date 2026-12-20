import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import Checkin from './Checkin.svelte';
import CheckinWorkItemList from './CheckinWorkItemList.svelte';
import CheckinWorkItemPicker from './CheckinWorkItemPicker.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const status = { name: 'in_progress', key: 'in-progress', isGlobal: true, color: 'blue', category: 'in_progress' };

const found = (id: string, itemKey: string, title: string) => ({
  id,
  projectId: 'p1',
  projectName: 'App',
  itemKey,
  title,
  status,
  type: { name: 'task', key: 'task', isGlobal: true, color: 'gray' },
  archived: false,
});

const linked = (field: string, id: string, itemKey: string, title: string, restricted = false) => ({
  field,
  item: restricted
    ? { id: '', projectId: '', projectName: '', itemKey, title: '', status: {}, archived: false, restricted: true }
    : { ...found(id, itemKey, title), projectName: 'App' },
});

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);

beforeEach(() => {
  (AppConfig as any).FeatureProject = true;
  (AppConfig as any).SubscriptionsEnabled = false;
  user.create({ id: 'user-1', name: 'Sam', rank: 'REGISTERED' } as SessionUser);
});

describe('CheckinWorkItemList', () => {
  it('shows the work items named under a field, as links that open in a new tab', async () => {
    render(CheckinWorkItemList, {
      field: 'today',
      workItems: [
        linked('today', 'i1', 'APP-1', 'Fix login') as any,
        linked('blockers', 'i2', 'APP-2', 'Other') as any,
      ],
    });

    const items = page.getByTestId('checkin-work-item');
    await expect.element(items).toHaveLength(1);
    const link = page.getByTestId('checkin-work-item-link');
    await expect.element(link).toHaveAttribute('href', '/projects/p1/items/i1');
    await expect.element(link).toHaveAttribute('target', '_blank');
    await expect.element(items).toHaveTextContent('Fix login');
    await expect.element(items).toHaveTextContent('In progress');
  });

  it('shows only the key of one the person cannot open', async () => {
    render(CheckinWorkItemList, {
      field: 'blockers',
      workItems: [linked('blockers', '', 'SEC-9', '', true) as any],
    });

    await expect.element(page.getByTestId('checkin-work-item')).toHaveTextContent('SEC-9');
    expect(page.getByTestId('checkin-work-item-link').query()).toBeNull();
    await expect.element(page.getByText("You can't open this work item.")).toBeInTheDocument();
  });

  it('is left out without any', async () => {
    render(CheckinWorkItemList, { field: 'today', workItems: undefined });

    expect(page.getByTestId('checkin-work-items-today').query()).toBeNull();
  });
});

describe('CheckinWorkItemPicker', () => {
  function setup(selected: object[] = [], keptKeys: string[] = [], results = [found('i1', 'APP-1', 'Fix login')]) {
    const xfetch = vi.fn(() => json(results));
    const view = render(CheckinWorkItemPicker, {
      field: 'today',
      userId: 'user-1',
      xfetch: xfetch as any,
      selected,
      keptKeys,
    });

    return { xfetch, ...view };
  }

  it('searches by what is typed, once there is enough of it, and offers what it finds', async () => {
    const { xfetch } = setup();
    const box = page.getByLabelText('Work items');

    await userEvent.fill(box, 'a');
    await new Promise(resolve => setTimeout(resolve, 400));
    expect(xfetch).not.toHaveBeenCalled();

    await userEvent.fill(box, 'login');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/item-search?q=login&limit=8'));
    const result = page.getByTestId('checkin-work-item-result');
    await expect.element(result).toHaveTextContent('APP-1');
    await expect.element(result).toHaveTextContent('Fix login');
    await expect.element(result).toHaveTextContent('App');
  });

  it('adds the one clicked, which can be taken off again', async () => {
    setup();

    await userEvent.fill(page.getByLabelText('Work items'), 'login');
    await userEvent.click(page.getByTestId('checkin-work-item-result'));

    await expect.element(page.getByTestId('checkin-work-item-chosen')).toHaveTextContent('APP-1');
    expect(page.getByTestId('checkin-work-item-results').query()).toBeNull();

    await userEvent.click(page.getByRole('button', { name: 'Remove APP-1' }));
    expect(page.getByTestId('checkin-work-item-chosen').query()).toBeNull();
  });

  it('takes the first match with the Enter key, without sending the check-in', async () => {
    const { xfetch } = setup();
    const submitted = vi.fn();
    document.addEventListener('submit', submitted);

    await userEvent.fill(page.getByLabelText('Work items'), 'login');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await expect.element(page.getByTestId('checkin-work-item-result')).toBeVisible();
    await userEvent.keyboard('{Enter}');

    await expect.element(page.getByTestId('checkin-work-item-chosen')).toHaveTextContent('APP-1');
    expect(submitted).not.toHaveBeenCalled();
    document.removeEventListener('submit', submitted);
  });

  it('searches at once when Enter is pressed before the results have come, and takes the first', async () => {
    const { xfetch } = setup();

    await userEvent.fill(page.getByLabelText('Work items'), 'login');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(1));
    await expect.element(page.getByTestId('checkin-work-item-chosen')).toHaveTextContent('APP-1');
  });

  it('does not offer what is chosen already', async () => {
    setup([{ id: 'i1', itemKey: 'APP-1', title: 'Fix login' }]);

    await userEvent.fill(page.getByLabelText('Work items'), 'login');

    await expect.element(page.getByText('No work items found.')).toBeVisible();
  });

  it('says when nothing was found', async () => {
    setup([], [], []);

    await userEvent.fill(page.getByLabelText('Work items'), 'nothing');

    await expect.element(page.getByText('No work items found.')).toBeVisible();
  });

  it('stops at the limit, counting those the person cannot open', async () => {
    const chosen = Array.from({ length: 9 }, (_, i) => ({ id: `i${i}`, itemKey: `APP-${i}`, title: `t${i}` }));
    setup(chosen, ['SEC-1']);

    await expect.element(page.getByText('Up to 10 work items.')).toBeVisible();
    expect(page.getByLabelText('Work items').query()).toBeNull();
  });

  it('shows the ones the person cannot open as they are, without a way to remove them', async () => {
    setup([], ['SEC-9']);

    await expect.element(page.getByText('SEC-9')).toBeVisible();
    expect(page.getByRole('button', { name: 'Remove SEC-9' }).query()).toBeNull();
  });
});

describe('the check-in form', () => {
  function setup(workItems: object[] = [], projects = true) {
    (AppConfig as any).FeatureProject = projects;
    const xfetch = vi.fn((url: string) => {
      if (url.includes('/item-search')) return json([found('i3', 'APP-3', 'Write docs')]);
      if (url.includes('/last')) return Promise.resolve({ status: 204, json: () => Promise.resolve({}) } as Response);
      return json({});
    });
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    render(Checkin, {
      userId: 'user-1',
      checkinId: workItems.length ? 'c1' : undefined,
      teamPrefix: '/api/teams/t1',
      xfetch: xfetch as any,
      notifications,
      workItems: workItems as any,
    });

    return { xfetch };
  }

  const saved = (xfetch: ReturnType<typeof vi.fn>) => (xfetch.mock.calls as any[]).find(call => call[1]?.body)?.[1];

  it('sends the work items chosen under each field', async () => {
    const { xfetch } = setup([
      linked('yesterday', 'i1', 'APP-1', 'Fix login'),
      linked('blockers', 'i2', 'APP-2', 'Other'),
      linked('blockers', '', 'SEC-9', '', true),
    ]);

    await userEvent.fill(page.getByLabelText('Work items').nth(1), 'docs');
    await userEvent.click(page.getByTestId('checkin-work-item-result'));
    await userEvent.click(page.getByTestId('save'));

    await vi.waitFor(() => expect(saved(xfetch)).toBeDefined());
    expect(saved(xfetch).method).toBe('PUT');
    // what the person can't open is not theirs to send, the server keeps it
    expect(saved(xfetch).body.workItems).toEqual({ yesterday: ['i1'], today: ['i3'], blockers: ['i2'] });
  });

  it('starts a new check-in with none, and sends none named', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('save'));

    await vi.waitFor(() => expect(saved(xfetch)).toBeDefined());
    expect(saved(xfetch).method).toBe('POST');
    expect(saved(xfetch).body.workItems).toEqual({ yesterday: [], today: [], blockers: [] });
  });

  it('offers and sends nothing where Projects are off', async () => {
    const { xfetch } = setup([], false);

    expect(page.getByTestId('checkin-work-item-picker-today').query()).toBeNull();
    await userEvent.click(page.getByTestId('save'));

    await vi.waitFor(() => expect(saved(xfetch)).toBeDefined());
    expect(saved(xfetch).body).not.toHaveProperty('workItems');
  });
});

describe('Checkin flagging blocker work items', () => {
  const blockers = '<p>Waiting on the <strong>vendor</strong></p>';

  function renderForm(options: { role?: string; flags?: Record<string, object>; refuse?: boolean } = {}) {
    const flags = { ...options.flags };
    let reads = 0;
    const xfetch = vi.fn().mockImplementation((url: string, request?: any) => {
      if (url === '/api/projects/p1') {
        return json({ meta: { role: options.role ?? 'MEMBER' } });
      }
      const item = url.match(/\/items\/(i\d)$/)?.[1];
      if (item) {
        reads++;
        return json({ flag: flags[item] ?? null });
      }
      if (url.endsWith('/flag') && options.refuse) {
        return Promise.reject(['', new Response('{}', { status: 409 })]);
      }

      return url.includes('/last') ? Promise.resolve({ status: 204 } as Response) : json({});
    });
    const notifications = { danger: vi.fn(), success: vi.fn(), warning: vi.fn() };
    const toggleCheckin = vi.fn();
    render(Checkin, {
      userId: 'user-1',
      checkinId: 'c1',
      blockers,
      xfetch,
      toggleCheckin,
      notifications: notifications as any,
      teamPrefix: '/api/teams/t1',
      workItems: [linked('blockers', 'i1', 'APP-1', 'Vendor') as any],
    });
    const flagged = () => xfetch.mock.calls.filter(([url]) => (url as string).endsWith('/flag'));

    return { flags, flagged, notifications, toggleCheckin, reads: () => reads };
  }

  const tick = () => page.getByRole('checkbox', { name: 'Flag APP-1 as blocked' });
  const save = () => page.getByTestId('save').click();

  it('is off until ticked, and says who can read the reason', async () => {
    const { flagged, toggleCheckin } = renderForm();

    await expect.element(tick()).not.toBeChecked();
    await expect.element(page.getByTestId('checkin-flag-note')).toHaveTextContent("can't see this team's check-ins");
    await save();

    await vi.waitFor(() => expect(toggleCheckin).toHaveBeenCalled());
    expect(flagged()).toEqual([]);
  });

  it('flags a ticked item with the blockers as plain text', async () => {
    const { flagged } = renderForm();

    await tick().click();
    await save();

    await vi.waitFor(() =>
      expect(flagged()).toEqual([
        ['/api/projects/p1/items/i1/flag', { method: 'PUT', body: { reason: 'Waiting on the vendor' } }],
      ]),
    );
  });

  it('says one is already flagged, and offers nothing', async () => {
    renderForm({ flags: { i1: { reason: 'Theirs' } } });

    await expect.element(page.getByTestId('checkin-blocker-flagged')).toHaveTextContent('APP-1 is already flagged.');
    expect(page.getByTestId('checkin-flag-note').query()).toBeNull();
  });

  it('leaves alone one flagged after it was ticked', async () => {
    const { flags, flagged, toggleCheckin } = renderForm();

    await tick().click();
    flags.i1 = { reason: 'Theirs' };
    await save();

    await vi.waitFor(() => expect(toggleCheckin).toHaveBeenCalled());
    expect(flagged()).toEqual([]);
  });

  it('is not offered to a project viewer', async () => {
    const { reads } = renderForm({ role: 'VIEWER' });

    await vi.waitFor(() => expect(reads()).toBeGreaterThan(0));
    expect(page.getByTestId('checkin-blocker-flags').query()).toBeNull();
  });

  it('says when flagging fails, with the check-in saved', async () => {
    const { notifications, toggleCheckin } = renderForm({ refuse: true });

    await tick().click();
    await save();

    await vi.waitFor(() => expect(toggleCheckin).toHaveBeenCalled());
    expect(notifications.warning).toHaveBeenCalledWith("Saved the check-in, but couldn't flag APP-1.");
  });
});

describe('Checkin moving work items', () => {
  const lookup = (id: string, key: string, category: string, sortOrder: number) => ({
    id,
    key,
    name: key,
    category,
    sortOrder,
    isGlobal: true,
    hidden: false,
    notDelivered: false,
  });
  const statuses = [
    lookup('todo', 'not-started', 'todo', 0),
    lookup('blocked', 'blocked', 'in_progress', 1),
    lookup('doing', 'in-progress', 'in_progress', 2),
    lookup('done', 'done', 'done', 3),
  ];

  function renderForm(options: { role?: string; status?: Record<string, string>; refuse?: string } = {}) {
    const at: Record<string, string> = { i1: 'doing', i2: 'todo', ...options.status };
    const xfetch = vi.fn().mockImplementation((url: string, request?: any) => {
      if (url === '/api/projects/p1') {
        return json({ meta: { role: options.role ?? 'MEMBER' } });
      }
      if (url.endsWith('/item-options')) {
        return json({ statuses });
      }
      if (url.endsWith('/item-workflow')) {
        return json([]);
      }
      if (request?.method === 'PATCH' && options.refuse) {
        return Promise.reject(['', new Response(JSON.stringify({ error: options.refuse }), { status: 400 })]);
      }
      const item = url.match(/\/items\/(i\d)$/)?.[1];
      if (item) {
        return json({ statusId: at[item], typeId: 'task' });
      }

      return url.includes('/last') ? Promise.resolve({ status: 204 } as Response) : json({});
    });
    const notifications = { danger: vi.fn(), success: vi.fn(), warning: vi.fn() };
    const toggleCheckin = vi.fn();
    render(Checkin, {
      userId: 'user-1',
      checkinId: 'c1',
      xfetch,
      toggleCheckin,
      notifications: notifications as any,
      teamPrefix: '/api/teams/t1',
      workItems: [linked('yesterday', 'i1', 'APP-1', 'Old') as any, linked('today', 'i2', 'APP-2', 'New') as any],
    });
    const moved = () =>
      xfetch.mock.calls
        .filter(([, request]) => request?.method === 'PATCH')
        .map(([url, request]) => [url, request.body]);

    return { xfetch, moved, notifications, toggleCheckin };
  }

  const finish = () => page.getByRole('checkbox', { name: 'Move APP-1 to Done' });
  const start = () => page.getByRole('checkbox', { name: 'Move APP-2 to In progress' });
  const save = () => page.getByTestId('save').click();

  it('is off until ticked', async () => {
    const { moved, toggleCheckin } = renderForm();

    await expect.element(finish()).not.toBeChecked();
    await expect.element(start()).not.toBeChecked();
    await save();

    await vi.waitFor(() => expect(toggleCheckin).toHaveBeenCalled());
    expect(moved()).toEqual([]);
  });

  it('starts today work and finishes yesterday work when ticked', async () => {
    const { moved } = renderForm();

    await finish().click();
    await start().click();
    await save();

    await vi.waitFor(() =>
      expect(moved()).toEqual([
        ['/api/projects/p1/items/i2', { statusId: 'doing' }],
        ['/api/projects/p1/items/i1', { statusId: 'done' }],
      ]),
    );
  });

  it('never offers to move finished work back', async () => {
    renderForm({ status: { i1: 'done', i2: 'todo' } });

    await expect.element(start()).toBeVisible();
    expect(finish().query()).toBeNull();
  });

  it('is not offered to a project viewer', async () => {
    const { xfetch } = renderForm({ role: 'VIEWER' });

    await vi.waitFor(() => expect(xfetch.mock.calls.some(([url]) => url.endsWith('/item-workflow'))).toBe(true));
    expect(page.getByRole('checkbox', { name: /Move APP/ }).query()).toBeNull();
  });

  it('says why an item could not be moved, with the check-in saved', async () => {
    const { notifications, toggleCheckin } = renderForm({ refuse: 'ITEM_TRANSITION_NOT_ALLOWED' });

    await finish().click();
    await save();

    await vi.waitFor(() => expect(toggleCheckin).toHaveBeenCalled());
    expect(notifications.warning).toHaveBeenCalledWith(
      expect.stringContaining("Saved the check-in, but couldn't move APP-1: "),
    );
  });
});

describe('Checkin carrying work items over', () => {
  const planned = (id: string, key: string, category = 'in_progress', extra: object = {}) => {
    const entry = linked('today', id, key, key + ' title') as any;
    return { ...entry, item: { ...entry.item, status: { ...entry.item.status, category }, ...extra } };
  };

  function renderForm(workItems: object[], checkinId = '') {
    const xfetch = vi
      .fn()
      .mockImplementation((url: string) =>
        url.includes('/last') ? json({ id: 'last', today: '<p>x</p>', workItems }) : json({}),
      );
    render(Checkin, {
      userId: 'user-1',
      checkinId,
      xfetch,
      toggleCheckin: vi.fn(),
      notifications: { danger: vi.fn(), success: vi.fn(), warning: vi.fn() } as any,
      teamPrefix: '/api/teams/t1',
    });

    return { xfetch };
  }

  const offered = (field: string) => page.getByTestId('checkin-work-item-suggested-' + field);
  const chosen = (field: string) => page.getByTestId('checkin-work-item-chosen-' + field);

  it('offers what was planned for yesterday, and the unfinished of it again for today', async () => {
    renderForm([planned('i1', 'APP-1', 'done'), planned('i2', 'APP-2')]);

    await expect.element(offered('yesterday')).toHaveTextContent('APP-1 title');
    await expect.element(offered('yesterday')).toHaveTextContent('APP-2 title');
    await expect.element(offered('today')).toHaveTextContent('APP-2 title');
    await expect.element(offered('today')).not.toHaveTextContent('APP-1');
    expect(chosen('yesterday').query()).toBeNull();
  });

  it('adds one, or all of them', async () => {
    renderForm([planned('i1', 'APP-1'), planned('i2', 'APP-2')]);

    await offered('today').getByRole('button', { name: 'Add APP-1' }).click();
    await expect.element(chosen('today')).toHaveTextContent('APP-1');
    await expect.element(chosen('today')).not.toHaveTextContent('APP-2');

    await offered('yesterday').getByRole('button', { name: 'Add all' }).click();
    await expect.element(chosen('yesterday')).toHaveTextContent('APP-2');
    expect(offered('yesterday').query()).toBeNull();
  });

  it('offers none that are archived or cannot be opened', async () => {
    renderForm([
      planned('i1', 'APP-1', 'todo', { archived: true }),
      planned('i2', 'APP-2', 'todo', { restricted: true }),
      planned('i3', 'APP-3'),
    ]);

    await expect.element(offered('today')).toHaveTextContent('APP-3');
    await expect.element(offered('today')).not.toHaveTextContent('APP-1');
    await expect.element(offered('today')).not.toHaveTextContent('APP-2');
  });

  it('offers nothing when editing', async () => {
    const { xfetch } = renderForm([planned('i1', 'APP-1')], 'c1');

    await expect.element(page.getByText('Previous Check-in')).toBeVisible();
    expect(xfetch).toHaveBeenCalled();
    expect(offered('today').query()).toBeNull();
  });
});
