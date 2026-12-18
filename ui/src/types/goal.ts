import type { KeyResult, ObjectivePeriodKind, ObjectiveStatus, ObjectiveUpdate } from './objective';

export type GoalVisibility = 'leads' | 'team' | 'organization';

export type Goal = {
  id: string;
  organizationId: string;
  userId: string;
  userName: string;
  title: string;
  description: string;
  /** what it rolls up to, empty where the reader can't open that */
  objectiveId: string;
  objectiveTitle: string;
  periodKind: ObjectivePeriodKind;
  /** YYYY-MM-DD */
  periodStart: string;
  periodEnd: string;
  status: ObjectiveStatus;
  statusNote: string;
  visibility: GoalVisibility;
  /** 0 to 1 */
  progress: number;
  /** true for the person whose goal it is */
  canEdit: boolean;
};

export type GoalDetail = Goal & {
  keyResults: KeyResult[];
  updates: ObjectiveUpdate[];
};

/** canWrite is false for someone who only looks on */
export type GoalOrganization = { id: string; name: string; canWrite: boolean };

export type GoalObjective = { id: string; title: string; scopeName: string };
