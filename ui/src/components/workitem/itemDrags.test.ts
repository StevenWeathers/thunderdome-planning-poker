import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { CLAIM_HEARTBEAT_MS } from '../../claims.svelte';
import { endItemDrag, itemDrags, setDragSender, setItemDrag, startItemDrag } from './itemDrags';

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  endItemDrag();
  setDragSender(null);
  itemDrags.clear();
  vi.useRealTimers();
});

describe('who is dragging work items', () => {
  it('remembers who holds an item with their name, and forgets them when they let go', () => {
    setItemDrag('ana', 'Ana', 'i1', true);
    expect(itemDrags.holders).toEqual({ i1: { userId: 'ana', name: 'Ana' } });

    setItemDrag('bo', 'Bo', 'i1', false);
    expect(itemDrags.holders.i1?.userId).toBe('ana');

    setItemDrag('ana', 'Ana', 'i1', false);
    expect(itemDrags.holders).toEqual({});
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
