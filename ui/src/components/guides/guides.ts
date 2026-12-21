// The agile guides there are, which the index and the related guides list. Their text is English only, so it stays out
// of the translation files. Each guide's content is loaded with its page, never with the index.
import { appRoutes } from '../../config';
import type { ModuleLoader } from '../../pageLoader';

export interface Guide {
  slug: string;
  title: string;
  summary: string;
  // the preview, from e2e/screenshots, its tile in the index shows
  picture: string;
  load: ModuleLoader;
}

export const guides: Guide[] = [
  {
    slug: 'story-mapping',
    title: 'Story Mapping',
    summary:
      'Lay your product out along the journey your users take, find what is missing, and slice releases that are useful on their own.',
    picture: 'story_mapping_guide_tile',
    load: () => import('../../pages/guides/StoryMappingGuide.svelte'),
  },
  {
    slug: 'planning-poker',
    title: 'Planning Poker',
    summary:
      'Estimate together: everyone votes in private, reveals at once, and the differences show what needs talking about.',
    picture: 'planning_poker_guide_tile',
    load: () => import('../../pages/guides/PlanningPokerGuide.svelte'),
  },
  {
    slug: 'retrospectives',
    title: 'Retrospectives',
    summary: 'Look back together at how the team works, agree a few changes with owners, and check on them next time.',
    picture: 'retrospective_guide_tile',
    load: () => import('../../pages/guides/RetrospectivesGuide.svelte'),
  },
  {
    slug: 'daily-standup',
    title: 'Daily Standup',
    summary: 'Coordinate towards the sprint goal in a few minutes, live or in writing, and get blockers moving.',
    picture: 'daily_standup_guide_tile',
    load: () => import('../../pages/guides/DailyStandupGuide.svelte'),
  },
  {
    slug: 'sprint-planning',
    title: 'Sprint Planning',
    summary: 'Agree on a sprint goal, take on what fits the team’s capacity, and know how to start.',
    picture: 'sprint_planning_guide_tile',
    load: () => import('../../pages/guides/SprintPlanningGuide.svelte'),
  },
  {
    slug: 'sprint-review',
    title: 'Sprint Review',
    summary: 'Look at the working product with stakeholders, and let what they say change the backlog.',
    picture: 'sprint_review_guide_tile',
    load: () => import('../../pages/guides/SprintReviewGuide.svelte'),
  },
  {
    slug: 'backlog-refinement',
    title: 'Backlog Refinement',
    summary: 'Split stories, write acceptance criteria and get the next items small and clear enough to plan.',
    picture: 'backlog_refinement_guide_tile',
    load: () => import('../../pages/guides/BacklogRefinementGuide.svelte'),
  },
];

export const guidePath = (slug: string) => `${appRoutes.guides}/${slug}`;
