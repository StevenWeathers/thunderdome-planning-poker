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
];

export const guidePath = (slug: string) => `${appRoutes.guides}/${slug}`;
