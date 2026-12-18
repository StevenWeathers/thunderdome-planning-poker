import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import PrivateFeedbackBoard from './PrivateFeedbackBoard.svelte';

const person = (id: string, name: string) => ({ id, name, avatar: '', gravatarHash: '', pictureUrl: '' });
const bob = person('bob', 'Bob');
const me = person('me', 'Me');
const askable = (id: string, name: string) => ({ ...person(id, name), canAsk: true });
const unopened = {
  id: 'f1',
  author: bob,
  recipient: me,
  message: '',
  requested: false,
  prompt: '',
  read: false,
  createdDate: '2026-12-01T12:00:00Z',
};
const incoming = {
  id: 'r1',
  requester: bob,
  responder: me,
  message: 'My demo?',
  createdDate: '2026-12-01T12:00:00Z',
  canAnswer: true,
};

function respond(data: unknown, meta?: unknown) {
  return Promise.resolve({ json: () => Promise.resolve({ data, meta }) } as Response);
}

function setup(props: Record<string, any> = {}, entries: any[] = [unopened], fail?: number, request = incoming) {
  const xfetch = vi.fn((url: string, config?: { method?: string; body?: any }) => {
    if (url.endsWith('/people'))
      return respond([
        { ...askable('bob', 'Bob'), leads: [person('lee', 'Lee')] },
        askable('cat', 'Cat'),
        person('val', 'Val'),
      ]);
    if (url.endsWith('/subjects'))
      return respond([
        { user: person('dan', 'Dan'), organizationId: 'org-1', organizationName: 'Acme', askIds: ['cat'] },
      ]);
    if (url.endsWith('/read')) return respond({ ...unopened, read: true, message: 'Great <b>demo</b>' });
    if (url.startsWith('/api/private-feedback?')) return respond(entries, { count: entries.length });
    if (url.endsWith('/requests') && !config) return respond({ incoming: [request], outgoing: [] });
    if (fail && config?.method) return Promise.reject([new Error('no'), { status: fail }]);
    return respond(null);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(PrivateFeedbackBoard, { xfetch: xfetch as any, notifications: notifications as any, ...props });

  return { xfetch, notifications };
}

describe('PrivateFeedbackBoard', () => {
  it('shows received feedback only once opened, as text', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByText('From Bob')).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Open' }));

    await expect.element(page.getByText('Great <b>demo</b>')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/private-feedback/f1/read', { method: 'POST' });
  });

  it('sends feedback', async () => {
    const { xfetch, notifications } = setup();

    await userEvent.selectOptions(page.getByLabelText('To', { exact: true }), 'cat');
    await userEvent.fill(page.getByLabelText('Your feedback'), 'Nice work');
    await userEvent.click(page.getByRole('button', { name: 'Send feedback' }));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/private-feedback', {
      method: 'POST',
      body: { recipientId: 'cat', message: 'Nice work', requestId: undefined, shareWithLead: false },
    });
  });

  it('asks several people for feedback', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Ask for feedback' }));
    await userEvent.selectOptions(page.getByLabelText('Ask', { exact: true }), 'bob');
    await userEvent.selectOptions(page.getByLabelText('Ask', { exact: true }), 'cat');
    await userEvent.fill(page.getByLabelText('About what? (optional)'), 'My talk');
    await userEvent.click(page.getByTestId('private-feedback-submit'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/private-feedback/requests', {
        method: 'POST',
        body: { userIds: ['bob', 'cat'], message: 'My talk', aboutId: undefined, organizationId: undefined },
      }),
    );
  });

  it('answers a request', async () => {
    const { xfetch } = setup({ initialTab: 'requests' });

    await userEvent.click(page.getByRole('button', { name: 'Write feedback' }));
    await expect.element(page.getByTestId('private-feedback-answering')).toHaveTextContent('My demo?');
    await userEvent.fill(page.getByLabelText('Your feedback'), 'Loved it');
    await userEvent.click(page.getByRole('button', { name: 'Send feedback' }));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/private-feedback', {
        method: 'POST',
        body: { recipientId: 'bob', message: 'Loved it', requestId: 'r1', shareWithLead: false },
      }),
    );
  });

  it('answers a request of the one chosen', async () => {
    setup();

    await userEvent.selectOptions(page.getByLabelText('To', { exact: true }), 'bob');

    await expect.element(page.getByTestId('private-feedback-answering')).toHaveTextContent('My demo?');
  });

  it('offers no answer to a request that can no longer be answered', async () => {
    setup({ initialTab: 'requests' }, [], undefined, { ...incoming, canAnswer: false });

    await expect.element(page.getByText('You can no longer send feedback to this person.')).toBeVisible();
    expect(page.getByRole('button', { name: 'Write feedback' }).query()).toBeNull();
  });

  it('shares with who they report to when asked', async () => {
    const { xfetch } = setup();

    await userEvent.selectOptions(page.getByLabelText('To', { exact: true }), 'bob');
    await userEvent.click(page.getByLabelText('Also share with who they report to: Lee'));
    await userEvent.fill(page.getByLabelText('Your feedback'), 'Nice work');
    await userEvent.click(page.getByRole('button', { name: 'Send feedback' }));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/private-feedback', {
        method: 'POST',
        body: { recipientId: 'bob', message: 'Nice work', requestId: 'r1', shareWithLead: true },
      }),
    );
  });

  it('asks about someone the user leads, only of those who can be', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Ask for feedback' }));
    await userEvent.selectOptions(page.getByLabelText('About', { exact: true }), 'org-1:dan');
    await expect.element(page.getByText('Dan will not see the answers.')).toBeVisible();
    expect(page.getByRole('option', { name: 'Bob' }).query()).toBeNull();
    await userEvent.selectOptions(page.getByLabelText('Ask', { exact: true }), 'cat');
    await userEvent.click(page.getByTestId('private-feedback-submit'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/private-feedback/requests', {
        method: 'POST',
        body: { userIds: ['cat'], message: '', aboutId: 'dan', organizationId: 'org-1' },
      }),
    );
  });

  it('names who shared feedback is about, unopened', async () => {
    setup({ initialTab: 'shared' }, [{ ...unopened, recipient: person('dan', 'Dan') }]);

    await expect.element(page.getByText('From Bob to Dan')).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Open' })).toBeVisible();
  });

  it('declines a request', async () => {
    const { xfetch } = setup({ initialTab: 'requests' });

    await userEvent.click(page.getByRole('button', { name: 'Decline' }));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/private-feedback/requests/r1', { method: 'DELETE' }),
    );
  });

  it('withdraws unread feedback, saying when it is too late', async () => {
    const sent = { ...unopened, author: me, recipient: bob, message: 'Oops' };
    const { xfetch, notifications } = setup({ initialTab: 'sent' }, [sent], 409);

    await userEvent.click(page.getByTestId('private-feedback-withdraw'));
    await userEvent.click(page.getByTestId('confirm-confirm'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('It has been read, so it can no longer be withdrawn.'),
    );
    expect(xfetch).toHaveBeenCalledWith('/api/private-feedback/f1', { method: 'DELETE' });
  });
});
