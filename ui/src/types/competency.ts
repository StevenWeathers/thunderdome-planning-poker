export type CompetencyOrganization = { id: string; name: string };

export type Competency = {
  id: string;
  name: string;
  description: string;
  /** what each level looks like, the first being level 1 */
  levels: string[];
};

export type CompetencyRole = {
  id: string;
  name: string;
  departmentId: string;
  departmentName: string;
  /** a role the reader holds */
  mine: boolean;
  canManage: boolean;
  expected: { competencyId: string; level: number }[];
};

export type CompetencyLibrary = {
  /** may define the competencies */
  canManage: boolean;
  competencies: Competency[];
  roles: CompetencyRole[];
};
