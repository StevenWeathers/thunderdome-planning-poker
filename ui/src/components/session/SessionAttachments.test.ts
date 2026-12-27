import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SessionAttachments from './SessionAttachments.svelte';

const flow = {
  id: 'a1',
  kind: 'diagram',
  targetId: 'd1',
  title: 'Sign in flow',
  ownerName: 'Core',
  path: '/diagrams/d1',
};

function setup(
  options: {
    canManage?: boolean;
    attachments?: (typeof flow)[];
    restricted?: number;
    targets?: object[];
    fail?: number;
  } = {},
) {
  const { canManage = false, attachments = [flow], restricted = 0, targets = [], fail } = options;
  const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: unknown }) => {
    if (url.includes('/targets')) return answer(targets);
    if (init?.body && fail) return Promise.reject([new Error('no'), { status: fail }]);
    return answer({ attachments, restricted });
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const props = { basePath: '/api/retros/r1', canManage, xfetch: xfetch as any, notifications, version: 0 };
  const view = render(SessionAttachments, props);

  return { xfetch, notifications, view, props };
}

describe('session attachments', () => {
  it('opens each title in a new tab', async () => {
    setup();

    const link = page.getByRole('link', { name: 'Sign in flow' });
    await expect.element(link).toHaveAttribute('href', '/diagrams/d1');
    await expect.element(link).toHaveAttribute('target', '_blank');
  });

  it("only counts what can't be opened", async () => {
    setup({ attachments: [], restricted: 1 });

    await expect.element(page.getByText("1 link you can't open")).toBeVisible();
  });

  it('shows nothing to those who only read when there is nothing', async () => {
    const { xfetch } = setup({ attachments: [] });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await expect.element(page.getByTestId('session-attachments')).not.toBeInTheDocument();
  });

  it('lets only facilitators attach and detach', async () => {
    setup();

    await expect.element(page.getByRole('link', { name: 'Sign in flow' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Link', exact: true })).not.toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Remove Sign in flow' })).not.toBeInTheDocument();
  });

  it('attaches what is picked', async () => {
    const { xfetch } = setup({
      canManage: true,
      attachments: [],
      targets: [{ kind: 'wiki_page', id: 'p1', title: 'Runbook', ownerName: 'Core', near: true }],
    });

    await page.getByRole('button', { name: 'Link', exact: true }).click();
    await page.getByRole('button', { name: /Runbook/ }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/retros/r1/attachments', { body: { kind: 'wiki_page', id: 'p1' } });
  });

  it('searches by title', async () => {
    const { xfetch } = setup({ canManage: true });

    await page.getByRole('button', { name: 'Link', exact: true }).click();
    await page.getByRole('searchbox').fill('run book');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/retros/r1/attachments/targets?search=run%20book'));
  });

  it('says when the session is full', async () => {
    const { notifications } = setup({
      canManage: true,
      fail: 409,
      targets: [{ kind: 'diagram', id: 'd2', title: 'Another', ownerName: 'Core', near: false }],
    });

    await page.getByRole('button', { name: 'Link', exact: true }).click();
    await page.getByRole('button', { name: /Another/ }).click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('At most 20 links.'));
  });

  it('detaches', async () => {
    const { xfetch } = setup({ canManage: true });

    await page.getByRole('button', { name: 'Remove Sign in flow' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/retros/r1/attachments/a1', { method: 'DELETE' });
  });

  it('reads them again when told they changed', async () => {
    const { xfetch, view, props } = setup();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(1));

    await view.rerender({ ...props, version: 1 });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(2));
  });
});
