import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Storage from './Storage.svelte';
import { user } from '../../stores';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();
  return { ...config, AppConfig: { ...config.AppConfig, OrganizationsEnabled: true } };
});

const byKind = (overrides: Record<string, number> = {}) => ({
  project_image: 0,
  wiki_image: 0,
  wiki_file: 0,
  item_attachment: 0,
  story_attachment: 0,
  risk_attachment: 0,
  test_attachment: 0,
  poker_image: 0,
  entity_logo: 0,
  user_avatar: 0,
  ...overrides,
});

const respond = (data: unknown, count = 0) =>
  Promise.resolve({ json: () => Promise.resolve({ data, meta: { count } }) });

function setup(fail = false) {
  const xfetch = vi.fn((url: string) => {
    if (fail) return Promise.reject([new Error('boom'), { status: 500 }]);
    if (url.startsWith('/api/admin/storage/owners')) {
      const type = new URL(url, 'http://localhost').searchParams.get('type');
      return respond(
        [{ id: 'o1', name: `Acme ${type}`, totalBytes: 3 << 20, byKind: byKind({ wiki_file: 3 << 20 }) }],
        60,
      );
    }
    if (url.startsWith('/api/admin/storage/limits')) {
      return respond(
        [
          {
            type: 'project',
            id: 'p1',
            name: 'Rocket',
            measure: 'images',
            usedBytes: 90 << 20,
            limitBytes: 100 << 20,
            percent: 90,
            nearLimit: true,
          },
          {
            type: 'department',
            id: 'd1',
            organizationId: 'o1',
            name: 'Design',
            measure: 'attachments',
            usedBytes: 1 << 20,
            limitBytes: 100 << 20,
            percent: 1,
            nearLimit: false,
          },
        ],
        2,
      );
    }
    return respond({ totalBytes: 5 << 20, byKind: byKind({ user_avatar: 5 << 20 }) });
  });
  const notifications = { danger: vi.fn(), success: vi.fn() };
  const router = { route: vi.fn() };

  render(Storage, { xfetch, router, notifications } as any);

  return { xfetch, notifications, router };
}

const lastOwnersURL = (xfetch: ReturnType<typeof setup>['xfetch']) =>
  xfetch.mock.calls.map(c => c[0]).findLast(url => url.startsWith('/api/admin/storage/owners'));

describe('Admin storage page', () => {
  beforeEach(() => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
  });

  it('shows totals by kind, the largest owners and use of limits', async () => {
    setup();

    await expect.element(page.getByTestId('storage-kind-user_avatar')).toHaveTextContent('5 MB');
    await expect.element(page.getByTestId('storage-total')).toHaveTextContent('5 MB');
    await expect
      .element(page.getByRole('link', { name: 'Acme organization' }))
      .toHaveAttribute('href', expect.stringContaining('/admin/organizations/o1'));
    await expect
      .element(page.getByRole('link', { name: 'Design' }))
      .toHaveAttribute('href', expect.stringContaining('/admin/organizations/o1/department/d1'));
    await expect.element(page.getByTestId('storage-limit-p1-images')).toHaveTextContent('90%');
    await expect.element(page.getByTestId('storage-limit-p1-images')).toHaveTextContent('Near limit');
    await expect.element(page.getByTestId('storage-limit-d1-attachments')).not.toHaveTextContent('Near limit');
  });

  it('asks for another type of owner and another order', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByRole('link', { name: 'Acme organization' })).toBeInTheDocument();

    await page.getByRole('button', { name: 'Users', exact: true }).click();
    await expect.element(page.getByRole('link', { name: 'Acme user' })).toBeInTheDocument();
    expect(lastOwnersURL(xfetch)).toContain('type=user&sort=total&order=desc');

    await page.getByRole('button', { name: 'Sort by Wiki files' }).click();
    await expect.poll(() => lastOwnersURL(xfetch)).toContain('sort=wiki_file&order=desc');

    await page.getByRole('button', { name: 'Sort by Wiki files' }).click();
    await expect.poll(() => lastOwnersURL(xfetch)).toContain('sort=wiki_file&order=asc');

    await page.getByRole('button', { name: 'Sort by Name' }).click();
    await expect.poll(() => lastOwnersURL(xfetch)).toContain('sort=name&order=asc');
  });

  it('pages the owners', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByRole('link', { name: 'Acme organization' })).toBeInTheDocument();

    await page.getByRole('button', { name: '2', exact: true }).click();

    await expect.poll(() => lastOwnersURL(xfetch)).toContain('limit=25&offset=25');
  });

  it('says when the report cannot be read', async () => {
    const { notifications } = setup(true);

    await expect.poll(() => notifications.danger.mock.calls.length).toBeGreaterThan(0);
  });

  it('is only for admins', () => {
    user.create({ id: 'user-id', name: 'User', rank: 'REGISTERED' } as any);
    const { router, xfetch } = setup();

    expect(router.route).toHaveBeenCalled();
    expect(xfetch).not.toHaveBeenCalledWith('/api/admin/storage');
  });
});
