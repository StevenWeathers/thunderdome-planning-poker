import type { RiskRef } from './risk';
export type ObjectiveStatus = 'on_track' | 'at_risk' | 'off_track';
export type ObjectivePeriodKind = 'quarter' | 'custom';
export type KeyResultSource = 'manual' | 'items' | 'epics' | 'releases' | 'initiatives';

export type Objective = {
  id: string;
  title: string;
  description: string;
  ownerId?: string;
  ownerName?: string;
  parentId?: string;
  parentTitle?: string;
  periodKind: ObjectivePeriodKind;
  /** YYYY-MM-DD */
  periodStart: string;
  periodEnd: string;
  status: ObjectiveStatus;
  statusNote: string;
  /** 0 to 1: the average of its key results and the objectives that roll up to it */
  progress: number;
  /** the scope that owns it, only the one it has is set; a department's organization is given as well */
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
  scopeName: string;
  keyResultCount: number;
  /** the objectives that roll up to it, whether or not the viewer can open them */
  childCount: number;
  /** set on an objective above those asked for, given to show what they roll up to */
  context: boolean;
  createdAt: string;
  updatedAt: string;
};

export type KeyResult = {
  id: string;
  objectiveId: string;
  title: string;
  unit: string;
  source: KeyResultSource;
  startValue: number;
  targetValue: number;
  /** by hand for a manual key result, otherwise the share of work done in percent */
  currentValue: number;
  /** 0 to 1 */
  progress: number;
  workTotal: number;
  workDone: number;
  position: number;
};

export type ObjectiveRelated = {
  id: string;
  title: string;
  key?: string;
  detail?: string;
  projectId?: string;
  /** the scope that owns an initiative, to link to it */
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
  done: number;
  total: number;
};

export type KeyResultDetail = KeyResult & {
  linked: ObjectiveRelated[];
  /** how many counted things the viewer can't open, given as a count only */
  hiddenCount: number;
};

export type ObjectiveUpdateValue = {
  keyResultId: string;
  title: string;
  value: number;
};

export type ObjectiveUpdate = {
  /** those behind an At risk check-in that the viewer can view */
  risks?: RiskRef[];
  id: string;
  userId?: string;
  userName?: string;
  status: ObjectiveStatus;
  note: string;
  progress: number;
  keyResults: ObjectiveUpdateValue[];
  createdAt: string;
};

export type ObjectiveDetail = Objective & {
  keyResults: KeyResultDetail[];
  children: Objective[];
  updates: ObjectiveUpdate[];
  canCheckIn: boolean;
};

export type ObjectiveFilter = {
  /** a quarter as YYYY-Q1 to YYYY-Q4, empty for all periods */
  period: string;
  ownerId: string;
  teamId: string;
  status: string;
};

export type ObjectiveTreeNode = {
  objective: Objective;
  children: ObjectiveTreeNode[];
};
