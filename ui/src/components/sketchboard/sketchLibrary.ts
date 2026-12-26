// Ready made pieces of an interface, each a group of plain shapes and words that can be changed like any others.
import { newId } from './sketchModel';
import type { Point, SketchElement, SketchKind, SketchStyle } from './sketchModel';

export const LIBRARY = [
  'button',
  'input',
  'checkbox',
  'dropdown',
  'form',
  'card',
  'list',
  'table',
  'nav',
  'dialog',
  'placeholder',
] as const;
export type LibraryItem = (typeof LIBRARY)[number];

export interface LibraryWords {
  title: string;
  heading: string;
  text: string;
  button: string;
  label: string;
  hint: string;
  option: string;
  item: string;
  name: string;
  email: string;
  column: string;
  link: string;
  submit: string;
  cancel: string;
  image: string;
}

type Part = (type: SketchKind, x: number, y: number, w: number, h: number, more?: Partial<SketchElement>) => void;

function parts(item: LibraryItem, part: Part, words: LibraryWords) {
  const box = (x: number, y: number, w: number, h: number, text?: string, more?: Partial<SketchElement>) =>
    part('rect', x, y, w, h, { ...(text ? { text } : {}), ...more });
  const write = (x: number, y: number, w: number, text: string, more?: Partial<SketchElement>) =>
    part('text', x, y, w, 24, { text, ...more });
  const line = (x: number, y: number, w: number) => part('line', x, y, w, 0);
  const button = (x: number, y: number, text: string, filled = true) =>
    box(x, y, 96, 36, text, { round: true, ...(filled ? { fill: 'blue' as const } : {}) });
  const field = (y: number, label: string, x = 0, w = 220) => {
    write(x, y, w, label);
    box(x, y + 26, w, 34, undefined, { round: true });
  };
  const tick = (x: number, y: number) => {
    box(x, y, 18, 18);
    part('line', x + 4, y + 9, 4, 5);
    part('line', x + 8, y + 14, 7, -10);
  };

  switch (item) {
    case 'button':
      return button(0, 0, words.button);
    case 'input':
      write(0, 0, 220, words.label);
      box(0, 26, 220, 34, undefined, { round: true });
      return write(10, 32, 200, words.hint, { color: 'gray' });
    case 'checkbox':
      tick(0, 3);
      return write(28, 2, 160, words.option);
    case 'dropdown':
      box(0, 0, 200, 34, undefined, { round: true });
      write(10, 6, 150, words.option);
      part('line', 172, 14, 7, 7);
      return part('line', 179, 21, 7, -7);
    case 'form':
      box(0, 0, 260, 236);
      write(20, 14, 220, words.heading, { fontSize: 22 });
      field(52, words.name, 20);
      field(120, words.email, 20);
      return button(144, 188, words.submit);
    case 'card':
      box(0, 0, 220, 150, undefined, { round: true });
      write(12, 10, 196, words.title);
      part('text', 12, 44, 196, 48, { text: words.text });
      return box(128, 106, 80, 30, words.button, { round: true });
    case 'list':
      box(0, 0, 220, 144);
      for (let i = 0; i < 3; i++) {
        part('ellipse', 14, 20 + i * 48, 10, 10, { fill: 'gray' });
        write(34, 13 + i * 48, 170, `${words.item} ${i + 1}`);
        if (i) line(0, i * 48, 220);
      }
      return;
    case 'table':
      box(0, 0, 360, 144);
      box(0, 0, 360, 36, undefined, { fill: 'gray' });
      for (let i = 0; i < 3; i++) {
        write(i * 120 + 10, 7, 100, `${words.column} ${i + 1}`);
        if (i) part('line', i * 120, 0, 0, 144);
        if (i) line(0, 36 + i * 36, 360);
      }
      return;
    case 'nav':
      box(0, 0, 480, 52, undefined, { fill: 'gray' });
      write(16, 14, 120, words.heading, { fontSize: 18 });
      for (let i = 0; i < 3; i++) write(200 + i * 90, 15, 80, `${words.link} ${i + 1}`);
      return;
    case 'dialog':
      box(0, 0, 320, 170, undefined, { round: true });
      write(20, 14, 250, words.heading, { fontSize: 18 });
      write(290, 12, 20, '×', { fontSize: 22 });
      line(0, 48, 320);
      part('text', 20, 62, 280, 40, { text: words.text });
      button(112, 118, words.cancel, false);
      return button(214, 118, words.button);
    case 'placeholder':
      box(0, 0, 240, 160);
      part('line', 0, 0, 240, 160);
      part('line', 0, 160, 240, -160);
      return box(84, 66, 72, 28, words.image, { fill: 'gray' });
  }
}

/** an item's shapes as one group, its top left at a point */
export function libraryElements(
  item: LibraryItem,
  at: Point,
  style: SketchStyle,
  words: LibraryWords,
): SketchElement[] {
  const group = newId();
  const made: SketchElement[] = [];
  parts(
    item,
    (type, x, y, w, h, more) =>
      made.push({ id: newId(), type, x: at.x + x, y: at.y + y, w, h, angle: 0, z: 0, style, group, ...more }),
    words,
  );
  return made;
}
