import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import CreateRetro from './CreateRetro.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';

const sprint = (id: string, more = {}) => ({
  id,
  name: id,
  projectId: 'project-1',
  projectName: 'Apollo',
  teamId: 'team-1',
  state: 'planned',
  startDate: '',
  endDate: '',
  ...more,
});

describe('CreateRetro sprint picker', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const router = { route: vi.fn() };
  const features = { project: AppConfig.FeatureProject, retro: AppConfig.FeatureRetro };

  beforeEach(() => {
    AppConfig.FeatureProject = true;
    AppConfig.FeatureRetro = true;
    user.create({ id: 'user-1', name: 'Alex Doe', rank: 'WARRIOR', locale: 'en' } as any);
  });

  afterEach(() => {
    AppConfig.FeatureProject = features.project;
    AppConfig.FeatureRetro = features.retro;
    user.delete();
    vi.clearAllMocks();
  });

  const api = (sprints: unknown[]) =>
    vi.fn((endpoint: string, options?: any) => {
      const data =
        endpoint === '/api/retro-templates/public'
          ? [{ id: 'template-1', name: 'Default', defaultTemplate: true }]
          : endpoint.startsWith('/api/users/user-1/sprint-choices')
            ? sprints
            : options?.body
              ? { id: 'retro-1' }
              : [];
      return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    });
  const picker = () => page.getByRole('combobox', { name: /sprint/i });
  const name = () => document.querySelector('input[name="retroName"]') as HTMLInputElement;
  const create = () => userEvent.click(page.getByRole('button', { name: /create retro/i }));

  it('selects the given sprint, names the retro after it and sends it', async () => {
    const xfetch = api([sprint('s1'), sprint('s2', { name: 'Sprint 2' })]);
    render(CreateRetro, {
      xfetch,
      notifications,
      router,
      scope: 'project',
      apiPrefix: '/api/projects/project-1',
      projectId: 'project-1',
      sprintId: 's2',
    });

    await expect.element(picker()).toHaveValue('s2');
    expect(name().value).toBe('Sprint 2 retrospective');
    expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/sprint-choices?projectId=project-1');
    await create();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/project-1/retros', {
      body: expect.objectContaining({ sprintId: 's2', retroName: 'Sprint 2 retrospective' }),
    });
  });

  it('selects nothing without a team, and clears in one action', async () => {
    const xfetch = api([sprint('s1', { state: 'completed', completedAt: new Date().toISOString() })]);
    render(CreateRetro, { xfetch, notifications, router });

    await expect.element(picker()).toHaveValue('');
    await userEvent.selectOptions(picker(), 's1');
    expect(name().value).toBe('s1 retrospective');
    await page.getByTestId('sprint-clear').click();

    await expect.element(picker()).toHaveValue('');
    expect(name().value).toBe('');
  });

  it("selects the project team's recently completed sprint", async () => {
    const xfetch = api([sprint('done', { state: 'completed', completedAt: new Date().toISOString() }), sprint('next')]);
    render(CreateRetro, {
      xfetch,
      notifications,
      router,
      scope: 'project',
      apiPrefix: '/api/projects/project-1',
      projectId: 'project-1',
      teamId: 'team-1',
    });

    await expect.element(picker()).toHaveValue('done');
  });

  it('is hidden when there is nothing to pick', async () => {
    const xfetch = api([]);
    render(CreateRetro, { xfetch, notifications, router });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/sprint-choices'));
    await expect.element(page.getByRole('button', { name: /create retro/i })).toBeVisible();
    expect(picker().query()).toBeNull();
  });
});
