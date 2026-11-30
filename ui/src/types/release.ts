import type { ItemProgress } from './workitem';

export type Release = {
  id: string;
  projectId: string;
  name: string;
  description: string;
  /** YYYY-MM-DD, empty when not set */
  startDate: string;
  targetDate: string;
  /** null while upcoming */
  releasedAt: string | null;
  progress: ItemProgress;
  createdAt: string;
  updatedAt: string;
};
