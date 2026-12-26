import { describe, expect, it, vi } from 'vitest';

import { createSaver, parts, type SketchChange } from './sketchSync';
import type { SketchElement } from './sketchModel';

const el = (id: string, x = 0): SketchElement => ({
  id,
  type: 'rect',
  x,
  y: 0,
  w: 10,
  h: 10,
  angle: 0,
  z: 1,
  style: 'clean',
});

describe('sketchSync', () => {
  it('sends only what was changed, added and removed since the last save', async () => {
    const [a, b] = [el('a'), el('b')];
    const send = vi.fn(async (_: SketchChange) => {});
    const saver = createSaver({ elements: [a, b], send, onState: () => {} });

    const moved = { ...a, x: 5 };
    const c = el('c');
    saver.changed([moved, c]);
    await saver.flush();

    expect(send.mock.calls.map(call => call[0])).toEqual([
      { upsert: [], remove: ['b'] },
      { upsert: [moved, c], remove: [] },
    ]);
    expect(saver.pending()).toBe(false);
    await saver.flush();
    expect(send).toHaveBeenCalledTimes(2);
  });

  it('keeps what could not be saved for the next try', async () => {
    const send = vi.fn(async (_: SketchChange) => {});
    send.mockRejectedValueOnce(new Error('offline'));
    const onState = vi.fn();
    const saver = createSaver({ elements: [], send, onState });

    saver.changed([el('a')]);
    await saver.flush();
    expect(onState).toHaveBeenLastCalledWith('failed', expect.any(Error));
    expect(saver.pending()).toBe(true);

    await saver.flush();
    expect(onState).toHaveBeenLastCalledWith('saved');
    expect(saver.pending()).toBe(false);
  });

  it('splits a large change into requests small enough to send', () => {
    const many = Array.from({ length: 100 }, (_, i) => el(`e${i}`));

    const split = parts({ upsert: many, remove: [] }, 1000);

    expect(split.length).toBeGreaterThan(5);
    expect(split.flatMap(part => part.upsert)).toEqual(many);
    expect(split.every(part => JSON.stringify(part).length < 1100)).toBe(true);
  });
});
