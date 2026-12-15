import { afterEach, describe, expect, it } from 'vitest';
import { anchorOfRange, clearHighlights, findAnchors, highlight, locate } from './commentAnchors';

function page(html: string) {
  const root = document.createElement('div');
  root.innerHTML = html;
  document.body.append(root);

  return root;
}

afterEach(() => {
  document.body.innerHTML = '';
  clearHighlights('test-highlight');
});

describe('locating the text a comment is about', () => {
  it('finds a quote that is there once', () => {
    expect(locate('Move the launch date to May.', { quote: 'launch date', prefix: '', suffix: '' })).toEqual({
      start: 9,
      end: 20,
    });
  });

  it('picks the one with the same words around it when the quote is there more than once', () => {
    const text = 'The date is fixed. Change the date to May. The date is final.';
    const anchor = { quote: 'date', prefix: 'Change the ', suffix: ' to May.' };

    expect(locate(text, anchor)).toEqual({ start: text.indexOf('date to'), end: text.indexOf('date to') + 4 });
  });

  it('still finds a quote whose surroundings were edited', () => {
    const anchor = { quote: 'launch date', prefix: 'Move the ', suffix: ' to May' };

    expect(locate('We now think the launch date is unknown', anchor)).not.toBeNull();
  });

  it('gives nothing when the text is gone', () => {
    expect(locate('Nothing like it', { quote: 'launch date', prefix: '', suffix: '' })).toBeNull();
    expect(locate('Anything', { quote: '', prefix: '', suffix: '' })).toBeNull();
  });
});

describe('anchoring to a selection of the page', () => {
  it('keeps the quote with the text before and after it, across elements', () => {
    const root = page('<p>Move the <strong>launch</strong> date to May.</p>');
    const range = document.createRange();
    range.setStart(root.querySelector('strong')!.firstChild!, 0);
    range.setEnd(root.querySelector('p')!.lastChild!, 5);

    expect(anchorOfRange(root, range)).toEqual({ quote: 'launch date', prefix: 'Move the ', suffix: ' to May.' });
  });

  it('leaves out the spaces a selection takes along', () => {
    const root = page('<p>Move the launch date.</p>');
    const text = root.querySelector('p')!.firstChild!;
    const range = document.createRange();
    range.setStart(text, 8);
    range.setEnd(text, 20);

    expect(anchorOfRange(root, range)?.quote).toBe('launch date');
  });

  it('is nothing for an empty selection, or one outside the page', () => {
    const root = page('<p>Inside</p>');
    const empty = document.createRange();
    empty.setStart(root.querySelector('p')!.firstChild!, 2);
    empty.collapse(true);
    const outside = document.createRange();
    outside.selectNodeContents(page('<p>Elsewhere</p>'));

    expect(anchorOfRange(root, empty)).toBeNull();
    expect(anchorOfRange(root, outside)).toBeNull();
  });

  it('keeps no more than the server takes', () => {
    const root = page(`<p>${'a'.repeat(900)}</p>`);
    const range = document.createRange();
    range.selectNodeContents(root.querySelector('p')!);

    const anchor = anchorOfRange(root, range)!;
    expect(anchor.quote).toHaveLength(500);
    expect(anchor.suffix.length).toBeLessThanOrEqual(64);
  });
});

describe('finding anchors in the page', () => {
  it('gives the range of each, and null for text that is gone', () => {
    const root = page('<p>Move the <em>launch</em> date to May.</p>');
    const found = findAnchors(
      root,
      new Map([
        ['here', { quote: 'launch date', prefix: '', suffix: '' }],
        ['gone', { quote: 'budget', prefix: '', suffix: '' }],
      ]),
    );

    expect(found.get('here')?.toString()).toBe('launch date');
    expect(found.get('gone')).toBeNull();
  });

  it('marks ranges without changing the page', () => {
    const root = page('<p>Mark this text</p>');
    const before = root.innerHTML;
    const range = findAnchors(root, new Map([['a', { quote: 'this', prefix: '', suffix: '' }]])).get('a')!;

    highlight('test-highlight', [range]);

    expect(root.innerHTML).toBe(before);
    expect((CSS as any).highlights.get('test-highlight').size).toBe(1);
    highlight('test-highlight', []);
    expect((CSS as any).highlights.has('test-highlight')).toBe(false);
  });
});

describe('a selection that runs past the page', () => {
  it('is taken as far as the page goes, as selecting a whole paragraph does', () => {
    const root = page('<p>Friday</p>');
    const after = page('<p>Footer</p>');
    const range = document.createRange();
    range.setStart(root.querySelector('p')!.firstChild!, 0);
    range.setEnd(after, 0);

    expect(anchorOfRange(root, range)?.quote).toBe('Friday');
  });

  it('is nothing when neither end is in the page', () => {
    const root = page('<p>Friday</p>');
    const before = page('<p>Header</p>');
    const after = page('<p>Footer</p>');
    const range = document.createRange();
    range.setStart(before, 0);
    range.setEnd(after, 1);

    expect(anchorOfRange(root, range)).toBeNull();
  });
});
