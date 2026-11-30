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
  /** the points counted then, null when it had none to count */
  startPoints: number | null;
  endPoints: number | null;
};

export type Sprint = {
  id: string;
  projectId: string;
  name: string;
  goal: string;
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
