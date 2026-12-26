// A board, or part of it, as a picture: PNG, SVG, or on paper through the browser's print, which also makes PDFs.
import rough from 'roughjs';
import { dataUrl, fetchPicture, loadPicture } from './sketchImages';
import { boxOf, bounds } from './sketchModel';
import { canvasColors, drawElement, themes } from './sketchRender';
import { svgContext } from './sketchSvg';
import type { SketchElement } from './sketchModel';
import type { Theme } from './sketchRender';
import type { CanvasColor } from '../../types/sketchboard';

const MARGIN = 16;
// canvases much larger than this are refused by browsers
const MAX_SIDE = 8192;

export interface Drawing {
  elements: SketchElement[];
  background?: CanvasColor;
  /** whether the canvas color is part of the picture, else it is left clear */
  filled: boolean;
  /** where image elements' pictures are read from */
  base?: string;
  direction?: 'ltr' | 'rtl';
}

async function prepared({ elements, background = '', filled, base }: Drawing) {
  const byId = new Map(elements.map(el => [el.id, el]));
  const box = boxOf(
    elements.flatMap(el => {
      const b = bounds(el, byId);
      return [b, { x: b.x + b.w, y: b.y + b.h }];
    }),
  );
  const pictures = new Map<string, HTMLImageElement>();
  for (const { image } of elements) {
    if (!image || !base || pictures.has(image)) continue;
    const blob = await fetchPicture(base + image);
    const loaded = blob && (await loadPicture(await dataUrl(blob)));
    if (loaded) pictures.set(image, loaded);
  }
  const color = canvasColors.light[background];
  const theme: Theme = { ...themes.light, background: color, picture: id => pictures.get(id) };

  return {
    byId,
    theme,
    color: filled ? color : undefined,
    x: box.x - MARGIN,
    y: box.y - MARGIN,
    width: Math.ceil(box.w + 2 * MARGIN),
    height: Math.ceil(box.h + 2 * MARGIN),
  };
}

export async function toSvg(drawing: Drawing) {
  const { byId, theme, color, x, y, width, height } = await prepared(drawing);
  const { context, body } = svgContext(drawing.direction);
  const roughCanvas = rough.canvas({ getContext: () => context, width, height } as unknown as HTMLCanvasElement);
  context.translate(-x, -y);
  for (const el of drawing.elements) drawElement(context, roughCanvas, el, byId, theme);
  const paper = color ? `<rect width="${width}" height="${height}" fill="${color}"/>` : '';

  return {
    width,
    height,
    svg: `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}">${paper}${body()}</svg>`,
  };
}

export async function toPng(drawing: Drawing): Promise<Blob | null> {
  const { byId, theme, color, x, y, width, height } = await prepared(drawing);
  const scale = Math.min(2, MAX_SIDE / width, MAX_SIDE / height);
  const canvas = document.createElement('canvas');
  canvas.width = Math.ceil(width * scale);
  canvas.height = Math.ceil(height * scale);
  const ctx = canvas.getContext('2d')!;
  if (color) {
    ctx.fillStyle = color;
    ctx.fillRect(0, 0, canvas.width, canvas.height);
  }
  ctx.setTransform(scale, 0, 0, scale, -x * scale, -y * scale);
  if (drawing.direction) ctx.direction = drawing.direction;
  const roughCanvas = rough.canvas(canvas);
  for (const el of drawing.elements) drawElement(ctx, roughCanvas, el, byId, theme);

  return new Promise(resolve => canvas.toBlob(resolve, 'image/png'));
}

export function saveAs(blob: Blob, name: string) {
  const link = document.createElement('a');
  link.href = URL.createObjectURL(blob);
  link.download = name;
  link.click();
  URL.revokeObjectURL(link.href);
}

let finish: (() => void) | undefined;

/** prints the board alone on one page, which the browser can also save as a PDF */
export async function printBoard(drawing: Drawing, name: string) {
  finish?.();
  const { svg, width, height } = await toSvg(drawing);
  const root = document.createElement('div');
  // the print styles diagrams use
  root.className = 'diagram-print-root';
  const title = document.createElement('h1');
  title.textContent = name;
  title.dir = 'auto';
  const image = new Image();
  image.alt = name;
  image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
  root.append(title, image);
  const page = document.createElement('style');
  page.textContent = `@page { size: ${width >= height ? 'landscape' : 'portrait'}; margin: 10mm; }`;
  // the browser suggests the page's title as the file's name
  const was = document.title;
  const done = () => {
    finish = undefined;
    window.removeEventListener('afterprint', done);
    document.body.classList.remove('diagram-printing');
    document.title = was;
    page.remove();
    root.remove();
  };
  finish = done;

  await image.decode().catch(() => {});
  // another print was asked for while this one was being drawn
  if (finish !== done) return;
  document.head.append(page);
  document.body.append(root);
  document.body.classList.add('diagram-printing');
  document.title = name;
  window.addEventListener('afterprint', done);
  window.print();
}
