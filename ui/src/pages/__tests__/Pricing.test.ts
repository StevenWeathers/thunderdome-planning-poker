import { describe, it, expect, vi, afterEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import Pricing from '../subscription/Pricing.svelte';
import { appRoutes } from '../../config';

const subscription = vi.hoisted(() => {
  const plan = () => ({ Enabled: true, MonthPrice: '1', YearPrice: '10', MonthCheckoutLink: '', YearCheckoutLink: '' });
  return { Individual: plan(), Team: plan(), Organization: plan() };
});

const flags = vi.hoisted(() => ({}) as Record<string, boolean>);

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  const appConfig = {
    ...config.AppConfig,
    FeatureHealthCheck: true,
    FeatureMCP: true,
    FeatureProject: true,
    FeatureWiki: true,
    AllowCsvImport: true,
    AllowJiraImport: true,
    Subscription: subscription,
  };

  return {
    ...config,
    AppConfig: new Proxy(appConfig, { get: (t, k) => flags[k as string] ?? t[k as keyof typeof t] }),
  };
});

const premiumItem = (text: string) => page.getByRole('listitem').filter({ hasText: text });

describe('Pricing page', () => {
  afterEach(() => {
    delete flags.SubscriptionsEnabled;
    delete flags.FeatureDiagramPublicLinks;
    delete flags.FeatureSprintReview;
    delete flags.FeatureProject;
    delete flags.AllowCsvImport;
    subscription.Individual.Enabled = true;
    subscription.Team.Enabled = true;
    subscription.Organization.Enabled = true;
  });

  it('lists the wiki, with what is free and what is paid', async () => {
    render(Pricing);

    await expect
      .element(page.getByText('Rich text or Markdown, page history with restore, and live editing together'))
      .toBeInTheDocument();
    await expect.element(premiumItem('Attach files to wiki pages')).toBeInTheDocument();
    await expect.element(premiumItem('Import from Confluence')).toBeInTheDocument();
  });

  it('lists Sprint Reviews, with what is free and what is paid', async () => {
    flags.FeatureSprintReview = true;
    render(Pricing);

    const reviews = page.getByRole('article', { name: 'Sprint Reviews' });
    await expect
      .element(reviews.getByText(/typed, taken from a sprint, picked from projects or imported from CSV/))
      .toBeInTheDocument();
    for (const text of [
      'Import items from Jira',
      'Create Jira issues from feedback',
      'Publish the summary to Confluence or GitLab Wiki',
      'over MCP',
    ]) {
      await expect.element(reviews.getByRole('listitem').filter({ hasText: text })).toHaveTextContent('Individual');
    }
    await expect.element(reviews.getByText('Publish the summary of a team’s review to its wiki')).toBeInTheDocument();
  });

  it('does not offer a sprint or projects as sources of items where Projects are off', async () => {
    flags.FeatureSprintReview = true;
    flags.FeatureProject = false;
    render(Pricing);

    const reviews = page.getByRole('article', { name: 'Sprint Reviews' });
    await expect.element(reviews.getByText('Items typed or imported from CSV and Jira XML files')).toBeInTheDocument();
    await expect.element(reviews.getByText('Action item follow-ups')).toBeInTheDocument();
  });

  it('promises no file import for Sprint Reviews where it is turned off', async () => {
    flags.FeatureSprintReview = true;
    flags.AllowCsvImport = false;
    render(Pricing);

    const reviews = page.getByRole('article', { name: 'Sprint Reviews' });
    await expect
      .element(reviews.getByText('Items typed, taken from a sprint or picked from projects'))
      .toBeInTheDocument();
    expect(reviews.element().textContent).not.toContain('CSV');
  });

  it('leaves Sprint Reviews out where they are off', async () => {
    flags.FeatureSprintReview = false;
    render(Pricing);

    await expect.element(page.getByRole('article', { name: 'Story Mapping' })).toBeInTheDocument();
    expect(page.getByText('Sprint Reviews', { exact: true }).query()).toBeNull();
  });

  it('lists diagrams, with public links and own templates as paid', async () => {
    flags.FeatureDiagramPublicLinks = true;
    render(Pricing);

    await expect.element(page.getByText(/Live editing together, comments, published versions/)).toBeInTheDocument();
    await expect.element(premiumItem('Read only public links to diagrams')).toHaveTextContent('Team');
    await expect.element(premiumItem('Save your own diagrams as the project’s templates')).toHaveTextContent('Team');
  });

  it('leaves out public diagram links where they are turned off', async () => {
    flags.FeatureDiagramPublicLinks = false;
    render(Pricing);

    await expect.element(page.getByText('Your own diagram templates')).toBeInTheDocument();
    expect(page.getByText('Read only public links to diagrams').query()).toBeNull();
  });

  it('lists what planning and goals give for free and what they cost', async () => {
    render(Pricing);

    await expect
      .element(page.getByText('Roadmaps for a project, team, department or organization, with health updates'))
      .toBeInTheDocument();
    await expect.element(page.getByText('Read objectives, initiatives and the service catalog')).toBeInTheDocument();
    for (const feature of [
      'Create and change objectives, key results and check-ins',
      'Create and change initiatives, and plan them on the planning board',
      'Create and change services, with their owners, links and dependencies',
    ]) {
      await expect.element(premiumItem(feature)).toHaveTextContent('Team');
    }
  });

  it('keeps the newer project and wiki features on the right side of the split', async () => {
    render(Pricing);

    await expect.element(page.getByText(/Checklists, acceptance criteria, definitions of done/)).toBeInTheDocument();
    await expect
      .element(page.getByText('Decision records, runbooks, questions, saved views and embeds'))
      .toBeInTheDocument();
    await expect.element(premiumItem('A public feedback portal')).toHaveTextContent('Team');
    await expect.element(premiumItem('Restrict a page to chosen people')).toHaveTextContent('Team');
    await expect.element(premiumItem('Sign-off: ask named people to approve a page')).not.toHaveTextContent('Team');
  });

  it('lists several boards and a sprint for each team among the free project features', async () => {
    render(Pricing);

    await expect
      .element(
        page.getByText(
          'Projects with work items, several boards, backlogs, a sprint for each team, releases and a timeline',
        ),
      )
      .toBeInTheDocument();
  });

  it('offers both voting modes for free', async () => {
    render(Pricing);

    await expect.element(page.getByText('Planning Poker with live and asynchronous voting')).toBeInTheDocument();
  });

  it('offers Affinity Estimation for free', async () => {
    render(Pricing);

    await expect.element(page.getByText('Affinity Estimation with free or turn-based sorting')).toBeInTheDocument();
  });

  it('lists the premium features', async () => {
    render(Pricing);

    for (const feature of [
      'Custom estimation scales for Planning Poker and Story Mapping',
      'Custom tags for retrospective brainstorm items',
      'Custom persona, color legend and storyboard templates',
      'Attach files to stories',
      'Squad Health Checks with anonymous responses and custom templates',
      'Share custom templates, tags and estimation scales across all your teams',
      'Single sign-on: let members sign in through your own OpenID Connect identity provider, and require it for your email domains',
    ]) {
      await expect.element(page.getByText(feature)).toBeInTheDocument();
    }
  });

  it('makes AI agents a premium feature from the first plan', async () => {
    render(Pricing);

    await expect
      .element(page.getByText('Connect AI agents over the Model Context Protocol', { exact: false }))
      .toBeInTheDocument();
    await expect.element(page.getByText('Connect your AI agents to your work through MCP')).toBeInTheDocument();
    await expect.element(page.getByText('Nothing here is free', { exact: false })).toBeInTheDocument();
  });

  it('keeps everyday project tracking free and charges for the advanced parts', async () => {
    render(Pricing);

    await expect.element(page.getByText('Velocity, burndown, throughput and cycle time reports')).toBeInTheDocument();
    for (const [feature, plan] of [
      ['Intake forms, work item templates and project templates', 'Team'],
      ['Outbound webhooks for work item, sprint and release changes', 'Team'],
      ['Attach files to work items', 'Team'],
      ['Custom work item types, statuses, priorities and fields', 'Team'],
    ]) {
      await expect.element(premiumItem(feature)).toHaveTextContent(plan);
    }
  });

  it('lists what story mapping gives for free', async () => {
    render(Pricing);

    for (const feature of [
      'Release lanes with points and progress for every goal',
      'Workshop mode with a timer, hidden brainstorms and dot voting',
      'History, snapshots to restore, and an archive',
      'Import from CSV, JSON or XML, export as JSON, CSV, XML, PNG or PDF',
      'Duplicate a map, and copy or move stories between maps',
    ]) {
      await expect.element(page.getByText(feature)).toBeInTheDocument();
    }
  });

  it('breaks down each major feature', async () => {
    render(Pricing);

    for (const tool of [
      'Planning Poker',
      'Sprint Retrospectives',
      'Story Mapping',
      'Check-ins and Health Checks',
      'Teams and Organizations',
    ]) {
      await expect.element(page.getByRole('heading', { name: tool, level: 3 })).toBeInTheDocument();
    }
  });

  it('tags each premium feature with the plan that includes it', async () => {
    render(Pricing);

    await expect
      .element(premiumItem('Write estimated story points back to Jira or Linear'))
      .toHaveTextContent('Individual');
    await expect.element(premiumItem('Custom Retrospective Templates')).toHaveTextContent('Team');
    await expect
      .element(premiumItem('Share custom templates, tags and estimation scales across all your teams'))
      .toHaveTextContent('Organization');
    await expect
      .element(
        premiumItem(
          'Single sign-on: let members sign in through your own OpenID Connect identity provider, and require it for your email domains',
        ),
      )
      .toHaveTextContent('Organization');
  });

  it('tags a feature with the next plan up when its own plan is not offered', async () => {
    subscription.Individual.Enabled = false;
    render(Pricing);

    const item = premiumItem('Write estimated story points back to Jira or Linear');
    await expect.element(item).toHaveTextContent('Team');
    await expect.element(item).not.toHaveTextContent('Individual');
  });

  it('keeps self-hosting apart from the paid plans', async () => {
    render(Pricing);

    await expect.element(page.getByRole('separator', { name: 'Want digital sovereignty?' })).toBeInTheDocument();
    await expect.element(page.getByRole('heading', { name: 'Sovereign, Open Source Thunderdome' })).toBeInTheDocument();
    await expect.element(page.getByText('Every premium feature included, free')).toBeInTheDocument();
  });

  it('leads from the self-hosting section to the self-hosting page, where the installation guide now is', async () => {
    flags.SubscriptionsEnabled = true;
    render(Pricing);

    await expect
      .element(page.getByRole('link', { name: 'Explore self-hosting' }))
      .toHaveAttribute('href', appRoutes.selfHosting);
    await expect.element(page.getByRole('link', { name: /Installation Guide/ })).not.toBeInTheDocument();
  });

  it('keeps the installation guide where there is no self-hosting page', async () => {
    flags.SubscriptionsEnabled = false;
    render(Pricing);

    await expect.element(page.getByRole('link', { name: /Installation Guide/ })).toBeInTheDocument();
    await expect.element(page.getByRole('link', { name: 'Explore self-hosting' })).not.toBeInTheDocument();
  });

  it('links the self-hosting section to the open source page', async () => {
    render(Pricing);

    await expect
      .element(page.getByRole('link', { name: 'Why Open Source' }))
      .toHaveAttribute('href', appRoutes.openSource);
  });
});

describe('Pricing page organization and people features', () => {
  afterEach(() => Object.keys(flags).forEach(key => delete flags[key]));

  it('breaks down what is free and which plan the paid parts need', async () => {
    flags.OrganizationsEnabled = true;
    flags.FeatureProjectWebhooks = true;
    render(Pricing);

    await expect.element(page.getByRole('heading', { name: 'People and Growth', level: 3 })).toBeInTheDocument();
    for (const feature of [
      'Organization roles, reporting lines, an org chart and a Directory',
      'Profiles, a skill catalog, a skills matrix and certification records',
      'Review cycles and project peer reviews with the built-in templates',
      '1:1s, personal goals, competencies and growth plans',
      'Shoutouts, company values and private feedback',
    ]) {
      await expect.element(page.getByText(feature)).toBeInTheDocument();
    }
    await expect.element(premiumItem('Your own review and project review templates')).toHaveTextContent('Team');
    await expect
      .element(premiumItem('Signed webhooks for changes to members, roles and reporting lines'))
      .toHaveTextContent('Organization');
    await expect.element(page.getByText('Your own review templates', { exact: true })).toBeInTheDocument();
    await expect.element(page.getByText('Webhooks for people and structure changes')).toBeInTheDocument();
  });

  it('says nothing of telling other systems where webhooks are off', async () => {
    flags.OrganizationsEnabled = true;
    flags.FeatureProjectWebhooks = false;
    render(Pricing);

    await expect.element(page.getByText(/Pay when you want to ask your own review questions\.$/)).toBeInTheDocument();
    expect(page.getByText(/tell other systems/).query()).toBeNull();
  });

  it('leaves out what the instance does not have', async () => {
    flags.OrganizationsEnabled = false;
    flags.FeatureProjectWebhooks = false;
    render(Pricing);

    await expect.element(page.getByRole('heading', { name: 'Story Mapping', level: 3 })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: 'People and Growth' }).query()).toBeNull();
    expect(page.getByText(/webhooks for people/i).query()).toBeNull();
  });
});
