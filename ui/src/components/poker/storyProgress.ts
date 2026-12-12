export interface ProgressStory {
  id: string;
  points: string;
  active?: boolean;
  skipped?: boolean;
}

export interface StoryProgress {
  estimated: number;
  total: number;
  /** skipped stories still without points, which are not offered as next but are not estimated either */
  skipped: number;
}

export function getStoryProgress(plans: ProgressStory[]): StoryProgress {
  return {
    estimated: plans.filter(p => p.points !== '').length,
    total: plans.length,
    skipped: plans.filter(p => p.skipped && p.points === '').length,
  };
}

// The next story to estimate: first unpointed, unskipped story after the current one in list order,
// wrapping to the top so stories left behind aren't forgotten. Pass the finalizing story as currentId.
export function getNextStory<T extends ProgressStory>(plans: T[], currentId = ''): T | undefined {
  const isCandidate = (p: T) => p.id !== currentId && p.points === '' && !p.skipped && !p.active;
  const currentIdx = plans.findIndex(p => p.id === currentId);
  return plans.slice(currentIdx + 1).find(isCandidate) ?? plans.slice(0, Math.max(currentIdx, 0)).find(isCandidate);
}
