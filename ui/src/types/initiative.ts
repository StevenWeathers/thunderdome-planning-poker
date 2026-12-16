import type { Objective } from './objective';

export type InitiativeStatus = 'planned' | 'on_track' | 'at_risk' | 'off_track' | 'done';
export type InitiativeView = 'list' | 'plan' | 'roadmap';

export type Initiative = {
  id: string;
  title: string;
  description: string;
  ownerId?: string;
  ownerName?: string;
  /** YYYY-MM-DD */
  startDate: string;
  endDate: string;
  status: InitiativeStatus;
  /** the work it groups, all of it whether or not the viewer can open it */
  workTotal: number;
  workDone: number;
  /** 0 to 1: the share of that work that is done */
  progress: number;
  itemCount: number;
  /** the teams whose column of the planning board it is placed in */
  teamIds: string[];
  /** the scope that owns it, only the one it has is set; a department's organization is given as well */
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
  scopeName: string;
  createdAt: string;
  updatedAt: string;
};

export type InitiativeItem = {
  id: string;
  title: string;
  key?: string;
  projectId: string;
  project: string;
  done: number;
  total: number;
  points: number;
  /** the team whose column it is placed in */
  teamId?: string;
};

export type InitiativeDetail = Initiative & {
  items: InitiativeItem[];
  /** how many items grouped the viewer can't open, given as a count only */
  hiddenCount: number;
  /** the objectives the viewer can open whose key results count the initiative */
  objectives: Objective[];
};

export type InitiativeFilter = {
  /** a quarter as YYYY-Q1 to YYYY-Q4, empty for all periods */
  period: string;
  ownerId: string;
  status: string;
};

export type InitiativePlanCard = {
  id: string;
  title: string;
  status: InitiativeStatus;
  points: number;
  itemCount: number;
  progress: number;
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
};

export type InitiativePlanColumn = {
  teamId: string;
  team: string;
  capacity: number;
  planned: number;
  over: boolean;
  initiatives: InitiativePlanCard[];
};

export type InitiativePlan = {
  periodFrom: string;
  periodTo: string;
  columns: InitiativePlanColumn[];
  unplaced: Initiative[];
};

export type InitiativeBar = {
  initiative: Initiative;
  /** where the bar starts and how wide it is, in percent of the roadmap */
  left: number;
  width: number;
};

export type InitiativeMonth = {
  /** YYYY-MM */
  key: string;
  left: number;
  width: number;
};

export type InitiativeRoadmapLayout = {
  from: string;
  to: string;
  months: InitiativeMonth[];
  bars: InitiativeBar[];
};
