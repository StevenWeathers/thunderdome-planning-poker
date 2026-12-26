import { get } from 'svelte/store';
import { LL, locale } from '../../i18n/i18n-svelte';
import { sortedChildren } from './treeOrder';
import { diagramBlock, parseDiagramToken, type ReadDiagram } from './diagramBlock';
import { parseSketchboardToken, sketchboardBlock, type ReadSketchboard } from './sketchboardBlock';
import type { DiagramData } from '../../types/diagram';
import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { WikiDecisionRow, WikiPageSummary } from '../../types/wiki';

// Blocks a page can hold beyond its text. Each is written as plain text, a paragraph of its own or, for the inline
// ones, a word among others, so that it is the same in the rich text editor, in Markdown and in history, and is laid
// out when the page is shown:
//   {{toc}}                      the headings of the page
//   {{children}}                 the pages under the page
//   {{columns}} … {{column}} … {{/columns}}   what lies between is set side by side
//   {{date:2026-12-15}}          a date, shown in the reader's language
//   {{status:green:Done}}        a coloured label
//   {{decisions}}                the wiki's decision records, which status= and label= can narrow

export const STATUS_COLORS = ['gray', 'blue', 'green', 'yellow', 'red', 'purple'] as const;
export type StatusColor = (typeof STATUS_COLORS)[number];

/** the most columns a row of them has */
export const MAX_COLUMNS = 3;

/** the lines that make a row of the given number of empty columns */
export function columnsBlock(count: number): string[] {
  const lines = ['{{columns}}', ''];
  for (let column = 1; column < Math.min(Math.max(count, 2), MAX_COLUMNS); column++) {
    lines.push('{{column}}', '');
  }
  lines.push('{{/columns}}');

  return lines;
}

export const dateToken = (date: Date) =>
  `{{date:${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}}}`;

export const statusToken = (color: StatusColor, label: string) => `{{status:${color}:${label}}}`;

/** whether the page's text has a block that stands in for what the page shows below it anyway */
export const hasBlock = (html: string | undefined, block: 'toc' | 'children') =>
  !!html && html.includes(`{{${block}}}`);

const INLINE = /\{\{(date|status):([^{}]{1,200})\}\}/g;
const DATE = /^(\d{4})-(\d{2})-(\d{2})$/;

export const statusClasses: Record<StatusColor, string> = {
  gray: 'bg-gray-200 text-gray-800 dark:bg-gray-700 dark:text-gray-200',
  blue: 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200',
  green: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
  yellow: 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200',
  red: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200',
  purple: 'bg-purple-100 text-purple-800 dark:bg-purple-900 dark:text-purple-200',
};

export interface BlockContext {
  /** the pages of the wiki, for the ones under the page; without them a list of those shows nothing */
  pages?: WikiPageSummary[];
  pageId?: string;
  /** the address of the wiki, a page's is under it */
  basePath?: string;
  /** what the page shown has, for a block of its properties; without it the block shows nothing */
  properties?: PageProperties;
  /** reads the pages a properties report asks for; without it the report shows nothing */
  report?: (query: Record<string, string>) => Promise<WikiReportRow[]>;
  /** reads the decision records a decision log asks for; without it the log shows nothing */
  decisions?: (query: Record<string, string>) => Promise<WikiDecisionRow[]>;
  /** reads a page to be shown in another, none when it can't be read; without it an included page shows nothing */
  include?: (pageId: string) => Promise<{ title: string; bodyHtml: string } | null>;
  /** reads a published version of a diagram; without it a page's diagrams show nothing but their text */
  diagram?: ReadDiagram;
  /** reads a published version of a sketchboard, as diagram does a diagram's */
  sketchboard?: ReadSketchboard;
  /** is given what a block is still reading, which print waits for */
  track?: (reading: Promise<unknown>) => void;
}

export interface PageProperties {
  labels: string[];
  ownerName: string;
  /** the day the page is to be reviewed by, empty for none */
  reviewBy: string;
  reviewOverdue: boolean;
}

export type WikiReportRow = {
  id: string;
  title: string;
  icon: string;
  ownerName: string;
  reviewBy: string;
  reviewOverdue: boolean;
  labels: string[];
};

/** what a properties report is asked for, written as name=value pairs between semicolons */
export const REPORT_FIELDS = ['label', 'review', 'owner'] as const;

export function parseReport(text: string): Record<string, string> {
  const query: Record<string, string> = {};
  for (const pair of text.split(';')) {
    const split = pair.indexOf('=');
    const name = pair.slice(0, split).trim().toLowerCase();
    const value = pair.slice(split + 1).trim();
    if (split > 0 && value && (REPORT_FIELDS as readonly string[]).includes(name)) {
      query[name] = value;
    }
  }

  return query;
}

/** what a decision log is asked for, written as name=value pairs between semicolons */
export const DECISION_FIELDS = ['status', 'label'] as const;

export function parseDecisions(text: string): Record<string, string> {
  const query: Record<string, string> = {};
  for (const pair of text.split(';')) {
    const split = pair.indexOf('=');
    const name = pair.slice(0, split).trim().toLowerCase();
    const value = pair.slice(split + 1).trim();
    if (split > 0 && value && (DECISION_FIELDS as readonly string[]).includes(name)) {
      query[name] = value;
    }
  }

  return query;
}

export const reportToken = (query: Record<string, string>) =>
  `{{report:${REPORT_FIELDS.filter(name => query[name])
    .map(name => `${name}=${query[name].replace(/[{};]/g, '')}`)
    .join(';')}}}`;

export const includeToken = (pageId: string) => `{{include:${pageId}}}`;

const PAGE_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

type Swap = { placed: Node[]; original: Node[] };

const marker = (element: Element) => element.tagName === 'P' && element.textContent?.trim();

/** the date as the reader's language writes it, none for one that isn't a date */
export function formatDate(text: string): string | null {
  const parts = DATE.exec(text.trim());
  if (!parts) {
    return null;
  }
  const date = new Date(Date.UTC(Number(parts[1]), Number(parts[2]) - 1, Number(parts[3])));
  if (Number.isNaN(date.getTime()) || date.getUTCMonth() !== Number(parts[2]) - 1) {
    return null;
  }

  return new Intl.DateTimeFormat(get(locale) || undefined, { dateStyle: 'medium', timeZone: 'UTC' }).format(date);
}

function tocBlock(root: HTMLElement, own: Node[]): HTMLElement {
  const text = get(LL);
  const nav = document.createElement('nav');
  nav.className = 'not-prose my-3 rounded-lg border border-gray-300 px-3 py-2 text-sm dark:border-gray-600';
  nav.setAttribute('aria-label', text.wikiContents());
  nav.dataset.testid = 'wiki-toc-block';
  const title = document.createElement('p');
  title.className = 'font-semibold';
  title.textContent = text.wikiContents();
  const list = document.createElement('ul');
  list.className = 'mt-1 space-y-1';
  nav.append(title, list);

  const found = [...root.querySelectorAll<HTMLHeadingElement>('h1, h2, h3, h4, h5, h6')].filter(
    heading => heading.textContent?.trim() && !own.some(node => node.contains(heading)),
  );
  const top = Math.min(...found.map(heading => Number(heading.tagName[1])));
  for (const heading of found) {
    const item = document.createElement('li');
    item.style.paddingInlineStart = `${Number(heading.tagName[1]) - top}rem`;
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'break-words text-start text-blue-600 hover:underline dark:text-sky-400';
    button.textContent = heading.textContent!.trim();
    // the address is left alone, the router would take a change to it as going somewhere
    button.onclick = () => {
      for (let fold = heading.closest('details'); fold; fold = fold.parentElement?.closest('details') ?? null) {
        fold.open = true;
      }
      heading.tabIndex = -1;
      heading.focus({ preventScroll: true });
      heading.scrollIntoView({ block: 'start' });
    };
    item.append(button);
    list.append(item);
  }
  nav.hidden = !found.length;

  return nav;
}

function childrenBlock(context: BlockContext): HTMLElement {
  const wrapper = document.createElement('div');
  wrapper.className = 'not-prose my-3';
  wrapper.dataset.testid = 'wiki-children-block';
  const subpages = context.pages && context.pageId ? sortedChildren(context.pages, context.pageId) : [];
  if (!subpages.length) {
    wrapper.hidden = true;

    return wrapper;
  }
  const list = document.createElement('ul');
  for (const subpage of subpages) {
    const item = document.createElement('li');
    const link = document.createElement('a');
    link.className = 'break-words text-blue-600 hover:underline dark:text-sky-400';
    link.href = `${context.basePath ?? ''}/${subpage.id}`;
    link.textContent = `${subpage.icon ? `${subpage.icon} ` : ''}${subpage.title}`;
    item.append(link);
    list.append(item);
  }
  wrapper.append(list);

  return wrapper;
}

/** the paragraphs from the opening of a row of columns to its end, which may be missing from a page edited by hand */
function columnsBlocks(opening: Element): { nodes: Element[]; closing: Element } | null {
  const nodes: Element[] = [];
  for (let next = opening.nextElementSibling; next; next = next.nextElementSibling) {
    if (marker(next) === '{{/columns}}') {
      return { nodes, closing: next };
    }
    if (marker(next) === '{{columns}}') {
      return null;
    }
    nodes.push(next);
  }

  return null;
}

function chip(token: RegExpExecArray): Node {
  if (token[1] === 'date') {
    const shown = formatDate(token[2]);
    if (!shown) {
      return document.createTextNode(token[0]);
    }
    const time = document.createElement('time');
    time.dateTime = token[2].trim();
    time.className = 'rounded bg-gray-100 px-1.5 py-0.5 text-sm dark:bg-gray-700';
    time.dataset.testid = 'wiki-date-chip';
    time.textContent = shown;

    return time;
  }
  const split = token[2].indexOf(':');
  const color = token[2].slice(0, split) as StatusColor;
  const label = token[2].slice(split + 1).trim();
  if (split < 0 || !label || !STATUS_COLORS.includes(color)) {
    return document.createTextNode(token[0]);
  }
  const span = document.createElement('span');
  span.className = `rounded px-2 py-0.5 text-sm font-medium ${statusClasses[color]}`;
  span.dataset.testid = 'wiki-status-chip';
  span.textContent = label;

  return span;
}

const muted = 'text-gray-500 dark:text-gray-400';

function textElement(tag: string, className: string, text: string, testid?: string): HTMLElement {
  const element = document.createElement(tag);
  element.className = className;
  element.textContent = text;
  if (testid) {
    element.dataset.testid = testid;
  }

  return element;
}

function reviewCell(by: string, overdue: boolean): HTMLElement {
  const text = get(LL);

  return textElement(
    'span',
    overdue ? 'font-medium text-red-700 dark:text-red-400' : '',
    by ? (overdue ? text.wikiReviewOverdue({ date: formatDate(by) ?? by }) : (formatDate(by) ?? by)) : '—',
  );
}

function propertiesBlock(context: BlockContext): HTMLElement {
  const text = get(LL);
  const box = textElement(
    'div',
    'not-prose my-3 rounded-lg border border-gray-300 px-3 py-2 text-sm dark:border-gray-600',
    '',
    'wiki-properties-block',
  );
  const found = context.properties;
  if (!found) {
    box.hidden = true;

    return box;
  }
  const list = textElement('dl', 'grid grid-cols-[auto_1fr] gap-x-4 gap-y-1', '');
  const row = (name: string, ...value: Node[]) => {
    const term = textElement('dt', 'font-semibold', name);
    const detail = document.createElement('dd');
    detail.append(...value);
    list.append(term, detail);
  };
  const labels = found.labels.length
    ? found.labels.map(name =>
        textElement('span', 'me-1 inline-block rounded bg-gray-200 px-2 py-0.5 dark:bg-gray-700', name),
      )
    : [document.createTextNode('—')];
  row(text.wikiLabels(), ...labels);
  row(text.wikiOwner(), document.createTextNode(found.ownerName || '—'));
  row(text.wikiReviewBy(), reviewCell(found.reviewBy, found.reviewOverdue));
  box.append(list);

  return box;
}

function reportBlock(query: Record<string, string>, context: BlockContext, stopped: () => boolean): HTMLElement {
  const text = get(LL);
  const box = textElement('div', 'not-prose my-3 overflow-x-auto text-sm', '', 'wiki-report-block');
  if (!context.report) {
    box.hidden = true;

    return box;
  }
  box.append(textElement('p', muted, text.wikiBlockLoading()));
  const reading = context
    .report(query)
    .then(rows => {
      if (stopped()) {
        return;
      }
      box.replaceChildren();
      if (!rows.length) {
        box.append(textElement('p', muted, text.wikiBlockReportNone()));
        return;
      }
      const table = textElement('table', 'w-full border-collapse text-start', '');
      const head = document.createElement('tr');
      head.className = 'border-b border-gray-300 dark:border-gray-600';
      for (const name of [text.wikiBlockPage(), text.wikiOwner(), text.wikiReviewBy(), text.wikiLabels()]) {
        head.append(textElement('th', 'px-2 py-1 text-start font-semibold', name));
      }
      table.append(head);
      for (const found of rows) {
        const tr = document.createElement('tr');
        tr.className = 'border-b border-gray-200 dark:border-gray-700';
        tr.dataset.testid = 'wiki-report-row';
        const cell = (...nodes: Node[]) => {
          const td = document.createElement('td');
          td.className = 'px-2 py-1 align-top';
          td.append(...nodes);
          tr.append(td);
        };
        const link = textElement(
          'a',
          'break-words text-blue-600 hover:underline dark:text-sky-400',
          `${found.icon ? `${found.icon} ` : ''}${found.title}`,
        ) as HTMLAnchorElement;
        link.href = `${context.basePath ?? ''}/${found.id}`;
        cell(link);
        cell(document.createTextNode(found.ownerName || '—'));
        cell(reviewCell(found.reviewBy, found.reviewOverdue));
        cell(document.createTextNode(found.labels.join(', ')));
        table.append(tr);
      }
      box.append(table);
    })
    .catch(() => {
      if (!stopped()) {
        box.replaceChildren(textElement('p', muted, text.wikiBlockUnavailable()));
      }
    });
  context.track?.(reading);

  return box;
}

function decisionsBlock(query: Record<string, string>, context: BlockContext, stopped: () => boolean): HTMLElement {
  const text = get(LL);
  const box = textElement('div', 'not-prose my-3 overflow-x-auto text-sm', '', 'wiki-decisions-block');
  if (!context.decisions) {
    box.hidden = true;

    return box;
  }
  box.append(textElement('p', muted, text.wikiBlockLoading()));
  const statusName: Record<string, string> = {
    proposed: text.wikiDecisionStatusProposed(),
    accepted: text.wikiDecisionStatusAccepted(),
    rejected: text.wikiDecisionStatusRejected(),
    deprecated: text.wikiDecisionStatusDeprecated(),
    superseded: text.wikiDecisionStatusSuperseded(),
  };
  const reading = context
    .decisions(query)
    .then(rows => {
      if (stopped()) {
        return;
      }
      box.replaceChildren();
      if (!rows.length) {
        box.append(textElement('p', muted, text.wikiDecisionNone()));
        return;
      }
      const table = textElement('table', 'w-full border-collapse text-start', '');
      const head = document.createElement('tr');
      head.className = 'border-b border-gray-300 dark:border-gray-600';
      for (const name of [
        text.wikiDecisionColNumber(),
        text.wikiDecisionColTitle(),
        text.wikiDecisionColStatus(),
        text.wikiDecisionColDate(),
        text.wikiDecisionColOwner(),
        text.wikiDecisionColLabels(),
      ]) {
        head.append(textElement('th', 'px-2 py-1 text-start font-semibold', name));
      }
      table.append(head);
      for (const found of rows) {
        const tr = document.createElement('tr');
        tr.className = 'border-b border-gray-200 dark:border-gray-700';
        tr.dataset.testid = 'wiki-decisions-row';
        const cell = (...nodes: Node[]) => {
          const td = document.createElement('td');
          td.className = 'px-2 py-1 align-top';
          td.append(...nodes);
          tr.append(td);
        };
        const link = textElement(
          'a',
          'break-words text-blue-600 hover:underline dark:text-sky-400',
          `${found.icon ? `${found.icon} ` : ''}${found.title}`,
        ) as HTMLAnchorElement;
        link.href = `${context.basePath ?? ''}/${found.pageId}`;
        cell(document.createTextNode(`ADR-${found.number}`));
        cell(link);
        cell(document.createTextNode(statusName[found.status] ?? found.status));
        cell(document.createTextNode(formatDate(found.date) ?? found.date));
        cell(document.createTextNode(found.ownerName || '—'));
        cell(document.createTextNode(found.labels.join(', ')));
        table.append(tr);
      }
      box.append(table);
    })
    .catch(() => {
      if (!stopped()) {
        box.replaceChildren(textElement('p', muted, text.wikiBlockUnavailable()));
      }
    });
  context.track?.(reading);

  return box;
}

function includeBlock(
  pageId: string,
  context: BlockContext,
  stopped: () => boolean,
  nested: (stop: () => void) => void,
): HTMLElement {
  const text = get(LL);
  const box = textElement(
    'div',
    'not-prose my-3 border-s-4 border-gray-300 ps-3 dark:border-gray-600',
    '',
    'wiki-include-block',
  );
  if (!context.include || !PAGE_ID.test(pageId)) {
    box.hidden = true;

    return box;
  }
  box.append(textElement('p', `text-sm ${muted}`, text.wikiBlockLoading()));
  // a page that includes itself would never end
  const reading = pageId === context.pageId ? Promise.resolve(null) : context.include(pageId).catch(() => null);
  reading.then(found => {
    if (stopped()) {
      return;
    }
    box.replaceChildren();
    if (!found) {
      box.append(textElement('p', `text-sm ${muted}`, text.wikiBlockUnavailable()));
      return;
    }
    const title = textElement(
      'a',
      'mb-1 block text-sm font-semibold text-blue-600 hover:underline dark:text-sky-400',
      found.title,
    ) as HTMLAnchorElement;
    title.href = `${context.basePath ?? ''}/${pageId}`;
    // the server has sanitized it, as it has the page it is shown in
    const body = textElement('div', 'prose max-w-none dark:prose-invert', '', 'wiki-include-body');
    body.innerHTML = found.bodyHtml;
    box.append(title, body);
    // its own blocks are laid out, but it includes nothing in turn
    nested(
      renderWikiBlocks(body, {
        pages: context.pages,
        pageId,
        basePath: context.basePath,
        diagram: context.diagram,
        sketchboard: context.sketchboard,
      }),
    );
  });
  context.track?.(reading);

  return box;
}

/**
 * Lays out the blocks of the page shown in root, and returns what puts the page back as it was. A block that can't be
 * shown, such as a date that isn't one, stays as written.
 */
export function renderWikiBlocks(root: HTMLElement, context: BlockContext = {}): () => void {
  const swaps: Swap[] = [];
  // what is read after the page is shown is left alone once it is put back
  let stopped = false;
  const nestedStops: (() => void)[] = [];
  const swap = (original: Node[], placed: Node[]) => {
    original[0].before(...placed);
    original.forEach(node => node.parentNode?.removeChild(node));
    swaps.push({ placed, original });
  };

  // rows of columns first, since what they hold is laid out as the rest is
  for (const opening of [...root.querySelectorAll('p')].filter(p => marker(p) === '{{columns}}')) {
    if (!opening.isConnected) {
      continue;
    }
    const found = columnsBlocks(opening);
    if (!found) {
      continue;
    }
    const cells: Element[][] = [[]];
    for (const node of found.nodes) {
      if (marker(node) === '{{column}}') {
        cells.push([]);
      } else {
        cells[cells.length - 1].push(node);
      }
    }
    if (cells.length < 2 || cells.length > MAX_COLUMNS) {
      continue;
    }
    const row = document.createElement('div');
    row.className = `my-3 grid grid-cols-1 gap-4 ${cells.length === 2 ? 'md:grid-cols-2' : 'md:grid-cols-3'}`;
    row.dataset.testid = 'wiki-columns';
    for (const cell of cells) {
      const column = document.createElement('div');
      column.className = 'min-w-0';
      column.dataset.testid = 'wiki-column';
      row.append(column);
      // the nodes are the page's own, so they go back as they were
      cell.forEach(node => column.append(node));
    }
    const original = [opening, ...found.nodes, found.closing];
    // the nodes now sit in the columns, so they are put back from there
    const anchor = document.createComment('');
    opening.before(anchor);
    opening.remove();
    found.nodes.filter(node => marker(node) === '{{column}}').forEach(node => node.remove());
    found.closing.replaceWith(row);
    swaps.push({ placed: [anchor, row], original });
  }

  for (const paragraph of [...root.querySelectorAll('p')]) {
    const text = marker(paragraph);
    if (text === '{{toc}}') {
      swap([paragraph], [tocBlock(root, [paragraph])]);
    } else if (text === '{{children}}') {
      swap([paragraph], [childrenBlock(context)]);
    } else if (text === '{{properties}}') {
      swap([paragraph], [propertiesBlock(context)]);
    } else if (text?.startsWith('{{report:') && text.endsWith('}}')) {
      const query = parseReport(text.slice('{{report:'.length, -2));
      swap([paragraph], [reportBlock(query, context, () => stopped)]);
    } else if (text === '{{decisions}}' || (text?.startsWith('{{decisions:') && text.endsWith('}}'))) {
      const query = parseDecisions(text === '{{decisions}}' ? '' : text.slice('{{decisions:'.length, -2));
      swap([paragraph], [decisionsBlock(query, context, () => stopped)]);
    } else if (context.diagram && text && parseDiagramToken(text)) {
      swap([paragraph], [diagramBlock(parseDiagramToken(text)!, context.diagram, () => stopped, context.track)]);
    } else if (context.sketchboard && text && parseSketchboardToken(text)) {
      swap(
        [paragraph],
        [sketchboardBlock(parseSketchboardToken(text)!, context.sketchboard, () => stopped, context.track)],
      );
    } else if (text?.startsWith('{{include:') && text.endsWith('}}')) {
      const id = text.slice('{{include:'.length, -2).trim();
      swap(
        [paragraph],
        [
          includeBlock(
            id,
            context,
            () => stopped,
            stop => nestedStops.push(stop),
          ),
        ],
      );
    }
  }

  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
    acceptNode: node =>
      node.nodeValue?.includes('{{') && node.parentElement && !node.parentElement.closest('pre, code')
        ? NodeFilter.FILTER_ACCEPT
        : NodeFilter.FILTER_SKIP,
  });
  const texts: Text[] = [];
  while (walker.nextNode()) {
    texts.push(walker.currentNode as Text);
  }
  for (const node of texts) {
    const value = node.nodeValue ?? '';
    const parts: Node[] = [];
    let last = 0;
    let changed = false;
    for (const token of value.matchAll(INLINE)) {
      const made = chip(token as RegExpExecArray);
      if (made.nodeType === Node.TEXT_NODE) {
        continue;
      }
      parts.push(document.createTextNode(value.slice(last, token.index)), made);
      last = token.index + token[0].length;
      changed = true;
    }
    if (changed) {
      parts.push(document.createTextNode(value.slice(last)));
      swap([node], parts);
    }
  }

  return () => {
    stopped = true;
    nestedStops.forEach(stop => stop());
    for (const { placed, original } of swaps.reverse()) {
      const anchor = placed.find(node => node.isConnected);
      if (!anchor) {
        continue;
      }
      // what the columns held is back among the page's own nodes before they are taken out
      anchor.before(...original);
      placed.forEach(node => node.parentNode?.removeChild(node));
    }
  };
}

export type BlockChoice = {
  id: string;
  /** what typing / finds it by, besides its label */
  keyword: string;
  label: string;
  /** the paragraphs of a block that stands alone */
  lines?: () => string[];
  /** a block made, or changed, in a dialog: a date or status among words, or a report or included page as a paragraph */
  dialog?: BlockDialog;
};

export type BlockDialog = 'date' | 'status' | 'report' | 'include' | 'diagram' | 'sketchboard';

/** what a writer can add, in the words of their language */
export function blockChoices(text: TranslationFunctions): BlockChoice[] {
  return [
    { id: 'toc', keyword: 'toc', label: text.wikiContents(), lines: () => ['{{toc}}'] },
    { id: 'children', keyword: 'children', label: text.wikiSubpages(), lines: () => ['{{children}}'] },
    { id: 'columns-2', keyword: 'columns', label: text.wikiBlockColumnsTwo(), lines: () => columnsBlock(2) },
    { id: 'columns-3', keyword: 'columns', label: text.wikiBlockColumnsThree(), lines: () => columnsBlock(3) },
    { id: 'date', keyword: 'date', label: text.wikiBlockDate(), dialog: 'date' },
    { id: 'status', keyword: 'status', label: text.workItemStatus(), dialog: 'status' },
    { id: 'properties', keyword: 'properties', label: text.wikiBlockProperties(), lines: () => ['{{properties}}'] },
    { id: 'report', keyword: 'report', label: text.wikiBlockReport(), dialog: 'report' },
    { id: 'decisions', keyword: 'decisions', label: text.wikiBlockDecisions(), lines: () => ['{{decisions}}'] },
    { id: 'include', keyword: 'include', label: text.wikiBlockInclude(), dialog: 'include' },
    { id: 'diagram', keyword: 'diagram', label: text.wikiBlockDiagram(), dialog: 'diagram' },
    { id: 'sketchboard', keyword: 'sketchboard', label: text.sketchboards(), dialog: 'sketchboard' },
  ];
}

export type InlineBlock = { kind: 'date'; date: string } | { kind: 'status'; color: StatusColor; label: string };

/** what an inline block written as text holds, none for anything that isn't one that shows */
export function parseInline(token: string): InlineBlock | null {
  const found = /^\{\{(date|status):([^{}]{1,200})\}\}$/.exec(token.trim());
  if (!found) {
    return null;
  }
  if (found[1] === 'date') {
    return formatDate(found[2]) ? { kind: 'date', date: found[2].trim() } : null;
  }
  const split = found[2].indexOf(':');
  const color = found[2].slice(0, split) as StatusColor;
  const label = found[2].slice(split + 1).trim();

  return split >= 0 && label && STATUS_COLORS.includes(color) ? { kind: 'status', color, label } : null;
}

/** the inline block in the text that the offset is inside of, with where it is */
export function inlineAt(text: string, offset: number): { start: number; end: number; token: string } | null {
  for (const found of text.matchAll(INLINE)) {
    if (offset > found.index && offset < found.index + found[0].length) {
      return { start: found.index, end: found.index + found[0].length, token: found[0] };
    }
  }

  return null;
}

/** whether a dialog makes a paragraph of its own, rather than words among others */
export const isParagraphDialog = (dialog: BlockDialog) =>
  dialog === 'report' || dialog === 'include' || dialog === 'diagram' || dialog === 'sketchboard';

/** the start of the paragraph a dialog's block is written as */
export const paragraphPrefix = (dialog: BlockDialog) => `{{${dialog}:`;

/** how the blocks that read from the wiki ask for what they show, for the wiki at the API address */
export function blockReaders(
  apiPrefix: string,
  xfetch: (path: string, options?: any) => Promise<any>,
): Pick<BlockContext, 'report' | 'decisions' | 'include' | 'diagram' | 'sketchboard'> {
  const data = (path: string) =>
    xfetch(path)
      .then((response: Response) => response.json())
      .then((result: { data?: any }) => result?.data);

  return {
    sketchboard: async ({ sketchboardId, version }) => {
      const found = await data(`/api/sketchboards/${sketchboardId}/location`);
      if (!found?.apiPath) return null;
      const published = await data(`${found.apiPath}/versions/${version}`);

      return published?.content
        ? {
            name: found.name,
            path: found.path,
            apiPath: found.apiPath,
            elements: published.content.elements ?? [],
            background: published.content.background,
          }
        : null;
    },
    diagram: ({ diagramId, version }) =>
      xfetch(`/api/diagrams/${diagramId}/versions/${version}`)
        .then((response: Response) => response.json())
        .then((result: { data?: { projectId: string; name: string; data?: DiagramData } }) =>
          result?.data?.data
            ? { projectId: result.data.projectId, name: result.data.name, data: result.data.data }
            : null,
        ),
    decisions: query =>
      xfetch(`${apiPrefix}/wiki/decisions?${new URLSearchParams(query)}`)
        .then((response: Response) => response.json())
        .then((result: { data: WikiDecisionRow[] }) => (Array.isArray(result?.data) ? result.data : [])),
    report: query =>
      xfetch(`${apiPrefix}/wiki/report?${new URLSearchParams(query)}`)
        .then((response: Response) => response.json())
        .then((result: { data: WikiReportRow[] }) => (Array.isArray(result?.data) ? result.data : [])),
    include: pageId =>
      xfetch(`${apiPrefix}/wiki/pages/${encodeURIComponent(pageId)}`)
        .then((response: Response) => response.json())
        .then((result: { data?: { title: string; bodyHtml: string } }) =>
          typeof result?.data?.bodyHtml === 'string'
            ? { title: result.data.title, bodyHtml: result.data.bodyHtml }
            : null,
        ),
  };
}
