// Paths made from SVG path data, which is remembered: a Path2D can't be asked what it holds, and an SVG export needs it.
const data = new WeakMap<Path2D, string>();

export function pathOf(d: string) {
  const path = new Path2D(d);
  data.set(path, d);
  return path;
}

export const dataOf = (path: Path2D) => data.get(path) ?? '';
