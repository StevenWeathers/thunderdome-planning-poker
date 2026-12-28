import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ProjectsLanding from '../project/ProjectsLanding.svelte';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return { ...config, AppConfig: { ...config.AppConfig, SubscriptionsEnabled: true, FeatureWiki: true } };
});

describe('Projects Landing page', () => {
  it('sets its own title', async () => {
    render(ProjectsLanding);

    await expect.poll(() => document.title).toBe('Projects | Thunderdome');
  });

  it('walks through boards, sprints, work items, timelines and reports', async () => {
    render(ProjectsLanding);

    for (const name of [
      'A Board Everyone Can Read',
      'Plan Sprints Without the Spreadsheet',
      'Work Items With the Whole Story',
      'Test What You Are About to Ship',
      'Roadmaps You Can Drag Around',
      'Know How the Team Is Really Doing',
      'Connected to Every Ceremony',
    ]) {
      await expect.element(page.getByRole('heading', { name })).toBeInTheDocument();
    }
    await expect
      .element(page.getByAltText('A timeline of epics, releases and sprints drawn as bars').first())
      .toBeInTheDocument();
  });

  it('writes up the wiki, and boards and sprints for each team', async () => {
    render(ProjectsLanding);

    await expect.element(page.getByRole('heading', { name: 'Write It Down Where the Work Is' })).toBeInTheDocument();
    await expect.element(page.getByText(/A board for every team:/)).toBeInTheDocument();
    await expect.element(page.getByText(/A sprint for each team:/)).toBeInTheDocument();
    await expect
      .element(page.getByAltText('A project wiki page with a tree of pages and the text of a decision').first())
      .toBeInTheDocument();
  });

  it('writes up tests, and says which plans include their files', async () => {
    render(ProjectsLanding);

    await expect.element(page.getByText('From failure to bug:')).toBeInTheDocument();
    await expect
      .element(page.getByText(/files to cases and results \(Team and Organization plans\)/))
      .toBeInTheDocument();
    await expect
      .element(page.getByAltText('A test run with its build, result counts and the result of each case').first())
      .toBeInTheDocument();
  });

  it('says which plans include intake forms and webhooks', async () => {
    render(ProjectsLanding);

    await expect.element(page.getByText(/makes a work item \(Team and Organization plans\)/)).toBeInTheDocument();
    await expect
      .element(page.getByText(/Tell your other tools when work changes \(Team and Organization plans\)/))
      .toBeInTheDocument();
  });

  it('starts with a free project for new visitors', async () => {
    render(ProjectsLanding);

    await expect.element(page.getByText('Free to start')).toBeInTheDocument();
    await expect
      .element(page.getByRole('link', { name: 'Start Your First Project' }))
      .toHaveAttribute('href', '/register');
  });
});

describe('Projects landing page guides', () => {
  it.each([
    ['New to Sprint Planning? Read the guide', 'sprint-planning'],
    ['New to the Sprint Review? Read the guide', 'sprint-review'],
    ['New to backlog refinement? Read the guide', 'backlog-refinement'],
    ['New to Scrum? Read the guide', 'scrum'],
    ['New to release planning? Read the guide', 'release-planning'],
    ['New to prioritization? Read the guide', 'prioritization'],
    ['New to tech debt? Read the guide', 'tech-debt'],
    ['New to blameless postmortems? Read the guide', 'blameless-postmortems'],
    ['New to feedback loops? Read the guide', 'customer-feedback-loops'],
    ['New to capacity planning? Read the guide', 'capacity-planning'],
    ['New to test management? Read the guide', 'test-management'],
    ['New to Kanban? Read the guide', 'kanban'],
    ['Scrum, Kanban or Shape Up? Compare them', 'choosing-a-way-of-working'],
  ])('links to "%s"', async (name, slug) => {
    render(ProjectsLanding);

    await expect.element(page.getByRole('link', { name })).toHaveAttribute('href', `/guides/${slug}`);
  });
});

describe('Projects landing page diagrams', () => {
  it('writes up diagrams with its picture', async () => {
    render(ProjectsLanding);

    await expect.element(page.getByRole('heading', { name: 'Diagrams Beside the Work' })).toBeInTheDocument();
    await expect.element(page.getByText('Shapes for software and infrastructure:')).toBeInTheDocument();
    await expect.element(page.getByText('In the wiki:')).toBeInTheDocument();
    await expect
      .element(page.getByAltText('An architecture diagram of a shop in the diagram editor').first())
      .toBeInTheDocument();
  });
});
