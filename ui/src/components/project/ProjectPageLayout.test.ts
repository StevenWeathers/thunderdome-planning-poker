import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { createRawSnippet } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import ProjectPageLayout from './ProjectPageLayout.svelte';

vi.mock('./projectLive', () => ({ watchProject: () => () => {} }));

const children = createRawSnippet(() => ({ render: () => '<p>The page</p>' }));
const link = (path: string) => document.querySelector(`a[href$="/projects/p1/${path}"]`);

describe('ProjectPageLayout', () => {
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
