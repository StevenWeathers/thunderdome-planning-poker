import { describe, it, expect } from 'vitest';

import { previewSources, previewStamp, previewStamps } from './previews';

describe('previewSources', () => {
  it('names a picture after the date of the whole set', () => {
    expect(previewSources('poker_game')).toEqual({
      light: `/img/previews/poker_game_${previewStamp}_light.png`,
      dark: `/img/previews/poker_game_${previewStamp}_dark.png`,
    });
  });

  it('gives the pictures that were retaken on their own their own date', () => {
    const [name, stamp] = Object.entries(previewStamps)[0];

    expect(previewSources(name).light).toBe(`/img/previews/${name}_${stamp}_light.png`);
    expect(stamp).not.toBe(previewStamp);
  });
});
