// A board as a file, to be kept or brought back, here or on another instance. The pictures travel inside it.
import { pasted } from './sketchClipboard';
import { dataUrl, fetchPicture } from './sketchImages';
import type { SketchElement } from './sketchModel';
import type { CanvasColor } from '../../types/sketchboard';

export const SCHEMA = 'thunderdome.sketchboard';
export const VERSION = 1;

const BACKGROUNDS: CanvasColor[] = ['gray', 'blue', 'yellow', 'pink'];
// only what the server takes, and nothing that could be a script
const PICTURE = /^data:image\/(png|jpeg|gif|webp);base64,[A-Za-z0-9+/]+=*$/;

export interface SketchFile {
  name?: string;
  background?: CanvasColor;
  elements: SketchElement[];
  /** data addresses by the ID elements name them by */
  images: Record<string, string>;
}

/** the file's text, with the pictures its elements show read from `base` */
export async function fileText(
  board: { name?: string; background?: CanvasColor; elements: SketchElement[] },
  base?: string,
) {
  const images: Record<string, string> = {};
  const ids = new Set(board.elements.flatMap(el => (el.image ? [el.image] : [])));
  for (const id of base ? ids : []) {
    const blob = await fetchPicture(base + id);
    if (blob) images[id] = await dataUrl(blob);
  }

  return JSON.stringify({
    schema: SCHEMA,
    version: VERSION,
    ...(board.name ? { name: board.name } : {}),
    ...(board.background ? { background: board.background } : {}),
    elements: board.elements,
    ...(Object.keys(images).length ? { images } : {}),
  });
}

/** what a file holds, checked, or nothing if it isn't a board we can read */
export function readFile(text: string): SketchFile | undefined {
  let file: any;
  try {
    file = JSON.parse(text);
  } catch {
    return;
  }
  if (file?.schema !== SCHEMA || file.version !== VERSION || !Array.isArray(file.elements)) return;
  const images: Record<string, string> = {};
  for (const [id, src] of Object.entries(file.images ?? {})) {
    if (typeof src === 'string' && PICTURE.test(src)) images[id] = src;
  }

  return {
    ...(typeof file.name === 'string' && file.name.trim() ? { name: file.name.trim().slice(0, 100) } : {}),
    ...(BACKGROUNDS.includes(file.background) ? { background: file.background } : {}),
    elements: pasted(text),
    images,
  };
}

/**
 * The elements with their pictures put where this board can show them: kept when it already can, else uploaded from
 * what `source` gives. One whose picture can't be had is left out.
 */
export async function rehomed(
  elements: SketchElement[],
  source: (id: string) => Promise<Blob | null>,
  upload: ((file: File) => Promise<string>) | undefined,
  here?: (id: string) => Promise<boolean>,
) {
  const moved = new Map<string, string | undefined>();
  for (const el of elements) {
    if (!el.image || moved.has(el.image)) continue;
    if (here && (await here(el.image))) {
      moved.set(el.image, el.image);
      continue;
    }
    const blob = upload && (await source(el.image));
    let id: string | undefined;
    if (blob) {
      try {
        id = await upload!(new File([blob], 'image', { type: blob.type }));
      } catch {
        // already reported by whoever uploads
      }
    }
    moved.set(el.image, id);
  }

  return elements.flatMap(el => {
    if (!el.image) return [el];
    const image = moved.get(el.image);
    return image ? [{ ...el, image }] : [];
  });
}

/** where a picture in a file is read from. Decoded here, as the content security policy keeps fetch from data addresses */
export const fromFile = (file: SketchFile) => async (id: string) => {
  const src = file.images[id];
  if (!src) return null;
  const comma = src.indexOf(',');
  let binary: string;
  try {
    binary = atob(src.slice(comma + 1));
  } catch {
    return null;
  }
  return new Blob([Uint8Array.from(binary, c => c.charCodeAt(0))], { type: src.slice(5, src.indexOf(';')) });
};
