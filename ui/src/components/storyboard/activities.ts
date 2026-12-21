import type { StoryboardActivity, StoryboardColumn, StoryboardGoal } from '../../types/storyboard';

export const ACTIVITY_NAME_MAX_LENGTH = 500;

/** neighbouring columns of a goal under one activity, or a single column in none */
export type ActivitySegment = {
  key: string;
  activity: StoryboardActivity | null;
  columns: StoryboardColumn[];
};

/** the columns of a goal as they are headed, from the first */
export function activitySegments(goal: Pick<StoryboardGoal, 'activities' | 'columns'>): ActivitySegment[] {
  const activities = new Map((goal.activities ?? []).map(activity => [activity.id, activity]));
  const segments: ActivitySegment[] = [];
  for (const column of goal.columns) {
    const activity = activities.get(column.activity_id ?? '') ?? null;
    const previous = segments[segments.length - 1];
    if (activity && previous?.activity?.id === activity.id) {
      previous.columns.push(column);
    } else {
      // keyed by its first column, as a drag in progress can have an activity apart for a moment
      segments.push({ key: column.id, activity, columns: [column] });
    }
  }

  return segments;
}

/** the activity a column is in */
export function columnActivity(
  goal: Pick<StoryboardGoal, 'activities'> | undefined,
  column: Pick<StoryboardColumn, 'activity_id'>,
): StoryboardActivity | undefined {
  return goal?.activities?.find(activity => activity.id === column.activity_id);
}

/**
 * The column an activity is put in front of to move one place, empty for the end, or null when it can't go further
 */
export function activityPlaceBefore(segments: ActivitySegment[], index: number, step: -1 | 1): string | null {
  const to = index + step;
  if (to < 0 || to >= segments.length) {
    return null;
  }
  // moving later is going in front of what follows the next one
  const before = segments[step < 0 ? to : to + 1];

  return before ? before.columns[0].id : '';
}
