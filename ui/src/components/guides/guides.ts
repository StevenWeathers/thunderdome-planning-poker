// The guides there are, and their categories, which the index, category pages, footer and related guides list. Their
// text is English only, so it stays out of the translation files, apart from the category names in the footer. Each
// guide's content is loaded with its page, never with the index.
import { appRoutes } from '../../config';
import type { ModuleLoader } from '../../pageLoader';

// Category and guide slugs share the addresses below /guides, so none may repeat.
// A category's page is also listed in internal/http/pagemeta.go and sitemap.go, from its first guide on.
export const categories = [
  {
    slug: 'agile-ceremonies',
    title: 'Agile Ceremonies',
    intro: 'The events and practices a team repeats to plan, build, review and improve its work.',
    label: 'guidesAgileCeremonies',
  },
  {
    slug: 'ways-of-working',
    title: 'Ways of Working',
    intro: 'Scrum, Kanban and choosing how to work, agile or not.',
    label: 'guidesWaysOfWorking',
  },
  {
    slug: 'project-management',
    title: 'Project Management',
    intro: 'Planning, forecasting, prioritization, objectives and the agreements a team works by.',
    label: 'guidesProjectManagement',
  },
  {
    slug: 'feedback-and-growth',
    title: 'Feedback and Growth',
    intro: 'Giving and receiving feedback, one-on-ones, reviews, health checks, skills and feedback loops.',
    label: 'guidesFeedbackAndGrowth',
  },
] as const;

export type CategorySlug = (typeof categories)[number]['slug'];

export interface Guide {
  slug: string;
  category: CategorySlug;
  title: string;
  summary: string;
  // the preview, from e2e/screenshots, its tile in the index shows
  picture: string;
  load: ModuleLoader;
}

export const guides: Guide[] = [
  {
    slug: 'story-mapping',
    category: 'agile-ceremonies',
    title: 'Story Mapping',
    summary:
      'Lay your product out along the journey your users take, find what is missing, and slice releases that are useful on their own.',
    picture: 'story_mapping_guide_tile',
    load: () => import('../../pages/guides/StoryMappingGuide.svelte'),
  },
  {
    slug: 'planning-poker',
    category: 'agile-ceremonies',
    title: 'Planning Poker',
    summary:
      'Estimate together: everyone votes in private, reveals at once, and the differences show what needs talking about.',
    picture: 'planning_poker_guide_tile',
    load: () => import('../../pages/guides/PlanningPokerGuide.svelte'),
  },
  {
    slug: 'retrospectives',
    category: 'agile-ceremonies',
    title: 'Retrospectives',
    summary: 'Look back together at how the team works, agree a few changes with owners, and check on them next time.',
    picture: 'retrospective_guide_tile',
    load: () => import('../../pages/guides/RetrospectivesGuide.svelte'),
  },
  {
    slug: 'daily-standup',
    category: 'agile-ceremonies',
    title: 'Daily Standup',
    summary: 'Coordinate towards the sprint goal in a few minutes, live or in writing, and get blockers moving.',
    picture: 'daily_standup_guide_tile',
    load: () => import('../../pages/guides/DailyStandupGuide.svelte'),
  },
  {
    slug: 'sprint-planning',
    category: 'agile-ceremonies',
    title: 'Sprint Planning',
    summary: 'Agree on a sprint goal, take on what fits the team’s capacity, and know how to start.',
    picture: 'sprint_planning_guide_tile',
    load: () => import('../../pages/guides/SprintPlanningGuide.svelte'),
  },
  {
    slug: 'sprint-review',
    category: 'agile-ceremonies',
    title: 'Sprint Review',
    summary: 'Look at the working product with stakeholders, and let what they say change the backlog.',
    picture: 'sprint_review_guide_tile',
    load: () => import('../../pages/guides/SprintReviewGuide.svelte'),
  },
  {
    slug: 'backlog-refinement',
    category: 'agile-ceremonies',
    title: 'Backlog Refinement',
    summary: 'Split stories, write acceptance criteria and get the next items small and clear enough to plan.',
    picture: 'backlog_refinement_guide_tile',
    load: () => import('../../pages/guides/BacklogRefinementGuide.svelte'),
  },
  {
    slug: 'scrum',
    category: 'ways-of-working',
    title: 'Scrum',
    summary: 'Short sprints, three accountabilities and a goal for each, and how the events fit together.',
    picture: 'scrum_guide_tile',
    load: () => import('../../pages/guides/ScrumGuide.svelte'),
  },
  {
    slug: 'kanban',
    category: 'ways-of-working',
    title: 'Kanban',
    summary: 'Make work visible, limit how much is underway, and measure how it flows to done.',
    picture: 'kanban_guide_tile',
    load: () => import('../../pages/guides/KanbanGuide.svelte'),
  },
  {
    slug: 'choosing-a-way-of-working',
    category: 'ways-of-working',
    title: 'Choosing a Way of Working',
    summary: 'Compare Scrum, Kanban and Shape Up, and pick from the problems your team has.',
    picture: 'ways_of_working_guide_tile',
    load: () => import('../../pages/guides/WaysOfWorkingGuide.svelte'),
  },
];

export const guidesIn = (category: CategorySlug) => guides.filter(guide => guide.category === category);

// a category is offered only once it has a guide
export const listedCategories = categories.filter(category => guidesIn(category.slug).length > 0);

// the address of a guide or of a category
export const guidePath = (slug: string) => `${appRoutes.guides}/${slug}`;
