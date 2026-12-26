import { describe, expect, it, vi } from 'vitest';

import { clipboardText, pasted, pastedFrom } from './sketchClipboard';
import { fileText, fromFile, readFile, rehomed } from './sketchFile';
import { toPng, toSvg } from './sketchExport';
import { LIBRARY, libraryElements } from './sketchLibrary';
import type { LibraryWords } from './sketchLibrary';
import type { SketchElement } from './sketchModel';

const ID = '0f8fad5b-d9cb-469f-a165-70867728950e';
const PNG =
  'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhWMjYwAAAABJRU5ErkJggg==';

const element = (more: Partial<SketchElement> = {}): SketchElement => ({
  id: 'a',
  type: 'rect',
  x: 10,
  y: 20,
  w: 100,
  h: 60,
  angle: 0,
  z: 0,
  style: 'sketchy',
  ...more,
});
const image = element({ id: 'i', type: 'image', image: ID });

const words = Object.fromEntries(
  [
    'title',
    'heading',
    'text',
    'button',
    'label',
    'hint',
    'option',
    'item',
    'name',
    'email',
    'column',
    'link',
    'submit',
    'cancel',
    'image',
  ].map(key => [key, key]),
) as unknown as LibraryWords;

describe('sketchboard files', () => {
  it('reads back what was written, pictures and all', async () => {
    const text = JSON.stringify({
      schema: 'thunderdome.sketchboard',
      version: 1,
      name: 'Plan',
      background: 'blue',
      elements: [element(), image],
      images: { [ID]: PNG, other: 'javascript:alert(1)' },
    });
    const file = readFile(text)!;
    expect(file).toMatchObject({ name: 'Plan', background: 'blue', images: { [ID]: PNG } });
    expect(Object.keys(file.images)).toEqual([ID]);
    expect(file.elements).toMatchObject([
      { type: 'rect', x: 10, y: 20 },
      { type: 'image', image: ID },
    ]);
    // and written again it is the same board
    const again = readFile(await fileText(file))!;
    expect(again.elements.map(({ id, ...el }) => el)).toEqual(file.elements.map(({ id, ...el }) => el));
  });

  it('refuses other files and versions it does not know', () => {
    expect(readFile('not json')).toBeUndefined();
    expect(readFile('{"schema":"other","version":1,"elements":[]}')).toBeUndefined();
    expect(readFile('{"schema":"thunderdome.sketchboard","version":2,"elements":[]}')).toBeUndefined();
  });

  it('uploads the pictures a board cannot show, and leaves out those it cannot get', async () => {
    const upload = vi.fn().mockResolvedValue('new');
    const source = vi.fn().mockResolvedValue(new Blob(['x'], { type: 'image/png' }));
    const moved = await rehomed([element(), image, image], source, upload);
    expect(moved.map(el => el.image)).toEqual([undefined, 'new', 'new']);
    expect(upload).toHaveBeenCalledTimes(1);

    expect(await rehomed([image], source, upload, async () => true)).toEqual([image]);
    expect(await rehomed([element(), image], async () => null, upload)).toEqual([element()]);
  });

  it('only takes picture addresses of a board here from a paste', () => {
    const from = `/api/teams/x/sketchboards/${ID}/images/`;
    expect(pastedFrom(clipboardText([image], from))).toBe(from);
    expect(pastedFrom(clipboardText([image], 'https://example.com/'))).toBeUndefined();
    expect(pasted(clipboardText([element({ type: 'image', image: '../secret' })]))).toEqual([]);
  });
});

describe('sketchboard library', () => {
  it('makes each piece as one group of shapes the server takes', () => {
    for (const item of LIBRARY) {
      const made = libraryElements(item, { x: 100, y: 100 }, 'sketchy', words);
      expect(made.length, item).toBeGreaterThan(0);
      expect(new Set(made.map(el => el.group)).size, item).toBe(1);
      expect(pasted(clipboardText(made)), item).toHaveLength(made.length);
    }
  });
});

describe('sketchboard pictures', () => {
  const drawing = {
    elements: [
      element({ fill: 'blue', text: 'A <b> & "c"' }),
      element({ id: 'e', type: 'ellipse', x: 150, style: 'clean' }),
      element({ id: 'n', type: 'note', x: 300, w: 140, h: 120, text: 'note' }),
      element({ id: 'd', type: 'draw', x: 0, y: 150, points: [0, 0, 20, 30, 40, 0] }),
      element({ id: 'l', type: 'arrow', x: 0, y: 220, w: 100, h: 0 }),
    ],
    filled: true,
    background: 'gray' as const,
  };

  it('draws SVG that a browser can show', async () => {
    const { svg, width, height } = await toSvg(drawing);
    const parsed = new DOMParser().parseFromString(svg, 'image/svg+xml');
    expect(parsed.querySelector('parsererror')).toBeNull();
    expect(parsed.querySelectorAll('path').length).toBeGreaterThan(5);
    expect([...parsed.querySelectorAll('text')].map(t => t.textContent).join(' ')).toContain('A <b> &');
    expect(parsed.querySelector('rect')?.getAttribute('fill')).toBe('#e2e5ea');

    const shown = new Image();
    shown.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
    await shown.decode();
    expect([shown.naturalWidth, shown.naturalHeight]).toEqual([width, height]);
  });

  it('draws PNG, clear around the shapes when the canvas is left out', async () => {
    const png = await toPng({ ...drawing, filled: false });
    const bitmap = await createImageBitmap(png!);
    const canvas = new OffscreenCanvas(bitmap.width, bitmap.height);
    const ctx = canvas.getContext('2d')!;
    ctx.drawImage(bitmap, 0, 0);
    expect(ctx.getImageData(1, 1, 1, 1).data[3]).toBe(0);
    expect(ctx.getImageData(0, 0, bitmap.width, bitmap.height).data.some((v, i) => i % 4 === 3 && v > 0)).toBe(true);
  });
});

describe('pictures in a file', () => {
  it('are read without fetching', async () => {
    const fetched = vi.spyOn(window, 'fetch');
    const blob = await fromFile({ elements: [], images: { [ID]: PNG } })(ID);
    expect(blob?.type).toBe('image/png');
    expect(blob?.size).toBeGreaterThan(60);
    expect(fetched).not.toHaveBeenCalled();
    fetched.mockRestore();
  });
});
