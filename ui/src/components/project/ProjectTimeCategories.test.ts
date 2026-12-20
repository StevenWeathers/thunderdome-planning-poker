import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectTimeCategories from './ProjectTimeCategories.svelte';

const base = '/api/projects/p1/time-categories';

const category = (id: string, name: string, entryCount = 0, extra: object = {}) => ({
  id,
  name,
  color: 'gray',
  sortOrder: 1,
  archived: false,
  entryCount,
  ...extra,
});

function setup(options: { categories?: object[]; failWith?: string } = {}) {
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (options.failWith && init?.method) {
      return Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: options.failWith }) }]);
    }
    if (url.startsWith(base) && !init?.method) {
      return reply(options.categories ?? []);
    }

    return reply(category('c1', 'Standup'));
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectTimeCategories, { xfetch, notifications, projectId: 'p1' });

  return { xfetch, notifications };
}

describe('ProjectTimeCategories', () => {
  it('says there are none and offers to add one', async () => {
    setup();

    await expect.element(page.getByText('There are no time categories yet.')).toBeVisible();
    await expect.element(page.getByTestId('project-time-category-add')).toBeVisible();
  });

  it('lists each category with its entries and marks the archived ones', async () => {
    const { xfetch } = setup({
      categories: [category('c1', 'Standup', 2, { color: 'blue' }), category('c2', 'Old', 1, { archived: true })],
    });

    await expect.element(page.getByTestId('project-time-category-name').first()).toHaveTextContent('Standup');
    await expect.element(page.getByTestId('project-time-category-name').first()).toHaveClass(/bg-blue-100/);
    await expect.element(page.getByTestId('project-time-category-count').first()).toHaveTextContent('2 entries');
    await expect.element(page.getByTestId('project-time-category-count').nth(1)).toHaveTextContent('1 entry');
    await expect.element(page.getByTestId('project-time-category-archived')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(`${base}?archived=true`);
  });

  it('adds a category with a color', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('project-time-category-add').click();
    await page.getByLabelText('Category name').fill('Support rota');
    await userEvent.selectOptions(page.getByLabelText('Color'), 'red');
    await page.getByTestId('project-time-category-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, {
        method: 'POST',
        body: { name: 'Support rota', color: 'red', sortOrder: 0, archived: false },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Category saved.'));
  });

  it("can't save without a name", async () => {
    setup();

    await page.getByTestId('project-time-category-add').click();

    await expect.element(page.getByTestId('project-time-category-save')).toBeDisabled();
  });

  it('archives a category', async () => {
    const { xfetch } = setup({ categories: [category('c1', 'Standup', 2)] });

    await page.getByTestId('project-time-category-edit').click();
    await page.getByTestId('project-time-category-archive').click();
    await page.getByTestId('project-time-category-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}/c1`, {
        method: 'PUT',
        body: { name: 'Standup', color: 'gray', sortOrder: 1, archived: true },
      }),
    );
  });

  it('says why a name is refused', async () => {
    const { notifications } = setup({ failWith: 'TIME_CATEGORY_DUPLICATE' });

    await page.getByTestId('project-time-category-add').click();
    await page.getByLabelText('Category name').fill('Standup');
    await page.getByTestId('project-time-category-save').click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('A category with that name already exists.'),
    );
  });

  it('asks before deleting and says one with time is archived instead', async () => {
    const { xfetch } = setup({ categories: [category('c1', 'Standup', 2)] });

    await page.getByTestId('project-time-category-delete').click();

    await expect.element(page.getByText(/has time logged against it, so it can't be deleted/)).toBeVisible();
    await page.getByRole('button', { name: 'Delete' }).last().click();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/c1`, { method: 'DELETE' }));
  });
});
