import { describe, expect, it, vi } from 'vitest';
import { embedWorkItems, formatEmbed, parseEmbed, type EmbedColumn } from './workItemEmbeds';
import { linkItemKeys } from './itemLinks';

const item = {
  id: 'i1',
  key: 'TD-12',
  title: 'Fix the build',
  projectId: 'p1',
  status: 'in_progress',
  statusKey: 'in-progress',
  statusGlobal: true,
  statusCategory: 'in_progress',
  type: 'Bug',
  typeKey: '',
  typeGlobal: false,
  priority: 'high',
  priorityKey: 'high',
  priorityGlobal: true,
  assignees: ['Ada Lovelace'],
};
const row = { ...item, sprint: 'Sprint 4', release: '' };
const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('the settings of a table of work items', () => {
  it('are read a line at a time, with the columns chosen or the usual ones', () => {
    expect(parseEmbed('project: TD\nstatus: open\nSprint: current\ncolumns: Key, status, nope, key')).toEqual({
      query: { project: 'TD', status: 'open', sprint: 'current' },
      columns: ['key', 'status'],
    });
    expect(parseEmbed('project: TD')?.columns).toEqual(['key', 'title', 'status', 'assignee']);
  });

  it('are nothing without a project, and ignore what is not a setting', () => {
    expect(parseEmbed('status: open')).toBeNull();
    expect(parseEmbed('a few words, no more')).toBeNull();
    expect(parseEmbed('project: TD\nbogus: 1\nsecret: x')?.query).toEqual({ project: 'TD' });
  });
});

describe('writing a table', () => {
  it('gives the text parseEmbed reads back as the same settings', () => {
    const table = {
      query: { project: 'TD', status: 'open', sprint: 'current', limit: '5' },
      columns: ['key', 'priority'] as EmbedColumn[],
    };

    expect(formatEmbed(table)).toBe('project: TD\nstatus: open\nsprint: current\nlimit: 5\ncolumns: key, priority');
    expect(parseEmbed(formatEmbed(table))).toEqual(table);
  });
});

describe('work items in a wiki page', () => {
  const show = (html: string, items = [item], xfetch: any = vi.fn(() => ok([row]))) => {
    const root = document.createElement('div');
    root.innerHTML = html;
    document.body.append(root);
    linkItemKeys(root, items);
    const stop = embedWorkItems(root, items, { apiPrefix: '/api/projects/p1', xfetch });

    return { root, stop, xfetch };
  };

  it('show a key alone in a paragraph as a card with its status, priority and people', async () => {
    const { root, stop } = show('<p>TD-12</p><p>TD-12 is what we do next</p>');

    const card = root.querySelector('[data-testid="wiki-item-card"]') as HTMLAnchorElement;
    expect(card.getAttribute('href')).toBe('/projects/p1/items/i1');
    expect(card.textContent).toContain('TD-12');
    expect(card.textContent).toContain('Fix the build');
    expect(card.textContent).toContain('In progress');
    expect(card.textContent).toContain('High');
    expect(card.textContent).toContain('Ada Lovelace');
    // a key among words stays a link in them
    expect(root.querySelectorAll('[data-testid="wiki-item-card"]')).toHaveLength(1);
    expect(root.querySelectorAll('p')).toHaveLength(1);

    stop();
    expect(root.querySelectorAll('[data-testid="wiki-item-card"]')).toHaveLength(0);
    expect(root.querySelectorAll('p')).toHaveLength(2);
    root.remove();
  });

  it('leave a key the reader can not open as the text it is', () => {
    const { root } = show('<p>TD-99</p>');

    expect(root.querySelector('[data-testid="wiki-item-card"]')).toBeNull();
    expect(root.querySelector('p')!.textContent).toBe('TD-99');
    root.remove();
  });

  it('show a work-items code block as a table read from the project, in the columns chosen', async () => {
    const { root, xfetch } = show(
      '<pre data-language="work-items">project: TD\nstatus: open\ncolumns: key, title, assignee, sprint</pre>',
    );

    await vi.waitFor(() => expect(root.querySelectorAll('[data-testid="wiki-item-row"]')).toHaveLength(1));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/wiki/items?project=TD&status=open');
    expect([...root.querySelectorAll('th')].map(cell => cell.textContent?.trim())).toEqual([
      'Key',
      'Title',
      'Assignees',
      'Sprint',
    ]);
    expect([...root.querySelectorAll('td')].map(cell => cell.textContent?.trim())).toEqual([
      'TD-12',
      'Fix the build',
      'Ada Lovelace',
      'Sprint 4',
    ]);
    expect(root.querySelector('pre')).toBeNull();
    root.remove();
  });

  it('say only that items can not be shown when the table can not be read', async () => {
    const { root } = show(
      '<pre data-language="work-items">project: XX</pre>',
      [],
      vi.fn(() => Promise.reject([new Error('no'), {}])),
    );

    await vi.waitFor(() => expect(root.querySelector('[data-testid="wiki-item-table-unavailable"]')).not.toBeNull());
    expect(root.textContent).toContain('These work items can’t be shown.');
    root.remove();
  });

  it('leave a code block that is not a table, or has no project, as code', () => {
    const { root, xfetch } = show(
      '<pre data-language="js">project: TD</pre><pre data-language="work-items">status: open</pre>',
    );

    expect(root.querySelectorAll('pre')).toHaveLength(2);
    expect(xfetch).not.toHaveBeenCalled();
    root.remove();
  });

  it('say so when a table has no items', async () => {
    const { root } = show(
      '<pre data-language="work-items">project: TD</pre>',
      [item],
      vi.fn(() => ok([])),
    );

    await vi.waitFor(() => expect(root.textContent).toContain('No work items match.'));
    root.remove();
  });
});
