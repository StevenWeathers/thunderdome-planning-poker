import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiTransfer from './WikiTransfer.svelte';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const team = {
  kind: 'team',
  id: 't1',
  name: 'Platform',
  departmentId: '',
  organizationId: '',
  apiPrefix: '/api/teams/t1',
  wikiPath: '/team/t1/wiki',
};
const org = { ...team, kind: 'organization', id: 'o1', name: 'Acme', apiPrefix: '/api/organizations/o1' };

function setup(targets: unknown[], props: Record<string, unknown> = {}) {
  const xfetch = vi.fn((path: string) =>
    path.endsWith('/transfer-targets')
      ? ok(targets)
      : ok([
          { id: 'a', parentId: null, title: 'Handbook', position: 0, icon: '' },
          { id: 'b', parentId: 'a', title: 'Onboarding', position: 0, icon: '' },
        ]),
  );
  const onTransfer = vi.fn();
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(WikiTransfer, {
    apiPrefix: '/api/projects/p1',
    hasChildren: true,
    saving: false,
    xfetch: xfetch as any,
    notifications: notifications as any,
    onTransfer,
    onClose: vi.fn(),
    ...props,
  });

  return { xfetch, onTransfer, notifications };
}

describe('sending a wiki page to another wiki', () => {
  it('says so when there is no wiki to send it to', async () => {
    setup([]);

    await expect.element(page.getByTestId('wiki-transfer-none')).toBeVisible();
    await expect.element(page.getByTestId('wiki-transfer-submit')).toBeDisabled();
  });

  it('clones to the top of the one wiki there is, warning that more people can read it', async () => {
    const { onTransfer } = setup([team]);

    await expect.element(page.getByTestId('wiki-transfer-wider')).toBeVisible();
    await expect.element(page.getByText('Onboarding')).toBeVisible();
    await page.getByTestId('wiki-transfer-submit').click();

    expect(onTransfer).toHaveBeenCalledWith({ target: team, parentId: null, move: false, includeChildren: false });
  });

  it('moves under a page, taking those below it, with no warning when fewer can read it', async () => {
    const { onTransfer } = setup([team, org], { apiPrefix: '/api/organizations/o1' });

    await page.getByRole('button', { name: /Platform/ }).click();
    await expect.element(page.getByText('Handbook')).toBeVisible();
    await expect.element(page.getByTestId('wiki-transfer-wider')).not.toBeInTheDocument();
    await page.getByRole('button', { name: 'Handbook' }).click();
    await page.getByTestId('wiki-transfer-move').click();
    await page.getByTestId('wiki-transfer-submit').click();

    expect(onTransfer).toHaveBeenCalledWith({ target: team, parentId: 'a', move: true, includeChildren: true });
  });
});
