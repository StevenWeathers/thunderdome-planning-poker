import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { CLAIM_TTL_MS } from '../../claims.svelte';
import { WorkshopState } from './workshop.svelte';
import type { StoryboardWorkshop } from '../../types/storyboard';

const describeWorkshop = (changes: Partial<StoryboardWorkshop> = {}): StoryboardWorkshop => ({
  timerEndsAt: null,
  timerSeconds: 0,
  serverTime: new Date().toISOString(),
  editingPaused: false,
  brainstorm: false,
  hiddenCount: 0,
  dotState: 'off',
  dotsPerUser: 5,
  myDots: {},
  counts: {},
  ...changes,
});

beforeEach(() => {
  window.localStorage.clear();
});

afterEach(() => {
  // localStorage is shared with other test files, so don't leave the follow choice behind
  window.localStorage.clear();
  vi.useRealTimers();
});

describe('WorkshopState', () => {
  it('counts the timer down by the clock of the server, not the one of the person', () => {
    // a frozen clock, as a real one moves between building the state and reading it
    vi.useFakeTimers({ toFake: ['Date'] });
    const now = Date.now();
    const workshop = new WorkshopState();
    // the server's clock is a minute ahead, and the timer ends ten seconds after its now
    workshop.apply(
      describeWorkshop({
        serverTime: new Date(now + 60_000).toISOString(),
        timerEndsAt: new Date(now + 70_000).toISOString(),
        timerSeconds: 10,
      }),
    );
    workshop.now = now;

    expect(workshop.remaining).toBe(10);
    workshop.now = now + 4_000;
    expect(workshop.remaining).toBe(6);
    workshop.now = now + 30_000;
    expect(workshop.remaining).toBe(0);
  });

  it('has no remaining time while there is no timer', () => {
    expect(new WorkshopState().remaining).toBeNull();
  });

  it('keeps the dots of the person from the board, and not from what is sent to all', () => {
    const workshop = new WorkshopState();
    workshop.apply(describeWorkshop({ dotState: 'voting', myDots: { a: 2, b: 1 } }), true);
    expect(workshop.dotsUsed).toBe(3);
    expect(workshop.dotsLeft).toBe(2);

    workshop.apply(describeWorkshop({ dotState: 'voting', myDots: {} }));
    expect(workshop.myDots).toEqual({ a: 2, b: 1 });

    workshop.setMyDots({ a: 5 });
    expect(workshop.dotsLeft).toBe(0);
  });

  it('starts a new round with no dots, and an ended one too', () => {
    const workshop = new WorkshopState();
    workshop.apply(describeWorkshop({ dotState: 'voting', myDots: { a: 2 } }), true);
    workshop.apply(describeWorkshop({ dotState: 'revealed', counts: { a: 4 } }));
    expect(workshop.myDots).toEqual({ a: 2 });

    workshop.apply(describeWorkshop({ dotState: 'off' }));
    expect(workshop.myDots).toEqual({});
  });

  it('shows the votes of a story only once they are revealed', () => {
    const workshop = new WorkshopState();
    workshop.apply(describeWorkshop({ dotState: 'voting', counts: { a: 3 } }));
    expect(workshop.votesFor('a')).toBe(0);

    workshop.apply(describeWorkshop({ dotState: 'revealed', counts: { a: 3 } }));
    expect(workshop.votesFor('a')).toBe(3);
    expect(workshop.votesFor('b')).toBe(0);
  });

  it('stops sorting by votes when the votes are no longer revealed', () => {
    const workshop = new WorkshopState();
    workshop.apply(describeWorkshop({ dotState: 'revealed' }));
    workshop.sortByVotes = true;

    workshop.apply(describeWorkshop({ dotState: 'off' }));

    expect(workshop.sortByVotes).toBe(false);
  });

  it('keeps track of who has each story open, apart from the person', () => {
    const workshop = new WorkshopState();
    workshop.setEditing('u1', 's1', true);
    workshop.setEditing('u2', 's1', true);
    workshop.setEditing('u1', 's1', true);

    expect(workshop.editorsOf('s1', 'me')).toEqual(['u2', 'u1']);
    expect(workshop.editorsOf('s1', 'u1')).toEqual(['u2']);

    workshop.setEditing('u1', 's1', false);
    workshop.setEditing('u2', 's1', false);
    expect(workshop.editorsOf('s1', 'me')).toEqual([]);
    expect(workshop.editing).toEqual({});
  });

  it('forgets everything a person who left was editing', () => {
    const workshop = new WorkshopState();
    workshop.setEditing('u1', 's1', true);
    workshop.setEditing('u1', 's2', true);
    workshop.setEditing('u2', 's2', true);

    workshop.dropUser('u1');

    expect(workshop.editorsOf('s1', 'me')).toEqual([]);
    expect(workshop.editorsOf('s2', 'me')).toEqual(['u2']);
  });

  it('keeps track of who is dragging each story, apart from the person', () => {
    const workshop = new WorkshopState();
    workshop.setDragging('u1', 's1', true);
    workshop.setDragging('u1', 's1', true);

    expect(workshop.draggersOf('s1', 'me')).toEqual(['u1']);
    expect(workshop.draggersOf('s1', 'u1')).toEqual([]);

    workshop.setDragging('u1', 's1', false);
    expect(workshop.draggersOf('s1', 'me')).toEqual([]);
  });

  it('lets go of the story once, however many columns the drag passed over', () => {
    vi.useFakeTimers();
    try {
      const workshop = new WorkshopState();
      const send = vi.fn();
      workshop.send = send;

      // the columns the card is dragged across each report it, but only the one it is dropped in sees the drop
      workshop.startDrag('s1');
      workshop.startDrag('s1');
      workshop.startDrag('s1');
      workshop.endDrag();
      send.mockClear();

      vi.advanceTimersByTime(CLAIM_TTL_MS * 2);

      expect(send).not.toHaveBeenCalled();
    } finally {
      vi.useRealTimers();
    }
  });

  it('forgets a drag that is not renewed in time, and keeps one that is', () => {
    vi.useFakeTimers();
    try {
      const workshop = new WorkshopState();
      workshop.setDragging('u1', 's1', true);
      workshop.setDragging('u2', 's2', true);

      vi.advanceTimersByTime(CLAIM_TTL_MS - 1000);
      workshop.setDragging('u2', 's2', true);
      vi.advanceTimersByTime(1000);

      expect(workshop.draggersOf('s1', 'me')).toEqual([]);
      expect(workshop.draggersOf('s2', 'me')).toEqual(['u2']);
    } finally {
      vi.useRealTimers();
    }
  });

  it('forgets a drag of a person who left', () => {
    const workshop = new WorkshopState();
    workshop.setDragging('u1', 's1', true);
    workshop.setDragging('u2', 's2', true);

    workshop.dropUser('u1');

    expect(workshop.draggersOf('s1', 'me')).toEqual([]);
    expect(workshop.draggersOf('s2', 'me')).toEqual(['u2']);
  });

  it('only follows a facilitator who has shared lately, and remembers the choice not to', () => {
    const workshop = new WorkshopState();
    expect(workshop.facilitatorSharing).toBe(false);

    workshop.receiveView({ x: 0.5, y: 0.25, scale: 1 });
    workshop.now = Date.now();
    expect(workshop.facilitatorSharing).toBe(true);
    workshop.now = Date.now() + 60_000;
    expect(workshop.facilitatorSharing).toBe(false);

    workshop.setFollowing(false);
    expect(new WorkshopState().following).toBe(false);
  });
});
