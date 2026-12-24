import { describe, expect, it } from 'vitest';
import {
  defaultSize,
  diagramSvg,
  edgeLabelMarkup,
  fitNode,
  isContainer,
  nodeMarkup,
  shapeGroups,
} from './diagramRender';
import type { DiagramNode, DiagramNodeType } from '../../types/diagram';

const node = (type: DiagramNodeType, patch: Partial<DiagramNode> = {}): DiagramNode => {
  const [w, h] = defaultSize(type);

  return { id: type, type, x: 0, y: 0, w, h, text: 'Orders', color: 'default', ...patch };
};

describe('C4 shapes', () => {
  it('say what each element is, and with what', () => {
    for (const [type, line] of [
      ['c4Person', '[Person]'],
      ['c4System', '[Software System]'],
      ['c4Container', '[Container: Go]'],
      ['c4Database', '[Container: Go]'],
      ['c4Queue', '[Container: Go]'],
      ['c4Component', '[Component: Go]'],
      ['c4External', '[External System]'],
      ['c4Boundary', '[Go]'],
    ] as const) {
      const tech = ['c4Person', 'c4System', 'c4External'].includes(type) ? undefined : 'Go';
      const markup = nodeMarkup(node(type, { tech }), 'light');

      expect(markup).toContain('>Orders<');
      expect(markup).toContain(`>${line}<`);
    }
    expect(nodeMarkup(node('c4Boundary'), 'light')).toContain('>[Boundary]<');
    expect(isContainer('c4Boundary')).toBe(true);
  });

  it('are solid until another color is chosen, and safe to write', () => {
    expect(nodeMarkup(node('c4System'), 'dark')).toContain('fill="#1168bd"');
    expect(nodeMarkup(node('c4System', { color: 'red' }), 'light')).not.toContain('#1168bd');
    expect(nodeMarkup(node('c4Container', { tech: '<script>', caption: 'a & b' }), 'light')).toContain(
      '[Container: &lt;script&gt;]',
    );
    // the shapes to choose from have nothing written on them
    for (const type of shapeGroups.find(group => group.id === 'c4')!.types) {
      expect(nodeMarkup(node(type, { text: '' }), 'light')).not.toContain('<text');
    }
  });

  it('grow to hold a description', () => {
    const long = node('c4Container', { caption: 'Takes orders and payments from customers. '.repeat(4) });

    expect(fitNode(long).h).toBeGreaterThan(long.h);
  });

  it('puts the technology of a relationship under what it is for', () => {
    const from = node('c4Person', { id: 'a' });
    const to = node('c4System', { id: 'b', x: 500 });
    const edge = {
      id: 'e',
      from: 'a',
      to: 'b',
      text: 'Buys using',
      route: 'elbow',
      arrows: 'end',
      dashed: false,
    } as const;

    const markup = edgeLabelMarkup({ ...edge, tech: 'HTTPS' }, from, to, 'light');
    expect(markup).toContain('>Buys using<');
    expect(markup).toContain('>[HTTPS]<');
    expect(edgeLabelMarkup({ ...edge, text: '', tech: 'HTTPS' }, from, to, 'light')).toContain('>[HTTPS]<');
    expect(diagramSvg({ nodes: [from, to], edges: [{ ...edge, tech: 'HTTPS' }] }).svg).toContain('[HTTPS]');
  });
});
