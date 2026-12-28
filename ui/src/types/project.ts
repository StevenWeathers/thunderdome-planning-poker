import type { RoadmapHealth } from './roadmap';

export type ProjectTeam = {
  id: string;
  name: string;
  color?: string;
  /** when the logo was uploaded in milliseconds, 0 when there is none */
  logoVersion?: number;
  departmentId: string | null;
  departmentName: string;
  /** whether the user may create the project's sessions for this team */
  canUse: boolean;
};

export type ProjectOwner = {
  id: string;
  name: string;
  color?: string;
  /** when the logo was uploaded in milliseconds, 0 when there is none */
  logoVersion?: number;
  /** whether the user may open the entity's own pages */
  canView: boolean;
};

/** a part of a project its admins can turn off */
export type ProjectFeature =
  | 'board'
  | 'backlog'
  | 'sprints'
  | 'releases'
  | 'timeline'
  | 'roadmaps'
  | 'reports'
  | 'timeTracking'
  | 'poker'
  | 'retros'
  | 'sprintReviews'
  | 'storyboards'
  | 'wiki'
  | 'traceability'
  | 'tests'
  | 'incidents'
  | 'services'
  | 'feedback'
  | 'dependencies'
  | 'diagrams'
  | 'sketchboards'
  | 'risks'
  | 'cycles'
  | 'cooldown'
  | 'pitches'
  | 'hillCharts';

export type ProjectMeta = {
  disabledFeatures?: ProjectFeature[];
  /** how long a cycle is suggested to be when there is none before it */
  cycleWeeks?: number;
  sprintWeeks?: number;
  cooldownWeeks?: number;
  bigAppetiteWeeks?: number;
  smallAppetiteWeeks?: number;
  /** whether the project asks for sign-off of its requirements */
  requirementApproval?: boolean;
  role: string;
  canManage: boolean;
  /** whether the project gets what needs its owner to be subscribed, undefined from a server that does not say */
  paid?: boolean;
  canLeave: boolean;
  /** when the project was archived, which makes it read only until it is restored */
  archivedAt?: string | null;
  archivedByName?: string;
  organization: ProjectOwner | null;
  department: ProjectOwner | null;
  team: ProjectOwner | null;
};

/** the setup of a project saved to start other projects from */
export type ProjectTemplate = {
  id: string;
  name: string;
  /** how many sample work items it holds */
  itemCount: number;
  /** the features it starts a project without */
  disabledFeatures: ProjectFeature[];
  /** it belongs to a parent of the organization, department or team asked about */
  inherited: boolean;
  createdAt: string;
  updatedAt: string;
};

/** a project whose latest status update is at risk or off track */
export type TroubledProject = {
  id: string;
  projectKey: string;
  name: string;
  color: string;
  logoVersion: number;
  health: RoadmapHealth;
  healthDate: string;
};
