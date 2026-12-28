import type { RetroAction } from '../../types/retro';

/** where an action item is changed: under its retro, or under the Sprint Review it was made in */
export function actionPath(action: Pick<RetroAction, 'id' | 'retroId' | 'sprintReviewId'>): string {
  return action.sprintReviewId
    ? `/api/sprint-reviews/${action.sprintReviewId}/actions/${action.id}`
    : `/api/retros/${action.retroId}/actions/${action.id}`;
}

/** what names a person to give an action item to or take it from, which the two APIs spell differently */
export function assigneeBody(action: Pick<RetroAction, 'sprintReviewId'>, userId: string) {
  return action.sprintReviewId ? { userId } : { user_id: userId };
}
