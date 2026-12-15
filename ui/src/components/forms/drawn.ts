// Draws the diagrams and equations a page holds. Mermaid and KaTeX are large, so this file is only imported once text
// has something to draw, and each library only once something needs it.
//
// The source stays in the saved text: a diagram is a code block of mermaid, an equation one of math, or $ ... $ among
// words. Nothing here changes what is saved, it only draws what a reader sees.
import 'katex/dist/katex.min.css';
import { DIAGRAM_LANGUAGE, MATH_LANGUAGE } from './drawnLanguages';

export interface DrawnLabels {
  /** names a drawn diagram for those who can't see it */
  diagram: string;
  equation: string;
  /** what is shown in place of a diagram or equation that can't be drawn */
  failed: (message: string) => string;
}

let drawnCount = 0;

// an equation sets its own size, the text between dollar signs is not one when it is a price
const INLINE_MATH = /(?<![\\$])\$(?![\s$])((?:\\.|[^$\\\n])+?)(?<![\s\\])\$(?!\d)/g;
const MAX_SOURCE = 20000;
const SKIPPED = 'pre, code, textarea, .katex, [data-drawn]';

const sourceOf = (block: HTMLElement) => {
  block.querySelectorAll('br').forEach(line => line.replaceWith('\n'));

  return block.textContent ?? '';
};

function failure(source: string, message: string, labels: DrawnLabels) {
  const failed = document.createElement('div');
  failed.dataset.drawn = 'error';
  failed.setAttribute('role', 'alert');
  failed.className = 'drawn-error';
  const text = document.createElement('p');
  text.textContent = labels.failed(message);
  const code = document.createElement('pre');
  code.textContent = source;
  failed.append(text, code);

  return failed;
}

async function katexOf() {
  return (await import('katex')).default;
}

const mathOptions = (displayMode: boolean) => ({
  displayMode,
  throwOnError: true,
  // no raw HTML, links or styles through \href, \htmlClass and the like, and no runaway macros
  trust: false,
  strict: 'ignore' as const,
  maxExpand: 1000,
  maxSize: 50,
  output: 'htmlAndMathml' as const,
});

/** the first line of what went wrong, which is enough to find it by */
const reason = (error: unknown) =>
  (error instanceof Error ? error.message : String(error)).split('\n')[0].slice(0, 300);

/** draws the diagram of a block of mermaid in its place, or says why it can't */
async function drawDiagram(block: HTMLElement, labels: DrawnLabels) {
  const source = sourceOf(block);
  let drawn: HTMLElement;
  try {
    if (source.length > MAX_SOURCE) {
      throw new Error('too large');
    }
    const mermaid = (await import('mermaid')).default;
    const dark = document.documentElement.classList.contains('dark');
    mermaid.initialize({
      startOnLoad: false,
      // the source is untrusted: no scripts, links or raw HTML in its labels
      securityLevel: 'strict',
      htmlLabels: false,
      flowchart: { htmlLabels: false },
      theme: dark ? 'dark' : 'default',
      suppressErrorRendering: true,
    });
    const { svg } = await mermaid.render(`drawn-diagram-${++drawnCount}`, source);
    drawn = document.createElement('div');
    drawn.className = 'drawn drawn-diagram';
    drawn.dataset.drawn = 'diagram';
    drawn.setAttribute('role', 'img');
    drawn.setAttribute('aria-label', labels.diagram);
    // the diagram is written in a left to right language whatever the page is read in
    drawn.dir = 'ltr';
    drawn.append(vector(svg));
  } catch (error) {
    drawn = failure(source, reason(error), labels);
  }
  // the text may have been replaced while the library came, or be one drawn out of the page
  if (block.parentNode) {
    block.replaceWith(drawn);
  }
}

/** draws the equation of a block of math in its place, or says why it can't */
async function drawEquation(block: HTMLElement, labels: DrawnLabels) {
  const source = sourceOf(block);
  let drawn: HTMLElement;
  try {
    if (source.length > MAX_SOURCE) {
      throw new Error('too large');
    }
    drawn = document.createElement('div');
    drawn.className = 'drawn drawn-math';
    drawn.dataset.drawn = 'equation';
    drawn.setAttribute('role', 'math');
    drawn.setAttribute('aria-label', labels.equation);
    drawn.dir = 'ltr';
    (await katexOf()).render(source, drawn, mathOptions(true));
  } catch (error) {
    drawn = failure(source, reason(error), labels);
  }
  if (block.parentNode) {
    block.replaceWith(drawn);
  }
}

/** draws the equations among the words of the text, leaving code as it is written */
async function drawInline(container: HTMLElement, labels: DrawnLabels) {
  const walker = document.createTreeWalker(container, NodeFilter.SHOW_TEXT, {
    acceptNode: node =>
      node.nodeValue?.includes('$') && !node.parentElement?.closest(SKIPPED)
        ? NodeFilter.FILTER_ACCEPT
        : NodeFilter.FILTER_REJECT,
  });
  const found: Text[] = [];
  while (walker.nextNode()) {
    found.push(walker.currentNode as Text);
  }
  if (!found.some(node => new RegExp(INLINE_MATH.source).test(node.nodeValue ?? ''))) {
    return;
  }
  const katex = await katexOf();
  for (const node of found) {
    const text = node.nodeValue ?? '';
    const parts = document.createDocumentFragment();
    let last = 0;
    for (const match of text.matchAll(INLINE_MATH)) {
      parts.append(text.slice(last, match.index));
      last = match.index + match[0].length;
      const equation = document.createElement('span');
      equation.dataset.drawn = 'equation';
      try {
        if (match[1].length > MAX_SOURCE) {
          throw new Error('too large');
        }
        katex.render(match[1], equation, mathOptions(false));
      } catch (error) {
        // what is left is the text as it was written, with the reason beside it
        equation.className = 'drawn-error';
        equation.title = labels.failed(reason(error));
        equation.textContent = match[0];
      }
      parts.append(equation);
    }
    if (last > 0 && node.parentNode) {
      parts.append(text.slice(last));
      node.replaceWith(parts);
    }
  }
}

/** draws the diagrams and equations in the container */
export async function drawAll(container: HTMLElement, labels: DrawnLabels) {
  const blocks = container.querySelectorAll<HTMLElement>('pre[data-language]');
  const work: Promise<void>[] = [];
  blocks.forEach(block => {
    if (block.dataset.language === DIAGRAM_LANGUAGE) {
      work.push(drawDiagram(block, labels));
    } else if (block.dataset.language === MATH_LANGUAGE) {
      work.push(drawEquation(block, labels));
    }
  });
  work.push(drawInline(container, labels));
  await Promise.all(work);
}

/** draws one diagram or equation from its source into the element, for the editor's preview */
export async function drawSource(
  target: HTMLElement,
  language: string,
  source: string,
  labels: DrawnLabels,
): Promise<void> {
  const block = document.createElement('pre');
  block.dataset.language = language;
  block.textContent = source;
  target.replaceChildren(block);
  await drawAll(target, labels);
}

/**
 * the drawing Mermaid made, as nodes. It is parsed as an image rather than set as HTML, so that nothing in it runs,
 * and what an SVG can run or load is taken out as well, though Mermaid's strict mode has already done so.
 */
function vector(svg: string): SVGElement {
  const parsed = new DOMParser().parseFromString(svg, 'image/svg+xml').documentElement;
  if (parsed.localName !== 'svg' || parsed.querySelector('parsererror')) {
    throw new Error('not a drawing');
  }
  parsed.querySelectorAll('script, foreignObject, iframe, object, embed').forEach(unsafe => unsafe.remove());
  [parsed, ...parsed.querySelectorAll('*')].forEach(element => {
    for (const attribute of [...element.attributes]) {
      const value = attribute.value.trim().toLowerCase();
      if (attribute.name.toLowerCase().startsWith('on') || value.startsWith('javascript:')) {
        element.removeAttribute(attribute.name);
      }
    }
  });

  return document.importNode(parsed, true) as SVGElement;
}
