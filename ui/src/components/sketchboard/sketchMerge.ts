// Bringing what others save into what is held here. Elements are replaced rather than changed, so one that is already
// as sent is left as the object it was: undo, the render cache and saving all go by which object an element is.
import type { SketchElement } from './sketchModel';

export interface SketchChange {
  upsert: SketchElement[];
  remove: string[];
}

/** back to front, as the server reads them out */
export const ordered = (elements: SketchElement[]) =>
  elements.sort((a, b) => a.z - b.z || (a.id < b.id ? -1 : a.id > b.id ? 1 : 0));

// the server leaves out what is empty or false
const meant = (value: unknown) => (value === '' || value === false ? undefined : value);

/** whether two say the same, however they were written */
export function same(a: SketchElement | undefined, b: SketchElement | undefined): boolean {
  if (!a || !b) return a === b;
  const keys = new Set([...Object.keys(a), ...Object.keys(b)]) as Set<keyof SketchElement>;
  return [...keys].every(key => {
    const [left, right] = [meant(a[key]), meant(b[key])];
    if (Array.isArray(left) && Array.isArray(right)) {
      return left.length === right.length && left.every((n, i) => n === right[i]);
    }
    return left === right;
  });
}

export function merged(elements: SketchElement[], change: SketchChange) {
  const byId = new Map(elements.map(el => [el.id, el]));
  change.remove.forEach(id => byId.delete(id));
  change.upsert.forEach(el => byId.set(el.id, el));
  return ordered([...byId.values()]);
}
