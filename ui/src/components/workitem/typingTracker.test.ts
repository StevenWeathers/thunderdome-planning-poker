import { describe, expect, it, vi } from 'vitest';
import { createTypingTracker } from './typingTracker';

const make = () => {
  const onTyping = vi.fn();
  const refresh = vi.fn();
  const tracker = createTypingTracker(['title', 'description', 'comments'] as const, ['title', 'description'], {
    onTyping,
    refresh,
  });

  return { tracker, onTyping, refresh };
};

describe('createTypingTracker', () => {
  it('reports typing while any part is dirty', () => {
    const { tracker, onTyping } = make();
    tracker.set('title', true);
    tracker.set('comments', true);
    tracker.set('title', false);
    expect(onTyping.mock.calls.map(call => call[0])).toEqual([true, true, true]);
    tracker.set('comments', false);
    expect(onTyping).toHaveBeenLastCalledWith(false);
  });

  it('refreshes at once when nothing guarded is typed', () => {
    const { tracker, refresh } = make();
    tracker.set('comments', true);
    tracker.remoteChanged();
    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it('waits for the typing to end before refreshing', () => {
    const { tracker, refresh } = make();
    tracker.set('description', true);
    tracker.remoteChanged();
    expect(refresh).not.toHaveBeenCalled();
    tracker.set('description', false);
    expect(refresh).toHaveBeenCalledTimes(1);
    tracker.set('description', true);
    tracker.set('description', false);
    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it('keeps waiting while another part is still typed', () => {
    const { tracker, refresh } = make();
    tracker.set('title', true);
    tracker.set('comments', true);
    tracker.remoteChanged();
    tracker.set('title', false);
    expect(refresh).not.toHaveBeenCalled();
    tracker.set('comments', false);
    expect(refresh).toHaveBeenCalledTimes(1);
  });
});
