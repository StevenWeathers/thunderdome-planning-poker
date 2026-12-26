import { describe, expect, it } from 'vitest';
import { parseSketchboardToken, sketchboardBlock, sketchboardToken } from './sketchboardBlock';

const ref = { sketchboardId: '0f8fad5b-d9cb-469f-a165-70867728950e', version: 2 };

describe('sketchboardBlock', () => {
  it('reads the token it writes, and nothing else', () => {
    expect(parseSketchboardToken(sketchboardToken(ref))).toEqual(ref);
    for (const other of ['{{sketchboard:nope:1}}', `{{sketchboard:${ref.sketchboardId}:0}}`, '{{diagram:x:1}}']) {
      expect(parseSketchboardToken(other)).toBeNull();
    }
  });

  it('says when a board can not be read', async () => {
    let reading: Promise<unknown> | undefined;
    const box = sketchboardBlock(
      ref,
      () => Promise.reject(new Error('forbidden')),
      () => false,
      made => (reading = made),
    );
    await reading;

    expect(box.textContent).toBe('This can’t be shown.');
  });
});
