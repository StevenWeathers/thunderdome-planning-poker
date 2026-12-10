import { getContext, setContext } from 'svelte';

export const commentModeratorKey = Symbol('retroCommentModerator');

/** tells the feedback cards below whether the user may edit and delete anyone's comments on them */
export function provideCommentModerator(moderates: () => boolean) {
  setContext(commentModeratorKey, moderates);
}

/** whether the user may edit and delete anyone's comments on the retro's feedback, false unless something above says */
export function useCommentModerator(): () => boolean {
  return getContext<(() => boolean) | undefined>(commentModeratorKey) ?? (() => false);
}
