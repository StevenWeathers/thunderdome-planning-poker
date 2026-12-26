import { describe, expect, it } from 'vitest';
import { recognize, type Spot } from './shapeRecognition';

const along = (...corners: Spot[]) =>
  corners.slice(1).flatMap((to, i) =>
    Array.from({ length: 20 }, (_, k) => ({
      x: corners[i].x + ((to.x - corners[i].x) * (k + 1)) / 20,
      y: corners[i].y + ((to.y - corners[i].y) * (k + 1)) / 20,
    })),
  );
const at = (x: number, y: number) => ({ x, y });

describe('recognize', () => {
  it.each([
    ['rectangle', along(at(0, 0), at(200, 0), at(200, 100), at(0, 100), at(0, 0))],
    ['diamond', along(at(100, 0), at(200, 60), at(100, 120), at(0, 60), at(100, 0))],
    ['line', along(at(0, 0), at(200, 40))],
    ['arrow', along(at(0, 0), at(200, 0), at(170, -20), at(200, 0), at(170, 20))],
  ])('takes a %s for one', (type, stroke) => {
    expect(recognize(stroke)?.type).toBe(type);
  });

  it('takes a ring for an ellipse', () => {
    const ring = Array.from({ length: 60 }, (_, i) => at(100 * Math.cos(i / 9.5), 60 * Math.sin(i / 9.5)));

    expect(recognize(ring)?.type).toBe('ellipse');
  });

  it('leaves a triangle, a corner and a tiny mark as they were drawn', () => {
    expect(recognize(along(at(100, 0), at(200, 150), at(0, 150), at(100, 0)))).toBeUndefined();
    expect(recognize(along(at(0, 0), at(150, 0), at(150, 150)))).toBeUndefined();
    expect(recognize(along(at(0, 0), at(8, 3)))).toBeUndefined();
  });
});
