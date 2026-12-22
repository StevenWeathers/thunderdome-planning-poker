import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { user } from '../../stores';
import ProjectSettings from './ProjectSettings.svelte';

function setup(canManage: boolean, paid?: boolean, archivedAt: string | null = null, disabledFeatures?: string[]) {
  user.create({ id: 'u1', name: 'Admin', rank: 'REGISTERED' } as any);
  const xfetch = vi.fn((url: string, _options?: { method?: string; body?: unknown }) => {
    if (url.endsWith('/item-lookups')) {
      return Promise.resolve(new Response(JSON.stringify({ data: { types: [], statuses: [], priorities: [] } })));
    }
    if (url.endsWith('/item-workflow')) {
      return Promise.resolve(new Response(JSON.stringify({ data: [] })));
    }

    return Promise.resolve(
      new Response(
        JSON.stringify({
          data: { id: 'p1', projectKey: 'APP', name: 'Mobile', description: '', departmentId: 'd1', isPublic: true },
          meta: {
            canManage,
            paid,
            archivedAt,
            disabledFeatures,
            organization: { id: 'o1', name: 'Acme', canView: true },
          },
        }),
      ),
    );
  });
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
  beforeEach(() => {
    // an earlier test's group is kept in the address
    window.history.replaceState(null, '', window.location.pathname);
  });

  const openGroup = (id: string) => userEvent.click(page.getByTestId(`settings-group-${id}`));

  it('sets the sprint length, or the cycle length where sprints run as cycles', async () => {
    setup(true, undefined, null, ['cycles']);

    await expect.element(page.getByLabelText('Sprint length in weeks')).toHaveValue(2);
    expect(page.getByTestId('cycle-settings').query()).toBeNull();
  });

  it('has no sprint length for a project with cycles', async () => {
    setup(true, undefined, null, []);

    await expect.element(page.getByLabelText('Cycle length in weeks')).toHaveValue(6);
    expect(page.getByTestId('sprint-settings').query()).toBeNull();
  });

  it('shows one group at a time, the first to begin with, and keeps the chosen one in the address', async () => {
    setup(true);

    await expect.element(page.getByTestId('project-settings-form')).toBeVisible();
    expect(page.getByTestId('project-import-card').query()).toBeNull();
    await expect.element(page.getByTestId('settings-group-general')).toHaveAttribute('aria-current', 'page');

    await openGroup('data');
    await expect.element(page.getByTestId('project-import-card')).toBeVisible();
    expect(page.getByTestId('project-settings-form').query()).toBeNull();
    expect(window.location.search).toContain('settings=data');
  });

  it('opens the group the address names', async () => {
    window.history.replaceState(null, '', '?settings=work-items');
    const { xfetch } = setup(true, true);

    await expect.element(page.getByTestId('project-work-item-settings')).toBeVisible();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-lookups'));
    expect(page.getByTestId('project-settings-form').query()).toBeNull();
  });

  it('keeps time categories and ceremonies on the Time tab, not with work items', async () => {
    setup(true);

    await openGroup('work-items');
    await expect.element(page.getByTestId('project-work-item-settings')).toBeVisible();
    expect(page.getByTestId('project-time-categories').query()).toBeNull();
    expect(page.getByTestId('project-ceremonies').query()).toBeNull();

    await openGroup('time');
    await expect.element(page.getByTestId('project-time-categories')).toBeInTheDocument();
    await expect.element(page.getByTestId('project-ceremonies')).toBeInTheDocument();
    expect(window.location.search).toContain('settings=time');
  });

  it('archives the project through its owner once confirmed', async () => {
    const { xfetch } = setup(true);

    await page.getByTestId('project-archive').click();
    expect(xfetch).not.toHaveBeenCalledWith(`${departmentProject}/archive`, expect.anything());
    await page.getByRole('dialog').getByRole('button', { name: 'Archive project' }).click();

    expect(xfetch).toHaveBeenCalledWith(`${departmentProject}/archive`, { method: 'PUT' });
  });

  it('restores an archived project straight away', async () => {
    const { xfetch } = setup(true, undefined, '2027-01-02T10:00:00Z');

    await page.getByTestId('project-restore').click();

    expect(xfetch).toHaveBeenCalledWith(`${departmentProject}/archive`, { method: 'DELETE' });
    expect(page.getByTestId('project-archive').query()).toBeNull();
  });

  it('saves through the owner of the project', async () => {
    const { xfetch } = setup(true);

    await page.getByRole('button', { name: 'Update Project' }).click();

    expect(xfetch).toHaveBeenCalledWith(departmentProject, expect.objectContaining({ method: 'PUT' }));
    expect(page.getByRole('dialog').query()).toBeNull();
  });

  it('leads to importing issues from Jira', async () => {
    setup(true);

    await openGroup('data');
    await expect.element(page.getByTestId('project-import-link')).toHaveAttribute('href', '/projects/p1/import');
  });

  it('downloads the whole project from the API, in a new tab', async () => {
    setup(true);

    await openGroup('data');
    const link = page.getByTestId('project-export');
    await expect.element(link).toHaveAttribute('href', '/api/projects/p1/export');
    await expect.element(link).toHaveAttribute('target', '_blank');
    await expect.element(page.getByTestId('project-export-card')).toHaveTextContent('Export project');
  });

  it('says a subscription is needed, instead of leading to the import, when the owner has none', async () => {
    setup(true, false);

    await openGroup('data');
    await expect.element(page.getByTestId('project-import-card')).toHaveTextContent('Subscribe now');
    expect(page.getByTestId('project-import-link').query()).toBeNull();
  });

  it('manages the lookups and workflow of the project, or asks for a subscription', async () => {
    const { xfetch } = setup(true, true);

    await openGroup('work-items');
    await expect.element(page.getByTestId('project-work-item-settings')).toBeVisible();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-lookups'));
  });

  it('asks for a subscription before the project can change its lookups', async () => {
    const { xfetch } = setup(true, false);

    await openGroup('work-items');
    await expect.element(page.getByTestId('project-work-item-settings')).toHaveTextContent('Subscribe now');
    expect(xfetch).not.toHaveBeenCalledWith('/api/projects/p1/item-lookups');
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
