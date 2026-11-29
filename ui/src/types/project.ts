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

export type ProjectMeta = {
  role: string;
  canManage: boolean;
  isDirectMember: boolean;
  organization: ProjectOwner | null;
  department: ProjectOwner | null;
  team: ProjectOwner | null;
};
