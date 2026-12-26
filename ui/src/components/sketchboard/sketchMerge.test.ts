import { describe, expect, it, vi } from 'vitest';

import { merged, same } from './sketchMerge';
import { createSaver } from './sketchSync';
import type { SketchElement } from './sketchModel';

const el = (id: string, more: Partial<SketchElement> = {}): SketchElement => ({
  id,
  type: 'rect',
  x: 0,
  y: 0,
  w: 10,
  h: 10,
  angle: 0,
  z: 1,
  style: 'clean',
  ...more,
});

describe('sketchMerge', () => {
  it('knows the same element however it was written', () => {
    expect(same(el('a', { locked: false, text: '' }), el('a'))).toBe(true);
    expect(same(el('a', { points: [1, 2] }), el('a', { points: [1, 3] }))).toBe(false);
    expect(same(el('a'), undefined)).toBe(false);
  });

  it('puts what arrives in its place, back to front', () => {
    const list = merged([el('b'), el('c', { z: 3 })], { upsert: [el('a', { z: 2 })], remove: ['b'] });

    expect(list.map(e => e.id)).toEqual(['a', 'c']);
  });

  it('takes in what others saved, but not over what is waiting to be saved here', async () => {
    const [a, b] = [el('a'), el('b')];
    const send = vi.fn(async () => {});
    const saver = createSaver({ elements: [a, b], send, onState: () => {} });
    const mine = { ...a, x: 5 };
    saver.changed([mine, b]);

    const news = saver.absorb({ upsert: [el('a', { x: 9 }), el('b'), el('c')], remove: [] });

    expect(news.conflicts).toEqual(['a']);
    // b says nothing new, so it stays the object it was
    expect(news.upsert.map(e => e.id)).toEqual(['c']);
    await saver.flush();
    expect(send).toHaveBeenCalledExactlyOnceWith({ upsert: [mine], remove: [] });
  });
});
