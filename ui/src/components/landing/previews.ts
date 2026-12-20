import { PathPrefix } from '../../config';

// The date in the names of the product previews in public/img/previews, made by e2e/screenshots. Change it after
// capturing a new set.
export const previewStamp = '20261205';

// Previews that were captured again on their own, by name, so that only they get a new date in their file names.
// Add a name here after retaking one scene, and fold them into previewStamp the next time the whole set is taken.
export const previewStamps: Record<string, string> = {
  health_check: '20261220',
  mcp: '20261212',
  org_chart: '20261220',
  org_growth: '20261220',
  org_overview: '20261220',
  org_reviews: '20261220',
  org_shoutouts: '20261220',
  org_skills: '20261220',
  poker_async: '20261212',
  poker_create: '20261212',
  poker_game: '20261212',
  poker_import: '20261212',
  poker_results: '20261212',
  poker_summary: '20261212',
  project_backlog: '20261220',
  project_board: '20261220',
  project_form: '20261220',
  project_item: '20261220',
  project_reports: '20261220',
  project_timeline: '20261220',
  project_wiki: '20261220',
  retro_actions: '20261208',
  retro_brainstorm: '20261208',
  retro_comments: '20261208',
  retro_create: '20261208',
  retro_discuss: '20261208',
  retro_group: '20261208',
  retro_results: '20261208',
  retro_trends: '20261208',
  retro_vote: '20261208',
  storyboard: '20261207',
  storyboard_overview: '20261207',
  storyboard_story: '20261207',
  storyboard_users: '20261207',
  team_agreement: '20261220',
  team_availability: '20261220',
  team_blockers: '20261220',
  team_checkins: '20261220',
  team_directory: '20261220',
  team_initiatives: '20261220',
  team_objectives: '20261220',
  team_objective_detail: '20261220',
  team_onboarding: '20261220',
  team_parking_lot: '20261220',
  team_roadmap: '20261220',
  team_services: '20261220',
  team_standup: '20261220',
  team_wiki: '20261220',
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
