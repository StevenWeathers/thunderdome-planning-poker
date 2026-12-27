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

export type ReleaseNotes = {
  releaseId: string;
  /** the release's name until notes are saved */
  title: string;
  /** HTML the server has sanitized */
  body: string;
  /** counts the saves, 0 before the first */
  version: number;
  /** null while a draft */
  publishedAt: string | null;
  updatedAt: string | null;
};

export type ReleaseNotesItemGroup = {
  typeName: string;
  titles: string[];
};
