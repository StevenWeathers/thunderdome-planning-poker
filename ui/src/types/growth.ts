import type { Competency, CompetencyRole } from './competency';

/** canWrite is false for someone who only looks on */
export type GrowthOrganization = { id: string; name: string; canWrite: boolean };

export type GrowthPerson = { id: string; name: string };

/** self and lead are the levels rated, 0 where not */
export type GrowthCompetency = Competency & { self: number; lead: number; leadName: string };

export type GrowthAction = {
  id: string;
  title: string;
  note: string;
  competencyId: string;
  competencyName: string;
  /** YYYY-MM-DD, empty without one */
  dueDate: string;
  /** YYYY-MM-DD, empty while open */
  doneDate: string;
  canDelete: boolean;
};

export type GrowthProfile = {
  userId: string;
  userName: string;
  own: boolean;
  canWrite: boolean;
  /** one's own rating, or the lead's */
  canRate: boolean;
  competencies: GrowthCompetency[];
  roles: CompetencyRole[];
  actions: GrowthAction[];
};
