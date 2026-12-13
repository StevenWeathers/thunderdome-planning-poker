import { describe, expect, it } from 'vitest';
import { diffLines, textLines } from './wikiDiff';

describe('textLines', () => {
  it('gives a line to each block, list entry, row and line of code', () => {
    const html = `<h2>Title</h2><p>One <strong>two</strong></p>
      <ul><li>First<ul><li>Nested</li></ul></li><li>Second</li></ul>
      <table><tbody><tr><th><p>a</p></th><td><p>b</p></td></tr></tbody></table>
      <pre data-language="go"><span>x := 1</span><br><span>y := 2</span></pre><hr><p><br></p>`;

    expect(textLines(html)).toEqual([
      'Title',
      'One two',
      'First',
      'Nested',
      'Second',
      'a | b',
      'x := 1',
      'y := 2',
      '---',
    ]);
  });
});

describe('textLines images', () => {
  it('shows an image by what it is called, wherever it is', () => {
    expect(textLines('<p>a <img src="x" alt="chart"></p><img src="y">')).toEqual(['a 🖼 chart', '🖼 ']);
  });
});

describe('diffLines', () => {
  const marks = (before: string[], after: string[]) =>
    diffLines(before, after).map(line => `${{ same: ' ', added: '+', removed: '-' }[line.type]}${line.text}`);

  it('keeps what two saves have in common', () => {
    expect(marks(['a', 'b', 'c', 'd'], ['a', 'x', 'c', 'd', 'e'])).toEqual([' a', '-b', '+x', ' c', ' d', '+e']);
    expect(marks([], ['a'])).toEqual(['+a']);
    expect(marks(['a'], [])).toEqual(['-a']);
    expect(marks(['a', 'a'], ['a'])).toEqual([' a', '-a']);
  });

  it('shows a very large change as replaced', () => {
    const before = Array.from({ length: 2001 }, (_, i) => `a${i}`);
    const after = Array.from({ length: 2001 }, (_, i) => `b${i}`);

    const lines = diffLines(before, after);
    expect(lines).toHaveLength(4002);
    expect(lines[0].type).toBe('removed');
    expect(lines[4001].type).toBe('added');
  });
});
