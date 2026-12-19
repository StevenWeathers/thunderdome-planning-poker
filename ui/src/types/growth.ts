import type { Competency, CompetencyRole, SkillChoice } from './competency';

/** canWrite is false for someone who only looks on */
export type GrowthOrganization = { id: string; name: string; canWrite: boolean };

export type GrowthPerson = { id: string; name: string };

/** someone else's rating of the person, mine being the reader's own */
export type GrowthRating = { raterName: string; level: number; mine: boolean };

/** self is the level they rated themselves, 0 where not */
export type GrowthCompetency = Competency & { self: number; ratings: GrowthRating[] };

export type GrowthAction = {
  id: string;
  title: string;
  note: string;
  competencyId: string;
  competencyName: string;
  /** the catalog skill pointed at, empty without one */
  skillId?: string;
  skillName?: string;
  /** those offering to mentor that skill */
  mentors?: { id: string; name: string }[];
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
  /** those an action can point at */
  skills?: SkillChoice[];
};
