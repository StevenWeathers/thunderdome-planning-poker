import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectWorkItemSettings from './ProjectWorkItemSettings.svelte';

const entry = {
  id: 'review',
  name: 'QA Review',
  key: 'qa-review',
  description: '',
  color: '',
  sortOrder: 40,
  category: 'in_progress',
  hierarchyLevel: 1,
  isGlobal: false,
  inherited: false,
  hidden: false,
  hiddenByParent: false,
};

function setup(paid: boolean) {
  const xfetch = vi.fn((url: string) => {
    const data = url.endsWith('/item-workflow') ? [] : { types: [], statuses: [entry], priorities: [] };

    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectWorkItemSettings, { xfetch, notifications, projectId: 'p1', paid });

  return { xfetch };
}

describe('ProjectWorkItemSettings', () => {
  it("manages the project's own lookups and workflow", async () => {
    const { xfetch } = setup(true);

    await expect.element(page.getByText('QA Review', { exact: true })).toBeVisible();
    await expect.element(page.getByTestId('item-statuses-create')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-lookups');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-workflow');
  });

  it('asks for a subscription without one, and loads nothing', async () => {
    const { xfetch } = setup(false);

    await expect.element(page.getByText('Customize your work item types, statuses and priorities.')).toBeVisible();
    expect(xfetch).not.toHaveBeenCalled();
  });
});
