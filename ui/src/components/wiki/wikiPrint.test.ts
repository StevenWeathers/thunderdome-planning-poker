import { describe, expect, it } from 'vitest';
import { linkPrintedPages, openFolds, printAnchor, printedPageOf, printOrder } from './wikiPrint';
import type { WikiPageSummary } from '../../types/wiki';

const a = '11111111-1111-4111-8111-111111111111';
const b = '22222222-2222-4222-8222-222222222222';
const c = '33333333-3333-4333-8333-333333333333';
const d = '44444444-4444-4444-8444-444444444444';

const page = (id: string, parentId: string | null): WikiPageSummary => ({
  id,
  parentId,
  title: id,
  position: 0,
  icon: '',
});

describe('wikiPrint', () => {
  it('lists a page and those below it in the order of the tree', () => {
    const pages = [page(a, null), page(b, a), page(c, b), page(d, a), page('x', null)];
    expect(printOrder(pages, a)).toEqual([
      { id: a, depth: 0 },
      { id: b, depth: 1 },
      { id: c, depth: 2 },
      { id: d, depth: 1 },
    ]);
    expect(printOrder(pages, b)).toEqual([
      { id: b, depth: 0 },
      { id: c, depth: 1 },
    ]);
  });

  it('lists a page once and none that are not there', () => {
    expect(printOrder([page(a, b), page(b, a)], a).map(p => p.id)).toEqual([a, b]);
    expect(printOrder([page(a, null)], b)).toEqual([]);
  });

  it('finds the printed page a link goes to', () => {
    const ids = new Set([a, b]);
    expect(printedPageOf(`/projects/p1/wiki/${a}`, ids)).toBe(a);
    expect(printedPageOf(`https://example.com/org/o/wiki/${b}?history=1`, ids)).toBe(b);
    expect(printedPageOf(`/projects/p1/wiki/${c}`, ids)).toBeNull();
    expect(printedPageOf('https://example.com/elsewhere', ids)).toBeNull();
  });

  it('points links between printed pages at each other', () => {
    const root = document.createElement('div');
    root.innerHTML = `<a id="in" href="/projects/p/wiki/${b}" target="_blank">in</a><a id="out" href="/projects/p/wiki/${c}">out</a>`;
    linkPrintedPages(root, new Set([a, b]));
    expect(root.querySelector('#in')!.getAttribute('href')).toBe(`#${printAnchor(b)}`);
    expect(root.querySelector('#in')!.hasAttribute('target')).toBe(false);
    expect(root.querySelector('#out')!.getAttribute('href')).toBe(`/projects/p/wiki/${c}`);
  });

  it('opens what folds away', () => {
    const root = document.createElement('div');
    root.innerHTML = '<details><summary>s</summary>x</details>';
    openFolds(root);
    expect(root.querySelector('details')!.open).toBe(true);
  });
});
