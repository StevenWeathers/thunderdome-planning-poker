import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import Landing from '../Landing.svelte';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return {
    ...config,
    AppConfig: {
      ...config.AppConfig,
      FeatureProject: true,
      FeatureWiki: true,
      FeatureDiagramPublicLinks: true,
      SubscriptionsEnabled: true,
    },
  };
});

describe('Landing page Projects', () => {
  it('names several boards, a sprint for each team and the wiki', async () => {
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    await expect.element(page.getByText(/on as many boards as your teams need/)).toBeInTheDocument();
    await expect.element(page.getByText(/Run a sprint for each team at once/)).toBeInTheDocument();
    await expect.element(page.getByText('A wiki beside the work:')).toBeInTheDocument();
    await expect.element(page.getByText(/Boards, sprints, reports and the wiki are free/)).toBeInTheDocument();
  });

  it('describes the Projects tool with the wiki in the overview', async () => {
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    const overview = page.getByRole('region', { name: 'Every Agile Ceremony, One Arena' });
    await expect
      .element(overview.getByText('Track the work itself with boards, sprints, reports and a wiki.'))
      .toBeInTheDocument();
  });
});

describe('Landing page planning and goals', () => {
  it('covers roadmaps and initiatives, and says what is paid', async () => {
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    await expect.element(page.getByRole('heading', { name: 'Plan Beyond the Sprint' })).toBeInTheDocument();
    await expect.element(page.getByText('Roadmaps:', { exact: true })).toBeInTheDocument();
    await expect.element(page.getByText('Initiatives:', { exact: true })).toBeInTheDocument();
    await expect.element(page.getByText('Roadmaps are free, with initiatives on paid plans')).toBeInTheDocument();
    await expect
      .element(page.getByAltText('A roadmap with a health update and a timeline of epics and a release').first())
      .toBeInTheDocument();
  });

  it('covers objectives and the service catalog', async () => {
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    await expect.element(page.getByRole('heading', { name: 'Know Why You Are Building It' })).toBeInTheDocument();
    await expect.element(page.getByText('Objectives and key results:', { exact: true })).toBeInTheDocument();
    await expect.element(page.getByText('A service catalog:', { exact: true })).toBeInTheDocument();
    await expect.element(page.getByText('Free to read, with changes on paid plans')).toBeInTheDocument();
  });

  it('links the overview to both sections', async () => {
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    const overview = page.getByRole('region', { name: 'Every Agile Ceremony, One Arena' });
    await expect
      .element(overview.getByRole('link', { name: /Roadmaps and Initiatives/ }))
      .toHaveAttribute('href', '#planning');
    await expect
      .element(overview.getByRole('link', { name: /Objectives and Services/ }))
      .toHaveAttribute('href', '#goals');
    expect(document.getElementById('planning')).not.toBeNull();
    expect(document.getElementById('goals')).not.toBeNull();
  });
});

describe('Landing page Wiki', () => {
  it('covers the wikis of teams, departments and organizations, and keeps project wikis apart', async () => {
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    await expect
      .element(page.getByRole('heading', { name: 'A Wiki for Every Team, Department and Organization' }))
      .toBeInTheDocument();
    await expect.element(page.getByText('One wiki for each group:')).toBeInTheDocument();
    await expect.element(page.getByText('Project wikis stay with the project:')).toBeInTheDocument();
    await expect
      .element(page.getByAltText('A team wiki page with a tree of pages and the text of a working agreement').first())
      .toBeInTheDocument();
  });

  it('links the overview to the section', async () => {
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    const overview = page.getByRole('region', { name: 'Every Agile Ceremony, One Arena' });
    await expect.element(overview.getByRole('link', { name: /Wiki/ })).toHaveAttribute('href', '#wiki');
    expect(document.getElementById('wiki')).not.toBeNull();
  });
});

describe('Landing page Diagrams', () => {
  it('has a section, linked from the overview, that says what is paid', async () => {
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    const overview = page.getByRole('region', { name: 'Every Agile Ceremony, One Arena' });
    await expect.element(overview.getByRole('link', { name: /Diagrams/ })).toHaveAttribute('href', '#diagrams');
    await expect.element(page.getByRole('heading', { name: 'Diagrams Beside the Work' })).toBeInTheDocument();
    await expect
      .element(page.getByText('Free, with public links and your own templates on paid plans'))
      .toBeInTheDocument();
  });
});
