import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { get } from 'svelte/store';
import { CLAIM_HEARTBEAT_MS, CLAIM_TTL_MS } from '../retro/claims';
import {
  clearItemDrags,
  dropUserDrags,
  endItemDrag,
  itemDrags,
  otherHolder,
  setDragSender,
  setItemDrag,
  startItemDrag,
} from './itemDrags';

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  endItemDrag();
  setDragSender(null);
  clearItemDrags();
  vi.useRealTimers();
});

describe('who is dragging work items', () => {
  it('remembers who holds an item, and forgets them when they let go', () => {
    setItemDrag('ana', 'Ana', 'i1', true);
    expect(get(itemDrags)).toEqual({ i1: { userId: 'ana', name: 'Ana' } });

    setItemDrag('ana', 'Ana', 'i1', false);
    expect(get(itemDrags)).toEqual({});
  });

  it('only lets the holder let go', () => {
    setItemDrag('ana', 'Ana', 'i1', true);
    setItemDrag('bo', 'Bo', 'i1', false);

    expect(get(itemDrags).i1.userId).toBe('ana');
  });

  it('forgets a hold that is not renewed, as the server does', () => {
    setItemDrag('ana', 'Ana', 'i1', true);
    vi.advanceTimersByTime(CLAIM_TTL_MS - 1);
    setItemDrag('ana', 'Ana', 'i1', true);
    vi.advanceTimersByTime(CLAIM_TTL_MS - 1);
    expect(get(itemDrags).i1).toBeDefined();

    vi.advanceTimersByTime(2);
    expect(get(itemDrags)).toEqual({});
  });

  it('lets go of everything of someone who left', () => {
    setItemDrag('ana', 'Ana', 'i1', true);
    setItemDrag('ana', 'Ana', 'i2', true);
    setItemDrag('bo', 'Bo', 'i3', true);

    dropUserDrags('ana');

    expect(Object.keys(get(itemDrags))).toEqual(['i3']);
  });

  it("doesn't count the person's own drag as someone else's", () => {
    setItemDrag('ana', 'Ana', 'i1', true);

    expect(otherHolder(get(itemDrags), 'i1', 'ana')).toBeUndefined();
    expect(otherHolder(get(itemDrags), 'i1', 'bo')?.name).toBe('Ana');
    expect(otherHolder(get(itemDrags), 'i2', 'bo')).toBeUndefined();
  });
});

describe('telling others about the own drag', () => {
  it('says so once, renews it while held, and says when it ends', () => {
    const send = vi.fn();
    setDragSender(send);

    startItemDrag('i1');
    startItemDrag('i1');
    expect(send).toHaveBeenCalledTimes(1);
    expect(send).toHaveBeenCalledWith('dragging_item', JSON.stringify({ itemId: 'i1', dragging: true }));

    vi.advanceTimersByTime(CLAIM_HEARTBEAT_MS);
    expect(send).toHaveBeenCalledTimes(2);

    endItemDrag();
    expect(send).toHaveBeenLastCalledWith('dragging_item', JSON.stringify({ itemId: 'i1', dragging: false }));
  });

  it("doesn't break the drag when the connection isn't there", () => {
    setDragSender(() => {
      throw new Error('not open');
    });

    expect(() => startItemDrag('i1')).not.toThrow();
    expect(() => endItemDrag()).not.toThrow();
  });
});
