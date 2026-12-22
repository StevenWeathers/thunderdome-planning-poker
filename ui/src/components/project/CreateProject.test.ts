import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import CreateProject from './CreateProject.svelte';

const notifications = () => ({
  show: vi.fn(),
  success: vi.fn(),
  danger: vi.fn(),
  warning: vi.fn(),
  info: vi.fn(),
  removeToast: vi.fn(),
});

// the form asks for the templates its owner has
const noTemplates = () => vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: [] }))));

describe('CreateProject', () => {
  it('sends what the project belongs to when an admin edits it', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: {} }))));
    render(CreateProject, {
      xfetch,
      notifications: notifications(),
      apiPrefix: '/api/admin',
      projectId: 'p1',
      projectKey: 'ABC',
      projectName: 'Apollo',
      teamId: 't1',
    });

    await page.getByRole('button', { name: 'Update Project' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/admin/projects/p1', {
      method: 'PUT',
      body: { projectKey: 'ABC', name: 'Apollo', color: 'gray', isPublic: false, teamId: 't1' },
    });
  });

  it('sends the key color that was chosen', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: {} }))));
    render(CreateProject, {
      xfetch,
      notifications: notifications(),
      apiPrefix: '/api/teams/t1',
      teamId: 't1',
      projectKey: 'ABC',
      projectName: 'Apollo',
      color: 'teal',
    });

    await page.getByRole('radio', { name: 'Rose' }).click({ force: true });
    await page.getByRole('button', { name: 'Create Project' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/projects', {
      method: 'POST',
      body: expect.objectContaining({ color: 'rose' }),
    });
  });

  it('creates a private project unless it is made public', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: {} }))));
    render(CreateProject, {
      xfetch,
      notifications: notifications(),
      apiPrefix: '/api/organizations/o1',
      organizationId: 'o1',
      projectKey: 'ABC',
      projectName: 'Apollo',
    });

    await page.getByText('Public: everyone in the organization can open it').click();
    await page.getByRole('button', { name: 'Create Project' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/projects', {
      method: 'POST',
      body: { projectKey: 'ABC', name: 'Apollo', color: 'gray', isPublic: true, organizationId: 'o1' },
    });
  });

  it('starts a Kanban project without sprints, and lets the features be changed', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: {} }))));
    render(CreateProject, {
      xfetch,
      notifications: notifications(),
      apiPrefix: '/api/teams/t1',
      teamId: 't1',
      projectKey: 'ABC',
      projectName: 'Apollo',
    });

    await expect.element(page.getByRole('checkbox', { name: 'Sprints', exact: true })).toBeChecked();
    await page.getByRole('radio', { name: 'Kanban' }).click();
    await expect.element(page.getByRole('checkbox', { name: 'Sprints', exact: true })).not.toBeChecked();
    await page.getByRole('checkbox', { name: 'Releases' }).click();
    await page.getByRole('button', { name: 'Create Project' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/projects', {
      method: 'POST',
      body: {
        projectKey: 'ABC',
        name: 'Apollo',
        isPublic: false,
        color: 'gray',
        teamId: 't1',
        disabledFeatures: ['sprints', 'releases'],
      },
    });
  });

  it('names the features that are off unless asked for when they are chosen', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: {} }))));
    render(CreateProject, {
      xfetch,
      notifications: notifications(),
      apiPrefix: '/api/teams/t1',
      teamId: 't1',
      projectKey: 'ABC',
      projectName: 'Apollo',
    });

    const cycles = page.getByRole('checkbox', { name: 'Run sprints as cycles' });
    await expect.element(cycles).not.toBeChecked();
    await cycles.click();
    await page.getByRole('button', { name: 'Create Project' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/projects', {
      method: 'POST',
      body: expect.objectContaining({ enabledFeatures: ['cycles'] }),
    });
  });

  it('starts a Shape Up project with cycles, pitches, hill charts and cooldown, without roadmaps', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: {} }))));
    render(CreateProject, {
      xfetch,
      notifications: notifications(),
      apiPrefix: '/api/teams/t1',
      teamId: 't1',
      projectKey: 'ABC',
      projectName: 'Apollo',
    });

    await page.getByRole('radio', { name: 'Shape Up' }).click();
    await page.getByRole('button', { name: 'Create Project' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/projects', {
      method: 'POST',
      body: {
        projectKey: 'ABC',
        name: 'Apollo',
        isPublic: false,
        color: 'gray',
        teamId: 't1',
        disabledFeatures: ['backlog', 'roadmaps'],
        enabledFeatures: ['cycles', 'cooldown', 'pitches', 'hillCharts'],
      },
    });
  });

  it('goes back to the pattern when it is chosen again', async () => {
    render(CreateProject, {
      xfetch: noTemplates(),
      notifications: notifications(),
      projectKey: 'ABC',
      projectName: 'A',
    });

    await page.getByRole('radio', { name: 'Kanban' }).click();
    await page.getByRole('checkbox', { name: 'Sprints', exact: true }).click();
    await page.getByRole('radio', { name: 'Scrum' }).click();

    await expect.element(page.getByRole('checkbox', { name: 'Sprints', exact: true })).toBeChecked();
  });

  it("doesn't offer patterns when editing", async () => {
    render(CreateProject, {
      xfetch: vi.fn(),
      notifications: notifications(),
      projectId: 'p1',
      projectKey: 'ABC',
      projectName: 'A',
    });

    expect(page.getByTestId('project-pattern').elements()).toHaveLength(0);
  });

  it('only lets the key be chosen when creating', async () => {
    const props = { xfetch: noTemplates(), notifications: notifications(), projectKey: 'ABC', projectName: 'Apollo' };
    const created = render(CreateProject, props);
    await expect.element(page.getByLabelText('Project Key')).toBeEnabled();
    created.unmount();

    render(CreateProject, { ...props, projectId: 'p1' });

    await expect.element(page.getByLabelText('Project Key')).toBeDisabled();
    await expect.element(page.getByText("The key can't be changed after the project is created.")).toBeVisible();
  });

  it('says when the key is already used', async () => {
    const notify = notifications();
    render(CreateProject, {
      xfetch: vi.fn(() => Promise.reject(['Conflict', new Response(null, { status: 409 })])),
      notifications: notify,
      projectKey: 'ABC',
      projectName: 'Apollo',
    });

    await page.getByRole('button', { name: 'Create Project' }).click();

    await vi.waitFor(() => expect(notify.danger).toHaveBeenCalledWith('That project key is already used here.'));
  });
});
