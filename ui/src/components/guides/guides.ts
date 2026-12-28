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
    intro: 'Scrum, Kanban, Shape Up and choosing how to work, agile or not.',
    label: 'guidesWaysOfWorking',
  },
  {
    slug: 'project-management',
    title: 'Project Management',
    intro: 'Planning, forecasting, prioritizing and agreeing how to work, and looking after what you build.',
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
    slug: 'shape-up',
    category: 'ways-of-working',
    title: 'Shape Up',
    summary: 'Shape the work, bet a fixed time on it, and give small teams room to build in six week cycles.',
    picture: 'shape_up_guide_tile',
    load: () => import('../../pages/guides/ShapeUpGuide.svelte'),
  },
  {
    slug: 'choosing-a-way-of-working',
    category: 'ways-of-working',
    title: 'Choosing a Way of Working',
    summary: 'Compare Scrum, Kanban and Shape Up, and pick from the problems your team has.',
    picture: 'ways_of_working_guide_tile',
    load: () => import('../../pages/guides/WaysOfWorkingGuide.svelte'),
  },
  {
    slug: 'release-planning',
    category: 'project-management',
    title: 'Release Planning and Forecasting',
    summary: 'Slice useful releases, forecast from what really happened, and say when the answer changes.',
    picture: 'team_roadmap',
    load: () => import('../../pages/guides/ReleasePlanningGuide.svelte'),
  },
  {
    slug: 'prioritization',
    category: 'project-management',
    title: 'Prioritization Techniques',
    summary: 'Value against effort, RICE, WSJF, MoSCoW and cost of delay, and who decides.',
    picture: 'prioritization_guide_tile',
    load: () => import('../../pages/guides/PrioritizationGuide.svelte'),
  },
  {
    slug: 'objectives-and-key-results',
    category: 'project-management',
    title: 'Objectives and Key Results',
    summary: 'Write objectives with measurable key results, check in on them and align teams.',
    picture: 'team_objective_detail',
    load: () => import('../../pages/guides/ObjectivesGuide.svelte'),
  },
  {
    slug: 'team-agreements',
    category: 'project-management',
    title: 'Definition of Ready, Done and Working Agreements',
    summary: 'What a team expects of its work and of each other, written once and revisited.',
    picture: 'team_agreement',
    load: () => import('../../pages/guides/TeamAgreementsGuide.svelte'),
  },
  {
    slug: 'tech-debt',
    category: 'project-management',
    title: 'Managing Tech Debt',
    summary: 'Record what a shortcut costs, make it visible and make room to repay it.',
    picture: 'tech_debt_guide_tile',
    load: () => import('../../pages/guides/TechDebtGuide.svelte'),
  },
  {
    slug: 'blameless-postmortems',
    category: 'project-management',
    title: 'Incidents and Blameless Postmortems',
    summary: 'Restore service first, then learn from what happened without looking for someone to blame.',
    picture: 'postmortem_guide_tile',
    load: () => import('../../pages/guides/PostmortemsGuide.svelte'),
  },
  {
    slug: 'customer-feedback-loops',
    category: 'project-management',
    title: 'Customer Feedback Loops',
    summary: 'Collect, vote, triage, build, and tell people what happened to their idea.',
    picture: 'feedback_loop_guide_tile',
    load: () => import('../../pages/guides/FeedbackLoopsGuide.svelte'),
  },
  {
    slug: 'decision-records',
    category: 'project-management',
    title: 'Decision Records and Team Documentation',
    summary: 'Keep why you decided, and keep the pages people rely on current and easy to find.',
    picture: 'project_wiki',
    load: () => import('../../pages/guides/DecisionRecordsGuide.svelte'),
  },
  {
    slug: 'test-management',
    category: 'project-management',
    title: 'Test Management',
    summary: 'Write checks once, run them on each release and see which requirements are proven.',
    picture: 'test_management_guide_tile',
    load: () => import('../../pages/guides/TestManagementGuide.svelte'),
  },
  {
    slug: 'capacity-planning',
    category: 'project-management',
    title: 'Capacity Planning',
    summary: 'Plan with the time people really have, after holidays, time off and other work.',
    picture: 'team_availability',
    load: () => import('../../pages/guides/CapacityPlanningGuide.svelte'),
  },
  {
    slug: 'service-ownership',
    category: 'project-management',
    title: 'Service Ownership',
    summary: 'Give every running service one team that answers for it, and a place to find out which.',
    picture: 'team_services',
    load: () => import('../../pages/guides/ServiceOwnershipGuide.svelte'),
  },
  {
    slug: 'soia-feedback',
    category: 'feedback-and-growth',
    title: 'SOIA Feedback',
    summary: 'Situation, Observation, Impact, Action: feedback a colleague can use.',
    picture: 'soia_guide_tile',
    load: () => import('../../pages/guides/SOIAGuide.svelte'),
  },
  {
    slug: 'receiving-feedback',
    category: 'feedback-and-growth',
    title: 'Receiving Feedback',
    summary: 'Listen without defending, ask for examples, and decide what to act on.',
    picture: 'receiving_feedback_guide_tile',
    load: () => import('../../pages/guides/ReceivingFeedbackGuide.svelte'),
  },
  {
    slug: 'peer-feedback',
    category: 'feedback-and-growth',
    title: 'Peer Feedback and Recognition',
    summary: 'Praise in the open, correct in private, and don’t save it for review time.',
    picture: 'org_shoutouts',
    load: () => import('../../pages/guides/PeerFeedbackGuide.svelte'),
  },
  {
    slug: 'one-on-ones',
    category: 'feedback-and-growth',
    title: 'One-on-Ones',
    summary: 'A regular conversation that belongs to the report, not a status update.',
    picture: 'one_on_one_guide_tile',
    load: () => import('../../pages/guides/OneOnOnesGuide.svelte'),
  },
  {
    slug: 'reviews-and-growth',
    category: 'feedback-and-growth',
    title: 'Performance Reviews and Growth',
    summary: 'Self, lead, peer and upward reviews that end with something to do next.',
    picture: 'org_growth',
    load: () => import('../../pages/guides/ReviewsGuide.svelte'),
  },
  {
    slug: 'team-health-checks',
    category: 'feedback-and-growth',
    title: 'Team Health Checks',
    summary: 'Ask how it is going, safely, and act on what you hear.',
    picture: 'health_check',
    load: () => import('../../pages/guides/HealthChecksGuide.svelte'),
  },
  {
    slug: 'skills-matrix',
    category: 'feedback-and-growth',
    title: 'Skills Matrices',
    summary: 'Find the skills that rest on one person and plan who learns them next.',
    picture: 'org_skills',
    load: () => import('../../pages/guides/SkillsMatrixGuide.svelte'),
  },
  {
    slug: 'feedback-loops',
    category: 'feedback-and-growth',
    title: 'Feedback Loops in Agile',
    summary: 'The loops from a day to a quarter, how to shorten them and when one is broken.',
    picture: 'retro_actions',
    load: () => import('../../pages/guides/FeedbackCyclesGuide.svelte'),
  },
];

export const guidesIn = (category: CategorySlug) => guides.filter(guide => guide.category === category);

// a category is offered only once it has a guide
export const listedCategories = categories.filter(category => guidesIn(category.slug).length > 0);

// the address of a guide or of a category
export const guidePath = (slug: string) => `${appRoutes.guides}/${slug}`;
