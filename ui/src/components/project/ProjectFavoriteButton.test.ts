import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectFavoriteButton from './ProjectFavoriteButton.svelte';

function setup(props: { favorite?: boolean; fail?: boolean } = {}) {
  const xfetch = vi.fn((_: string, options?: { method?: string }) => {
    if (props.fail && options?.method) {
      return Promise.reject([new Error('fail'), { status: 500 }]);
    }
    return Promise.resolve({ json: () => Promise.resolve({ data: { favorite: true } }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  render(ProjectFavoriteButton, {
    xfetch,
    notifications,
    projectId: 'p1',
    projectName: 'Web checkout',
    favorite: props.favorite,
    onChange,
  });
  return { xfetch, notifications, onChange };
}

describe('ProjectFavoriteButton', () => {
  it('marks a project as a favorite', async () => {
    const { xfetch, onChange } = setup({ favorite: false });

    await page.getByRole('button', { name: 'Add Web checkout to favorites' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/favorite', { method: 'PUT' });
    await expect
      .element(page.getByRole('button', { name: 'Remove Web checkout from favorites' }))
      .toHaveAttribute('aria-pressed', 'true');
    expect(onChange).toHaveBeenCalledWith(true);
  });

  it('removes a favorite', async () => {
    const { xfetch, onChange } = setup({ favorite: true });

    await page.getByRole('button', { name: 'Remove Web checkout from favorites' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/favorite', { method: 'DELETE' });
    await expect.element(page.getByRole('button', { name: 'Add Web checkout to favorites' })).toBeVisible();
    expect(onChange).toHaveBeenCalledWith(false);
  });

  it('asks whether it is one when the list did not say', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByRole('button', { name: 'Remove Web checkout from favorites' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/favorite');
  });

  it('keeps the state and says so when saving fails', async () => {
    const { notifications, onChange } = setup({ favorite: false, fail: true });

    await page.getByRole('button', { name: 'Add Web checkout to favorites' }).click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    await expect.element(page.getByRole('button', { name: 'Add Web checkout to favorites' })).toBeVisible();
    expect(onChange).not.toHaveBeenCalled();
  });
});
