import { describe, expect, it, vi } from 'vitest';
import {
  blockChoices,
  columnsBlock,
  dateToken,
  hasBlock,
  includeToken,
  inlineAt,
  parseDecisions,
  parseReport,
  reportToken,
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

describe('the blocks that read the wiki', () => {
  const pause = () => new Promise(resolve => setTimeout(resolve, 0));
  const id = '0198a8b2-7c1e-7d0a-9a3f-2b6c4d5e6f70';

  it('write a report as name=value pairs, and read them back', () => {
    expect(reportToken({ label: 'Ops', review: 'overdue', owner: '' })).toBe('{{report:label=Ops;review=overdue}}');
    expect(reportToken({ label: 'a;b{c}', review: '', owner: 'me' })).toBe('{{report:label=abc;owner=me}}');
    expect(parseReport('label=Ops;review=overdue;nonsense;other=x;owner=')).toEqual({
      label: 'Ops',
      review: 'overdue',
    });
    expect(includeToken(id)).toBe(`{{include:${id}}}`);
  });

  it('show the properties of the page', () => {
    const properties = { labels: ['Ops', 'Docs'], ownerName: 'Ada', reviewBy: '2026-12-15', reviewOverdue: true };
    const { root, stop } = show('<p>{{properties}}</p>', { properties });

    const block = root.querySelector('[data-testid="wiki-properties-block"]')!;
    expect(block.textContent).toContain('Ops');
    expect(block.textContent).toContain('Ada');
    expect(block.textContent).toMatch(/2026/);
    stop();
    expect(root.innerHTML).toBe('<p>{{properties}}</p>');

    // where the page's own are not known, nothing shows
    const bare = show('<p>{{properties}}</p>');
    expect(bare.root.textContent).toBe('');
    bare.stop();
    root.remove();
    bare.root.remove();
  });

  it('list the pages a report asks for, and put the text back', async () => {
    const report = vi.fn().mockResolvedValue([
      {
        id: 'p1',
        title: 'Runbook',
        icon: '📘',
        ownerName: 'Ada',
        reviewBy: '2026-01-02',
        reviewOverdue: true,
        labels: ['Ops'],
      },
    ]);
    const { root, stop } = show('<p>{{report:label=Ops;review=overdue}}</p>', { report, basePath: '/wiki' });
    await pause();

    expect(report).toHaveBeenCalledWith({ label: 'Ops', review: 'overdue' });
    expect(root.querySelectorAll('[data-testid="wiki-report-row"]')).toHaveLength(1);
    expect(root.querySelector('a')!.getAttribute('href')).toBe('/wiki/p1');
    expect(root.textContent).toContain('📘 Runbook');
    stop();
    expect(root.innerHTML).toBe('<p>{{report:label=Ops;review=overdue}}</p>');
    root.remove();
  });

  it('list the decision records a decision log asks for, and put the text back', async () => {
    const decisions = vi.fn().mockResolvedValue([
      {
        pageId: 'p1',
        number: 7,
        title: 'Use Postgres',
        icon: '',
        status: 'accepted',
        date: '2026-12-01',
        ownerName: 'Ada',
        labels: ['Data'],
        supersededByNumber: 0,
      },
    ]);
    const { root, stop } = show('<p>{{decisions:status=accepted;label=Data}}</p>', { decisions, basePath: '/wiki' });
    await pause();

    expect(decisions).toHaveBeenCalledWith({ status: 'accepted', label: 'Data' });
    expect(root.querySelectorAll('[data-testid="wiki-decisions-row"]')).toHaveLength(1);
    expect(root.textContent).toContain('ADR-7');
    expect(root.textContent).toContain('Accepted');
    expect(root.querySelector('a')!.getAttribute('href')).toBe('/wiki/p1');
    stop();
    expect(root.innerHTML).toBe('<p>{{decisions:status=accepted;label=Data}}</p>');
    root.remove();

    const all = show('<p>{{decisions}}</p>', { decisions });
    await pause();
    expect(decisions).toHaveBeenLastCalledWith({});
    all.stop();
    all.root.remove();
    expect(parseDecisions('status=accepted;nonsense;other=x;label=')).toEqual({ status: 'accepted' });
    expect(blockChoices(get(LL)).map(choice => choice.id)).toContain('decisions');
  });

  it('say so when a report has nothing, or can not be read, and leave a page put back alone', async () => {
    const none = show('<p>{{report:label=Ops}}</p>', { report: vi.fn().mockResolvedValue([]) });
    const failed = show('<p>{{report:}}</p>', { report: vi.fn().mockRejectedValue(new Error('no')) });
    const early = show('<p>{{report:}}</p>', {
      report: vi.fn().mockResolvedValue([{ id: 'x', title: 'X', labels: [] }]),
    });
    early.stop();
    await pause();

    expect(none.root.textContent).toBe('No pages match.');
    expect(failed.root.textContent).toBe('This can’t be shown.');
    expect(early.root.innerHTML).toBe('<p>{{report:}}</p>');
    for (const found of [none, failed, early]) {
      found.stop();
      found.root.remove();
    }
  });

  it('show an included page in place, with its own blocks laid out and nothing it includes', async () => {
    const include = vi.fn().mockResolvedValue({
      title: 'Terms',
      bodyHtml: `<p>Be kind</p><p>{{date:2026-12-15}}</p><p>{{include:${id}}}</p>`,
    });
    const { root, stop } = show(`<p>Before</p><p>{{include:${id}}}</p>`, {
      include,
      pageId: 'other',
      basePath: '/wiki',
    });
    await pause();

    expect(include).toHaveBeenCalledWith(id);
    const box = root.querySelector('[data-testid="wiki-include-block"]')!;
    expect(box.textContent).toContain('Terms');
    expect(box.textContent).toContain('Be kind');
    expect(box.querySelector('time')).not.toBeNull();
    expect(box.querySelectorAll('[data-testid="wiki-include-block"]')).toHaveLength(1);
    expect(box.querySelector('a')!.getAttribute('href')).toBe(`/wiki/${id}`);

    stop();
    expect(root.innerHTML).toBe(`<p>Before</p><p>{{include:${id}}}</p>`);
    root.remove();
  });

  it('say nothing of why an included page can not be shown, and never include a page in itself', async () => {
    const gone = show(`<p>{{include:${id}}}</p>`, { include: vi.fn().mockResolvedValue(null), pageId: 'other' });
    const same = show(`<p>{{include:${id}}}</p>`, {
      include: vi.fn().mockResolvedValue({ title: 'T', bodyHtml: '<p>x</p>' }),
      pageId: id,
    });
    const bad = show('<p>{{include:not-an-id}}</p>', { include: vi.fn() });
    await pause();

    expect(gone.root.textContent).toBe('This can’t be shown.');
    expect(same.root.textContent).toBe('This can’t be shown.');
    expect(bad.root.textContent).toBe('');
    for (const found of [gone, same, bad]) {
      found.stop();
      found.root.remove();
    }
  });
});
