export type WorkloadUnit = 'hours' | 'points' | 'count';
export type WorkloadGranularity = 'day' | 'week' | 'month';

export type WorkloadCell = {
  load: number;
  /** how many of the items have no estimate in the unit */
  unestimated: number;
  /** whether the load is more than the capacity */
  over: boolean;
};

export type WorkloadRow = {
  projectId?: string;
  projectKey?: string;
  projectName?: string;
  cells: WorkloadCell[];
  unscheduled: WorkloadCell;
  /** what the sprints give in each period, null for a project with no sprint in the range */
  capacity: number[] | null;
};

export type WorkloadData = {
  unit: WorkloadUnit;
  granularity: WorkloadGranularity;
  /** YYYY-MM-DD, first to last day */
  periods: { start: string; end: string }[];
  projects: WorkloadRow[];
  total: WorkloadRow;
};
