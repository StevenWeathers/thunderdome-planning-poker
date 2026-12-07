import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectLabels from './ProjectLabels.svelte';

const base = '/api/projects/p1/labels';

const label = (id: string, name: string, itemCount: number, color = 'gray') => ({
  id,
  name,
  color,
  itemCount,
  createdAt: '',
});

function setup(options: { labels?: object[]; failWith?: string } = {}) {
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (options.failWith && init?.method) {
      return Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: options.failWith }) }]);
    }
    if (url === base && !init?.method) {
      return reply(options.labels ?? []);
    }

    return reply(label('l1', 'bug', 0));
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectLabels, { xfetch, notifications, projectId: 'p1' });

  return { xfetch, notifications };
}

describe('ProjectLabels', () => {
  it('says there are none and offers to add one', async () => {
    setup();

    await expect.element(page.getByText('There are no labels yet.')).toBeVisible();
    await expect.element(page.getByTestId('project-label-add')).toBeVisible();
  });

  it('lists each label with how many work items have it', async () => {
    setup({ labels: [label('l1', 'bug', 2, 'red'), label('l2', 'ui', 1)] });

    await expect.element(page.getByTestId('project-label-name').first()).toHaveTextContent('bug');
    await expect.element(page.getByTestId('project-label-count').first()).toHaveTextContent('2 work items');
    await expect.element(page.getByTestId('project-label-count').nth(1)).toHaveTextContent('1 work item');
    await expect.element(page.getByTestId('project-label-name').first()).toHaveClass(/bg-red-100/);
  });

  it('adds a label with a color', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('project-label-add').click();
    await page.getByLabelText('Label name').fill('Tech debt');
    await userEvent.selectOptions(page.getByLabelText('Color'), 'blue');
    await page.getByTestId('project-label-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, { method: 'POST', body: { name: 'Tech debt', color: 'blue' } }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('The label was saved'));
  });

  it('renames a label', async () => {
    const { xfetch } = setup({ labels: [label('l1', 'bug', 2)] });

    await page.getByTestId('project-label-edit').click();
    await page.getByLabelText('Label name').fill('defect');
    await page.getByTestId('project-label-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}/l1`, { method: 'PUT', body: { name: 'defect', color: 'gray' } }),
    );
  });

  it('says when the name is taken', async () => {
    const { notifications } = setup({ labels: [label('l1', 'bug', 2)], failWith: 'PROJECT_LABEL_EXISTS' });

    await page.getByTestId('project-label-edit').click();
    await page.getByLabelText('Label name').fill('ui');
    await page.getByTestId('project-label-save').click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('The project already has a label with that name'),
    );
  });

  it('merges the chosen labels into one', async () => {
    const { xfetch, notifications } = setup({
      labels: [label('l1', 'bug', 2), label('l2', 'defect', 1), label('l3', 'ui', 4)],
    });

    await page.getByTestId('project-label-merge').first().click();
    await expect.element(page.getByText('Merge labels into bug')).toBeVisible();
    expect(page.getByTestId('project-label-merge-save').element()).toHaveProperty('disabled', true);
    await page.getByLabelText('defect (1)').click();
    await page.getByTestId('project-label-merge-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}/l1/merge`, { method: 'POST', body: { sourceIds: ['l2'] } }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('The labels were merged'));
  });

  it('asks before deleting, saying how many work items lose it', async () => {
    const { xfetch } = setup({ labels: [label('l1', 'bug', 2)] });

    await page.getByTestId('project-label-delete').click();
    await expect
      .element(page.getByText('Delete the label bug? It is taken off the 2 work items that have it.'))
      .toBeVisible();
    await page.getByRole('button', { name: 'Delete' }).last().click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/l1`, { method: 'DELETE' }));
  });
});
