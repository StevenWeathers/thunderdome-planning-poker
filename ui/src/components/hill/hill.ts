/** how far along the hill its far end is, where done work sits */
export const hillEnd = 100;

/** how high the hill is at a position, from 0 at its foot to 1 at its top halfway along */
export const hillHeight = (position: number) => (1 - Math.cos((2 * Math.PI * position) / hillEnd)) / 2;

/** the position a pointer is at across a chart */
export const positionAt = (x: number, left: number, width: number) =>
  width ? Math.round(Math.min(Math.max((x - left) / width, 0), 1) * hillEnd) : 0;
