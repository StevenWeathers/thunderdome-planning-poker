/**
 * Comments on a wiki page can be about text in it. The text is kept as a quote with a little of what surrounds it,
 * and found again in the page as it is shown, whether it was written as rich text or Markdown. A quote that is no
 * longer there leaves the comment without a place in the page, which is shown as such and not lost.
 */
export type CommentAnchor = { quote: string; prefix: string; suffix: string };

// as the server limits them
export const QUOTE_MAX = 500;
export const CONTEXT_MAX = 64;

type Flat = { text: string; nodes: { node: Text; start: number }[] };

/** The text of the page as one string, with which text node each part is in */
function flatten(root: Node): Flat {
  const nodes: Flat['nodes'] = [];
  let text = '';
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  for (let node = walker.nextNode() as Text | null; node; node = walker.nextNode() as Text | null) {
    nodes.push({ node, start: text.length });
    text += node.data;
  }

  return { text, nodes };
}

function offsetOf(flat: Flat, container: Node, offset: number): number | null {
  if (container.nodeType === Node.TEXT_NODE) {
    const found = flat.nodes.find(entry => entry.node === container);
    return found ? found.start + offset : null;
  }
  // a point between elements is where the text after it starts
  const child = container.childNodes[offset];
  if (child) {
    const first = flat.nodes.find(entry => child === entry.node || child.contains(entry.node));
    if (first) {
      return first.start;
    }
  }
  const last = [...flat.nodes].reverse().find(entry => container.contains(entry.node));

  return last ? last.start + last.node.data.length : null;
}

function rangeOf(flat: Flat, start: number, end: number): Range | null {
  const at = (position: number, atEnd: boolean) =>
    flat.nodes.find(entry => {
      const length = entry.node.data.length;
      return atEnd
        ? position > entry.start && position <= entry.start + length
        : position >= entry.start && position < entry.start + length;
    });
  const from = at(start, false);
  const to = at(end, true);
  if (!from || !to) {
    return null;
  }
  const range = document.createRange();
  range.setStart(from.node, start - from.start);
  range.setEnd(to.node, end - to.start);

  return range;
}

/** What the selection in the root is about, null when it is empty or isn't in the root */
export function anchorOfRange(root: HTMLElement, range: Range): CommentAnchor | null {
  if (range.collapsed || !(root.contains(range.startContainer) || root.contains(range.endContainer))) {
    return null;
  }
  const flat = flatten(root);
  // a selection that runs past the page, as selecting a whole paragraph can, is taken as far as the page goes
  const inside = (node: Node) => root.contains(node);
  let start = inside(range.startContainer) ? offsetOf(flat, range.startContainer, range.startOffset) : 0;
  let end = inside(range.endContainer) ? offsetOf(flat, range.endContainer, range.endOffset) : flat.text.length;
  if (start === null || end === null || end <= start) {
    return null;
  }
  // the spaces a selection takes along aren't what it is about
  while (start < end && /\s/.test(flat.text[start])) {
    start++;
  }
  while (end > start && /\s/.test(flat.text[end - 1])) {
    end--;
  }
  if (end <= start) {
    return null;
  }
  end = Math.min(end, start + QUOTE_MAX);

  return {
    quote: flat.text.slice(start, end),
    prefix: flat.text.slice(Math.max(0, start - CONTEXT_MAX), start),
    suffix: flat.text.slice(end, end + CONTEXT_MAX),
  };
}

const commonSuffix = (a: string, b: string) => {
  let n = 0;
  while (n < a.length && n < b.length && a[a.length - 1 - n] === b[b.length - 1 - n]) {
    n++;
  }

  return n;
};

const commonPrefix = (a: string, b: string) => {
  let n = 0;
  while (n < a.length && n < b.length && a[n] === b[n]) {
    n++;
  }

  return n;
};

/** Where in the text of the page the anchor's quote is, the likeliest place when it is there more than once */
export function locate(text: string, anchor: CommentAnchor): { start: number; end: number } | null {
  if (!anchor.quote) {
    return null;
  }
  let best: { start: number; score: number } | null = null;
  for (let at = text.indexOf(anchor.quote); at !== -1; at = text.indexOf(anchor.quote, at + 1)) {
    const score =
      commonSuffix(text.slice(Math.max(0, at - CONTEXT_MAX), at), anchor.prefix) +
      commonPrefix(text.slice(at + anchor.quote.length, at + anchor.quote.length + CONTEXT_MAX), anchor.suffix);
    if (!best || score > best.score) {
      best = { start: at, score };
    }
  }

  return best ? { start: best.start, end: best.start + anchor.quote.length } : null;
}

/** The place of each anchor in the root, with none for one whose text is gone */
export function findAnchors(root: HTMLElement, anchors: Map<string, CommentAnchor>): Map<string, Range | null> {
  const flat = flatten(root);
  const found = new Map<string, Range | null>();
  for (const [id, anchor] of anchors) {
    const place = locate(flat.text, anchor);
    found.set(id, place ? rangeOf(flat, place.start, place.end) : null);
  }

  return found;
}

type HighlightRegistry = { set(name: string, highlight: unknown): void; delete(name: string): void };

const registry = (): HighlightRegistry | undefined =>
  (globalThis.CSS as unknown as { highlights?: HighlightRegistry })?.highlights;

/** Whether the browser can mark ranges of text without changing the page */
export const canHighlight = () => registry() !== undefined && typeof (globalThis as any).Highlight === 'function';

/** Marks the ranges under a name that the stylesheet colors, as ::highlight(name) */
export function highlight(name: string, ranges: Range[]) {
  const highlights = registry();
  if (!highlights) {
    return;
  }
  if (ranges.length === 0) {
    highlights.delete(name);
    return;
  }
  highlights.set(name, new (globalThis as any).Highlight(...ranges));
}

export function clearHighlights(...names: string[]) {
  names.forEach(name => registry()?.delete(name));
}
