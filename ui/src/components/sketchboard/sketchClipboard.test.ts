import { describe, expect, it } from 'vitest';

import { clipboardText, pasted } from './sketchClipboard';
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

describe('sketchClipboard', () => {
  it('gives new IDs and keeps what was attached and grouped together', () => {
    const [a, b, arrow] = pasted(
      clipboardText([
        el('a', { group: 'g', locked: true }),
        el('b', { group: 'g' }),
        el('c', { type: 'arrow', from: 'a', to: 'gone' }),
      ]),
    );

    expect([a.id, b.id]).not.toContain('a');
    expect(a.group).toBe(b.group);
    expect(a.group).not.toBe('g');
    expect(a.locked).toBeUndefined();
    expect(arrow.from).toBe(a.id);
    expect(arrow.to).toBeUndefined();
  });

  it('takes nothing that could not be saved', () => {
    const bad = [
      el('a', { x: 1e12 }),
      el('b', { type: 'video' as any }),
      el('c', { type: 'draw' }),
      el('d', { type: 'draw', points: new Array(9000).fill(1) }),
      el('e', { color: '#f00' as any, text: 'x'.repeat(5000) }),
    ];

    const found = pasted(clipboardText(bad));

    expect(found).toHaveLength(1);
    expect(found[0].color).toBeUndefined();
    expect(found[0].text).toHaveLength(2000);
    expect(pasted('some words')).toEqual([]);
    expect(pasted('{"elements":[]}')).toEqual([]);
  });
});
