import { describe, it, expect } from 'vitest';

import { boardImage, boardPrintHtml, canvasScale, escapeXml, svgToPng, wrapText } from './boardImage';
import type { Storyboard } from '../../types/storyboard';

const story = (name: string, extra: Record<string, unknown> = {}) => ({
  id: name,
  name,
  color: 'blue',
  points: '',
  closed: false,
  comments: [],
  ...extra,
});

const board = {
  name: 'Roadmap <1> & "more"',
  goals: [
    {
      id: 'g1',
      name: 'Sign up',
      columns: [
        {
          id: 'c1',
          name: 'Start',
          stories: [story('Fill the form', { points: '3' }), story('Done thing', { closed: true })],
        },
        { id: 'c2', name: 'Finish', stories: [] },
      ],
    },
    { id: 'g2', name: 'Pay', columns: [] },
  ],
} as unknown as Storyboard;

describe('wrapText', () => {
  it('breaks lines at spaces', () => {
    expect(wrapText('one two three four', 9)).toEqual(['one two', 'three', 'four']);
  });

  it('cuts a word longer than a line', () => {
    expect(wrapText('abcdefghij', 4)).toEqual(['abcd', 'efgh', 'ij']);
  });

  it('ends a long text with an ellipsis', () => {
    const lines = wrapText('a b c d e f g h', 1, 3);

    expect(lines).toHaveLength(3);
    expect(lines[2]).toBe('…');
  });

  it('gives an empty line for no text', () => {
    expect(wrapText('   ')).toEqual(['']);
  });
});

describe('escapeXml', () => {
  it('escapes what could be taken for markup', () => {
    expect(escapeXml(`<a href="x">'&'</a>`)).toBe('&lt;a href=&quot;x&quot;&gt;&#39;&amp;&#39;&lt;/a&gt;');
  });
});

describe('boardImage', () => {
  it('draws the goals, columns and stories, with names that do not break the markup', () => {
    const { svg, width, height } = boardImage(board);

    expect(svg.startsWith('<svg')).toBe(true);
    expect(svg).toContain('Roadmap &lt;1&gt; &amp; &quot;more&quot;');
    expect(svg).toContain('Sign up');
    expect(svg).toContain('Fill the form');
    expect(svg).toContain('✓');
    // two columns side by side, and enough height for the cards
    expect(width).toBeGreaterThan(2 * 220);
    expect(height).toBeGreaterThan(200);
    expect(new DOMParser().parseFromString(svg, 'image/svg+xml').querySelector('parsererror')).toBeNull();
  });

  it('is still an image for a board without goals', () => {
    const { svg, width, height } = boardImage({ name: 'Empty', goals: [] });

    expect(svg).toContain('Empty');
    expect(width).toBeGreaterThan(0);
    expect(height).toBeGreaterThan(0);
  });
});

describe('activities', () => {
  const grouped = {
    name: 'Map',
    goals: [
      {
        id: 'g1',
        name: 'Shop',
        activities: [{ id: 'a1', name: 'Buy <now>' }],
        columns: [
          { id: 'c1', name: 'Search', activity_id: 'a1', stories: [] },
          { id: 'c2', name: 'Pay', activity_id: 'a1', stories: [] },
          { id: 'c3', name: 'Later', stories: [] },
        ],
      },
    ],
  } as unknown as Storyboard;

  it('heads the columns of the picture', () => {
    const { svg } = boardImage(grouped);

    expect(svg).toContain('Buy &lt;now&gt;');
    expect(svg).toContain('width="452" height="28"');
  });

  it('wraps the columns of the printed page', () => {
    const page = new DOMParser().parseFromString(boardPrintHtml(grouped, 'Done'), 'text/html');

    expect(page.querySelector('.activity h4')?.textContent).toBe('Buy <now>');
    expect(page.querySelectorAll('.activity .column')).toHaveLength(2);
    expect(page.querySelectorAll('.column')).toHaveLength(3);
  });
});

describe('canvasScale', () => {
  it('sharpens a small image', () => {
    expect(canvasScale(800, 600)).toBe(2);
  });

  it('shrinks the scale for an image the browser could not draw', () => {
    expect(canvasScale(20000, 1000)).toBeLessThan(1);
    expect(canvasScale(10000, 10000)).toBeLessThan(2);
  });
});

describe('svgToPng', () => {
  it('draws the image in the browser', async () => {
    const blob = await svgToPng(boardImage(board));

    expect(blob?.type).toBe('image/png');
    expect(blob!.size).toBeGreaterThan(100);
  });
});

describe('boardPrintHtml', () => {
  it('has each goal, column and story, escaped', () => {
    const html = boardPrintHtml(board, 'Done');

    expect(html).toContain('<h1>Roadmap &lt;1&gt; &amp; &quot;more&quot;</h1>');
    expect(html).toContain('<h2>Sign up</h2>');
    expect(html).toContain('<h3>Start</h3>');
    expect(html).toContain('Fill the form');
    expect(html).toContain('<small>3</small>');
    expect(html).toContain('<small>Done</small>');
    expect(html).not.toContain('<script');
  });

  it('keeps the direction of the page', () => {
    expect(boardPrintHtml(board, 'Done', 'rtl')).toContain('<html dir="rtl">');
  });
});

describe('release swimlanes in exports', () => {
  const released = {
    name: 'Map',
    releases: [{ id: 'r1', name: 'MVP <1>', description: '', targetDate: '', sortOrder: 'a0' }],
    goals: [
      {
        id: 'g1',
        name: 'Pay',
        columns: [
          { id: 'c1', name: 'Cart', stories: [story('Later thing'), story('First thing', { release_id: 'r1' })] },
          { id: 'c2', name: 'Card', stories: [story('Also later')] },
        ],
      },
    ],
  } as unknown as Storyboard;
  const swimlanes = { unscheduled: 'Unscheduled' };
  const yOf = (svg: string, text: string) => Number(new RegExp(`y="(\\d+)"[^>]*>${text}<`).exec(svg)?.[1]);

  it('draws a row for each release across the columns, headed by its name', () => {
    const { svg } = boardImage(released, swimlanes);

    expect(yOf(svg, 'MVP &lt;1&gt;')).toBeLessThan(yOf(svg, 'First thing'));
    expect(yOf(svg, 'First thing')).toBeLessThan(yOf(svg, 'Unscheduled'));
    expect(yOf(svg, 'Unscheduled')).toBeLessThan(yOf(svg, 'Later thing'));
    // the stories of the two columns in a row line up, whatever is above them in their column
    expect(yOf(svg, 'Later thing')).toBe(yOf(svg, 'Also later'));
  });

  it('heads swimlanes with the activities, above the columns in the picture and the printed table', () => {
    const goal = released.goals[0];
    const grouped = {
      ...released,
      goals: [
        {
          ...goal,
          activities: [{ id: 'a1', name: 'Buy' }],
          columns: [goal.columns[0], { ...goal.columns[1], activity_id: 'a1' }],
        },
      ],
    } as Storyboard;

    const { svg } = boardImage(grouped, swimlanes);
    const html = boardPrintHtml(grouped, 'Done', 'ltr', swimlanes);
    const printed = new DOMParser().parseFromString(html, 'text/html');

    expect(yOf(svg, 'Buy')).toBeLessThan(yOf(svg, 'Card'));
    const headings = [...printed.querySelectorAll('thead tr')].map(row =>
      [...row.children].map(cell => cell.textContent),
    );
    expect(headings).toEqual([
      ['', 'Buy'],
      ['Cart', 'Card'],
    ]);
  });

  it('prints a table with a row for each release, leaving an empty cell empty', () => {
    const html = boardPrintHtml(released, 'Done', 'ltr', swimlanes);
    const document = new DOMParser().parseFromString(html, 'text/html');
    const rows = [...document.querySelectorAll('tbody tr')].map(row => [...row.children].map(cell => cell.textContent));

    expect([...document.querySelectorAll('thead th')].map(cell => cell.textContent)).toEqual(['Cart', 'Card']);
    expect(rows).toEqual([['MVP <1>'], ['First thing', ''], ['Unscheduled'], ['Later thing', 'Also later']]);
  });

  it('prints a wide goal as tables of a few columns, so they can be read', () => {
    const columns = Array.from({ length: 8 }, (_, i) => ({ id: `c${i}`, name: `Column ${i}`, stories: [] }));
    const wide = { ...released, goals: [{ id: 'g1', name: 'Pay', columns }] } as unknown as Storyboard;
    const html = boardPrintHtml(wide, 'Done', 'ltr', swimlanes);
    const document = new DOMParser().parseFromString(html, 'text/html');

    expect([...document.querySelectorAll('table')].map(table => table.querySelectorAll('thead th').length)).toEqual([
      6, 2,
    ]);
  });

  it('keeps the columns whole without the swimlanes', () => {
    expect(boardImage(released).svg).not.toContain('MVP');
    expect(boardPrintHtml(released, 'Done')).not.toContain('<table');
  });
});
