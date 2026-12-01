import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import ProjectSettings from './ProjectSettings.svelte';

function setup(canManage: boolean, paid?: boolean) {
  user.create({ id: 'u1', name: 'Admin', rank: 'REGISTERED' } as any);
  const xfetch = vi.fn((_url: string, _options?: { method?: string; body?: unknown }) =>
    Promise.resolve(
      new Response(
        JSON.stringify({
          data: { id: 'p1', projectKey: 'APP', name: 'Mobile', description: '', departmentId: 'd1', isPublic: true },
          meta: { canManage, paid, organization: { id: 'o1', name: 'Acme', canView: true } },
        }),
      ),
    ),
  );
  const router = { route: vi.fn() };
  render(ProjectSettings, {
    xfetch,
    router,
    notifications: {
      show: vi.fn(),
      success: vi.fn(),
      danger: vi.fn(),
      warning: vi.fn(),
      info: vi.fn(),
      removeToast: vi.fn(),
    },
    projectId: 'p1',
  });

  return { xfetch, router };
}

const departmentProject = '/api/organizations/o1/departments/d1/projects/p1';

describe('ProjectSettings', () => {
  it('saves through the owner of the project', async () => {
    const { xfetch } = setup(true);

    await page.getByRole('button', { name: 'Update Project' }).click();

    expect(xfetch).toHaveBeenCalledWith(departmentProject, expect.objectContaining({ method: 'PUT' }));
    expect(page.getByRole('dialog').query()).toBeNull();
  });

  it('leads to importing issues from Jira', async () => {
    setup(true);

    await expect.element(page.getByTestId('project-import-link')).toHaveAttribute('href', '/projects/p1/import');
  });

  it('says a subscription is needed, instead of leading to the import, when the owner has none', async () => {
    setup(true, false);

    await expect.element(page.getByTestId('project-import-card')).toHaveTextContent('Subscribe now');
    expect(page.getByTestId('project-import-link').query()).toBeNull();
  });

  it('deletes after confirming', async () => {
    const { xfetch, router } = setup(true);

    await page.getByTestId('project-delete').click();
    expect(xfetch).not.toHaveBeenCalledWith(departmentProject, { method: 'DELETE' });
    await page.getByRole('dialog').getByRole('button', { name: 'Remove Project' }).click();

    expect(xfetch).toHaveBeenCalledWith(departmentProject, { method: 'DELETE' });
    await vi.waitFor(() => expect(router.route).toHaveBeenCalled());
  });

  it('sends away someone who cannot manage the project', async () => {
    const { router } = setup(false);

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith(expect.stringContaining('/projects/p1')));
    expect(page.getByTestId('project-settings-form').query()).toBeNull();
  });
});
