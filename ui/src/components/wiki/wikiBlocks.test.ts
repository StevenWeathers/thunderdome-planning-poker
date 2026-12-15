import { describe, expect, it } from 'vitest';
import {
  blockChoices,
  columnsBlock,
  dateToken,
  hasBlock,
  inlineAt,
  parseInline,
  renderWikiBlocks,
  statusToken,
} from './wikiBlocks';
import { LL } from '../../i18n/i18n-svelte';
import { get } from 'svelte/store';

const show = (html: string, context = {}) => {
  const root = document.createElement('div');
  root.innerHTML = html;
  document.body.append(root);

  return { root, stop: renderWikiBlocks(root, context) };
};

const pages = [
  { id: 'a', title: 'Parent', parentId: null, position: 0 },
  { id: 'b', title: 'Second', parentId: 'a', position: 1, icon: '📘' },
  { id: 'c', title: 'First', parentId: 'a', position: 0 },
] as any;

describe('the blocks of a wiki page', () => {
  it('are written as text', () => {
    expect(columnsBlock(2)).toEqual(['{{columns}}', '', '{{column}}', '', '{{/columns}}']);
    expect(columnsBlock(9)).toHaveLength(7);
    expect(dateToken(new Date(2026, 11, 5))).toBe('{{date:2026-12-05}}');
    expect(statusToken('green', 'Done')).toBe('{{status:green:Done}}');
    expect(hasBlock('<p>{{toc}}</p>', 'toc')).toBe(true);
    expect(hasBlock('<p>text</p>', 'toc')).toBe(false);
    expect(blockChoices(get(LL)).map(choice => choice.id)).toContain('columns-3');
  });

  it('lay out a table of contents from the headings, not counting itself', () => {
    const { root, stop } = show('<p>{{toc}}</p><h2>One</h2><h3>Two</h3>');

    const toc = root.querySelector('[data-testid="wiki-toc-block"]')!;
    expect([...toc.querySelectorAll('button')].map(button => button.textContent)).toEqual(['One', 'Two']);
    expect(root.textContent).not.toContain('{{toc}}');

    stop();
    expect(root.innerHTML).toBe('<p>{{toc}}</p><h2>One</h2><h3>Two</h3>');
    root.remove();
  });

  it('list the pages under the page in the order the tree has them', () => {
    const { root, stop } = show('<p>{{children}}</p>', { pages, pageId: 'a', basePath: '/wiki' });

    const links = [...root.querySelectorAll('a')];
    expect(links.map(link => link.textContent)).toEqual(['📘 Second', 'First']);
    expect(links[1].getAttribute('href')).toBe('/wiki/c');
    stop();
    expect(root.innerHTML).toBe('<p>{{children}}</p>');

    // with no pages to list, nothing shows
    const bare = show('<p>{{children}}</p>');
    expect(bare.root.textContent).toBe('');
    bare.stop();
    root.remove();
    bare.root.remove();
  });

  it('set what lies between the markers side by side, and put it back', () => {
    const html =
      '<p>{{columns}}</p><p>Left</p><h2>Head</h2><p>{{column}}</p><p>Right</p><p>{{/columns}}</p><p>After</p>';
    const { root, stop } = show(html);

    const columns = [...root.querySelectorAll('[data-testid="wiki-column"]')];
    expect(columns.map(column => column.textContent)).toEqual(['LeftHead', 'Right']);
    expect(root.textContent).toBe('LeftHeadRightAfter');

    stop();
    expect(root.innerHTML).toBe(html);
    root.remove();
  });

  it('leave columns that are unfinished or too many as written', () => {
    const open = '<p>{{columns}}</p><p>Only</p>';
    const many =
      '<p>{{columns}}</p><p>a</p><p>{{column}}</p><p>b</p><p>{{column}}</p><p>c</p><p>{{column}}</p><p>d</p><p>{{/columns}}</p>';
    for (const html of [open, many]) {
      const { root, stop } = show(html);
      expect(root.querySelector('[data-testid="wiki-columns"]')).toBeNull();
      stop();
      expect(root.innerHTML).toBe(html);
      root.remove();
    }
  });

  it('show a date and a status among words, and leave what is not one', () => {
    const html =
      '<p>Due {{date:2026-12-15}} is {{status:red:Blocked}} not {{date:2026-02-31}} or {{status:pink:No}}</p><pre>{{date:2026-12-15}}</pre>';
    const { root, stop } = show(html);

    const date = root.querySelector('time')!;
    expect(date.getAttribute('datetime')).toBe('2026-12-15');
    expect(date.textContent).toMatch(/2026/);
    expect(root.querySelector('[data-testid="wiki-status-chip"]')!.textContent).toBe('Blocked');
    expect(root.querySelectorAll('time')).toHaveLength(1);
    expect(root.querySelectorAll('[data-testid="wiki-status-chip"]')).toHaveLength(1);
    // a bad date or colour, and anything in code, stays as written
    expect(root.querySelector('p')!.textContent).toContain('{{date:2026-02-31}}');
    expect(root.querySelector('p')!.textContent).toContain('{{status:pink:No}}');
    expect(root.querySelector('pre')!.textContent).toBe('{{date:2026-12-15}}');

    stop();
    expect(root.innerHTML).toBe(html);
    root.remove();
  });
});

describe('the inline blocks of a text', () => {
  it('are read, and found only when the cursor is inside one', () => {
    expect(parseInline('{{status:green:Done}}')).toEqual({ kind: 'status', color: 'green', label: 'Done' });
    expect(parseInline('{{date:2026-12-15}}')).toEqual({ kind: 'date', date: '2026-12-15' });
    expect(parseInline('{{date:2026-02-31}}')).toBeNull();
    expect(parseInline('{{status:pink:No}}')).toBeNull();

    const text = 'A {{date:2026-12-15}} b';
    expect(inlineAt(text, 10)?.token).toBe('{{date:2026-12-15}}');
    // beside one is where the next is put in, not where it is changed
    expect(inlineAt(text, 2)).toBeNull();
    expect(inlineAt(text, 21)).toBeNull();
  });
});
