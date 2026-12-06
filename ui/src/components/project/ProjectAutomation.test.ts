import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectAutomation from './ProjectAutomation.svelte';

const url = '/api/projects/p1/automation';

const off = { archiveDoneAfterDays: null, closeParentWhenDone: false, defaultAssigneeId: '' };

function setup(options: { automation?: object; failWith?: string } = {}) {
  const xfetch = vi.fn((path: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (init?.method === 'PUT') {
      if (options.failWith) {
        return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: options.failWith }) }]);
      }
      return reply(init.body);
    }
    if (path === url) return reply(options.automation ?? off);
    if (path.endsWith('/assignable-users')) {
      return reply([
        { id: 'u1', name: 'Sam' },
        { id: 'u2', name: 'Alex' },
      ]);
    }
    return reply(null);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectAutomation, { xfetch, notifications, projectId: 'p1' });

  return { xfetch, notifications };
}

describe('ProjectAutomation', () => {
  it('starts with everything off', async () => {
    setup();

    await expect.element(page.getByTestId('automation-archive')).not.toBeChecked();
    await expect.element(page.getByTestId('automation-close-parent')).not.toBeChecked();
    await expect.element(page.getByTestId('automation-assignee')).toHaveValue('');
    expect(page.getByTestId('automation-days').query()).toBeNull();
  });

  it('shows what the project is set to', async () => {
    setup({ automation: { archiveDoneAfterDays: 14, closeParentWhenDone: true, defaultAssigneeId: 'u2' } });

    await expect.element(page.getByTestId('automation-archive')).toBeChecked();
    await expect.element(page.getByTestId('automation-days')).toHaveValue(14);
    await expect.element(page.getByTestId('automation-close-parent')).toBeChecked();
    await expect.element(page.getByTestId('automation-assignee')).toHaveValue('u2');
  });

  it('saves what was chosen', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('automation-archive').click();
    await page.getByTestId('automation-days').fill('45');
    await page.getByTestId('automation-close-parent').click();
    await userEvent.selectOptions(page.getByTestId('automation-assignee'), 'u1');
    await page.getByTestId('automation-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url, {
        method: 'PUT',
        body: { archiveDoneAfterDays: 45, closeParentWhenDone: true, defaultAssigneeId: 'u1' },
      }),
    );
    expect(notifications.success).toHaveBeenCalledWith('The automation was saved');
  });

  it('turns archiving off by sending no days', async () => {
    const { xfetch } = setup({ automation: { ...off, archiveDoneAfterDays: 30 } });

    await page.getByTestId('automation-archive').click();
    await page.getByTestId('automation-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        url,
        expect.objectContaining({ body: expect.objectContaining({ archiveDoneAfterDays: null }) }),
      ),
    );
  });

  it('keeps days that are out of range from being saved', async () => {
    setup({ automation: { ...off, archiveDoneAfterDays: 30 } });

    await page.getByTestId('automation-days').fill('400');
    await expect.element(page.getByTestId('automation-save')).toBeDisabled();
    await page.getByTestId('automation-days').fill('0');
    await expect.element(page.getByTestId('automation-save')).toBeDisabled();
    await page.getByTestId('automation-days').fill('365');
    await expect.element(page.getByTestId('automation-save')).toBeEnabled();
  });

  it('says when the person cannot be assigned', async () => {
    const { notifications } = setup({ failWith: 'AUTOMATION_INVALID' });

    await page.getByTestId('automation-save').click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith("That person can't be assigned to this project's work"),
    );
  });
});
