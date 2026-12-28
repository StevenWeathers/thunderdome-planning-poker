import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectsList from './ProjectsList.svelte';
import { AppConfig, appRoutes } from '../../config';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const config = AppConfig as any;
const original = { project: config.FeatureProject, subscriptions: config.SubscriptionsEnabled };

afterEach(() => {
  config.FeatureProject = original.project;
  config.SubscriptionsEnabled = original.subscriptions;
});

async function open(props: Record<string, unknown>, rank = 'REGISTERED', subscriptions = true, projects = true) {
  config.FeatureProject = projects;
  config.SubscriptionsEnabled = subscriptions;
  user.create({ id: 'user-1', rank } as SessionUser);
  render(ProjectsList, {
    xfetch: vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: [] }) })) as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    teamId: 't1',
    apiPrefix: '/api/teams/t1',
    isEntityAdmin: true,
    ...props,
  });
  await page.getByTestId('project-create').click();
  await expect.element(page.getByLabelText('Project Key')).toBeInTheDocument();
}

describe('ProjectsList showing the health', () => {
  it('badges a project with its latest status', async () => {
    config.FeatureProject = true;
    user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
    render(ProjectsList, {
      xfetch: vi.fn() as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      teamId: 't1',
      apiPrefix: '/api/teams/t1',
      projectCount: 2,
      projects: [
        { id: 'p1', projectKey: 'APP', name: 'App', createdAt: '2027-01-01T00:00:00Z', health: 'completed' },
        { id: 'p2', projectKey: 'WEB', name: 'Web', createdAt: '2027-01-01T00:00:00Z' },
      ] as any,
    });

    await expect.element(page.getByTestId('roadmap-health')).toHaveTextContent('Completed');
    expect(page.getByTestId('roadmap-health').elements()).toHaveLength(1);
  });
});

describe('ProjectsList offering to fill a new project from Jira', () => {
  it('offers it when the owner is subscribed', async () => {
    await open({ subscribed: true });

    await expect.element(page.getByTestId('project-import-option')).toBeInTheDocument();
  });

  it('says a subscription is needed when the owner has none', async () => {
    await open({ subscribed: false });

    await expect.element(page.getByTestId('project-import-subscribe')).toBeInTheDocument();
    expect(page.getByTestId('project-import-option').query()).toBeNull();
  });

  it('offers it on an instance without subscriptions', async () => {
    await open({ subscribed: false }, 'REGISTERED', false);

    await expect.element(page.getByTestId('project-import-option')).toBeInTheDocument();
  });

  it('offers it to a global admin, who needs no subscription', async () => {
    await open({ subscribed: false, isEntityAdmin: false }, 'ADMIN');

    await expect.element(page.getByTestId('project-import-option')).toBeInTheDocument();
  });

  it('offers nothing on the admin page, where projects are made for others', async () => {
    await open({ subscribed: true, isAdminPage: true, organizationId: 'o1' }, 'ADMIN');

    expect(page.getByTestId('project-import-option').query()).toBeNull();
    expect(page.getByTestId('project-import-subscribe').query()).toBeNull();
  });

  it('offers nothing when Projects are off', async () => {
    await open({ subscribed: true }, 'REGISTERED', true, false);

    expect(page.getByTestId('project-import-option').query()).toBeNull();
  });
});

describe('ProjectsList archived projects', () => {
  const projects = [
    { id: 'p1', projectKey: 'ACT', name: 'Active', teamId: 't1', createdAt: '2027-01-01T00:00:00Z' },
    {
      id: 'p2',
      projectKey: 'OLD',
      name: 'Old',
      teamId: 't1',
      createdAt: '2027-01-01T00:00:00Z',
      archivedAt: '2027-02-01T00:00:00Z',
    },
  ];

  function show(props: Record<string, unknown> = {}) {
    user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
    const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: [] }) }));
    const getProjects = vi.fn();
    render(ProjectsList, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      teamId: 't1',
      apiPrefix: '/api/teams/t1',
      isEntityAdmin: true,
      projects,
      getProjects,
      ...props,
    });

    return { xfetch, getProjects };
  }

  it('marks the archived ones', async () => {
    show();

    await expect.element(page.getByTestId('project-archived')).toBeVisible();
    expect(page.getByTestId('project-archived').elements()).toHaveLength(1);
  });

  it('asks the page to load again when the archived are shown', async () => {
    const { getProjects } = show();

    await page.getByTestId('project-show-archived').click();

    expect(getProjects).toHaveBeenCalledTimes(1);
  });

  it('has no toggle for them on the admin page', async () => {
    show({ isAdminPage: true, teamId: undefined });

    await expect.element(page.getByTestId('project-archived')).toBeVisible();
    expect(page.getByTestId('project-show-archived').query()).toBeNull();
  });
});

describe('ProjectsList rows', () => {
  function show() {
    user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
    render(ProjectsList, {
      xfetch: vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: {} }) })) as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      teamId: 't1',
      apiPrefix: '/api/teams/t1',
      projects: [
        { id: 'p1', projectKey: 'APP', name: 'App', description: 'The app', createdAt: '2027-01-01T00:00:00Z' },
      ] as any,
    });
    // keeps the test page where it is when the link is followed
    const followed = vi.fn((e: Event) => e.preventDefault());
    const link = page.getByRole('link', { name: 'App' });
    link.element().addEventListener('click', followed);

    return { link, followed };
  }

  it('links each name to its project', async () => {
    const { link } = show();

    await expect.element(link).toHaveAttribute('href', `${appRoutes.projects}/p1`);
  });

  it('opens the project from anywhere on the row', async () => {
    const { followed } = show();

    await page.getByTestId('project-description').click();

    expect(followed).toHaveBeenCalledTimes(1);
  });

  it("stays put when the row's own controls are used", async () => {
    const { followed } = show();

    await page.getByRole('button', { name: 'Add App to favorites' }).click();

    expect(followed).not.toHaveBeenCalled();
  });
});

describe('ProjectsList workload link', () => {
  function show(props: Record<string, unknown>) {
    user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
    render(ProjectsList, {
      xfetch: vi.fn() as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      teamId: 't1',
      apiPrefix: '/api/teams/t1',
      workloadLink: '/team/t1/workload',
      ...props,
    });
  }

  it('leads admins of the owner to the workload', async () => {
    show({ isEntityAdmin: true });

    await expect.element(page.getByTestId('project-workload-link')).toHaveAttribute('href', '/team/t1/workload');
  });

  it('leaves it to the admins', async () => {
    show({ isEntityAdmin: false });

    expect(page.getByTestId('project-workload-link').query()).toBeNull();
  });
});

describe('ProjectsList favorites', () => {
  function list(extra: Record<string, unknown> = {}) {
    config.FeatureProject = true;
    user.create({ id: 'user-1', rank: 'REGISTERED' } as SessionUser);
    const getProjects = vi.fn();
    const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: {} }) })) as any;
    render(ProjectsList, {
      xfetch,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      teamId: 't1',
      apiPrefix: '/api/teams/t1',
      projectCount: 2,
      getProjects,
      projects: [
        { id: 'p1', projectKey: 'APP', name: 'App', createdAt: '2027-01-01T00:00:00Z', isFavorite: true },
        { id: 'p2', projectKey: 'WEB', name: 'Web', createdAt: '2027-01-01T00:00:00Z' },
      ] as any,
      ...extra,
    });
    return { getProjects, xfetch };
  }

  it('stars each project and shows which are favorites', async () => {
    list();

    await expect.element(page.getByRole('button', { name: 'Remove App from favorites' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Add Web to favorites' })).toBeVisible();
  });

  it('reloads the list when favorites only is switched', async () => {
    const { getProjects } = list();

    await page.getByTestId('project-show-favorites').click();

    expect(getProjects).toHaveBeenCalled();
  });
});
