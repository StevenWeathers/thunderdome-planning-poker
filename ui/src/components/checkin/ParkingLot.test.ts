import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ParkingLot from './ParkingLot.svelte';

const person = (id: string, name: string) => ({
  id,
  name,
  email: '',
  role: 'MEMBER',
  avatar: 'identicon',
  gravatarHash: id,
});

const members = [person('u1', 'Sam'), person('u2', 'Robin')];

const item = (id: string, title: string, extra: Record<string, unknown> = {}) => ({
  id,
  teamId: 't1',
  title,
  description: '',
  reporter: members[0],
  owner: null,
  severity: 'medium',
  status: 'open',
  resolution: '',
  resolvedBy: null,
  resolvedDate: null,
  checkinId: null,
  checkinDate: null,
  workItem: null,
  daysParked: 0,
  createdDate: '2027-02-08T10:00:00Z',
  updatedDate: '2027-02-08T10:00:00Z',
  ...extra,
});

type Stub = { open: any[]; history: any[]; historyTotal?: number };

function setup(stub: Stub, props: Record<string, unknown> = {}) {
  const calls: Array<{ url: string; options?: any }> = [];
  const xfetch = vi.fn((url: string, options?: any) => {
    calls.push({ url, options });
    const history = url.includes('status=history');
    const more = url.includes('offset=1');
    const data = options?.method
      ? item('new', 'saved')
      : more
        ? [item('h9', 'Later', { status: 'resolved' })]
        : history
          ? stub.history
          : stub.open;
    const meta = { count: history ? (stub.historyTotal ?? stub.history.length) : stub.open.length };

    return Promise.resolve({ json: () => Promise.resolve({ data, meta }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const onOpenCheckin = vi.fn();
  render(ParkingLot, {
    xfetch,
    notifications: notifications as any,
    teamPrefix: '/api/teams/t1',
    members: members as any,
    currentUserId: 'u1',
    isAdmin: false,
    onOpenCheckin,
    ...props,
  });

  return { calls, xfetch, notifications, onOpenCheckin };
}

describe('ParkingLot', () => {
  it('shows the open items with their severity and how long they have been parked', async () => {
    setup({
      open: [
        item('a', 'Flaky deploys', { severity: 'critical', daysParked: 3 }),
        item('b', 'Naming', { daysParked: 1 }),
      ],
      history: [],
    });

    await expect.element(page.getByText('Flaky deploys')).toBeVisible();
    await expect.element(page.getByText('3 days parked')).toBeVisible();
    await expect.element(page.getByText('1 day parked')).toBeVisible();
    await expect.element(page.getByTestId('parking-lot-count')).toHaveTextContent('2 open');
    await expect.element(page.getByTestId('parking-lot-severity-badge').first()).toHaveTextContent('Critical');
  });

  it('says when nothing is parked', async () => {
    setup({ open: [], history: [] });

    await expect.element(page.getByTestId('parking-lot-empty')).toBeVisible();
  });

  it('parks a topic with its severity and owner', async () => {
    const { calls } = setup({ open: [], history: [] });

    await page.getByTestId('parking-lot-new-title').fill('Retro format');
    await page.getByLabelText('Severity').selectOptions('high');
    await page.getByLabelText('Owner').selectOptions('u2');
    await page.getByTestId('parking-lot-add').click();

    await vi.waitFor(() => {
      const post = calls.find(call => call.options?.method === 'POST');
      expect(post?.url).toBe('/api/teams/t1/parking-lot');
      expect(post?.options.body).toEqual({ title: 'Retro format', severity: 'high', ownerId: 'u2' });
    });
  });

  it('keeps what is typed for the next topic while one is still being sent', async () => {
    let finish: () => void = () => {};
    const xfetch = vi.fn((_url: string, options?: any) =>
      options?.method === 'POST'
        ? new Promise<Response>(resolve => {
            finish = () => resolve({ json: () => Promise.resolve({ data: {}, meta: {} }) } as Response);
          })
        : Promise.resolve({ json: () => Promise.resolve({ data: [], meta: { count: 0 } }) } as Response),
    );
    render(ParkingLot, {
      xfetch: xfetch as any,
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
      teamPrefix: '/api/teams/t1',
      members: members as any,
      currentUserId: 'u1',
      isAdmin: false,
    });

    await page.getByTestId('parking-lot-new-title').fill('First');
    await page.getByTestId('parking-lot-add').click();
    await page.getByTestId('parking-lot-new-title').fill('Second');
    finish();

    await expect.element(page.getByTestId('parking-lot-new-title')).toHaveValue('Second');
  });

  it('puts a topic back in the form when it could not be parked', async () => {
    const notifications = { success: vi.fn(), danger: vi.fn() };
    const xfetch = vi.fn((_url: string, options?: any) =>
      options?.method === 'POST'
        ? Promise.reject([new Error('x'), { status: 500 }])
        : Promise.resolve({ json: () => Promise.resolve({ data: [], meta: { count: 0 } }) } as Response),
    );
    render(ParkingLot, {
      xfetch: xfetch as any,
      notifications: notifications as any,
      teamPrefix: '/api/teams/t1',
      members: members as any,
      currentUserId: 'u1',
      isAdmin: false,
    });

    await page.getByTestId('parking-lot-new-title').fill('Lost topic');
    await page.getByTestId('parking-lot-add').click();

    await expect.element(page.getByTestId('parking-lot-new-title')).toHaveValue('Lost topic');
    expect(notifications.danger).toHaveBeenCalledWith("Couldn't save the parking lot topic.");
  });

  it('does not park a topic without a title', async () => {
    setup({ open: [], history: [] });

    await expect.element(page.getByTestId('parking-lot-add')).toBeDisabled();
  });

  it('resolves an item with a note', async () => {
    const { calls } = setup({ open: [item('a', 'Flaky deploys')], history: [] });

    await page.getByTestId('parking-lot-resolve').click();
    await page.getByTestId('parking-lot-resolution').fill('Pinned the runner');
    await page.getByTestId('parking-lot-close-confirm').click();

    await vi.waitFor(() => {
      const put = calls.find(call => call.options?.method === 'PUT');
      expect(put?.url).toBe('/api/teams/t1/parking-lot/a/status');
      expect(put?.options.body).toEqual({ status: 'resolved', resolution: 'Pinned the runner' });
    });
  });

  it('drops an item', async () => {
    const { calls } = setup({ open: [item('a', 'Flaky deploys')], history: [] });

    await page.getByTestId('parking-lot-drop').click();
    await page.getByTestId('parking-lot-close-confirm').click();

    await vi.waitFor(() => {
      const put = calls.find(call => call.options?.method === 'PUT');
      expect(put?.options.body).toEqual({ status: 'dropped', resolution: '' });
    });
  });

  it('changes the severity of an item in place', async () => {
    const { calls } = setup({ open: [item('a', 'Flaky deploys', { description: '<p>why</p>' })], history: [] });

    await page.getByTestId('parking-lot-severity').selectOptions('critical');

    await vi.waitFor(() => {
      const put = calls.find(call => call.options?.method === 'PUT');
      expect(put?.url).toBe('/api/teams/t1/parking-lot/a');
      expect(put?.options.body).toEqual({
        title: 'Flaky deploys',
        description: '<p>why</p>',
        severity: 'critical',
        ownerId: '',
      });
    });
  });

  it('assigns an item in place', async () => {
    const { calls } = setup({ open: [item('a', 'Flaky deploys', { severity: 'high' })], history: [] });

    await page.getByTestId('parking-lot-owner').selectOptions('u2');

    await vi.waitFor(() => {
      const put = calls.find(call => call.options?.method === 'PUT');
      expect(put?.options.body).toMatchObject({ severity: 'high', ownerId: 'u2' });
    });
  });

  it("leaves another person's item alone, unless an admin", async () => {
    setup({ open: [item('a', 'Not mine', { reporter: members[1] })], history: [] });

    await expect.element(page.getByText('Not mine')).toBeVisible();
    expect(page.getByTestId('parking-lot-resolve').query()).toBeNull();
    expect(page.getByTestId('parking-lot-severity').query()).toBeNull();
    expect(page.getByTestId('parking-lot-delete').query()).toBeNull();
  });

  it('lets the owner change an item', async () => {
    setup({ open: [item('a', 'Assigned', { reporter: members[1], owner: members[0] })], history: [] });

    await expect.element(page.getByTestId('parking-lot-resolve')).toBeVisible();
    expect(page.getByTestId('parking-lot-delete').query()).toBeNull();
  });

  it('lets a team admin delete', async () => {
    const { calls } = setup(
      { open: [item('a', 'Not mine', { reporter: members[1] })], history: [] },
      { isAdmin: true },
    );

    await page.getByTestId('parking-lot-delete').click();
    await page.getByTestId('confirm-confirm').click();

    await vi.waitFor(() => {
      expect(calls.some(call => call.options?.method === 'DELETE' && call.url === '/api/teams/t1/parking-lot/a')).toBe(
        true,
      );
    });
  });

  it('is only read by a viewer', async () => {
    setup({ open: [item('a', 'Flaky deploys')], history: [] }, { readOnly: true });

    await expect.element(page.getByText('Flaky deploys')).toBeVisible();
    expect(page.getByTestId('parking-lot-add-form').query()).toBeNull();
    expect(page.getByTestId('parking-lot-resolve').query()).toBeNull();
  });

  it('opens the check-in an item was raised from', async () => {
    const { onOpenCheckin } = setup({
      open: [item('a', 'Flaky deploys', { checkinId: 'c1', checkinDate: '2027-02-08' })],
      history: [],
    });

    await page.getByTestId('parking-lot-checkin-link').click();

    expect(onOpenCheckin).toHaveBeenCalledWith('2027-02-08', 'c1');
  });

  it('shows the work item an item is linked to, and one the person cannot open by its key', async () => {
    const linked = (restricted: boolean) => ({
      id: 'w1',
      projectId: 'p1',
      projectName: 'App',
      itemKey: 'APP-1',
      title: restricted ? '' : 'Fix it',
      status: { name: 'Open', key: 'open', isGlobal: true, color: '', category: 'todo' },
      archived: false,
      restricted,
    });
    setup({
      open: [item('a', 'Open one', { workItem: linked(false) }), item('b', 'Hidden one', { workItem: linked(true) })],
      history: [],
    });

    await expect.element(page.getByTestId('checkin-work-item-link')).toHaveTextContent('Fix it');
    await expect.element(page.getByText('APP-1').nth(1)).toBeVisible();
  });

  it('shows the description of an item when asked', async () => {
    setup({ open: [item('a', 'Flaky deploys', { description: '<p>It fails on Mondays</p>' })], history: [] });

    expect(page.getByText('It fails on Mondays').query()).toBeNull();
    await page.getByRole('button', { name: 'Description' }).click();

    await expect.element(page.getByText('It fails on Mondays')).toBeVisible();
  });

  it('shows the history of resolved and dropped items, which can be opened again', async () => {
    const { calls } = setup({
      open: [],
      history: [
        item('h1', 'Old topic', {
          status: 'resolved',
          resolution: 'Fixed in v2',
          resolvedBy: members[1],
          resolvedDate: '2027-02-09T10:00:00Z',
        }),
        item('h2', 'Dropped topic', {
          status: 'dropped',
          resolvedBy: members[0],
          resolvedDate: '2027-02-09T10:00:00Z',
        }),
      ],
    });

    await page.getByTestId('parking-lot-history-toggle').click();

    await expect.element(page.getByText('Old topic')).toBeVisible();
    await expect.element(page.getByText('Fixed in v2')).toBeVisible();
    await expect.element(page.getByText(/Resolved by Robin on/)).toBeVisible();
    await expect.element(page.getByText(/Dropped by Sam on/)).toBeVisible();
    expect(page.getByTestId('parking-lot-add-form').query()).toBeNull();

    await page.getByTestId('parking-lot-reopen').first().click();
    await vi.waitFor(() => {
      const put = calls.find(call => call.options?.method === 'PUT');
      expect(put?.url).toBe('/api/teams/t1/parking-lot/h1/status');
      expect(put?.options.body).toEqual({ status: 'open', resolution: '' });
    });
  });

  it('loads more of a long history', async () => {
    const { calls } = setup({
      open: [],
      history: [item('h1', 'First', { status: 'resolved' })],
      historyTotal: 3,
    });

    await page.getByTestId('parking-lot-history-toggle').click();
    await page.getByTestId('parking-lot-load-more').click();

    await vi.waitFor(() => {
      expect(calls.some(call => call.url === '/api/teams/t1/parking-lot?status=history&limit=20&offset=1')).toBe(true);
    });
  });

  it('can be folded away', async () => {
    setup({ open: [item('a', 'Flaky deploys')], history: [] });

    await userEvent.click(page.getByTestId('parking-lot-toggle'));

    expect(page.getByText('Flaky deploys').query()).toBeNull();
    await expect.element(page.getByTestId('parking-lot-count')).toHaveTextContent('1 open');
  });

  it('says when it could not be loaded', async () => {
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(ParkingLot, {
      xfetch: vi.fn(() => Promise.reject([new Error('x'), { status: 500 }])) as any,
      notifications: notifications as any,
      teamPrefix: '/api/teams/t1',
      members: members as any,
      currentUserId: 'u1',
      isAdmin: false,
    });

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't load the parking lot."));
  });
});
