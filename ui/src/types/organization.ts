export type Organization = {
  createdDate: string;
  id: string;
  name: string;
  /** one of the label colors, gray when none was chosen */
  color?: string;
  /** when the logo was uploaded in milliseconds, 0 when there is none */
  logoVersion?: number;
  updatedDate: string;
};

export type Department = {
  createdDate: string;
  id: string;
  name: string;
  /** one of the label colors, gray when none was chosen */
  color?: string;
  /** when the logo was uploaded in milliseconds, 0 when there is none */
  logoVersion?: number;
  updatedDate: string;
};

export type DepartmentUser = {
  avatar: string;
  email: string;
  gravatarHash: string;
  id: string;
  name: string;
  role: string;
  country?: string;
};

/** the counts shown on the organization page, the recent ones being of the last 30 days */
export type OrganizationMetrics = {
  user_count: number;
  department_count: number;
  team_count: number;
  project_count: number;
  recent_poker_count: number;
  recent_retro_count: number;
  recent_storyboard_count: number;
  recent_team_checkin_count: number;
};

/** a department or team someone is a member of */
export type OrganizationPlaceGroup = {
  id: string;
  name: string;
  color: string;
  logoVersion: number;
  /** of a team that is in a department */
  departmentId?: string;
};

export type OrganizationPlacePerson = {
  id: string;
  name: string;
  roleName: string;
};

/** where the person looking fits in an organization */
export type OrganizationPlace = {
  departments: OrganizationPlaceGroup[];
  teams: OrganizationPlaceGroup[];
  managers: OrganizationPlacePerson[];
  reports: OrganizationPlacePerson[];
};

export type OrganizationAttentionPlace = {
  departmentId?: string;
  teamId?: string;
  name: string;
  count: number;
};

export type OrganizationAttention = {
  pendingInvites: OrganizationAttentionPlace[];
  expiredInvites: OrganizationAttentionPlace[];
  membersWithoutTeam: { id: string; name: string }[];
  teamsWithoutAdmin: OrganizationAttentionPlace[];
  expiringCredentials: number;
  onboardings: OrganizationAttentionPlace[];
};

export type OrganizationSetup = {
  departments: boolean;
  teams: boolean;
  invites: boolean;
  sso: boolean;
  roles: boolean;
  structureEnabled: boolean;
  dismissed: boolean;
};
