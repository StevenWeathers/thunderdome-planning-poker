import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import ProjectReleases from '../project/ProjectReleases.svelte';
import ProjectBacklog from '../project/ProjectBacklog.svelte';
import ProjectIncidents from '../project/ProjectIncidents.svelte';
import ProjectFeedback from '../project/ProjectFeedback.svelte';
import ProjectWiki from '../project/ProjectWiki.svelte';
import Roadmaps from '../roadmap/Roadmaps.svelte';
import Objectives from '../objective/Objectives.svelte';
import OwnerWiki from '../wiki/OwnerWiki.svelte';
import Services from '../catalog/Services.svelte';
import TeamAgreement from '../team/TeamAgreement.svelte';
import TeamAvailability from '../team/TeamAvailability.svelte';
import TeamWorkload from '../team/TeamWorkload.svelte';
import OneOnOnes from '../OneOnOnes.svelte';
import PrivateFeedback from '../PrivateFeedback.svelte';
import ReviewTemplates from '../ReviewTemplates.svelte';
import Shoutouts from '../Shoutouts.svelte';
import TeamShoutouts from '../team/TeamShoutouts.svelte';
import MyGrowth from '../MyGrowth.svelte';
import Review from '../Review.svelte';
import TeamHealthChecks from '../team/TeamHealthChecks.svelte';
import OrganizationSkills from '../organization/OrganizationSkills.svelte';

// the links show before anything has loaded, so the API never needs to answer
const props = () => ({
  xfetch: vi.fn(() => new Promise<Response>(() => {})),
  notifications: { success: vi.fn(), danger: vi.fn() } as any,
  router: { route: vi.fn() } as any,
});

describe('links from signed in pages to their guides', () => {
  beforeEach(() => user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any));

  it.each([
    ['releases', ProjectReleases, { projectId: 'p1' }, 'release planning', 'release-planning'],
    ['roadmaps', Roadmaps, { teamId: 't1' }, 'release planning', 'release-planning'],
    ['backlog', ProjectBacklog, { projectId: 'p1' }, 'prioritization', 'prioritization'],
    ['objectives', Objectives, { teamId: 't1' }, 'objectives and key results', 'objectives-and-key-results'],
    ['working agreement', TeamAgreement, { teamId: 't1' }, 'team agreements', 'team-agreements'],
    ['incidents', ProjectIncidents, { projectId: 'p1' }, 'blameless postmortems', 'blameless-postmortems'],
    ['feedback', ProjectFeedback, { projectId: 'p1' }, 'feedback loops', 'customer-feedback-loops'],
    ['project wiki', ProjectWiki, { projectId: 'p1' }, 'decision records', 'decision-records'],
    ['team wiki', OwnerWiki, { teamId: 't1' }, 'decision records', 'decision-records'],
    ['availability', TeamAvailability, { teamId: 't1' }, 'capacity planning', 'capacity-planning'],
    ['workload', TeamWorkload, { teamId: 't1' }, 'capacity planning', 'capacity-planning'],
    ['services', Services, { teamId: 't1' }, 'service ownership', 'service-ownership'],
    ['one-on-ones', OneOnOnes, {}, 'one-on-ones', 'one-on-ones'],
    ['private feedback', PrivateFeedback, {}, 'SOIA feedback', 'soia-feedback'],
    ['private feedback, received', PrivateFeedback, {}, 'receiving feedback', 'receiving-feedback'],
    ['review templates', ReviewTemplates, { organizationId: 'o1' }, 'SOIA feedback', 'soia-feedback'],
    ['shoutouts', Shoutouts, {}, 'peer feedback', 'peer-feedback'],
    ['team shoutouts', TeamShoutouts, { teamId: 't1' }, 'peer feedback', 'peer-feedback'],
    ['my growth', MyGrowth, {}, 'performance reviews', 'reviews-and-growth'],
    ['review', Review, { pairingId: 'r1' }, 'performance reviews', 'reviews-and-growth'],
    ['health checks', TeamHealthChecks, { teamId: 't1' }, 'health checks', 'team-health-checks'],
    ['skills', OrganizationSkills, { organizationId: 'o1' }, 'skills matrices', 'skills-matrix'],
  ])('%s', async (_, Page: any, ids, topic, slug) => {
    render(Page, { ...props(), ...ids });

    await expect
      .element(page.getByRole('link', { name: `New to ${topic}? Read the guide` }))
      .toHaveAttribute('href', `/guides/${slug}`);
  });
});
