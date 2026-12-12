import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import McpConnection from './McpConnection.svelte';
import { AppConfig } from '../../config';

const notifications = () => ({ success: vi.fn(), danger: vi.fn() }) as any;

describe('McpConnection', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    AppConfig.SubscriptionsEnabled = false;
  });

  it('shows the address of the server and a client configuration that uses it', async () => {
    render(McpConnection, { notifications: notifications() });

    const endpoint = `${window.location.origin}${AppConfig.PathPrefix}/api/mcp`;
    await expect.element(page.getByTestId('mcp-endpoint')).toHaveTextContent(endpoint);
    const config = JSON.parse(page.getByTestId('mcp-config').element().textContent as string);
    expect(config.mcpServers.thunderdome.url).toBe(endpoint);
    expect(config.mcpServers.thunderdome.headers['X-API-Key']).toBe('<your API key>');
  });

  it('copies the address and the configuration', async () => {
    const writeText = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
    const notes = notifications();
    render(McpConnection, { notifications: notes });

    await userEvent.click(page.getByTestId('mcp-copy-endpoint'));
    await vi.waitFor(() => expect(notes.success).toHaveBeenCalledTimes(1));
    expect(writeText).toHaveBeenLastCalledWith(page.getByTestId('mcp-endpoint').element().textContent);

    await userEvent.click(page.getByTestId('mcp-copy-config'));
    await vi.waitFor(() => expect(notes.success).toHaveBeenCalledTimes(2));
    expect(writeText).toHaveBeenLastCalledWith(page.getByTestId('mcp-config').element().textContent);
  });

  it('says when copying failed', async () => {
    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('denied'));
    const notes = notifications();
    render(McpConnection, { notifications: notes });

    await userEvent.click(page.getByTestId('mcp-copy-endpoint'));

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledTimes(1));
  });

  it('mentions the subscription only when subscriptions are on', async () => {
    const view = render(McpConnection, { notifications: notifications() });
    expect(page.getByTestId('mcp-subscription').query()).toBeNull();
    view.unmount();

    AppConfig.SubscriptionsEnabled = true;
    render(McpConnection, { notifications: notifications() });

    await expect.element(page.getByTestId('mcp-subscription')).toBeInTheDocument();
  });
});
