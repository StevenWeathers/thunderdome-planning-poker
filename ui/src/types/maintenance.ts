export interface CleanupPreview {
  daysOld: number;
  cutoff: string;
  count: number;
}

export type CleanupKind = 'guests' | 'games' | 'retros' | 'storyboards';

/** those of features turned off are left out */
export type CleanupPreviews = Partial<Record<CleanupKind, CleanupPreview>>;
