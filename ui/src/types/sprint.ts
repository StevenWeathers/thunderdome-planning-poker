import type { ItemProgress } from './workitem';

export type SprintState = 'planned' | 'active' | 'completed';

/** what was recorded of an item in a completed sprint */
export type SprintReportItem = {
  id: string;
  itemKey: string;
  title: string;
  atStart: boolean;
  atEnd: boolean;
  done: boolean;
  /** closed without being delivered, in which case it isn't done */
  dropped?: boolean;
  /** the points counted then, null when it had none to count */
  startPoints: number | null;
  endPoints: number | null;
};

export type Sprint = {
  id: string;
  projectId: string;
  name: string;
  goal: string;
  /** the project team the sprint belongs to, null for one of the whole project */
  teamId: string | null;
  teamName: string;
  /** YYYY-MM-DD, empty when not set */
  startDate: string;
  endDate: string;
  state: SprintState;
  startedAt: string | null;
  completedAt: string | null;
  /** for a completed sprint, as recorded when it was completed */
  progress: ItemProgress;
  createdAt: string;
  updatedAt: string;
};

export type SprintCapacityValues = {
  /** what they have to give when fully available */
  points: number;
  hours: number;
  daysOff: number;
  allocationPercent: number;
};

export type SprintCapacityMember = SprintCapacityValues & {
  user: { id: string; name: string; avatar: string; gravatarHash: string; pictureUrl: string };
  /** false when nothing has been entered, so they give nothing */
  set: boolean;
  /** what is left after time off and allocation */
  effectivePoints: number;
  effectiveHours: number;
};

export type SprintCapacity = {
  /** weekdays in the sprint, 0 when it has no dates */
  workingDays: number;
  members: SprintCapacityMember[];
  points: number;
  hours: number;
  plannedPoints: number;
  /** null when no sprint has been completed */
  averageVelocity: number | null;
};

/** what to do with the unfinished items of a sprint being completed */
export type SprintCompletion = {
  unfinished: 'move' | 'backlog' | 'drop';
  /** the planned sprint they move to */
  targetSprintId: string;
  /** the status dropped items are given */
  statusId?: string;
};

/** a work item that couldn't be dropped */
export type SprintDropItem = {
  id: string;
  itemKey: string;
  title: string;
};
