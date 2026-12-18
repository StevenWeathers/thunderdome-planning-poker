import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import ShoutoutBoard from './ShoutoutBoard.svelte';
import { user } from '../../stores';

const audiences = [
  { type: 'organization', id: 'org-1', name: 'Acme', canPost: true },
  { type: 'team', id: 'team-1', name: 'Squad', canPost: true },
];
const people = [
  { id: 'bob', name: 'Bob', avatar: '', gravatarHash: '', pictureUrl: '' },
  { id: 'cat', name: 'Cat', avatar: '', gravatarHash: '', pictureUrl: '' },
];
const entry = {
  id: 's1',
  kind: 'shoutout',
  audience: audiences[1],
  author: people[0],
  recipients: [people[1]],
  message: 'Great <b>demo</b>',
  createdDate: '2026-12-01T12:00:00Z',
  reactions: [],
  canReact: true,
  canDelete: false,
  isRecipient: false,
  hidden: false,
};

function respond(data: unknown, meta?: unknown) {
  return Promise.resolve({ json: () => Promise.resolve({ data, meta }) } as Response);
}

function setup(props: Record<string, any> = {}, entries: any[] = [entry], count = entries.length) {
  user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' } as any);
  const xfetch = vi.fn((url: string, _config?: { method?: string; body?: any }) => {
    if (url === '/api/shoutouts/audiences') return respond(audiences);
    if (url.endsWith('/people')) return respond(people);
    if (url.startsWith('/api/shoutouts?')) return respond(entries, { count });
    return respond(null);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(ShoutoutBoard, { xfetch: xfetch as any, notifications: notifications as any, ...props });

  return { xfetch, notifications };
}

describe('ShoutoutBoard', () => {
  it('lists the feed with a message shown as text', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByText('Great <b>demo</b>')).toBeVisible();
    await expect.element(page.getByTestId('shoutout-entry').getByText('Squad')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/shoutouts?limit=20&offset=0');
  });

  it('shows a kudo as formatted text, with nothing to change it by', async () => {
    setup({}, [{ ...entry, kind: 'kudo', message: 'Nice <strong>work</strong>' }]);

    await expect.element(page.getByText('Check-in kudos')).toBeVisible();
    await expect.element(page.getByText('work', { exact: true })).toBeVisible();
    expect(page.getByTestId('shoutout-reaction-toggle').query()).toBeNull();
    expect(page.getByTestId('shoutout-delete').query()).toBeNull();
  });

  it('praises the chosen people in the chosen audience', async () => {
    const { xfetch, notifications } = setup();

    await userEvent.selectOptions(page.getByLabelText('Share with'), 'team:team-1');
    await userEvent.selectOptions(page.getByLabelText('To', { exact: true }), 'bob');
    await userEvent.selectOptions(page.getByLabelText('To', { exact: true }), 'cat');
    await userEvent.click(page.getByRole('button', { name: 'Remove Bob' }));
    await userEvent.fill(page.getByLabelText('What did they do?'), 'Shipped it');
    await userEvent.click(page.getByRole('button', { name: 'Give shoutout' }));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/shoutouts', {
        method: 'POST',
        body: { audienceType: 'team', audienceId: 'team-1', recipientIds: ['cat'], message: 'Shipped it' },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('keeps to one audience when given one', async () => {
    const { xfetch } = setup({ audience: { type: 'team', id: 'team-1' } });

    await expect.element(page.getByTestId('shoutout-entry')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/shoutouts?limit=20&offset=0&audienceType=team&audienceId=team-1');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/shoutouts/audiences/team/team-1/people'));
    expect(page.getByLabelText('Share with').query()).toBeNull();
    expect(page.getByLabelText('Show', { exact: true }).query()).toBeNull();
  });

  it('offers no form to one who only looks in', async () => {
    setup({ audience: { type: 'team', id: 'another-team' } });

    await expect.element(page.getByTestId('shoutout-entry')).toBeVisible();
    expect(page.getByTestId('shoutout-form').query()).toBeNull();
  });

  it('filters by audience and loads more', async () => {
    const { xfetch } = setup({}, [entry], 2);

    await userEvent.click(page.getByRole('button', { name: 'Load more' }));
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/shoutouts?limit=20&offset=1'));
    await userEvent.selectOptions(page.getByLabelText('Show', { exact: true }), 'organization:org-1');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/shoutouts?limit=20&offset=0&audienceType=organization&audienceId=org-1',
      ),
    );
  });

  it('lets the praised hide their name and react', async () => {
    const { xfetch } = setup({}, [
      { ...entry, isRecipient: true, reactions: [{ id: 'r1', userId: 'me', reaction: '🎉' }] },
    ]);

    await userEvent.click(page.getByRole('button', { name: 'Hide my name' }));
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/shoutouts/s1/hidden', { method: 'PUT', body: { hidden: true } }),
    );
    await userEvent.click(page.getByRole('button', { name: /hooray/i }));
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/shoutouts/s1/reactions/r1', { method: 'DELETE' }));
  });

  it('deletes after confirming', async () => {
    const { xfetch } = setup({}, [{ ...entry, canDelete: true }]);

    await userEvent.click(page.getByTestId('shoutout-delete'));
    await userEvent.click(page.getByTestId('confirm-confirm'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/shoutouts/s1', { method: 'DELETE' }));
  });

  it('shows everything again when what was filtered to is gone', async () => {
    const xfetch = vi.fn((url: string) => {
      if (url === '/api/shoutouts/audiences') return respond(audiences);
      if (url.endsWith('/people')) return respond(people);
      if (url.includes('audienceType')) return Promise.reject([new Error('no'), { status: 404 }]);
      return respond([entry], { count: 1 });
    });
    render(ShoutoutBoard, { xfetch: xfetch as any, notifications: { success: vi.fn(), danger: vi.fn() } as any });

    await userEvent.selectOptions(page.getByLabelText('Show', { exact: true }), 'organization:org-1');

    await expect.element(page.getByLabelText('Show', { exact: true })).toHaveValue('');
    await expect.element(page.getByTestId('shoutout-entry')).toBeVisible();
  });

  it('says when shoutouts are not to be had', async () => {
    const xfetch = vi.fn((url: string) =>
      url === '/api/shoutouts/audiences' ? respond([]) : Promise.reject([new Error('no'), { status: 404 }]),
    );
    render(ShoutoutBoard, {
      xfetch: xfetch as any,
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
      audience: { type: 'department', id: 'd1' },
    });

    await expect.element(page.getByText('Shoutouts are not available here.')).toBeVisible();
  });
});

describe('Company values on shoutouts', () => {
  const care = { id: 'v1', name: 'Care' };

  it('carries the values chosen and filters by one', async () => {
    user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' } as any);
    const xfetch = vi.fn((url: string, _config?: { method?: string; body?: any }) => {
      if (url === '/api/shoutouts/audiences') return respond([{ ...audiences[1], values: [care] }]);
      if (url.endsWith('/people')) return respond(people);
      if (url.startsWith('/api/shoutouts?')) return respond([{ ...entry, values: [care] }], { count: 1 });
      return respond(null);
    });
    render(ShoutoutBoard, { xfetch: xfetch as any, notifications: { success: vi.fn(), danger: vi.fn() } as any });

    await userEvent.selectOptions(page.getByTestId('shoutout-recipient'), 'bob');
    await userEvent.fill(page.getByLabelText('What did they do?'), 'Thanks');
    await userEvent.click(page.getByRole('checkbox', { name: 'Care' }));
    await userEvent.click(page.getByTestId('shoutout-give'));
    await vi.waitFor(() =>
      expect(xfetch.mock.calls.find(([, c]) => c?.method === 'POST')?.[1]?.body.valueIds).toEqual(['v1']),
    );

    await userEvent.click(page.getByRole('button', { name: 'Show shoutouts for Care' }));
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/shoutouts?limit=20&offset=0&valueId=v1'));
  });
});
