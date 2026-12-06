import type { StoryComment } from '../../types/storyboard';

export type CommentThread = { comment: StoryComment; replies: StoryComment[] };

/**
 * Groups comments into threads, each a comment and its replies in the order they were written. A reply whose parent
 * isn't there, such as one that arrived before it, is shown as a comment of its own rather than lost.
 */
export function threadComments(comments: StoryComment[]): CommentThread[] {
  const rootIds = new Set(comments.filter(comment => !comment.parent_id).map(comment => comment.id));
  const threads = new Map<string, CommentThread>();
  for (const comment of comments) {
    if (!comment.parent_id || !rootIds.has(comment.parent_id)) {
      threads.set(comment.id, { comment, replies: [] });
    }
  }
  for (const comment of comments) {
    if (comment.parent_id && threads.has(comment.parent_id)) {
      threads.get(comment.parent_id)!.replies.push(comment);
    }
  }

  return [...threads.values()];
}
