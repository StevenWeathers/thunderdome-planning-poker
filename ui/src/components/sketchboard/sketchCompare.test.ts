import { describe, expect, it } from 'vitest';
import { compareElements } from './sketchCompare';
import type { SketchElement } from './sketchModel';

const rect = (id: string, more: Partial<SketchElement> = {}) =>
  ({ id, type: 'rect', x: 0, y: 0, w: 10, h: 10, angle: 0, z: 1, style: 'clean', ...more }) as SketchElement;

describe('compareElements', () => {
  it('says what was added, removed, changed and only moved', () => {
    const changes = compareElements(
      [rect('same'), rect('gone'), rect('moved'), rect('changed')],
      [rect('same'), rect('moved', { x: 40 }), rect('changed', { w: 20 }), rect('new')],
    );

    expect(changes.map(change => [change.element.id, change.kind])).toEqual([
      ['moved', 'moved'],
      ['changed', 'changed'],
      ['new', 'added'],
      ['gone', 'removed'],
    ]);
  });

  it('reads the same fields in another order as no change', () => {
    const { id, ...rest } = rect('a');

    expect(compareElements([rect('a')], [{ ...rest, id } as SketchElement])).toEqual([]);
  });
});
