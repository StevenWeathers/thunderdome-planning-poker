import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import NavUserMenu from './NavUserMenu.svelte';
import { user } from '../../stores';

async function setup(rank: string, currentPage = '') {
  user.create({ id: 'u1', name: 'Sam', rank } as any);
  const router = { route: vi.fn() };
  render(NavUserMenu, {
    currentPage,
    router,
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    xfetch: vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: {} }) } as Response)),
  });
  await userEvent.click(page.getByRole('button', { name: 'Account' }));

  return { router };
}

describe('NavUserMenu', () => {
  afterEach(() => user.delete());

  it('gathers feedback and development under My Growth', async () => {
    const { router } = await setup('REGISTERED');

    for (const gone of ['Shoutouts', 'Private feedback', '1:1s', 'Competencies', 'Growth', 'My goals']) {
      expect(page.getByRole('button', { name: gone, exact: true }).query()).toBeNull();
    }
    await userEvent.click(page.getByTestId('my-growth-link'));
    expect(router.route).toHaveBeenCalledWith('/my-growth', true);
  });

  it.each(['GUEST', 'PRIVATE'])('offers it to no %s user', async rank => {
    await setup(rank);

    await expect.element(page.getByTestId('userprofile-link')).toBeVisible();
    expect(page.getByTestId('my-growth-link').query()).toBeNull();
  });

  it.each(['my-growth', 'shoutouts', 'private-feedback', 'one-on-ones', 'goals', 'growth', 'competencies'])(
    'marks My Growth as current on the %s page',
    async currentPage => {
      await setup('REGISTERED', currentPage);

      await expect.element(page.getByTestId('my-growth-link')).toHaveAttribute('aria-current', 'page');
    },
  );

  it('leaves it unmarked elsewhere', async () => {
    await setup('REGISTERED', 'profile');

    await expect.element(page.getByTestId('my-growth-link')).not.toHaveAttribute('aria-current');
  });
});
