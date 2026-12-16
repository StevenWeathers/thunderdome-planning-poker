/** a quantity of work, as items and as the story points that are numbers */
export type Amount = { items: number; points: number };

export type ReportUnit = keyof Amount;

export type BurndownDay = {
  /** YYYY-MM-DD */
  date: string;
  /** null for days that haven't happened */
  remaining: Amount | null;
  total: Amount | null;
  ideal: Amount | null;
};

export type SprintBurndown = {
  /** the work in the sprint when it started */
  start: Amount;
  days: BurndownDay[];
};

export type SprintVelocity = {
  id: string;
  name: string;
  completedAt: string;
  committed: Amount;
  completed: Amount;
};

export type CycleTimeItem = {
  id: string;
  itemKey: string;
  title: string;
  finishedAt: string;
  leadDays: number;
  /** null when it was never in progress */
  cycleDays: number | null;
  /** its story points, 0 when they aren't a number or items under it have their own */
  points: number;
};

/** how long the work in progress has been going */
export type CardAges = {
  /** days since each item in progress first started, by item ID */
  ageDays: Record<string, number>;
  /** the age past which an item is slow, null until enough items have finished to say */
  slowAfterDays: number | null;
};

/** someone who logged work in the period, with all they logged whoever the timesheet is limited to */
export type TimesheetMember = {
  /** empty for work whose author's account is gone */
  id: string;
  name: string;
  totalMinutes: number;
};

/** the time one member logged on one work item, on the day the work started */
export type TimesheetRow = {
  userId: string;
  itemId: string;
  itemKey: string;
  itemTitle: string;
  /** YYYY-MM-DD in the viewer's time zone */
  date: string;
  minutes: number;
};

export type Timesheet = {
  /** the first and last day, YYYY-MM-DD */
  from: string;
  to: string;
  members: TimesheetMember[];
  rows: TimesheetRow[];
};

/** how many work items were in each status category at the end of a day */
export type FlowDay = {
  /** YYYY-MM-DD */
  date: string;
  todo: number;
  inProgress: number;
  done: number;
};

export type CumulativeFlow = {
  days: FlowDay[];
};

export type CreatedResolvedDay = {
  /** YYYY-MM-DD */
  date: string;
  created: number;
  resolved: number;
};

export type CreatedResolved = {
  days: CreatedResolvedDay[];
};

export type ReleaseBurnupDay = {
  /** YYYY-MM-DD */
  date: string;
  /** all the work in the release, null for days that haven't happened */
  scope: Amount | null;
  /** what of it is finished */
  done: Amount | null;
};

export type ReleaseBurnup = {
  /** YYYY-MM-DD, empty when the release has none */
  targetDate: string;
  days: ReleaseBurnupDay[];
};
