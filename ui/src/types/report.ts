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
};
