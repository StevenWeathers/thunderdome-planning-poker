export type DiffLine = { type: 'same' | 'added' | 'removed'; text: string };

/** beyond this many comparisons the changed middle is shown as replaced, rather than freezing the page */
const COMPARISONS_MAX = 4_000_000;

/** the text of a sanitized page, a line for each paragraph, heading, list entry, table row and line of code */
export function textLines(html: string): string[] {
  const lines: string[] = [];
  const add = (text: string) => lines.push(...text.split('\n').filter(line => line.trim() !== ''));
  const image = (element: Element) => `🖼 ${element.getAttribute('alt') ?? ''}`;
  const own = (element: Element): string =>
    Array.from(element.childNodes)
      .map(node => {
        if (node instanceof Element) {
          if (node.matches('br')) return '\n';
          if (node.matches('ul, ol')) return '';
          if (node.matches('img')) return image(node);
          return own(node);
        }
        return node.textContent ?? '';
      })
      .join('');

  function visit(element: Element) {
    if (element.matches('ul, ol, table, thead, tbody, tfoot')) {
      Array.from(element.children).forEach(visit);
    } else if (element.matches('li')) {
      add(own(element));
      element.querySelectorAll(':scope > ul, :scope > ol').forEach(visit);
    } else if (element.matches('tr')) {
      add(
        Array.from(element.children)
          .map(cell => own(cell).trim())
          .join(' | '),
      );
    } else if (element.matches('img')) {
      add(image(element));
    } else if (element.matches('hr')) {
      add('---');
    } else {
      add(own(element));
    }
  }

  // parsed apart from the document, so nothing in it loads or runs
  Array.from(new DOMParser().parseFromString(html, 'text/html').body.children).forEach(visit);

  return lines;
}

/** what turns one set of lines into another, keeping the most lines in common */
export function diffLines(before: string[], after: string[]): DiffLine[] {
  let start = 0;
  while (start < before.length && start < after.length && before[start] === after[start]) {
    start++;
  }
  let end = 0;
  while (
    end < before.length - start &&
    end < after.length - start &&
    before[before.length - 1 - end] === after[after.length - 1 - end]
  ) {
    end++;
  }

  const same = (text: string): DiffLine => ({ type: 'same', text });
  const removed = (text: string): DiffLine => ({ type: 'removed', text });
  const added = (text: string): DiffLine => ({ type: 'added', text });
  const a = before.slice(start, before.length - end);
  const b = after.slice(start, after.length - end);
  const middle: DiffLine[] = [];

  if (a.length * b.length > COMPARISONS_MAX) {
    middle.push(...a.map(removed), ...b.map(added));
  } else {
    // common[i][j] is the most lines a from i and b from j have in common, in order
    const common = Array.from({ length: a.length + 1 }, () => new Uint32Array(b.length + 1));
    for (let i = a.length - 1; i >= 0; i--) {
      for (let j = b.length - 1; j >= 0; j--) {
        common[i][j] = a[i] === b[j] ? common[i + 1][j + 1] + 1 : Math.max(common[i + 1][j], common[i][j + 1]);
      }
    }
    let i = 0;
    let j = 0;
    while (i < a.length || j < b.length) {
      if (i < a.length && j < b.length && a[i] === b[j]) {
        middle.push(same(a[i]));
        i++;
        j++;
      } else if (i < a.length && (j === b.length || common[i + 1][j] >= common[i][j + 1])) {
        middle.push(removed(a[i++]));
      } else {
        middle.push(added(b[j++]));
      }
    }
  }

  return [...before.slice(0, start).map(same), ...middle, ...before.slice(before.length - end).map(same)];
}
