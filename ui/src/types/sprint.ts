import type { ItemProgress } from './workitem';

export type SprintState = 'planned' | 'active' | 'completed';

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
