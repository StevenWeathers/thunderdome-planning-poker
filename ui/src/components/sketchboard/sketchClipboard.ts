// Copying elements from one board to another, as text on the system clipboard. What is pasted comes from anywhere, so
// it is rebuilt from what is known and within what the server takes: one bad element would stop the board being saved.
import { palette } from '../diagram/palette';
import {
  ARROW_HEADS,
  KINDS,
  MAX_ARROW_POINTS,
  MAX_COORDINATE,
  MAX_ELEMENTS,
  MAX_POINTS,
  MAX_TEXT,
  isAppLink,
  linkFrom,
  newId,
} from './sketchModel';
import type { SketchElement } from './sketchModel';

const SCHEMA = 'thunderdome.sketchboard';

const IMAGE_ID = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/;
// where a board's pictures are read from, which is only ever another board here
const BOARD = /^(\/[\w-]+)*\/sketchboards\/[0-9a-f-]{36}\/images\/$/;

/** `from` says where the pictures are, for a paste onto a board that can't show them */
export const clipboardText = (elements: SketchElement[], from?: string) =>
  JSON.stringify({ schema: SCHEMA, version: 1, ...(from ? { from } : {}), elements });

/** where the pictures of copied elements are read from, when it is a board of this instance */
export function pastedFrom(text: string): string | undefined {
  try {
    const { from } = JSON.parse(text);
    return typeof from === 'string' && BOARD.test(from) ? from : undefined;
  } catch {
    return undefined;
  }
}

const number = (value: unknown) => (typeof value === 'number' && Math.abs(value) <= MAX_COORDINATE ? value : undefined);

const numbers = (value: unknown) =>
  Array.isArray(value) && value.every(n => number(n) !== undefined) ? (value as number[]) : undefined;

const color = (value: unknown) =>
  typeof value === 'string' && Object.hasOwn(palette.light, value) ? (value as SketchElement['color']) : undefined;

function read(value: any, z: number): SketchElement | undefined {
  const [x, y, w, h, angle] = [value?.x, value?.y, value?.w, value?.h, value?.angle].map(number);
  if (x === undefined || y === undefined || w === undefined || h === undefined || angle === undefined) return;
  if (!KINDS.includes(value.type)) return;
  const linear = value.type === 'line' || value.type === 'arrow';
  let points = value.type === 'draw' || linear ? numbers(value.points) : undefined;
  if (value.type === 'draw' && !(points && points.length > 0 && points.length % 2 === 0)) return;
  if (value.type === 'draw' && points!.length > 2 * MAX_POINTS) return;
  // what a line goes through can be done without, and the line kept
  if (linear && !(points?.length && points.length % 2 === 0 && points.length <= 2 * MAX_ARROW_POINTS)) {
    points = undefined;
  }
  const pressures = value.type === 'draw' ? numbers(value.pressures) : undefined;
  const arrowType =
    (value.arrowType === 'curved' && linear) || (value.arrowType === 'elbow' && value.type === 'arrow')
      ? (value.arrowType as SketchElement['arrowType'])
      : undefined;
  const head = (name: unknown) =>
    value.type === 'arrow' && (ARROW_HEADS as readonly unknown[]).includes(name)
      ? (name as SketchElement['startHead'])
      : undefined;
  const endHead = value.type === 'arrow' && value.endHead === 'none' ? ('none' as const) : head(value.endHead);
  const image = value.type === 'image' && IMAGE_ID.test(value.image) ? (value.image as string) : undefined;
  if (value.type === 'image' && !image) return;

  return {
    id: newId(),
    type: value.type,
    x,
    y,
    w,
    h,
    angle,
    z,
    style: ['clean', 'cartoon'].includes(value.style) ? value.style : 'sketchy',
    ...([2, 3].includes(value.strokeWidth) ? { strokeWidth: value.strokeWidth } : {}),
    ...(value.round === true ? { round: true } : {}),
    ...(['hand', 'sans', 'serif', 'mono'].includes(value.font) ? { font: value.font } : {}),
    ...(Number.isInteger(value.fontSize) && value.fontSize >= 8 && value.fontSize <= 96
      ? { fontSize: value.fontSize }
      : {}),
    ...(['start', 'center', 'end'].includes(value.align) ? { align: value.align } : {}),
    ...(['top', 'bottom'].includes(value.valign) ? { valign: value.valign } : {}),
    ...(['dashed', 'dotted'].includes(value.dash) ? { dash: value.dash } : {}),
    ...(Number.isInteger(value.opacity) && value.opacity > 0 && value.opacity < 100 ? { opacity: value.opacity } : {}),
    ...(typeof value.link === 'string' && linkFrom(value.link) ? { link: linkFrom(value.link) } : {}),
    ...(typeof value.linkLabel === 'string' && typeof value.link === 'string' && isAppLink(value.link)
      ? { linkLabel: value.linkLabel.slice(0, 256) }
      : {}),
    ...(image ? { image } : {}),
    ...(points ? { points } : {}),
    ...(arrowType ? { arrowType } : {}),
    ...(head(value.startHead) ? { startHead: head(value.startHead) } : {}),
    ...(endHead ? { endHead } : {}),
    ...(points && pressures?.length === points.length / 2 ? { pressures } : {}),
    ...(typeof value.text === 'string' && value.text ? { text: value.text.slice(0, MAX_TEXT) } : {}),
    ...(color(value.color) ? { color: color(value.color) } : {}),
    ...(color(value.fill) ? { fill: color(value.fill) } : {}),
  };
}

const ID = /^[a-z0-9]{1,32}$/;
const named = (value: unknown) => (typeof value === 'string' && ID.test(value) ? value : undefined);

/** an element someone else is in the middle of making, as itself, or nothing if it couldn't be one */
export function checked(value: any): SketchElement | undefined {
  const el = read(value, number(value?.z) ?? 0);
  if (!el || !named(value.id)) return;
  return { ...el, id: value.id, from: named(value.from), to: named(value.to) };
}

/** the elements in copied text, as new ones: their own IDs and groups, still attached to one another. None if it is
 * anything else */
export function pasted(text: string): SketchElement[] {
  let file: any;
  try {
    file = JSON.parse(text);
  } catch {
    return [];
  }
  if (file?.schema !== SCHEMA || !Array.isArray(file.elements)) return [];

  const ids = new Map<string, string>();
  const groups = new Map<string, string>();
  const made: [any, SketchElement][] = [];
  for (const value of file.elements.slice(0, MAX_ELEMENTS)) {
    const el = read(value, made.length);
    if (!el) continue;
    ids.set(value.id, el.id);
    if (typeof value.group === 'string') {
      if (!groups.has(value.group)) groups.set(value.group, newId());
      el.group = groups.get(value.group);
    }
    made.push([value, el]);
  }

  return made.map(([value, el]) => {
    if (el.type === 'arrow' && ids.has(value.from)) el.from = ids.get(value.from);
    if (el.type === 'arrow' && ids.has(value.to)) el.to = ids.get(value.to);
    return el;
  });
}
