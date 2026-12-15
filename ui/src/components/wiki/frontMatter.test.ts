import { describe, expect, it } from 'vitest';
import { splitFrontMatter } from './frontMatter';

describe('front matter', () => {
  it('is taken off the Markdown, with the title and icon it holds', () => {
    expect(splitFrontMatter('---\ntitle: "Plans & \\"more\\""\nicon: "📘"\n---\n\n# Body\n')).toEqual({
      front: { title: 'Plans & "more"', icon: '📘' },
      body: '# Body\n',
    });
  });

  it('reads plain and single quoted values, and the line endings of Windows', () => {
    expect(splitFrontMatter("---\r\ntitle: Plain title\r\nicon: 'it''s'\r\n---\r\nText")).toEqual({
      front: { title: 'Plain title', icon: "it's" },
      body: 'Text',
    });
  });

  it('is left in a page that has no title or icon in it, or none at all', () => {
    const other = '---\nauthor: me\n---\n\nText';
    expect(splitFrontMatter(other)).toEqual({ front: {}, body: other });
    expect(splitFrontMatter('# Just Markdown\n---\nnot front matter')).toEqual({
      front: {},
      body: '# Just Markdown\n---\nnot front matter',
    });
  });
});
