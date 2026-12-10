import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { CLAIM_HEARTBEAT_MS, CLAIM_TTL_MS, ClaimStore, claimColor, createClaimSender } from './claims.svelte';

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('ClaimStore', () => {
  it('remembers who holds a key, and forgets them when they let go', () => {
    const claims = new ClaimStore();
    claims.set('a', { userId: 'ana', name: 'Ana' });
    expect(claims.holders).toEqual({ a: { userId: 'ana', name: 'Ana' } });

    claims.release('a', 'ana');
    expect(claims.holders).toEqual({});
  });

  it('only lets the holder let go', () => {
    const claims = new ClaimStore();
    claims.set('a', { userId: 'ana' });

    claims.release('a', 'bo');

    expect(claims.holders.a?.userId).toBe('ana');
  });

  it('forgets a claim whoever holds it, as when the thing claimed is gone', () => {
    const claims = new ClaimStore();
    claims.set('a', { userId: 'ana' });

    claims.forget('a');

    expect(claims.holders).toEqual({});
  });

  it('keeps a claim while it is renewed, and drops it once it goes quiet', () => {
    const claims = new ClaimStore();
    claims.set('a', { userId: 'ana' });
    vi.advanceTimersByTime(CLAIM_TTL_MS - 1);
    claims.set('a', { userId: 'ana' });
    vi.advanceTimersByTime(CLAIM_TTL_MS - 1);
    expect(claims.holders.a).toBeDefined();

    vi.advanceTimersByTime(1);
    expect(claims.holders).toEqual({});
  });

  it('a released claim is not dropped again by its old timer', () => {
    const claims = new ClaimStore();
    claims.set('a', { userId: 'ana' });
    claims.release('a', 'ana');
    claims.set('a', { userId: 'bo' });

    vi.advanceTimersByTime(CLAIM_TTL_MS - 1);

    expect(claims.holders.a?.userId).toBe('bo');
  });

  it('drops everything a user held when they leave', () => {
    const claims = new ClaimStore();
    claims.set('a', { userId: 'ana' });
    claims.set('b', { userId: 'ana' });
    claims.set('c', { userId: 'bo' });

    claims.dropUser('ana');

    expect(Object.keys(claims.holders)).toEqual(['c']);
  });

  it('clears everything and stops its timers', () => {
    const claims = new ClaimStore();
    claims.set('a', { userId: 'ana' });

    claims.clear();

    expect(claims.holders).toEqual({});
    expect(vi.getTimerCount()).toBe(0);
  });

  it('says who holds a key besides the person themselves', () => {
    const claims = new ClaimStore();
    claims.set('a', { userId: 'ana', name: 'Ana' });

    expect(claims.otherHolder('a', 'ana')).toBeUndefined();
    expect(claims.otherHolder('a', 'bo')?.name).toBe('Ana');
    expect(claims.otherHolder('b', 'bo')).toBeUndefined();
  });
});

describe('createClaimSender', () => {
  it('claims once, however often a drag moves', () => {
    const tell = vi.fn();
    const claim = createClaimSender(tell);

    claim.start('a');
    claim.start('a');

    expect(tell).toHaveBeenCalledTimes(1);
    expect(tell).toHaveBeenCalledWith('a', true);
  });

  it('lets go when it ends, and only when there was a claim', () => {
    const tell = vi.fn();
    const claim = createClaimSender(tell);

    claim.end();
    expect(tell).not.toHaveBeenCalled();

    claim.start('a');
    claim.end();
    claim.end();

    expect(tell).toHaveBeenCalledTimes(2);
    expect(tell).toHaveBeenLastCalledWith('a', false);
  });

  it('renews the claim while it lasts, and stops when it ends', () => {
    const tell = vi.fn();
    const claim = createClaimSender(tell);

    claim.start('a');
    vi.advanceTimersByTime(CLAIM_HEARTBEAT_MS * 2);
    expect(tell).toHaveBeenCalledTimes(3);

    claim.end();
    vi.advanceTimersByTime(CLAIM_HEARTBEAT_MS * 2);
    expect(tell).toHaveBeenCalledTimes(4);
  });

  it('lets go of the old claim when another starts', () => {
    const tell = vi.fn();
    const claim = createClaimSender(tell);

    claim.start('a');
    claim.start('b');

    expect(tell.mock.calls).toEqual([
      ['a', true],
      ['a', false],
      ['b', true],
    ]);
  });

  it('renews more often than the server forgets', () => {
    expect(CLAIM_HEARTBEAT_MS * 2).toBeLessThan(CLAIM_TTL_MS);
  });
});

describe('claimColor', () => {
  it('gives a person the same color every time', () => {
    expect(claimColor('ana')).toBe(claimColor('ana'));
    expect(claimColor('ana')).not.toBe(claimColor('bo'));
  });
});
