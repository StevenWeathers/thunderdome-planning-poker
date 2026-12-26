// What differs between two states of a board.
import type { SketchElement } from './sketchModel';

export type SketchChange = {
  kind: 'added' | 'removed' | 'changed' | 'moved';
  /** as it is in the later state, or was when removed */
  element: SketchElement;
};

// the same however the fields are ordered
const stable = (value: unknown): string =>
  JSON.stringify(value, (_, part) =>
    part && typeof part === 'object' && !Array.isArray(part)
      ? Object.fromEntries(Object.entries(part).sort(([a], [b]) => a.localeCompare(b)))
      : part,
  );

// where it is, apart from what it is
const without = ({ x: _x, y: _y, z: _z, ...rest }: SketchElement) => rest;

export function compareElements(before: SketchElement[], after: SketchElement[]): SketchChange[] {
  const was = new Map(before.map(el => [el.id, el]));
  const is = new Set(after.map(el => el.id));
  const changes: SketchChange[] = [];

  for (const element of after) {
    const old = was.get(element.id);
    if (!old) changes.push({ kind: 'added', element });
    else if (stable(old) !== stable(element))
      changes.push({ kind: stable(without(old)) === stable(without(element)) ? 'moved' : 'changed', element });
  }
  for (const element of before) if (!is.has(element.id)) changes.push({ kind: 'removed', element });

  return changes;
}

export const changeColors: Record<SketchChange['kind'], string> = {
  added: '#16a34a',
  removed: '#dc2626',
  changed: '#d97706',
  moved: '#2563eb',
};
