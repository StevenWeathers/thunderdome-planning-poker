import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import AdminPageLayout from '../admin/AdminPageLayout.svelte';
import OrgPageLayout from '../organization/OrgPageLayout.svelte';
import DepartmentPageLayout from '../organization/DepartmentPageLayout.svelte';
import TeamPageLayout from '../team/TeamPageLayout.svelte';
import ProjectPageLayout from '../project/ProjectPageLayout.svelte';
import { resetScopeNames } from './ScopeHeader.svelte';
import { AppConfig } from '../../config';

vi.mock('../project/projectLive', () => ({ watchProject: () => () => {} }));

const sections = (labels: string[]) =>
  labels.forEach(label => expect(page.getByRole('button', { name: label }).query()).not.toBeNull());

function departmentFetch(organizationRole: string, departmentRole: string) {
  return vi.fn((url: string | URL | Request) => {
    const data = /\/departments\/d\d$/.test(String(url))
      ? { organization: { name: 'Acme' }, department: { name: 'Engineering' }, organizationRole, departmentRole }
      : {};

    return Promise.resolve(new Response(JSON.stringify({ data }), { status: 200 }));
  }) as typeof fetch;
}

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

  it('groups the department pages', async () => {
    AppConfig.FeatureProject = true;
    globalThis.fetch = departmentFetch('MEMBER', 'ADMIN');
    render(DepartmentPageLayout, { organizationId: 'o2', departmentId: 'd2', activePage: 'projects' } as any);

    await expect.element(page.getByTestId('department-nav')).toBeVisible();
    sections(['Overview', 'People', 'Delivery', 'Settings']);
    await expect.element(page.getByTestId('nav-scope-name')).toHaveTextContent('Engineering');
    await expect.element(page.getByRole('link', { name: 'Acme' })).toHaveAttribute('href', '/organization/o2');
    await expect.element(page.getByRole('link', { name: 'Projects' })).toHaveAttribute('aria-current', 'page');
    expect(page.getByRole('link', { name: 'Settings' }).element().getAttribute('href')).toBe(
      '/organization/o2/department/d2/settings',
    );
    expect(page.getByRole('link', { name: 'Users' }).element().getAttribute('href')).toBe(
      '/organization/o2/department/d2/users',
    );
    await expect.element(page.getByRole('link', { name: 'Review templates' })).toBeVisible();
  });

  it('keeps reviews from the menu of a department member', async () => {
    globalThis.fetch = departmentFetch('MEMBER', 'MEMBER');
    render(DepartmentPageLayout, { organizationId: 'o3', departmentId: 'd3', activePage: 'department' } as any);

    await expect.element(page.getByTestId('nav-scope-name')).toHaveTextContent('Engineering');
    expect(page.getByRole('link', { name: 'Review templates' }).query()).toBeNull();
    expect(page.getByRole('link', { name: 'Review cycles' }).query()).toBeNull();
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
