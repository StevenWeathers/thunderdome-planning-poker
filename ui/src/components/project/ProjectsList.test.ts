import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectsList from './ProjectsList.svelte';
import { AppConfig } from '../../config';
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
