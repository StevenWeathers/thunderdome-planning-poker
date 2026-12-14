import { render } from 'vitest-browser-svelte';
import { page as screen } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiTemplates from './WikiTemplates.svelte';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const notes = { id: 't', name: 'Retro notes' };

function setup(isAdmin: boolean) {
  const xfetch = vi.fn((path: string, options?: any) => {
    if (options) {
      return ok({});
    }
    return ok(path.endsWith('/t') ? { ...notes, format: 'rich', bodyHtml: '<p>x</p>' } : [notes]);
  });
  const onUse = vi.fn();
  render(WikiTemplates, {
    path: '/api/teams/1/wiki/templates',
    page: { id: 'p', title: 'Standup' },
    isAdmin,
    disabled: false,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    onUse,
  });
  return { xfetch, onUse };
}

describe('wiki page templates', () => {
  it('start a new page, and are only for admins to manage', async () => {
    const { onUse } = setup(false);

    await screen.getByRole('combobox', { name: 'New page from template' }).selectOptions('Retro notes');

    await vi.waitFor(() => expect(onUse).toHaveBeenCalledWith(expect.objectContaining({ bodyHtml: '<p>x</p>' })));
    expect(screen.getByTestId('wiki-templates').query()).toBeNull();
  });

  it('are saved from the page shown, and deleted once confirmed', async () => {
    const { xfetch } = setup(true);
    await screen.getByText('Templates', { exact: true }).click();

    await expect.element(screen.getByRole('textbox', { name: 'Template name' })).toHaveValue('Standup');
    await screen.getByRole('button', { name: 'Save this page as a template' }).click();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/templates', { body: { pageId: 'p', name: 'Standup' } });

    await screen.getByRole('button', { name: 'Delete template Retro notes' }).click();
    await screen.getByRole('button', { name: 'Delete', exact: true }).click();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/templates/t', { method: 'DELETE' });
  });
});
