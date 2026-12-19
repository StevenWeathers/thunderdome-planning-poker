export type CompetencyOrganization = { id: string; name: string };

/** a catalog skill that can be linked */
export type SkillChoice = { id: string; name: string; category: string };

/** level is the skill level expected, empty when any will do */
export type CompetencySkill = SkillChoice & { retired: boolean; level: string };

export type Competency = {
  id: string;
  name: string;
  description: string;
  /** what each level looks like, the first being level 1 */
  levels: string[];
  /** related catalog skills, none while profiles are off */
  skills?: CompetencySkill[];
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
  /** those that can be related to a competency, for who may define them */
  skills?: SkillChoice[];
};

/** what saving a competency sends */
export type CompetencyInput = Pick<Competency, 'name' | 'description' | 'levels'> & {
  skills?: { skillId: string; level: string }[];
};
