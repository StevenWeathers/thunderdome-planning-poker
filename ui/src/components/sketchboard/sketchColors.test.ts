import { describe, expect, it } from 'vitest';

import { clipboardText, pasted } from './sketchClipboard';
import { toSvg } from './sketchExport';
import { noteColors } from './sketchRender';
import type { SketchElement } from './sketchModel';

const el = (id: string, more: Partial<SketchElement> = {}): SketchElement => ({
  id,
  type: 'rect',
  x: 0,
  y: 0,
  w: 100,
  h: 60,
  angle: 0,
  z: 1,
  style: 'clean',
  ...more,
});

async function drawn(element: SketchElement) {
  const { svg } = await toSvg({ elements: [element], filled: false });
  const parsed = new DOMParser().parseFromString(svg, 'image/svg+xml');
  const of = (selector: string, attribute: string) =>
    [...parsed.querySelectorAll(selector)].map(found => found.getAttribute(attribute));

  return {
    fills: of('path', 'fill'),
    strokes: of('path', 'stroke'),
    words: of('text', 'fill'),
  };
}

describe('custom colors of sketches', () => {
  it('draws the fill and line colors chosen', async () => {
    const { fills, strokes } = await drawn(el('a', { fill: '#336699', color: '#ff0000' }));

    expect(fills).toContain('#336699');
    expect(strokes).toContain('#ff0000');
  });

  it('writes on a custom fill in black or white, unless a color is set', async () => {
    expect((await drawn(el('a', { text: 'hi', fill: '#000080' }))).words).toEqual(['#ffffff']);
    expect((await drawn(el('a', { text: 'hi', fill: '#ffff00' }))).words).toEqual(['#000000']);
    expect((await drawn(el('a', { text: 'hi', fill: '#000080', color: '#ff8800' }))).words).toEqual(['#ff8800']);
  });

  it('gives a note the colors chosen, in both themes', () => {
    for (const theme of ['light', 'dark'] as const) {
      expect(noteColors(el('a', { type: 'note', fill: '#000080' }), theme)).toEqual({
        fill: '#000080',
        ink: '#ffffff',
      });
      expect(noteColors(el('a', { type: 'note', fill: '#000080', color: '#ff8800' }), theme).ink).toBe('#ff8800');
    }
  });

  it('keeps them when copied and pasted, and nothing that is not a color', () => {
    const [kept] = pasted(clipboardText([el('a', { color: '#ff0000', fill: '#336699' })]));
    const [dropped] = pasted(clipboardText([el('a', { color: '#f00' as any, fill: 'url(#a)' as any })]));

    expect(kept).toMatchObject({ color: '#ff0000', fill: '#336699' });
    expect(dropped.color).toBeUndefined();
    expect(dropped.fill).toBeUndefined();
  });
});
