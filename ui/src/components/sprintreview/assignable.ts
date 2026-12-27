import type { SprintReviewUser } from '../../types/sprintreview';

/** who in the review an action item can be given to */
export function assignable(users: SprintReviewUser[]) {
  return users.map(({ id, name, avatar, gravatarHash }) => ({ id, name, avatar, gravatarHash }));
}
