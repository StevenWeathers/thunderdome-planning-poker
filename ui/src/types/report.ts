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

/** one time entry, which is time not on a work item, on the day it started */
export type TimesheetCategoryRow = {
  entryId: string;
  userId: string;
  categoryId: string;
  categoryName: string;
  categoryColor: string;
  /** plain text, empty when there is none */
  description: string;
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
  /** time that is not on a work item, such as a standup */
  categoryRows?: TimesheetCategoryRow[];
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

/** what a share of the futures a forecast played out reached */
export type ForecastLevel = {
  /** that share, a percentage */
  confidence: number;
  /** YYYY-MM-DD, empty when it is too far ahead to say */
  date: string;
  /** at least how many items are finished */
  items: number;
};

export type Forecast = {
  /** how many items were finished in the days it goes by */
  finished: number;
  sampleDays: number;
  /** the day asked about, empty when asking when */
  date: string;
  /** how many items are to be finished, 0 when asking about a date */
  items: number;
  /** empty when too few items were finished to say, or there are none to finish */
  levels: ForecastLevel[];
};

/** work counted, and how much of it is tech debt */
export type TechDebtShare = { total: number; debt: number };

export type TechDebtSprint = {
  id: string;
  name: string;
  completedAt: string;
  completed: TechDebtShare;
};

export type TechDebtMonth = {
  /** YYYY-MM */
  month: string;
  /** the work delivered in the month, and the work open when it ended */
  completed: TechDebtShare;
  backlog: TechDebtShare;
};

/** the open debt flagged for fromDays up to toDays, no limit when toDays is 0 */
export type TechDebtAgeBucket = { fromDays: number; toDays: number; items: number };

export type TechDebtOpenItem = {
  id: string;
  itemKey: string;
  title: string;
  impact: string;
  effort: string;
  ageDays: number;
};

export type TechDebtReport = {
  completed: TechDebtShare;
  backlog: TechDebtShare;
  /** the latest completed sprints, oldest first */
  sprints: TechDebtSprint[];
  /** oldest first, up to the current month */
  months: TechDebtMonth[];
  ages: TechDebtAgeBucket[];
  oldestAgeDays: number;
  /** the oldest open debt first */
  open: TechDebtOpenItem[];
};
