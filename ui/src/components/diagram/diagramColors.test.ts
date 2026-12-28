import { describe, expect, it } from 'vitest';
import { isColor, parseHex, readableOn, usedColors } from './palette';
import { diagramSvg, inkColor, lineColor, swatch } from './diagramRender';
import { clipText, readClip } from './diagramClipboard';
import type { DiagramData, DiagramNode } from '../../types/diagram';

const node = (id: string, more: Partial<DiagramNode> = {}): DiagramNode => ({
  id,
  type: 'rectangle',
  x: 0,
  y: 0,
  w: 160,
  h: 80,
  text: id,
  color: 'default',
  ...more,
});

const drawn = (data: DiagramData, theme: 'light' | 'dark' = 'light') =>
  new DOMParser().parseFromString(diagramSvg(data, { theme }).svg, 'image/svg+xml');
const fills = (svg: Document, text: string) =>
  [...svg.querySelectorAll('text')].filter(t => t.textContent === text).map(t => t.getAttribute('fill'));

describe('custom colors', () => {
  it('takes named colors and strict #rrggbb only', () => {
    for (const color of ['red', 'default', '#1a2b3c', '#A1B2C3']) expect(isColor(color), color).toBe(true);
    for (const color of ['#abc', '#1a2b3c80', 'url(#a)', '#000000"', 'constructor', 5, undefined]) {
      expect(isColor(color), String(color)).toBe(false);
    }
  });

  it('reads what is typed as a hex color', () => {
    expect(parseHex(' #AABBCC ')).toBe('#aabbcc');
    expect(parseHex('aabbcc')).toBe('#aabbcc');
    expect(parseHex('#abc')).toBeUndefined();
    expect(parseHex('red')).toBeUndefined();
  });

  it('writes black or white, whichever reads better', () => {
    expect(readableOn('#ffffff')).toBe('#000000');
    expect(readableOn('#ffff00')).toBe('#000000');
    expect(readableOn('#000080')).toBe('#ffffff');
    expect(readableOn('#c00000')).toBe('#ffffff');
  });

  it('looks the same in both themes', () => {
    for (const theme of ['light', 'dark'] as const) {
      expect(swatch('#336699', theme).fill).toBe('#336699');
      expect(lineColor('#336699', theme)).toBe('#336699');
      expect(inkColor('#336699', theme)).toBe('#336699');
    }
  });

  it('fills a shape, with a border that follows unless one is chosen', () => {
    const shape = (more: Partial<DiagramNode>) => drawn({ nodes: [node('a', more)], edges: [] }).querySelector('g g')!;

    const followed = shape({ color: '#336699' });
    expect(followed.getAttribute('fill')).toBe('#336699');
    // told apart from the fill, so that the details of a shape can be seen
    expect(followed.getAttribute('stroke')).toMatch(/^#[0-9a-f]{6}$/);
    expect(followed.getAttribute('stroke')).not.toBe('#336699');

    expect(shape({ color: '#336699', strokeColor: '#ff0000' }).getAttribute('stroke')).toBe('#ff0000');
    expect(shape({ color: 'blue', strokeColor: 'red' }).getAttribute('stroke')).toBe(swatch('red', 'light').stroke);
  });

  it('borders a shape without a fill in the very color chosen', () => {
    for (const type of ['group', 'c4Boundary', 'swimlane', 'lane'] as const) {
      const svg = drawn({ nodes: [node('a', { type, color: '#336699' })], edges: [] });
      expect(svg.querySelector('g g')!.getAttribute('stroke'), type).toBe('#336699');
    }
  });

  it('marks the keys of a table so they show on a custom fill', () => {
    const svg = drawn({ nodes: [node('a', { type: 'table', color: '#a16207', text: 't\nid int PK' })], edges: [] });
    const marks = [...svg.querySelectorAll('title')].map(title => title.parentElement!.getAttribute('stroke'));

    expect(marks.length).toBeGreaterThan(0);
    expect(new Set(marks)).toEqual(new Set([readableOn('#a16207')]));
  });

  it('writes on a custom fill in black or white, unless a text color is set', () => {
    for (const theme of ['light', 'dark'] as const) {
      const svg = drawn(
        {
          nodes: [
            node('dark', { color: '#000080' }),
            node('pale', { color: '#ffff00' }),
            node('chosen', { color: '#000080', textColor: '#ff8800' }),
            node('usual', { color: '#000080', textColor: 'default' }),
            node('paper', { type: 'note', color: '#000080' }),
            node('row', { type: 'table', color: '#000080', text: 'row\nid int' }),
          ],
          edges: [],
        },
        theme,
      );

      expect(fills(svg, 'dark')).toEqual(['#ffffff']);
      expect(fills(svg, 'pale')).toEqual(['#000000']);
      expect(fills(svg, 'chosen')).toEqual(['#ff8800']);
      expect(fills(svg, 'usual')).toEqual(['#ffffff']);
      expect(fills(svg, 'paper')).toEqual(['#ffffff']);
      expect(fills(svg, 'int')).toEqual(['#ffffff']);
    }
  });

  it('keeps the usual text where the words are not on the fill', () => {
    const svg = drawn({ nodes: [node('who', { type: 'user', color: '#000080' })], edges: [] });

    expect(fills(svg, 'who')).toEqual([inkColor('default', 'light')]);
  });

  it('is kept when copied and pasted', () => {
    const data: DiagramData = {
      nodes: [node('a', { color: '#336699', strokeColor: '#ff0000', textColor: '#00ff00' }), node('b')],
      edges: [
        {
          id: 'e',
          from: 'a',
          to: 'b',
          text: '',
          route: 'elbow',
          arrows: 'end',
          dashed: false,
          color: '#123456',
          textColor: '#654321',
        },
      ],
    };

    expect(readClip(clipText(data, { owner: 'p', diagramId: 'd' }))?.data).toEqual(data);
    const bad = { ...data, nodes: [node('a', { color: '#abc' as any }), node('b')] };
    expect(readClip(clipText(bad, { owner: 'p', diagramId: 'd' }))).toBeNull();
  });

  it('keeps the colors of what was added last when there are too many', () => {
    const many = Array.from({ length: 30 }, (_, i) => `#0000${(i + 16).toString(16)}` as const);

    expect(usedColors(many)).toEqual(many.slice(-20));
  });

  it('lists the custom colors already used, each once', () => {
    expect(usedColors(['red', '#AA0000', undefined, '#aa0000', '#00bb00', 'default'])).toEqual(['#aa0000', '#00bb00']);
  });
});
