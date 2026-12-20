import { describe, it, expect } from 'vitest';

import { previewSources, previewStamp, previewStamps } from './previews';

describe('previewSources', () => {
  it('names a picture after the date of the whole set', () => {
    expect(previewSources('never_retaken')).toEqual({
      light: `/img/previews/never_retaken_${previewStamp}_light.png`,
      dark: `/img/previews/never_retaken_${previewStamp}_dark.png`,
    });
  });

  it('gives the pictures that were retaken on their own their own date', () => {
    previewStamps.retaken_alone = '20200101';

    try {
      expect(previewSources('retaken_alone').light).toBe('/img/previews/retaken_alone_20200101_light.png');
      expect(previewSources('never_retaken').light).toContain(previewStamp);
    } finally {
      delete previewStamps.retaken_alone;
    }
  });
});
