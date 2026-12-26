import { get } from 'svelte/store';
import { AppConfig, PathPrefix } from '../../config';
import { LL } from '../../i18n/i18n-svelte';
import type { SketchElement } from '../sketchboard/sketchModel';
import type { CanvasColor } from '../../types/sketchboard';

// A published version of a sketchboard, shown in a page. It is written as a paragraph of its own,
// {{sketchboard:board:version}}, and names the version so that the page doesn't change as the board does. It doesn't
// name the owner, so that a board moved to another is still found.

export type SketchboardRef = { sketchboardId: string; version: number };

const TOKEN = /^\{\{sketchboard:([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}):([1-9][0-9]{0,3})\}\}$/i;

export const sketchboardToken = ({ sketchboardId, version }: SketchboardRef) =>
  `{{sketchboard:${sketchboardId}:${version}}}`;

export function parseSketchboardToken(text: string): SketchboardRef | null {
  const found = TOKEN.exec(text.trim());

  return found ? { sketchboardId: found[1], version: Number(found[2]) } : null;
}

/** the version, with where the board now is */
export type ReadSketchboard = (ref: SketchboardRef) => Promise<{
  name: string;
  /** the board's page */
  path: string;
  /** the board in the API, which its pictures are read from */
  apiPath: string;
  elements: SketchElement[];
  background?: CanvasColor;
} | null>;

/** the block that stands in for a token, filled once the version is read; one that can't be read says so */
export function sketchboardBlock(
  ref: SketchboardRef,
  read: ReadSketchboard,
  stopped: () => boolean,
  track?: (reading: Promise<unknown>) => void,
): HTMLElement {
  const text = get(LL);
  const box = document.createElement('figure');
  box.className = 'not-prose my-3';
  box.dataset.testid = 'wiki-sketchboard-block';
  const note = (message: string) => {
    const line = document.createElement('p');
    line.className = 'text-sm text-gray-500 dark:text-gray-400';
    line.textContent = message;
    box.replaceChildren(line);
  };
  note(text.wikiBlockLoading());

  const reading = read(ref)
    .then(async found => {
      if (stopped()) {
        return;
      }
      if (!found || !AppConfig.FeatureSketchboard) {
        note(text.wikiBlockUnavailable());
        return;
      }
      // the drawing code is large, so only pages holding a board download it
      const { toSvg } = await import('../sketchboard/sketchExport');
      const { svg, width, height } = await toSvg({
        elements: found.elements,
        background: found.background,
        filled: true,
        base: `${PathPrefix}${found.apiPath}/images/`,
      });
      if (stopped()) {
        return;
      }
      const link = document.createElement('a');
      link.href = `${PathPrefix}${found.path}`;
      link.className = 'block overflow-x-auto';
      const image = document.createElement('img');
      image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
      image.width = width;
      image.height = height;
      image.alt = found.name;
      image.className = 'mx-auto h-auto max-w-full rounded';
      link.append(image);
      const caption = document.createElement('figcaption');
      caption.className = 'mt-1 text-center text-sm text-gray-500 dark:text-gray-400';
      caption.textContent = `${found.name} · ${text.diagramVersionNumber({ version: ref.version })}`;
      box.replaceChildren(link, caption);
      // so that print waits for the drawing too
      await image.decode().catch(() => {});
    })
    .catch(() => {
      if (!stopped()) note(text.wikiBlockUnavailable());
    });
  track?.(reading);

  return box;
}
