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
  /** the mean of the ceremony hours of the members */
  ceremonyHoursPerPerson?: number;
  /** whether those hours were taken from what the members give */
  ceremoniesSubtracted?: boolean;
  endPoints: number | null;
};

export type Sprint = {
  id: string;
  /** the last day of the cooldown after it, empty without an end date */
  cooldownEndDate?: string;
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
  /** how much of their working time goes to planned work */
  focusPercent: number;
  /** how many of the sprint's weekdays they work, after working days, time off and holidays */
  availableDays: number;
  /** the work assigned to them in the sprint, shared with the others assigned */
  plannedPoints: number;
  plannedHours: number;
  /** the time of the scheduled ceremonies they attend in the sprint */
  ceremonyHours?: number;
  over: boolean;
};

export type SprintCapacity = {
  /** weekdays in the sprint, 0 when it has no dates */
  workingDays: number;
  /** days off in the sprint that apply to its members */
  holidays: { id: string; name: string; date: string; scope: string }[];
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
  /** the unfinished bets carried on into another sprint, the others are dropped */
  extend?: { itemId: string; targetSprintId: string }[];
};

/** a work item that couldn't be dropped */
export type SprintDropItem = {
  id: string;
  itemKey: string;
  title: string;
};

/** a sprint a retro can be linked to, told with the project it is of */
export type SprintChoice = {
  id: string;
  name: string;
  projectId: string;
  projectName: string;
  /** the sprint's team, or else its project's */
  teamId?: string;
  state: SprintState;
  startDate: string;
  endDate: string;
  completedAt?: string;
};
