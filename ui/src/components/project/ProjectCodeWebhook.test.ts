import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectCodeWebhook from './ProjectCodeWebhook.svelte';

const base = '/api/projects/p1/code-webhook';

function setup(existing: boolean) {
  const xfetch = vi.fn((url: string, options?: { method?: string }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (url !== base) {
      return Promise.reject(new Error('unexpected ' + url));
    }
    if (options?.method === 'POST') {
      return reply({ projectId: 'p1', secret: 'abc123', createdAt: '2027-01-01T00:00:00Z' });
    }
    if (options?.method === 'DELETE') {
      return reply(null);
    }

    return existing
      ? reply({ projectId: 'p1', createdAt: '2027-01-01T00:00:00Z' })
      : Promise.reject([new Error(), { status: 404 }]);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectCodeWebhook, { xfetch, notifications, projectId: 'p1', projectKey: 'APP' });

  return { xfetch, notifications };
}

describe('ProjectCodeWebhook', () => {
  it('offers to create a webhook when there is none, naming a work item key as an example', async () => {
    setup(false);

    await expect.element(page.getByTestId('code-webhook-create')).toBeVisible();
    await expect.element(page.getByTestId('project-code-webhook')).toHaveTextContent('APP-12');
    expect(page.getByTestId('code-webhook-address').query()).toBeNull();
  });

  it('shows the address and the secret, once, after it is created', async () => {
    const { xfetch, notifications } = setup(false);

    await page.getByTestId('code-webhook-create').click();

    expect(xfetch).toHaveBeenCalledWith(base, { method: 'POST' });
    await expect.element(page.getByTestId('code-webhook-secret')).toHaveValue('abc123');
    await expect
      .element(page.getByTestId('code-webhook-address'))
      .toHaveValue(`${window.location.origin}/api/projects/p1/webhooks/code`);
    await expect
      .element(page.getByTestId('code-webhook-token-address'))
      .toHaveValue(`${window.location.origin}/api/projects/p1/webhooks/code?token=abc123`);
    expect(notifications.success).toHaveBeenCalledWith('Webhook created.');
  });

  it('never shows the secret of a webhook that was made earlier', async () => {
    setup(true);

    await expect.element(page.getByTestId('code-webhook-address')).toBeVisible();
    expect(page.getByTestId('code-webhook-secret').query()).toBeNull();
    await expect.element(page.getByTestId('code-webhook-rotate')).toBeVisible();
  });

  it('creates a new secret for an existing webhook', async () => {
    const { notifications } = setup(true);

    await page.getByTestId('code-webhook-rotate').click();

    await expect.element(page.getByTestId('code-webhook-secret')).toHaveValue('abc123');
    expect(notifications.success).toHaveBeenCalledWith('New secret created.');
  });

  it('removes the webhook after it is confirmed', async () => {
    const { xfetch, notifications } = setup(true);

    await page.getByTestId('code-webhook-remove').click();
    expect(xfetch).not.toHaveBeenCalledWith(base, { method: 'DELETE' });
    await page.getByRole('button', { name: 'Remove webhook' }).last().click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(base, { method: 'DELETE' }));
    await expect.element(page.getByTestId('code-webhook-create')).toBeVisible();
    expect(notifications.success).toHaveBeenCalledWith('Webhook removed.');
  });
});
