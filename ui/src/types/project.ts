export type ProjectTeam = {
  id: string;
  name: string;
  departmentId: string | null;
  departmentName: string;
  /** whether the user may create the project's sessions for this team */
  canUse: boolean;
};

export type ProjectOwner = {
  id: string;
  name: string;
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
  | 'storyboards';

export type ProjectMeta = {
  disabledFeatures?: ProjectFeature[];
  role: string;
  canManage: boolean;
  /** whether the project gets what needs its owner to be subscribed, undefined from a server that does not say */
  paid?: boolean;
  canLeave: boolean;
  organization: ProjectOwner | null;
  department: ProjectOwner | null;
  team: ProjectOwner | null;
};
