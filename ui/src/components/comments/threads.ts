/** A comment as the check-in and storyboard APIs give it, which can be in a thread and reacted to */
export type ThreadedComment = {
  id: string;
  user_id: string;
  /** HTML the server has sanitized */
  comment: string;
  created_date: string;
  updated_date: string;
  /** the comment this replies to, empty for one that starts a thread */
  parent_id?: string | null;
  reactions?: { id: string; reaction: string; user_id: string }[];
  /** the text of a page the thread is about, where comments can be */
  anchor?: { quote: string; prefix: string; suffix: string } | null;
  /** when the thread was marked done, for the comment that starts it */
  resolvedAt?: string | null;
  resolvedByName?: string;
};

export type CommentThread<T extends ThreadedComment = ThreadedComment> = { comment: T; replies: T[] };

/**
 * Groups comments into threads, each a comment and its replies in the order they were written. A reply whose parent
 * isn't there, such as one that arrived before it, is shown as a comment of its own rather than lost.
 */
export function threadComments<T extends ThreadedComment>(comments: T[]): CommentThread<T>[] {
  const rootIds = new Set(comments.filter(comment => !comment.parent_id).map(comment => comment.id));
  const threads = new Map<string, CommentThread<T>>();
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
