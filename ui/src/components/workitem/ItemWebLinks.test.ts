import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemWebLinks from './ItemWebLinks.svelte';

const person = (id: string, name: string) => ({ id, name, avatar: '', gravatarHash: '', pictureUrl: '' });

const webLinks = [
  {
    id: 'w1',
    itemId: 'i1',
    url: 'https://example.com/design',
    title: 'Design',
    createdAt: new Date().toISOString(),
    createdBy: person('me', 'Sam'),
  },
  {
    id: 'w2',
    itemId: 'i1',
    url: 'https://github.com/org/repo/pull/3',
    title: 'github.com',
    createdAt: new Date().toISOString(),
    createdBy: null,
  },
];

function setup({ data = webLinks, readOnly = false, failure = '' } = {}) {
  const xfetch = vi.fn((_: string, config?: any) => {
    if (config?.method && failure) {
      return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: failure }) }]);
    }

    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  render(ItemWebLinks, { xfetch, notifications, projectPrefix: '/api/projects/p1', itemId: 'i1', readOnly, onChange });

  return { xfetch, notifications, onChange };
}

const base = '/api/projects/p1/items/i1/web-links';

describe('ItemWebLinks', () => {
  it('lists the web links, opening each in a new tab without access to this page', async () => {
    setup();

    const row = page.getByTestId('item-web-link').first();
    const link = row.getByRole('link', { name: 'Design' });
    await expect.element(link).toHaveAttribute('href', 'https://example.com/design');
    await expect.element(link).toHaveAttribute('target', '_blank');
    await expect.element(link).toHaveAttribute('rel', 'noopener noreferrer nofollow');
    await expect.element(row).toHaveTextContent('https://example.com/design');
    await expect.element(row).toHaveTextContent('Sam');
  });

  it('adds a web link with its title, then reads the list again', async () => {
    const { xfetch, notifications, onChange } = setup({ data: [] });

    await userEvent.click(page.getByTestId('item-add-web-link'));
    await userEvent.fill(page.getByLabelText('Address'), ' https://example.com/spec ');
    await userEvent.fill(page.getByLabelText('Title (optional)'), 'Spec');
    await userEvent.click(page.getByTestId('item-save-web-link'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, {
        method: 'POST',
        body: { url: 'https://example.com/spec', title: 'Spec' },
      }),
    );
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
    expect(notifications.success).toHaveBeenCalledWith('Web link added.');
  });

  it('can not be saved without an address', async () => {
    setup({ data: [] });

    await userEvent.click(page.getByTestId('item-add-web-link'));

    await expect.element(page.getByTestId('item-save-web-link')).toBeDisabled();
  });

  it('says why the server refused a web link', async () => {
    const { notifications } = setup({ data: [], failure: 'WEB_LINK_EXISTS' });

    await userEvent.click(page.getByTestId('item-add-web-link'));
    await userEvent.fill(page.getByLabelText('Address'), 'https://example.com');
    await userEvent.click(page.getByTestId('item-save-web-link'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('This item already has that web link.'));
  });

  it('removes a web link', async () => {
    const { xfetch, notifications, onChange } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Remove Design' }));

    expect(xfetch).toHaveBeenCalledWith(`${base}/w1`, { method: 'DELETE' });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
    expect(notifications.success).toHaveBeenCalledWith('Web link removed.');
  });

  it('shows an archived item its web links without a way to change them', async () => {
    setup({ readOnly: true });

    await expect.element(page.getByRole('link', { name: 'Design' })).toBeVisible();
    expect(page.getByTestId('item-add-web-link').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Remove Design' }).query()).toBeNull();
  });

  it('is left out of an archived item that has none', async () => {
    const { xfetch } = setup({ data: [], readOnly: true });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('item-web-links').query()).toBeNull();
  });
});
