import { describe, expect, it } from 'vitest';

import { parkingLotTitleMax, plainText, titleFromText } from './parkingLotView';

describe('parking lot text', () => {
  it('reads the text of rich text, with blocks apart', () => {
    expect(plainText('<p>First <strong>topic</strong></p><p>second</p><ul><li>a</li><li>b</li></ul>')).toBe(
      'First topic second a b',
    );
  });

  it('does not run what the text holds', () => {
    document.title = 'unchanged';

    expect(plainText('<img src=x onerror="document.title=1"><p>hi</p>')).toBe('hi');
    expect(document.title).toBe('unchanged');
  });

  it('uses short text as it is', () => {
    expect(titleFromText('<p>Flaky deploys</p>')).toBe('Flaky deploys');
  });

  it('cuts long text at a word to fit the title', () => {
    const title = titleFromText(`<p>${'word '.repeat(100)}</p>`);

    expect([...title].length).toBeLessThanOrEqual(parkingLotTitleMax);
    expect(title.endsWith('word…')).toBe(true);
  });

  it('cuts text without spaces at the limit', () => {
    const title = titleFromText('x'.repeat(500));

    expect([...title].length).toBe(parkingLotTitleMax);
    expect(title.endsWith('…')).toBe(true);
  });
});
