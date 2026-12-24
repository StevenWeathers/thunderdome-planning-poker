import { describe, expect, it } from 'vitest';

import { resize } from './diagramEdit';
import { diagramSvg, fitNode, stepFontSize } from './diagramRender';
import { shapeMatches } from './diagramNames';
import { i18nObject } from '../../i18n/i18n-util';
import type { DiagramNode } from '../../types/diagram';

const node: DiagramNode = { id: 'a', type: 'rectangle', x: 100, y: 100, w: 160, h: 80, text: 'API', color: 'default' };

describe('diagram styling and sizing', () => {
  it('keeps the far side still while a handle is dragged', () => {
    expect(resize(node, { x: -1, y: -1 }, -40, -20)).toMatchObject({ x: 60, y: 80, w: 200, h: 100 });
    expect(resize(node, { x: 1, y: 0 }, 40, 500)).toMatchObject({ x: 100, y: 100, w: 200, h: 80 });
    // never smaller than can be taken hold of
    expect(resize(node, { x: -1, y: 0 }, 1000, 0)).toMatchObject({ x: 220, w: 40 });
  });

  it('grows a shape to hold its label, and never shrinks it', () => {
    expect(fitNode(node)).toBe(node);
    const long = fitNode({ ...node, text: 'a label of many words '.repeat(10), fontSize: 24 });
    expect(long.h).toBeGreaterThan(node.h);
    expect(long.w).toBe(node.w);
    const fn = fitNode({ ...node, type: 'function', text: 'resize uploaded images '.repeat(8) });
    expect(fn.w).toBeGreaterThan(node.w);
  });

  it('steps through the text sizes and stops at the ends', () => {
    expect(stepFontSize(undefined, 1)).toBe(18);
    expect(stepFontSize(undefined, -1)).toBe(12);
    expect(stepFontSize(32, 1)).toBe(32);
    expect(stepFontSize(10, -1)).toBe(10);
  });

  it('draws the chosen colors and size', () => {
    const { svg } = diagramSvg({
      nodes: [
        { ...node, fontSize: 24, textColor: 'red' },
        { ...node, id: 'b', x: 400 },
      ],
      edges: [
        { id: 'e', from: 'a', to: 'b', text: '', route: 'straight', arrows: 'end', dashed: false, color: 'teal' },
      ],
    });
    expect(svg).toContain('font-size="24" fill="#b91c1c"');
    expect(svg).toContain('stroke="#0f766e"');
    expect(svg).toContain('fill="#0f766e"');
  });

  it('finds shapes by name and by what else they are called', () => {
    const LL = i18nObject('en');
    expect(shapeMatches(LL, 'database', 'data')).toBe(true);
    expect(shapeMatches(LL, 'queue', 'Kafka')).toBe(true);
    expect(shapeMatches(LL, 'loadbalancer', 'lb')).toBe(true);
    expect(shapeMatches(LL, 'server', 'kafka')).toBe(false);
  });
});
