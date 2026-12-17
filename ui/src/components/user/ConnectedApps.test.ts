import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import ConnectedApps from './ConnectedApps.svelte';

const app = {
  id: 'a1',
  clientName: 'Claude',
  redirectUri: 'https://claude.ai/api/mcp/auth_callback',
  createdDate: '2026-12-01T10:00:00Z',
  lastUsedDate: '2026-12-02T10:00:00Z',
};

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));
const refused = (status: number) => Promise.reject([new Error('refused'), new Response('{}', { status })]);

const show = (xfetch: any, notes = notifications()) =>
  render(ConnectedApps, { endpoint: '/api/oauth-apps', description: 'Your apps', xfetch, notifications: notes });

const confirmDisconnect = async () => {
  await userEvent.click(page.getByTestId('connected-app-disconnect'));
  await userEvent.click(page.getByRole('dialog').getByRole('button', { name: 'Disconnect' }));
};

describe('ConnectedApps', () => {
  it('says when no apps are connected', async () => {
    const xfetch = vi.fn(() => respond([]));
    show(xfetch);

    await expect.element(page.getByTestId('connected-apps-empty')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/oauth-apps');
  });

  it('lists an app and disconnects it once confirmed', async () => {
    const notes = notifications();
    const xfetch = vi.fn((_url: string, config?: any) => (config?.method === 'DELETE' ? respond({}) : respond([app])));
    show(xfetch, notes);

    await expect.element(page.getByTestId('connected-app')).toHaveTextContent('Claude');
    await expect.element(page.getByTestId('connected-app')).toHaveTextContent(app.redirectUri);

    await userEvent.click(page.getByTestId('connected-app-disconnect'));
    expect(xfetch).toHaveBeenCalledTimes(1);
    await userEvent.click(page.getByRole('dialog').getByRole('button', { name: 'Disconnect' }));

    await expect.element(page.getByTestId('connected-apps-empty')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/oauth-apps/a1', { method: 'DELETE' });
    expect(notes.success).toHaveBeenCalled();
  });

  it('keeps the app when disconnecting fails', async () => {
    const notes = notifications();
    show(
      vi.fn((_url: string, config?: any) => (config?.method === 'DELETE' ? refused(500) : respond([app]))),
      notes,
    );

    await confirmDisconnect();

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalled());
    await expect.element(page.getByTestId('connected-app')).toBeInTheDocument();
  });

  it('drops an app that is already gone', async () => {
    show(vi.fn((_url: string, config?: any) => (config?.method === 'DELETE' ? refused(404) : respond([app]))));

    await confirmDisconnect();

    await expect.element(page.getByTestId('connected-apps-empty')).toBeInTheDocument();
  });
});
