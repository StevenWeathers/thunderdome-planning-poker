import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { createRawSnippet } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import ProjectPageLayout from './ProjectPageLayout.svelte';
import { AppConfig } from '../../config';

vi.mock('./projectLive', () => ({ watchProject: () => () => {} }));

const children = createRawSnippet(() => ({ render: () => '<p>The page</p>' }));
const link = (path: string) => document.querySelector(`a[href$="/projects/p1/${path}"]`);

describe('ProjectPageLayout', () => {
  it('says the project is archived, and by whom', async () => {
    render(ProjectPageLayout, {
      projectId: 'p1',
      archivedAt: '2027-01-02T10:00:00Z',
      archivedByName: 'Ada',
      children,
    } as any);

    await expect.element(page.getByTestId('project-archived-banner')).toHaveTextContent('archived on');
    await expect.element(page.getByTestId('project-archived-banner')).toHaveTextContent('by Ada');
    await expect.element(page.getByText('The page')).toBeVisible();
  });

  it('has no banner for an active project', async () => {
    render(ProjectPageLayout, { projectId: 'p1', children } as any);

    await expect.element(page.getByText('The page')).toBeVisible();
    expect(page.getByTestId('project-archived-banner').query()).toBeNull();
  });

  it('links to everything unless it is turned off', async () => {
    render(ProjectPageLayout, { projectId: 'p1', activePage: 'releases', children } as any);

    await expect.element(page.getByText('The page')).toBeVisible();
    expect(link('releases')).not.toBeNull();
    expect(link('timesheet')).not.toBeNull();
  });

  it('leaves out what is turned off, and says so on its page', async () => {
    render(ProjectPageLayout, {
      projectId: 'p1',
      activePage: 'releases',
      disabledFeatures: ['releases', 'timeTracking'],
      children,
    } as any);

    await expect.element(page.getByTestId('feature-off')).toBeVisible();
    expect(page.getByText('The page').query()).toBeNull();
    expect(link('releases')).toBeNull();
    expect(link('timesheet')).toBeNull();
    expect(link('items')).not.toBeNull();
  });

  it('links to the sprints in place of a backlog that is turned off', async () => {
    render(ProjectPageLayout, { projectId: 'p1', disabledFeatures: ['backlog'], children } as any);

    await expect.element(page.getByText('The page')).toBeVisible();
    expect(link('backlog')).toBeNull();
    expect(link('sprints')).not.toBeNull();
  });

  it('turns off traceability, incidents, services, feedback and dependencies on their own', async () => {
    Object.assign(AppConfig, { FeatureFeedbackPortal: true });
    render(ProjectPageLayout, {
      projectId: 'p1',
      activePage: 'incidents',
      canManage: true,
      disabledFeatures: ['incidents', 'services', 'feedback', 'dependencies'],
      children,
    } as any);

    await expect.element(page.getByTestId('feature-off')).toBeVisible();
    for (const path of ['incidents', 'services', 'feedback', 'dependencies']) {
      expect(link(path)).toBeNull();
    }
    expect(link('traceability')).not.toBeNull();
    expect(link('reports')).not.toBeNull();
  });

  it('takes traceability and incidents with the reports', async () => {
    render(ProjectPageLayout, { projectId: 'p1', disabledFeatures: ['reports'], children } as any);

    await expect.element(page.getByText('The page')).toBeVisible();
    for (const path of ['reports', 'traceability', 'incidents']) {
      expect(link(path)).toBeNull();
    }
    expect(link('services')).not.toBeNull();
  });

  it("goes by the page's feature when it isn't its menu entry's", async () => {
    render(ProjectPageLayout, {
      projectId: 'p1',
      activePage: 'backlog',
      feature: 'sprints',
      disabledFeatures: ['sprints'],
      children,
    } as any);

    await expect.element(page.getByTestId('feature-off')).toBeVisible();
    expect(link('backlog')).not.toBeNull();
  });
});
