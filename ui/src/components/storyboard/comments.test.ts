import { describe, it, expect } from 'vitest';

import { threadComments } from './comments';
import type { StoryComment } from '../../types/storyboard';

const comment = (id: string, parent: string | null = null): StoryComment => ({
  id,
  comment: id,
  story_id: 's',
  user_id: 'u',
  created_date: '2026-01-01T10:00:00Z',
  updated_date: '2026-01-01T10:00:00Z',
  parent_id: parent,
});

describe('threadComments', () => {
  it('puts replies under the comment that started the thread, in the order written', () => {
    const threads = threadComments([
      comment('a'),
      comment('b'),
      comment('a1', 'a'),
      comment('a2', 'a'),
      comment('b1', 'b'),
    ]);

    expect(threads.map(t => t.comment.id)).toEqual(['a', 'b']);
    expect(threads[0].replies.map(r => r.id)).toEqual(['a1', 'a2']);
    expect(threads[1].replies.map(r => r.id)).toEqual(['b1']);
  });

  it('shows a reply whose parent is missing as a comment of its own', () => {
    const threads = threadComments([comment('a'), comment('x1', 'gone')]);

    expect(threads.map(t => t.comment.id)).toEqual(['a', 'x1']);
  });

  it('keeps comments without a parent field, as from before threads', () => {
    const old = { ...comment('a') } as Partial<StoryComment>;
    delete old.parent_id;

    expect(threadComments([old as StoryComment])).toHaveLength(1);
  });

  it('is empty without comments', () => {
    expect(threadComments([])).toEqual([]);
  });
});
