// Saving a sketchboard as it is drawn on. Only what differs from what was last saved is sent, which elements being
// replaced rather than changed makes a matter of comparing objects. One save is under way at a time.
import { merged, same } from './sketchMerge';
import type { SketchChange } from './sketchMerge';
import type { SketchElement } from './sketchModel';

export type { SketchChange };

export type SaveState = 'saved' | 'saving' | 'failed';

// a request may be 1 MB, so a large change goes in parts
const PART_BYTES = 500_000;

export function changesBetween(saved: Map<string, SketchElement>, elements: SketchElement[]): SketchChange {
  const present = new Set(elements.map(el => el.id));
  return {
    upsert: elements.filter(el => saved.get(el.id) !== el),
    remove: [...saved.keys()].filter(id => !present.has(id)),
  };
}

/** the change in parts small enough to send. What is removed goes first, to make room on a full board. */
export function parts(change: SketchChange, limit = PART_BYTES): SketchChange[] {
  const out: SketchChange[] = [];
  if (change.remove.length) out.push({ upsert: [], remove: change.remove });
  let upsert: SketchElement[] = [];
  let bytes = 0;
  for (const el of change.upsert) {
    // characters can take three bytes each
    const size = JSON.stringify(el).length * (el.text ? 3 : 1);
    if (upsert.length && bytes + size > limit) {
      out.push({ upsert, remove: [] });
      upsert = [];
      bytes = 0;
    }
    upsert.push(el);
    bytes += size;
  }
  if (upsert.length) out.push({ upsert, remove: [] });
  return out;
}

export function createSaver(options: {
  /** the elements as the server has them */
  elements: SketchElement[];
  send: (change: SketchChange) => Promise<void>;
  onState: (state: SaveState, error?: unknown) => void;
  delay?: number;
}) {
  const saved = new Map(options.elements.map(el => [el.id, el]));
  let latest = options.elements;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let running: Promise<void> | undefined;

  const pending = () => {
    const change = changesBetween(saved, latest);
    return change.upsert.length > 0 || change.remove.length > 0;
  };

  async function run() {
    try {
      while (pending()) {
        for (const part of parts(changesBetween(saved, latest))) {
          await options.send(part);
          part.remove.forEach(id => saved.delete(id));
          part.upsert.forEach(el => saved.set(el.id, el));
        }
      }
      options.onState('saved');
    } catch (error) {
      // what wasn't saved is still different, so goes with the next change
      options.onState('failed', error);
    }
  }

  function flush() {
    clearTimeout(timer);
    timer = undefined;
    running ??= run().finally(() => (running = undefined));
    return running;
  }

  return {
    /**
     * takes in what the server now has, and gives what of it is to be shown. What is changed here and not yet saved is
     * left alone, as saving it will put it over theirs, and is named so the board can be read again to make sure.
     */
    absorb(change: SketchChange) {
      const mine = new Map(latest.map(el => [el.id, el]));
      const dirty = (id: string) => mine.get(id) !== saved.get(id);
      const conflicts = [...change.upsert.map(el => el.id), ...change.remove].filter(dirty);
      const news: SketchChange = {
        upsert: change.upsert.filter(el => !dirty(el.id) && !same(saved.get(el.id), el)),
        remove: change.remove.filter(id => !dirty(id) && saved.has(id)),
      };
      news.upsert.forEach(el => saved.set(el.id, el));
      news.remove.forEach(id => saved.delete(id));
      latest = merged(latest, news);
      return { ...news, conflicts };
    },
    /** the IDs of everything the server is known to have */
    known: () => [...saved.keys()],
    changed(elements: SketchElement[]) {
      latest = elements;
      options.onState('saving');
      clearTimeout(timer);
      timer = setTimeout(flush, options.delay ?? 800);
    },
    flush,
    pending,
  };
}
