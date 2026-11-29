import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import AddExistingSession from './AddExistingSession.svelte';

const endpoint = '/api/projects/p1/linkable-poker';

function setup(list: (url: string) => unknown, link: () => Promise<Response> = () => Promise.resolve(new Response())) {
  const notifications = {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  };
  const xfetch = vi.fn((url: string) =>
    url.startsWith(endpoint) ? Promise.resolve(new Response(JSON.stringify(list(url)))) : link(),
  );
  const onAdded = vi.fn();
  render(AddExistingSession, {
    xfetch,
    notifications,
    sessionsEndpoint: endpoint,
    linkPrefix: '/api/projects/p1/poker',
    toggleClose: vi.fn(),
    onAdded,
  });

  return { xfetch, notifications, onAdded };
}

const one = () => ({ data: [{ id: 'g2', name: 'Other game' }], meta: { count: 1 } });

describe('AddExistingSession', () => {
  it('links a session', async () => {
    const { xfetch, onAdded } = setup(one);

    await page.getByRole('button', { name: 'Add', exact: true }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/poker/g2', { method: 'POST' });
    await vi.waitFor(() => expect(onAdded).toHaveBeenCalled());
    expect(page.getByRole('button', { name: 'Load more' }).query()).toBeNull();
  });

  it('loads more than the first page', async () => {
    const { xfetch } = setup(url =>
      url.includes('offset=0')
        ? { data: [{ id: 'g1', name: 'First game' }], meta: { count: 2 } }
        : { data: [{ id: 'g2', name: 'Second game' }], meta: { count: 2 } },
    );

    await page.getByRole('button', { name: 'Load more' }).click();

    await expect.element(page.getByText('Second game')).toBeVisible();
    await expect.element(page.getByText('First game')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(`${endpoint}?limit=20&offset=1`);
  });

  it('searches by name', async () => {
    const { xfetch } = setup(url => (url.includes('search=') ? { data: [], meta: { count: 0 } } : one()));

    await expect.element(page.getByText('Other game')).toBeVisible();
    await page.getByLabelText('Search by name').fill('sprint 9');

    await expect.element(page.getByText('Nothing matches your search.')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(`${endpoint}?limit=20&offset=0&search=sprint+9`);
  });

  it('says when there is nothing to add', async () => {
    setup(() => ({ data: [], meta: { count: 0 } }));

    await expect.element(page.getByText('You facilitate nothing else that can be added.')).toBeVisible();
  });

  it('explains that only a facilitator can link', async () => {
    const { notifications } = setup(one, () => Promise.reject(['Forbidden', new Response(null, { status: 403 })]));

    await page.getByRole('button', { name: 'Add', exact: true }).click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('Only a facilitator can add this to a project.'),
    );
  });
});
