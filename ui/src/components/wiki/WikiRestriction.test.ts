import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiRestriction from './WikiRestriction.svelte';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const wiki = '/api/teams/1/wiki';
const people = [
  { id: 'u1', name: 'Alice' },
  { id: 'u2', name: 'Bob' },
];

function setup(restriction: object = {}, save: () => Promise<unknown> = () => ok({})) {
  const xfetch = vi.fn((path: string, options?: any) => {
    if (path === `${wiki}/mentionable`) {
      return ok(people);
    }
    if (options?.method === 'PUT') {
      return save();
    }
    return ok({ readRestricted: false, editRestricted: false, people: [], inherited: null, ...restriction });
  });
  const onChange = vi.fn();
  const notifications = { danger: vi.fn(), success: vi.fn() };
  const toggleClose = vi.fn();
  render(WikiRestriction, {
    path: `${wiki}/pages/p/restriction`,
    peoplePath: `${wiki}/mentionable`,
    xfetch: xfetch as any,
    notifications: notifications as any,
    onChange,
    toggleClose,
  });

  return { xfetch, onChange, notifications, toggleClose };
}

describe('restricting a wiki page', () => {
  it('starts open to everyone, with no one to choose', async () => {
    setup();

    await expect.element(page.getByRole('radio', { name: 'Everyone who can open the wiki' })).toBeChecked();
    await expect.element(page.getByRole('radio', { name: 'Everyone who can read it' })).toBeChecked();
    await expect.element(page.getByTestId('wiki-restriction-people')).not.toBeInTheDocument();
  });

  it('saves who may read and who may change the page', async () => {
    const { xfetch, onChange, toggleClose } = setup();

    await page.getByRole('radio', { name: 'Only the people chosen below' }).first().click();
    await expect
      .element(page.getByText(/public link, and those of the pages below it, will stop working/))
      .toBeVisible();
    await page.getByRole('checkbox', { name: 'Let in Bob' }).click();
    await page.getByRole('checkbox', { name: 'Can change Bob' }).click();
    await page.getByTestId('wiki-restriction-save').click();

    await vi.waitFor(() => expect(toggleClose).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith(`${wiki}/pages/p/restriction`, {
      method: 'PUT',
      body: { readRestricted: true, editRestricted: false, people: [{ userId: 'u2', canEdit: true }] },
    });
    expect(onChange).toHaveBeenCalledWith(true);
  });

  it('shows what a page is already restricted to, and lifts it', async () => {
    const { xfetch, onChange } = setup({
      readRestricted: true,
      people: [{ userId: 'u1', name: 'Alice', canEdit: false }],
    });

    await expect.element(page.getByRole('checkbox', { name: 'Let in Alice' })).toBeChecked();
    await expect.element(page.getByRole('checkbox', { name: 'Let in Bob' })).not.toBeChecked();

    await page.getByRole('radio', { name: 'Everyone who can open the wiki' }).click();
    await page.getByTestId('wiki-restriction-save').click();

    await vi.waitFor(() => expect(onChange).toHaveBeenCalledWith(false));
    expect(xfetch).toHaveBeenLastCalledWith(`${wiki}/pages/p/restriction`, {
      method: 'PUT',
      body: { readRestricted: false, editRestricted: false, people: [] },
    });
  });

  it('keeps someone let in who can no longer be chosen', async () => {
    const { xfetch } = setup({
      editRestricted: true,
      people: [{ userId: 'gone', name: 'Zed', canEdit: true }],
    });

    await expect.element(page.getByRole('checkbox', { name: 'Let in Zed' })).toBeChecked();
    await page.getByTestId('wiki-restriction-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenLastCalledWith(`${wiki}/pages/p/restriction`, {
        method: 'PUT',
        body: { readRestricted: false, editRestricted: true, people: [{ userId: 'gone', canEdit: true }] },
      }),
    );
  });

  it('says that a restriction a page above sets is held to too', async () => {
    setup({ inherited: { id: 'top', title: 'Handbook' } });

    await expect.element(page.getByTestId('wiki-restriction-inherited')).toHaveTextContent('Handbook');
  });

  it('says restricting needs a subscription when it is refused', async () => {
    const { notifications, toggleClose } = setup({}, () => Promise.reject([new Error('no'), { status: 403 }]));

    await page.getByRole('radio', { name: 'Only the people chosen below' }).first().click();
    await page.getByTestId('wiki-restriction-save').click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('Restricting pages needs a subscription.'),
    );
    expect(toggleClose).not.toHaveBeenCalled();
  });
});
