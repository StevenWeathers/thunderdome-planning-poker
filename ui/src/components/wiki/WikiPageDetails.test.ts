import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiPageDetails from './WikiPageDetails.svelte';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const wikiPage: any = {
  id: 'p1',
  parentId: null,
  title: 'Runbook',
  position: 0,
  icon: '',
  labels: [{ id: 'l1', name: 'ops' }],
  ownerId: 'u1',
  ownerName: 'Ada',
  reviewBy: '',
};

function setup(isAdmin = false, canSetOwner = true) {
  const xfetch = vi.fn((path: string, options?: any) => {
    if (path.endsWith('/mentionable')) {
      return ok([
        { id: 'u1', name: 'Ada' },
        { id: 'u2', name: 'Grace' },
      ]);
    }
    if (path.endsWith('/labels') && options?.method === 'POST') {
      return ok({ id: 'l3', name: options.body.name });
    }
    return ok({});
  });
  const onSaved = vi.fn();
  render(WikiPageDetails, {
    apiPrefix: '/api/teams/t1',
    page: wikiPage,
    labels: [
      { id: 'l1', name: 'ops' },
      { id: 'l2', name: 'howto' },
    ],
    isAdmin,
    canSetOwner,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    onSaved,
    onClose: vi.fn(),
  });
  return { xfetch, onSaved };
}

describe('the details of a wiki page', () => {
  it('leaves the owner to the owner and admins', async () => {
    const { xfetch } = setup(false, false);

    await expect.element(page.getByLabelText('Owner')).toBeDisabled();
    await expect.element(page.getByText('Only the owner or an admin can change the owner.')).toBeVisible();
    await page.getByRole('button', { name: 'Save' }).click();
    expect(xfetch).not.toHaveBeenCalledWith(expect.stringContaining('/owner'), expect.anything());
  });

  it('saves the labels, owner and review date that changed', async () => {
    const { xfetch, onSaved } = setup();

    await expect.element(page.getByRole('checkbox', { name: 'ops' })).toBeChecked();
    await page.getByRole('checkbox', { name: 'howto' }).click();
    await page.getByLabelText('Owner').selectOptions('u2');
    await page.getByLabelText('Review by').fill('2099-01-31');
    await page.getByRole('button', { name: 'Save' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/wiki/pages/p1/labels', {
      method: 'PUT',
      body: { labelIds: ['l1', 'l2'] },
    });
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/wiki/pages/p1/owner', {
      method: 'PUT',
      body: { ownerId: 'u2' },
    });
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/wiki/pages/p1/review', {
      method: 'PUT',
      body: { reviewBy: '2099-01-31' },
    });
    const saved = onSaved.mock.calls[0][0];
    expect(saved.ownerName).toBe('Grace');
    expect(saved.reviewOverdue).toBe(false);
    expect(saved.labels.map((label: any) => label.name)).toEqual(['ops', 'howto']);
  });

  it('sends nothing for what did not change', async () => {
    const { xfetch } = setup();

    await page.getByRole('button', { name: 'Save' }).click();

    expect(xfetch.mock.calls.filter(([, options]) => options?.method === 'PUT')).toHaveLength(0);
  });

  it('adds a label of the wiki and chooses it', async () => {
    const { xfetch } = setup();

    await page.getByLabelText('New label').fill('policy');
    await page.getByRole('button', { name: 'Add label' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/wiki/labels', { method: 'POST', body: { name: 'policy' } });
    await expect.element(page.getByRole('checkbox', { name: 'policy' })).toBeChecked();
  });

  it('lets only admins rename and remove labels', async () => {
    setup(false);
    await expect.element(page.getByRole('button', { name: 'Rename' })).not.toBeInTheDocument();
  });

  it('offers admins to rename and remove labels', async () => {
    setup(true);
    await expect.element(page.getByRole('button', { name: 'Rename' }).first()).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Delete' }).first()).toBeVisible();
  });
});
