import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import AdminPageLayout from '../admin/AdminPageLayout.svelte';
import OrgPageLayout from '../organization/OrgPageLayout.svelte';
import TeamPageLayout from '../team/TeamPageLayout.svelte';
import ProjectPageLayout from '../project/ProjectPageLayout.svelte';
import { resetScopeNames } from './ScopeHeader.svelte';

vi.mock('../project/projectLive', () => ({ watchProject: () => () => {} }));

const sections = (labels: string[]) =>
  labels.forEach(label => expect(page.getByRole('button', { name: label }).query()).not.toBeNull());

describe('the navigation of each scope', () => {
  beforeEach(async () => {
    resetScopeNames();
    await page.viewport(1280, 800);
    globalThis.fetch = vi.fn(() =>
      Promise.resolve(new Response(JSON.stringify({ data: {} }), { status: 200 })),
    ) as typeof fetch;
  });

  it('groups the admin pages', async () => {
    render(AdminPageLayout, { activePage: 'teams' } as any);

    await expect.element(page.getByTestId('admin-nav')).toBeVisible();
    sections(['Overview', 'People']);
    await expect.element(page.getByTestId('nav-scope-name')).toHaveTextContent('Administration');
    await expect.element(page.getByRole('link', { name: 'Teams' })).toHaveAttribute('aria-current', 'page');
  });

  it('groups the organization pages', async () => {
    render(OrgPageLayout, { organizationId: 'o1', activePage: 'departments' } as any);

    await expect.element(page.getByTestId('organization-nav')).toBeVisible();
    sections(['Overview', 'People', 'Settings']);
    await expect.element(page.getByRole('link', { name: 'Departments' })).toHaveAttribute('aria-current', 'page');
    expect(page.getByRole('link', { name: 'Departments' }).element().getAttribute('href')).toBe(
      '/organization/o1/departments',
    );
  });

  it('groups the team pages and keeps their routes', async () => {
    render(TeamPageLayout, { teamId: 't1', activePage: 'users' } as any);

    await expect.element(page.getByTestId('team-nav')).toBeVisible();
    sections(['Overview', 'People', 'Settings']);
    await expect.element(page.getByRole('link', { name: 'Users' })).toHaveAttribute('aria-current', 'page');
    expect(page.getByRole('link', { name: 'Users' }).element().getAttribute('href')).toBe('/team/t1/users');
  });

  it('groups the project pages', async () => {
    render(ProjectPageLayout, { projectId: 'p1', activePage: 'items' } as any);

    await expect.element(page.getByTestId('project-nav')).toBeVisible();
    sections(['Overview', 'Delivery', 'Settings']);
    await expect.element(page.getByRole('link', { name: 'Work Items' })).toHaveAttribute('aria-current', 'page');
  });
});
