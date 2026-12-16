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
  it('start a decision record or a runbook from the templates every wiki has', async () => {
    const onDecision = vi.fn();
    const onRunbook = vi.fn();
    render(WikiTemplates, {
      path: '/api/teams/1/wiki/templates',
      page: null,
      isAdmin: false,
      disabled: false,
      xfetch: vi.fn(() => ok([])) as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      onUse: vi.fn(),
      onDecision,
      onRunbook,
    });

    await screen.getByTestId('wiki-template-select').selectOptions('Runbook');
    expect(onRunbook).toHaveBeenCalled();
    expect(onDecision).not.toHaveBeenCalled();
  });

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

  describe('editing', () => {
    const markdown = { ...notes, format: 'markdown', markdown: '# Hi', bodyHtml: '<h1>Hi</h1>' };

    function setupEdit(fail?: number) {
      const xfetch = vi.fn((path: string, options?: any) => {
        if (options?.method === 'PUT') {
          return fail ? Promise.reject([new Error('failed'), { status: fail }]) : ok({ id: 't', name: 'x' });
        }
        return ok(path.endsWith('/t') ? markdown : [notes]);
      });
      const notifications = { danger: vi.fn(), success: vi.fn() };
      render(WikiTemplates, {
        path: '/api/teams/1/wiki/templates',
        page: null,
        isAdmin: true,
        disabled: false,
        apiPrefix: '/api/teams/1',
        xfetch: xfetch as any,
        notifications: notifications as any,
        onUse: vi.fn(),
      });

      return { xfetch, notifications };
    }

    async function open() {
      await screen.getByText('Templates', { exact: true }).click();
      await screen.getByRole('button', { name: 'Edit template Retro notes' }).click();
    }

    it('changes the name and the body, written as the template was', async () => {
      const { xfetch, notifications } = setupEdit();
      await open();

      await expect.element(screen.getByRole('textbox', { name: 'Template name' })).toHaveValue('Retro notes');
      await expect.element(screen.getByTestId('wiki-markdown')).toHaveValue('# Hi');
      await screen.getByRole('textbox', { name: 'Template name' }).fill('Retro');
      await screen.getByTestId('wiki-markdown').fill('# Hello');
      await screen.getByTestId('wiki-template-edit-save').click();

      await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Template saved.'));
      expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/templates/t', {
        method: 'PUT',
        body: { name: 'Retro', format: 'markdown', bodyHtml: '', markdown: '# Hello' },
      });
      // the list is read again, and the dialog is gone
      await expect.element(screen.getByTestId('wiki-template-edit-save')).not.toBeInTheDocument();
    });

    it('keeps the dialog open and says why when the name is taken', async () => {
      const { notifications } = setupEdit(409);
      await open();

      await screen.getByTestId('wiki-template-edit-save').click();

      await vi.waitFor(() =>
        expect(notifications.danger).toHaveBeenCalledWith('A template with that name already exists.'),
      );
      await expect.element(screen.getByTestId('wiki-template-edit-save')).toBeVisible();
    });

    it('says when it could not be saved', async () => {
      const { notifications } = setupEdit(500);
      await open();

      await screen.getByTestId('wiki-template-edit-save').click();

      await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't save the template."));
    });
  });

  it('offer a decision record in every wiki, whatever templates it has', async () => {
    const onDecision = vi.fn();
    render(WikiTemplates, {
      path: '/api/teams/1/wiki/templates',
      page: null,
      isAdmin: false,
      disabled: false,
      xfetch: vi.fn(() => ok([])) as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      onUse: vi.fn(),
      onDecision,
    });

    await screen.getByRole('combobox', { name: 'New page from template' }).selectOptions('Decision record (ADR)');

    expect(onDecision).toHaveBeenCalledTimes(1);
  });
});
