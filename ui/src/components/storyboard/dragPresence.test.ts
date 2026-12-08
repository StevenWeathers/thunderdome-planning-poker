import { describe, expect, it, vi } from 'vitest';
import { CLAIM_HEARTBEAT_MS } from '../retro/claims';
import { createDragPresence } from './dragPresence';

describe('createDragPresence', () => {
  it('tells once that a story is dragged, however often the drag moves', () => {
    const send = vi.fn();
    const presence = createDragPresence(send);

    presence.start('s1');
    presence.start('s1');

    expect(send).toHaveBeenCalledTimes(1);
    expect(send).toHaveBeenCalledWith('dragging_story', JSON.stringify({ storyId: 's1', dragging: true }));
  });

  it('tells when the drag ends, and only when there was one', () => {
    const send = vi.fn();
    const presence = createDragPresence(send);

    presence.end();
    expect(send).not.toHaveBeenCalled();

    presence.start('s1');
    presence.end();
    presence.end();

    expect(send).toHaveBeenCalledTimes(2);
    expect(send).toHaveBeenLastCalledWith('dragging_story', JSON.stringify({ storyId: 's1', dragging: false }));
  });

  it('renews the hold while the drag lasts, and stops when it ends', () => {
    vi.useFakeTimers();
    try {
      const send = vi.fn();
      const presence = createDragPresence(send);

      presence.start('s1');
      vi.advanceTimersByTime(CLAIM_HEARTBEAT_MS * 2);
      expect(send).toHaveBeenCalledTimes(3);

      presence.end();
      vi.advanceTimersByTime(CLAIM_HEARTBEAT_MS * 3);
      expect(send).toHaveBeenCalledTimes(4);
      expect(send).toHaveBeenLastCalledWith('dragging_story', JSON.stringify({ storyId: 's1', dragging: false }));
    } finally {
      vi.useRealTimers();
    }
  });

  it('ends the drag of one story before another starts', () => {
    const send = vi.fn();
    const presence = createDragPresence(send);

    presence.start('s1');
    presence.start('s2');

    expect(send).toHaveBeenNthCalledWith(2, 'dragging_story', JSON.stringify({ storyId: 's1', dragging: false }));
    expect(send).toHaveBeenNthCalledWith(3, 'dragging_story', JSON.stringify({ storyId: 's2', dragging: true }));
  });
});
