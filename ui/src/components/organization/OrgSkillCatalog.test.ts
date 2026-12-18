import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import OrgSkillCatalog from './OrgSkillCatalog.svelte';

const skills = [
  { id: 's1', name: 'Go', category: 'Languages', status: 'active' },
  { id: 's2', name: 'Welding', category: '', status: 'pending', suggestedByName: 'Ada' },
];

function renderCatalog(isAdmin: boolean, respond = (_url: string, _options?: any): Promise<any> | null => null) {
  const xfetch = vi.fn(
    (url: string, options?: any) =>
      respond(url, options) ??
      Promise.resolve({ json: () => Promise.resolve({ data: { openCatalog: true, isAdmin, skills } }) }),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(OrgSkillCatalog, {
    props: { xfetch: xfetch as any, notifications: notifications as any, apiPrefix: '/api/organizations/o1' },
  });

  return { xfetch, notifications };
}

describe('OrgSkillCatalog', () => {
  it('lets members add a skill but not manage the catalog', async () => {
    renderCatalog(false);

    await expect.element(page.getByText('Welding')).toBeVisible();
    await expect.element(page.getByTestId('skill-add')).toBeVisible();
    await expect.element(page.getByTestId('skill-starter')).not.toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Approve: Welding' })).not.toBeInTheDocument();
  });

  it('approves a suggested skill', async () => {
    const { xfetch } = renderCatalog(true);

    await expect.element(page.getByText('Suggested by Ada')).toBeVisible();
    await page.getByRole('button', { name: 'Approve: Welding' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/skills/s2/approve', {
      method: 'POST',
      body: undefined,
    });
  });

  it('says when a name is taken', async () => {
    const { notifications } = renderCatalog(false, (_url, options) =>
      options?.method === 'POST'
        ? Promise.reject([
            new Error(),
            { status: 409, json: () => Promise.resolve({ error: 'DUPLICATE_ORGANIZATION_SKILL' }) },
          ])
        : null,
    );

    await page.getByTestId('skill-add').click();
    await page.getByRole('textbox', { name: 'Skill', exact: true }).fill('Go');
    await page.getByTestId('skill-save').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('That skill is already in the catalog.'));
  });

  it('filters by name or category', async () => {
    renderCatalog(false);

    await page.getByRole('textbox', { name: 'Search skills' }).fill('lang');

    await expect.element(page.getByText('Go', { exact: true })).toBeVisible();
    await expect.element(page.getByText('Welding')).not.toBeInTheDocument();
  });
});
