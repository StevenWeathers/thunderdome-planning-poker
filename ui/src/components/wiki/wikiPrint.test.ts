import { describe, expect, it, vi } from 'vitest';
import {
  linkPrintedPages,
  openFolds,
  printAnchor,
  printComments,
  printedPageOf,
  printOrder,
  readPrintPages,
} from './wikiPrint';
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

describe('readPrintPages', () => {
  const page = (id: string) => ({ id, title: `T${id}`, icon: undefined, bodyHtml: `<p>${id}</p>` }) as any;

  it('keeps the order, reuses the held page and limits reads in flight', async () => {
    const order = ['a', 'b', 'c', 'd', 'e', 'f', 'g'].map((id, depth) => ({ id, depth }));
    let inFlight = 0;
    let peak = 0;
    const read = vi.fn(async (id: string) => {
      inFlight++;
      peak = Math.max(peak, inFlight);
      await new Promise(resolve => setTimeout(resolve, 5));
      inFlight--;

      return page(id);
    });
    const result = await readPrintPages(order, page('a'), read, 3);
    expect(result.map(each => each.id)).toEqual(['a', 'b', 'c', 'd', 'e', 'f', 'g']);
    expect(result.map(each => each.depth)).toEqual([0, 1, 2, 3, 4, 5, 6]);
    expect(result[0].icon).toBe('');
    expect(read).not.toHaveBeenCalledWith('a');
    expect(peak).toBeLessThanOrEqual(3);
  });

  it('rejects when a page cannot be read', async () => {
    await expect(
      readPrintPages([{ id: 'x', depth: 0 }], page('a'), () => Promise.reject(new Error('no'))),
    ).rejects.toThrow('no');
  });
});

describe('printComments', () => {
  it('flattens threads with their replies', () => {
    const found = [
      {
        id: '1',
        user_id: 'u',
        user_name: 'Ann',
        comment: '<p>a</p>',
        created_date: 'd1',
        updated_date: 'd1',
        resolvedAt: 'x',
      },
      { id: '2', user_id: 'u', comment: '<p>b</p>', created_date: 'd2', updated_date: 'd2', parent_id: '1' },
    ];
    const result = printComments(found);
    expect(result.map(each => [each.id, each.reply, each.resolved, each.userName])).toEqual([
      ['1', false, true, 'Ann'],
      ['2', true, true, ''],
    ]);
  });

  it('is empty without comments', () => {
    expect(printComments(null)).toEqual([]);
  });
});
