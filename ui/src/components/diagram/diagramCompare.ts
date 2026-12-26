// What differs between two drawings, sorted the same way as in the history, in thunderdome/diagram_history.go
import { diagramSvg, edgePoints, pointsPath, type DiagramTheme } from './diagramRender';
import type { DiagramData, DiagramEdge, DiagramNode } from '../../types/diagram';

/** moved is a change of place or size alone, changed one of what something says, looks like or connects */
export type ChangeKind = 'added' | 'removed' | 'changed' | 'moved';

export interface DiagramChange {
  kind: ChangeKind;
  /** it was moved as well as changed */
  moved?: boolean;
  /** as it is after, or as it was when removed */
  item: DiagramNode | DiagramEdge;
}

export const kindColors: Record<ChangeKind, string> = {
  added: '#16a34a',
  removed: '#dc2626',
  changed: '#d97706',
  moved: '#2563eb',
};

// the same however the fields are ordered
const stable = (value: unknown): string =>
  JSON.stringify(value, (_, v) =>
    v && typeof v === 'object' && !Array.isArray(v)
      ? Object.fromEntries(Object.entries(v).sort(([a], [b]) => a.localeCompare(b)))
      : v,
  );

function compare<T extends DiagramNode | DiagramEdge>(before: T[], after: T[], place: (keyof T)[]): DiagramChange[] {
  const was = new Map(before.map(item => [item.id, item]));
  const changes: DiagramChange[] = [];
  for (const item of after) {
    const old = was.get(item.id);
    was.delete(item.id);
    if (!old) {
      changes.push({ kind: 'added', item });
      continue;
    }
    if (stable(old) === stable(item)) continue;
    const there = { ...old };
    for (const key of place) there[key] = item[key];
    if (stable(there) === stable(item)) changes.push({ kind: 'moved', item });
    else changes.push({ kind: 'changed', item, ...(stable(there) !== stable(old) && { moved: true }) });
  }

  return [...changes, ...[...was.values()].map(item => ({ kind: 'removed' as const, item }))];
}

export const compareDiagrams = (before: DiagramData, after: DiagramData): DiagramChange[] => [
  ...compare<DiagramNode>(before.nodes, after.nodes, ['x', 'y', 'w', 'h']),
  ...compare<DiagramEdge>(before.edges, after.edges, ['points']),
];

/** the drawing as it is after, with what was removed still on it and each change marked */
export function compareImage(before: DiagramData, after: DiagramData, theme: DiagramTheme = 'light') {
  const changes = compareDiagrams(before, after);
  const gone = changes.filter(change => change.kind === 'removed').map(change => change.item);
  const both: DiagramData = {
    ...after,
    nodes: [...after.nodes, ...gone.filter((item): item is DiagramNode => !('from' in item))],
    edges: [...after.edges, ...gone.filter((item): item is DiagramEdge => 'from' in item)],
  };
  const nodes = new Map(both.nodes.map(node => [node.id, node]));
  const marks = changes.map(({ kind, item }) => {
    const style = `fill="none" stroke="${kindColors[kind]}"${kind === 'removed' ? ' stroke-dasharray="8 5"' : ''}`;
    if (!('from' in item)) {
      return `<rect x="${item.x - 7}" y="${item.y - 7}" width="${item.w + 14}" height="${item.h + 14}" rx="6" stroke-width="3" ${style}/>`;
    }
    const from = nodes.get(item.from);
    const to = nodes.get(item.to);
    if (!from || !to) return '';

    return `<path d="${pointsPath(edgePoints(item, from, to))}" stroke-width="9" stroke-opacity="0.5" ${style}/>`;
  });
  const { svg, width, height } = diagramSvg(both, { theme });
  const marked = svg.replace(/<\/svg>$/, () => `${marks.join('')}</svg>`);

  return { src: `data:image/svg+xml;charset=utf-8,${encodeURIComponent(marked)}`, width, height, changes };
}
