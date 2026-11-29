export type ProjectTeam = {
  id: string;
  name: string;
  departmentId: string | null;
  departmentName: string;
  /** whether the user may create the project's sessions for this team */
  canUse: boolean;
};
