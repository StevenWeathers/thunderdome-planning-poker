import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectIntakeForms from './ProjectIntakeForms.svelte';

function setup(templates: object[]) {
  const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: templates }) } as Response));
  render(ProjectIntakeForms, { projectId: 'p1', xfetch, notifications: { danger: vi.fn(), success: vi.fn() } as any });
}

describe('ProjectIntakeForms', () => {
  it('lists the templates that are forms, each with a link', async () => {
    setup([
      { id: 't1', name: 'Report a bug', isForm: true },
      { id: 't2', name: 'Plain template', isForm: false },
    ]);

    await expect.element(page.getByTestId('item-form-entry')).toHaveTextContent('Report a bug');
    await expect.element(page.getByTestId('item-form-entry')).toHaveAttribute('href', '/projects/p1/forms/t1');
    expect(page.getByText('Plain template').query()).toBeNull();
  });

  it('shows nothing when there are no forms', async () => {
    setup([{ id: 't2', name: 'Plain template', isForm: false }]);

    await vi.waitFor(() => expect(page.getByTestId('item-forms').query()).toBeNull());
  });
});
