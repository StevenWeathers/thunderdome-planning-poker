import { describe, expect, it } from 'vitest';

import { actionPath, assigneeBody } from './actionPaths';

describe('action item paths', () => {
  it('changes a retro action under its retro', () => {
    expect(actionPath({ id: 'a', retroId: 'r' })).toBe('/api/retros/r/actions/a');
    expect(assigneeBody({}, 'u')).toEqual({ user_id: 'u' });
  });

  it('changes a Sprint Review action under its review', () => {
    expect(actionPath({ id: 'a', retroId: '', sprintReviewId: 's' })).toBe('/api/sprint-reviews/s/actions/a');
    expect(assigneeBody({ sprintReviewId: 's' }, 'u')).toEqual({ userId: 'u' });
  });
});
