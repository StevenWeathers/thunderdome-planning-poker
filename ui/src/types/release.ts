/** the active items of a release by the category of their status */
export type ReleaseProgress = {
  toDo: number;
  inProgress: number;
  done: number;
  /** the story points that are numbers, added up */
  points: number;
  donePoints: number;
  /** how many items have no story points that are a number */
  unestimated: number;
};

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
  progress: ReleaseProgress;
  createdAt: string;
  updatedAt: string;
};
