import { get } from 'svelte/store';
import { LL } from '../../i18n/i18n-svelte';
import { diagramImage } from '../diagram/diagramImage';
import { withImages } from '../diagram/diagramImages';
import { diagramFilesPrefix, diagramsRoute } from '../diagram/diagramScope';
import { roadmapOwner, type RoadmapOwnerIds } from '../roadmap/roadmapScope';
import type { DiagramData } from '../../types/diagram';

// A published version of a diagram, shown in a page. It is written as a paragraph of its own,
// {{diagram:diagram:version}}, and names the version so that the page doesn't change as the diagram does. It doesn't
// name what owns it, so that a diagram moved to another owner is still found.

export type DiagramRef = { diagramId: string; version: number };

const TOKEN = /^\{\{diagram:([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}):([1-9][0-9]{0,3})\}\}$/i;

export const diagramToken = ({ diagramId, version }: DiagramRef) => `{{diagram:${diagramId}:${version}}}`;

export function parseDiagramToken(text: string): DiagramRef | null {
  const found = TOKEN.exec(text.trim());

  return found ? { diagramId: found[1], version: Number(found[2]) } : null;
}

/** the version, with what now owns the diagram */
export type ReadDiagram = (ref: DiagramRef) => Promise<(RoadmapOwnerIds & { name: string; data: DiagramData }) | null>;

/** the block that stands in for a token, filled once the version is read; one that can't be read says so */
export function diagramBlock(
  ref: DiagramRef,
  read: ReadDiagram,
  stopped: () => boolean,
  track?: (reading: Promise<unknown>) => void,
): HTMLElement {
  const text = get(LL);
  const box = document.createElement('figure');
  box.className = 'not-prose my-3';
  box.dataset.testid = 'wiki-diagram-block';
  const note = (message: string) => {
    const line = document.createElement('p');
    line.className = 'text-sm text-gray-500 dark:text-gray-400';
    line.textContent = message;
    box.replaceChildren(line);
  };
  note(text.wikiBlockLoading());

  const reading = read(ref)
    .catch(() => null)
    .then(async found => {
      if (stopped()) {
        return;
      }
      if (!found) {
        note(text.wikiBlockUnavailable());
        return;
      }
      const route = diagramsRoute(found);
      const link = document.createElement('a');
      // the id comes from the page's text, so it is encoded though the token allows only UUIDs
      link.href = `${route}/${encodeURIComponent(ref.diagramId)}`;
      link.className = 'block overflow-x-auto';
      const drawing = await withImages(diagramFilesPrefix(roadmapOwner(found).apiPrefix), found.data);
      if (stopped()) {
        return;
      }
      // one drawing for each theme, the page's styles show the one that suits
      const images = (['light', 'dark'] as const).map(theme => {
        const drawn = diagramImage(drawing, theme);
        const image = document.createElement('img');
        image.src = drawn.src;
        image.width = drawn.width;
        image.height = drawn.height;
        image.alt = found.name;
        image.className = `mx-auto h-auto max-w-full rounded ${theme === 'light' ? 'dark:hidden' : 'hidden dark:block'}`;
        return image;
      });
      link.append(...images);
      const caption = document.createElement('figcaption');
      caption.className = 'mt-1 text-center text-sm text-gray-500 dark:text-gray-400';
      caption.textContent = `${found.name} · ${text.diagramVersionNumber({ version: ref.version })}`;
      box.replaceChildren(link, caption);
      // the drawing can't be clicked through, so the diagrams its shapes lead to are linked under it, as they are now
      const details = new Map(
        found.data.nodes.flatMap(node => (node.link?.type === 'diagram' ? [[node.link.id, node.link.label]] : [])),
      );
      if (details.size) {
        const more = document.createElement('p');
        more.className = 'mt-1 flex flex-wrap justify-center gap-x-3 text-sm';
        more.dataset.testid = 'wiki-diagram-details';
        more.append(text.diagramDetailDiagrams());
        for (const [id, label] of details) {
          const to = document.createElement('a');
          to.href = `${route}/${encodeURIComponent(id)}`;
          to.textContent = label;
          more.append(to);
        }
        box.append(more);
      }
      // so that print waits for the drawing too
      await Promise.all(images.map(image => image.decode().catch(() => {})));
    });
  track?.(reading);

  return box;
}
