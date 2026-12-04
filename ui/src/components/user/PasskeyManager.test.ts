import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import PasskeyManager from './PasskeyManager.svelte';

const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));
const notifications = () => ({ success: vi.fn(), danger: vi.fn() }) as any;

const laptop = { id: 'p1', name: 'Work laptop', createdDate: '2026-01-02T10:00:00Z', lastUsedDate: null };
const phone = { id: 'p2', name: 'Phone', createdDate: '2026-02-03T10:00:00Z', lastUsedDate: '2026-03-04T10:00:00Z' };

const creationOptions = {
  publicKey: {
    challenge: 'Y2hhbGxlbmdl',
    rp: { name: 'Thunderdome', id: 'localhost' },
    user: { id: 'dXNlcg', name: 'thor@example.com', displayName: 'thor@example.com' },
    pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
  },
};

function fakeAuthenticator(result: () => Promise<any>) {
  return vi.spyOn(navigator.credentials, 'create').mockImplementation(result as any);
}

// the form is behind the Add a passkey button, which opens it in a dialog that has its own
async function openAdd() {
  if (page.getByRole('dialog').query() === null) {
    await userEvent.click(page.getByRole('button', { name: 'Add a passkey' }));
  }
}
const addButton = () => page.getByRole('dialog').getByRole('button', { name: 'Add a passkey' });

describe('PasskeyManager', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('lists the passkeys with when they were added and used', async () => {
    const xfetch = vi.fn(() => respond([laptop, phone]));
    render(PasskeyManager, { xfetch, notifications: notifications() } as any);

    await expect.element(page.getByText('Work laptop')).toBeInTheDocument();
    await expect.element(page.getByText('Phone')).toBeInTheDocument();
    await expect.element(page.getByText(/Never used/)).toBeInTheDocument();
    await expect.element(page.getByText(/Last used/)).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/auth/passkeys');
  });

  it('says when there are none', async () => {
    render(PasskeyManager, { xfetch: vi.fn(() => respond([])), notifications: notifications() } as any);

    await expect.element(page.getByText('You have not added a passkey yet')).toBeInTheDocument();
  });

  it('keeps the form out of sight until asked, and forgets it when closed', async () => {
    render(PasskeyManager, { xfetch: vi.fn(() => respond([])), notifications: notifications() } as any);

    expect(page.getByLabelText('Passkey name').query()).toBeNull();
    expect(page.getByLabelText('Your password').query()).toBeNull();

    await openAdd();
    await userEvent.fill(page.getByLabelText('Passkey name'), 'Tablet');
    await userEvent.fill(page.getByLabelText('Your password'), 'hunter2');
    await userEvent.click(page.getByRole('button', { name: 'Close modal' }));
    expect(page.getByRole('dialog').query()).toBeNull();

    await openAdd();
    await expect.element(page.getByLabelText('Passkey name')).toHaveValue('');
    await expect.element(page.getByLabelText('Your password')).toHaveValue('');
  });

  it('adds a passkey the authenticator creates', async () => {
    const created = { id: 'p3', name: 'Tablet', createdDate: '2026-04-05T10:00:00Z', lastUsedDate: null };
    const xfetch = vi.fn((endpoint: string) => {
      if (endpoint === '/api/auth/passkeys/register/begin') {
        return respond({ challengeId: 'c1', options: creationOptions });
      }
      return respond(endpoint === '/api/auth/passkeys/register/finish' ? created : []);
    });
    const create = fakeAuthenticator(() => Promise.resolve({ toJSON: () => ({ id: 'credential-id' }) }));
    const notes = notifications();
    render(PasskeyManager, { xfetch, notifications: notes } as any);

    await openAdd();
    const add = addButton();
    await expect.element(add).toBeDisabled();
    await openAdd();
    await userEvent.fill(page.getByLabelText('Passkey name'), ' Tablet ');
    await userEvent.fill(page.getByLabelText('Your password'), 'hunter2');
    await userEvent.click(add);

    await expect.element(page.getByText('Tablet')).toBeInTheDocument();
    expect(create).toHaveBeenCalled();
    expect(xfetch).toHaveBeenCalledWith('/api/auth/passkeys/register/begin', {
      body: { password: 'hunter2', passcode: '' },
    });
    expect(xfetch).toHaveBeenCalledWith('/api/auth/passkeys/register/finish', {
      body: { challengeId: 'c1', name: 'Tablet', credential: { id: 'credential-id' } },
    });
    expect(notes.success).toHaveBeenCalledWith('Passkey added');
    expect(page.getByRole('dialog').query()).toBeNull();
  });

  it('stays quiet when the browser prompt is dismissed', async () => {
    const xfetch = vi.fn((endpoint: string) =>
      endpoint === '/api/auth/passkeys/register/begin'
        ? respond({ challengeId: 'c1', options: creationOptions })
        : respond([]),
    );
    fakeAuthenticator(() => Promise.reject(new DOMException('cancelled', 'NotAllowedError')));
    const notes = notifications();
    render(PasskeyManager, { xfetch, notifications: notes } as any);

    await openAdd();
    await userEvent.fill(page.getByLabelText('Passkey name'), 'Tablet');
    await userEvent.fill(page.getByLabelText('Your password'), 'hunter2');
    await userEvent.click(addButton());

    await expect.element(addButton()).toBeEnabled();
    expect(notes.danger).not.toHaveBeenCalled();
    expect(xfetch).not.toHaveBeenCalledWith('/api/auth/passkeys/register/finish', expect.anything());
  });

  it('says when the device already has a passkey', async () => {
    const xfetch = vi.fn((endpoint: string) =>
      endpoint === '/api/auth/passkeys/register/begin'
        ? respond({ challengeId: 'c1', options: creationOptions })
        : respond([]),
    );
    fakeAuthenticator(() => Promise.reject(new DOMException('exists', 'InvalidStateError')));
    const notes = notifications();
    render(PasskeyManager, { xfetch, notifications: notes } as any);

    await openAdd();
    await userEvent.fill(page.getByLabelText('Passkey name'), 'Tablet');
    await userEvent.fill(page.getByLabelText('Your password'), 'hunter2');
    await userEvent.click(addButton());

    await vi.waitFor(() =>
      expect(notes.danger).toHaveBeenCalledWith('This device already has a passkey for your account'),
    );
  });

  it('says when the limit is reached', async () => {
    const xfetch = vi.fn((endpoint: string) => {
      if (endpoint === '/api/auth/passkeys/register/begin') {
        return respond({ challengeId: 'c1', options: creationOptions });
      }
      if (endpoint === '/api/auth/passkeys/register/finish') {
        return Promise.reject([
          new Error('Bad Request'),
          new Response(JSON.stringify({ error: 'PASSKEY_LIMIT_REACHED' }), { status: 400 }),
        ]);
      }
      return respond([]);
    });
    fakeAuthenticator(() => Promise.resolve({ toJSON: () => ({ id: 'credential-id' }) }));
    const notes = notifications();
    render(PasskeyManager, { xfetch, notifications: notes } as any);

    await openAdd();
    await userEvent.fill(page.getByLabelText('Passkey name'), 'Tablet');
    await userEvent.fill(page.getByLabelText('Your password'), 'hunter2');
    await userEvent.click(addButton());

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledWith('You have reached the most passkeys you can add'));
  });

  it('asks for the authenticator code of users with 2FA, and sends it', async () => {
    const xfetch = vi.fn((endpoint: string) =>
      endpoint === '/api/auth/passkeys/register/begin'
        ? respond({ challengeId: 'c1', options: creationOptions })
        : respond([]),
    );
    fakeAuthenticator(() => Promise.reject(new DOMException('cancelled', 'NotAllowedError')));
    render(PasskeyManager, { xfetch, notifications: notifications(), mfaEnabled: true } as any);

    await openAdd();
    await userEvent.fill(page.getByLabelText('Passkey name'), 'Tablet');
    await userEvent.fill(page.getByLabelText('Your password'), 'hunter2');
    await openAdd();
    const add = addButton();
    await expect.element(add).toBeDisabled();
    await userEvent.fill(page.getByLabelText('Authenticator Token'), '123456');
    await userEvent.click(add);

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/auth/passkeys/register/begin', {
        body: { password: 'hunter2', passcode: '123456' },
      }),
    );
  });

  it('does not ask for a code without 2FA', async () => {
    render(PasskeyManager, { xfetch: vi.fn(() => respond([])), notifications: notifications() } as any);

    await openAdd();
    await expect.element(page.getByLabelText('Your password')).toBeInTheDocument();
    expect(page.getByLabelText('Authenticator Token').query()).toBeNull();
  });

  it.each([
    ['REAUTH_FAILED', 'The password or authenticator code is incorrect'],
    ['RATE_LIMITED', 'Too many attempts. Wait a few minutes and try again.'],
    ['REAUTH_PASSWORD_NOT_SET', 'Set a password with Forgot Password, or turn on 2FA, before adding a passkey'],
  ])('explains a refusal of %s', async (code, message) => {
    const xfetch = vi.fn((endpoint: string) =>
      endpoint === '/api/auth/passkeys/register/begin'
        ? Promise.reject([new Error('Forbidden'), new Response(JSON.stringify({ error: code }), { status: 403 })])
        : respond([]),
    );
    const notes = notifications();
    render(PasskeyManager, { xfetch, notifications: notes } as any);

    await openAdd();
    await userEvent.fill(page.getByLabelText('Passkey name'), 'Tablet');
    await userEvent.fill(page.getByLabelText('Your password'), 'nope');
    await userEvent.click(addButton());

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledWith(message));
  });

  it('removes a passkey once confirmed', async () => {
    const xfetch = vi.fn((endpoint: string) =>
      endpoint === '/api/auth/passkeys' ? respond([laptop, phone]) : respond(null),
    );
    const notes = notifications();
    render(PasskeyManager, { xfetch, notifications: notes } as any);

    await userEvent.click(page.getByRole('button', { name: 'Remove Work laptop' }));
    await expect.element(page.getByText(/remove the passkey Work laptop/)).toBeInTheDocument();
    await userEvent.click(page.getByRole('button', { name: 'Remove', exact: true }));

    await vi.waitFor(() => expect(page.getByText('Work laptop').query()).toBeNull());
    expect(xfetch).toHaveBeenCalledWith('/api/auth/passkeys/p1', { method: 'DELETE' });
    expect(notes.success).toHaveBeenCalledWith('Passkey removed');
    await expect.element(page.getByText('Phone')).toBeInTheDocument();
  });
});
