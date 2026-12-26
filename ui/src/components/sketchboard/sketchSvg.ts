// A drawing context that writes SVG rather than painting, so the SVG of a board is drawn by the same code as the
// board itself. It does only what that code asks of a canvas.
import { dataOf } from './sketchPath';

const escaped = (text: string) =>
  text.replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]!);

const n = (value: number) => Math.round(value * 100) / 100;

interface State {
  matrix: DOMMatrix;
  globalAlpha: number;
  fillStyle: string;
  strokeStyle: string;
  lineWidth: number;
  lineCap: CanvasLineCap;
  dash: number[];
  font: string;
  textAlign: CanvasTextAlign;
  textBaseline: CanvasTextBaseline;
  direction: CanvasDirection;
}

export function svgContext(direction: 'ltr' | 'rtl' = 'ltr') {
  const measure = document.createElement('canvas').getContext('2d')!;
  const out: string[] = [];
  const stack: State[] = [];
  let state: State = {
    matrix: new DOMMatrix(),
    globalAlpha: 1,
    fillStyle: '#000000',
    strokeStyle: '#000000',
    lineWidth: 1,
    lineCap: 'butt',
    dash: [],
    font: '16px sans-serif',
    textAlign: 'start',
    textBaseline: 'top',
    direction,
  };
  let path = '';

  const placed = () => {
    const { a, b, c, d, e, f } = state.matrix;
    const moved = state.matrix.isIdentity ? '' : ` transform="matrix(${[a, b, c, d, e, f].map(n).join(' ')})"`;
    return state.globalAlpha < 1 ? `${moved} opacity="${n(state.globalAlpha)}"` : moved;
  };
  const stroked = () =>
    `fill="none" stroke="${escaped(state.strokeStyle)}" stroke-width="${n(state.lineWidth)}"` +
    (state.lineCap === 'butt' ? '' : ` stroke-linecap="${state.lineCap}"`) +
    (state.dash.length ? ` stroke-dasharray="${state.dash.map(n).join(' ')}"` : '');
  const emit = (d: string, paint: string) => d && out.push(`<path d="${d.trim()}" ${paint}${placed()}/>`);
  const rect = (x: number, y: number, w: number, h: number, r = 0) =>
    r
      ? `M ${n(x + r)} ${n(y)} h ${n(w - 2 * r)} a ${r} ${r} 0 0 1 ${r} ${r} v ${n(h - 2 * r)} ` +
        `a ${r} ${r} 0 0 1 ${-r} ${r} h ${n(2 * r - w)} a ${r} ${r} 0 0 1 ${-r} ${-r} v ${n(2 * r - h)} ` +
        `a ${r} ${r} 0 0 1 ${r} ${-r} Z`
      : `M ${n(x)} ${n(y)} h ${n(w)} v ${n(h)} h ${n(-w)} Z`;

  const context = {
    save: () => void stack.push({ ...state, matrix: DOMMatrix.fromMatrix(state.matrix) }),
    restore: () => void (state = stack.pop() ?? state),
    translate: (x: number, y: number) => void state.matrix.translateSelf(x, y),
    rotate: (angle: number) => void state.matrix.rotateSelf((angle * 180) / Math.PI),
    setLineDash: (dash: number[]) => void (state.dash = dash),
    lineDashOffset: 0,
    beginPath: () => void (path = ''),
    closePath: () => void (path += 'Z '),
    moveTo: (x: number, y: number) => void (path += `M ${n(x)} ${n(y)} `),
    lineTo: (x: number, y: number) => void (path += `${path ? 'L' : 'M'} ${n(x)} ${n(y)} `),
    bezierCurveTo: (...p: number[]) => void (path += `C ${p.map(n).join(' ')} `),
    quadraticCurveTo: (...p: number[]) => void (path += `Q ${p.map(n).join(' ')} `),
    // only whole circles are asked for
    arc: (x: number, y: number, r: number) =>
      void (path += `M ${n(x - r)} ${n(y)} a ${r} ${r} 0 1 0 ${2 * r} 0 a ${r} ${r} 0 1 0 ${-2 * r} 0 Z `),
    roundRect: (x: number, y: number, w: number, h: number, r: number) => void (path += `${rect(x, y, w, h, r)} `),
    fill: (given?: Path2D) => void emit(given ? dataOf(given) : path, `fill="${escaped(state.fillStyle)}"`),
    stroke: (given?: Path2D) => void emit(given ? dataOf(given) : path, stroked()),
    fillRect: (x: number, y: number, w: number, h: number) =>
      void emit(rect(x, y, w, h), `fill="${escaped(state.fillStyle)}"`),
    strokeRect: (x: number, y: number, w: number, h: number) => void emit(rect(x, y, w, h), stroked()),
    measureText: (text: string) => {
      measure.font = state.font;
      return measure.measureText(text);
    },
    fillText: (text: string, x: number, y: number) => {
      if (!text) return;
      const anchor = { center: 'middle', end: 'end', start: 'start', left: 'start', right: 'end' }[state.textAlign];
      out.push(
        `<text x="${n(x)}" y="${n(y)}" style="font: ${escaped(state.font)}; white-space: pre" ` +
          `fill="${escaped(state.fillStyle)}" text-anchor="${anchor}" dominant-baseline="text-before-edge"` +
          (state.direction === 'rtl' ? ' direction="rtl"' : '') +
          `${placed()}>${escaped(text)}</text>`,
      );
    },
    drawImage: (image: HTMLImageElement, x: number, y: number, w: number, h: number) =>
      void out.push(
        `<image href="${escaped(image.src)}" x="${n(x)}" y="${n(y)}" width="${n(w)}" height="${n(h)}" ` +
          `preserveAspectRatio="none"${placed()}/>`,
      ),
  };
  for (const key of Object.keys(state) as (keyof State)[]) {
    if (key === 'matrix' || key === 'dash') continue;
    Object.defineProperty(context, key, { get: () => state[key], set: value => void ((state as any)[key] = value) });
  }

  return { context: context as unknown as CanvasRenderingContext2D, body: () => out.join('') };
}
