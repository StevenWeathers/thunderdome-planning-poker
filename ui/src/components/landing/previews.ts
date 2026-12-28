import { PathPrefix } from '../../config';

// The date in the names of the product previews in public/img/previews, made by e2e/screenshots. Change it after
// capturing a new set.
export const previewStamp = '20261220';

// Previews that were captured again on their own, by name, so that only they get a new date in their file names.
// Add a name here after retaking one scene, and fold them into previewStamp the next time the whole set is taken.
export const previewStamps: Record<string, string> = {
  scrum_guide: '20261221',
  scrum_guide_tile: '20261221',
  kanban_guide: '20261221',
  kanban_guide_tile: '20261221',
  ways_of_working_guide: '20261222',
  ways_of_working_guide_tile: '20261222',
  shape_up_guide: '20261222',
  shape_up_guide_tile: '20261222',
  soia_guide: '20261221',
  soia_guide_tile: '20261221',
  receiving_feedback_guide: '20261221',
  receiving_feedback_guide_tile: '20261221',
  one_on_one_guide: '20261221',
  one_on_one_guide_tile: '20261221',
  prioritization_guide: '20261221',
  prioritization_guide_tile: '20261221',
  tech_debt_guide: '20261221',
  tech_debt_guide_tile: '20261221',
  postmortem_guide: '20261221',
  postmortem_guide_tile: '20261221',
  feedback_loop_guide: '20261221',
  feedback_loop_guide_tile: '20261221',
  daily_standup_guide: '20261221',
  daily_standup_guide_tile: '20261221',
  sprint_planning_guide: '20261221',
  sprint_planning_guide_tile: '20261221',
  sprint_review_guide: '20261228',
  sprint_review_guide_follow_ups: '20261228',
  sprint_review_guide_summary: '20261228',
  sprint_review_guide_tile: '20261228',
  backlog_refinement_guide: '20261221',
  backlog_refinement_guide_tile: '20261221',
  planning_poker_guide: '20261221',
  planning_poker_guide_tile: '20261221',
  selfhost_admin_dashboard: '20261221',
  selfhost_configuration: '20261221',
  selfhost_system_status: '20261221',
  retrospective_guide: '20261221',
  retrospective_guide_tile: '20261221',
  story_mapping_guide: '20261223',
  story_mapping_guide_tile: '20261223',
  storyboard: '20261223',
  storyboard_overview: '20261223',
  storyboard_story: '20261224',
  storyboard_users: '20261223',
  project_diagram: '20261224',
  sketchboard: '20261226',
  poker_affinity: '20261227',
  sprint_review_create: '20261228',
  sprint_review_present: '20261228',
  sprint_review_follow_up: '20261228',
  sprint_review_summary: '20261228',
  test_management_guide: '20261227',
  test_management_guide_tile: '20261227',
  project_tests: '20261228',
};

export interface Shot {
  // the preview's name without date or theme, such as poker_game
  name: string;
  alt: string;
}

export function previewSources(name: string) {
  const base = `${PathPrefix}/img/previews/${name}_${previewStamps[name] ?? previewStamp}`;
  return { light: `${base}_light.png`, dark: `${base}_dark.png` };
}
