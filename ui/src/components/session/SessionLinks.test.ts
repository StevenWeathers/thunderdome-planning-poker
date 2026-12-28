import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SessionLinks from './SessionLinks.svelte';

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
    links?: (typeof flow)[];
    restricted?: number;
    targets?: object[];
    fail?: number;
    menu?: boolean;
  } = {},
) {
  const { canManage = false, links = [flow], restricted = 0, targets = [], fail, menu = false } = options;
  const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: unknown }) => {
    if (url.includes('/targets')) return answer(targets);
    if (init?.body && fail) return Promise.reject([new Error('no'), { status: fail }]);
    return answer({ links, restricted });
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const props = { basePath: '/api/retros/r1', canManage, xfetch: xfetch as any, notifications, version: 0, menu };
  const view = render(SessionLinks, props);

  return { xfetch, notifications, view, props };
}

describe('session links', () => {
  it('opens each title in a new tab', async () => {
    setup();

    const link = page.getByRole('link', { name: 'Sign in flow' });
    await expect.element(link).toHaveAttribute('href', '/diagrams/d1');
    await expect.element(link).toHaveAttribute('target', '_blank');
  });

  it("only counts what can't be opened", async () => {
    setup({ links: [], restricted: 1 });

    await expect.element(page.getByText("1 link you can't open")).toBeVisible();
  });

  it('shows nothing to those who only read when there is nothing', async () => {
    const { xfetch } = setup({ links: [] });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await expect.element(page.getByTestId('session-links')).not.toBeInTheDocument();
  });

  it('lets only facilitators link and unlink', async () => {
    setup();

    await expect.element(page.getByRole('link', { name: 'Sign in flow' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Link', exact: true })).not.toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Remove Sign in flow' })).not.toBeInTheDocument();
  });

  it('links what is picked', async () => {
    const { xfetch } = setup({
      canManage: true,
      links: [],
      targets: [{ kind: 'wiki_page', id: 'p1', title: 'Runbook', ownerName: 'Core', near: true }],
    });

    await page.getByRole('button', { name: 'Link', exact: true }).click();
    await page.getByRole('button', { name: /Runbook/ }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/retros/r1/links', { body: { kind: 'wiki_page', id: 'p1' } });
  });

  it('searches by title', async () => {
    const { xfetch } = setup({ canManage: true });

    await page.getByRole('button', { name: 'Link', exact: true }).click();
    await page.getByRole('searchbox').fill('run book');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/retros/r1/links/targets?search=run%20book'));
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

  it('unlinkes', async () => {
    const { xfetch } = setup({ canManage: true });

    await page.getByRole('button', { name: 'Remove Sign in flow' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/retros/r1/links/a1', { method: 'DELETE' });
  });

  it('reads them again when told they changed', async () => {
    const { xfetch, view, props } = setup();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(1));

    await view.rerender({ ...props, version: 1 });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(2));
  });

  describe('as a menu', () => {
    const toggle = () => page.getByRole('button', { name: /^Links \(/ });
    const link = () => page.getByRole('link', { name: 'Sign in flow' });

    it('shows nothing until there is a link, even to facilitators', async () => {
      const { xfetch } = setup({ menu: true, canManage: true, links: [] });

      await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
      await expect.element(page.getByTestId('session-links')).not.toBeInTheDocument();
    });

    it('counts the links, including those that cannot be opened, and lists them when opened', async () => {
      setup({ menu: true, restricted: 1 });

      await expect.element(toggle()).toHaveTextContent('Links (2)');
      await expect.element(toggle()).toHaveAttribute('aria-expanded', 'false');
      await expect.element(link()).not.toBeInTheDocument();

      await toggle().click();

      await expect.element(link()).toHaveAttribute('target', '_blank');
      await expect.element(page.getByText("1 link you can't open")).toBeVisible();
      await expect.element(page.getByRole('button', { name: 'Add link' })).not.toBeInTheDocument();
    });

    it('closes on Escape and returns focus to its button', async () => {
      setup({ menu: true });

      await toggle().click();
      await link().element().focus();
      await userEvent.keyboard('{Escape}');

      await expect.element(link()).not.toBeInTheDocument();
      await expect.element(toggle()).toHaveFocus();
    });

    it('closes on a click elsewhere', async () => {
      setup({ menu: true });

      await toggle().click();
      await userEvent.click(document.body);

      await expect.element(link()).not.toBeInTheDocument();
    });

    it('lets facilitators add another and remove', async () => {
      const { xfetch } = setup({ menu: true, canManage: true });

      await toggle().click();
      await page.getByRole('button', { name: 'Remove Sign in flow' }).click();
      expect(xfetch).toHaveBeenCalledWith('/api/retros/r1/links/a1', { method: 'DELETE' });

      await page.getByRole('button', { name: 'Add link' }).click();
      await expect.element(page.getByRole('searchbox')).toBeVisible();
    });

    it('opens the picker for an action kept elsewhere', async () => {
      const { view } = setup({ menu: true, canManage: true, links: [] });

      view.component.add();

      await expect.element(page.getByRole('searchbox')).toBeVisible();
    });
  });
});
