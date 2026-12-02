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
