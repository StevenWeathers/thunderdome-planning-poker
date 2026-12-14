import { describe, expect, it } from 'vitest';
import { hasImagesFromElsewhere } from './wikiPath';

const own = '/api/projects/p';

describe('images a wiki page takes from elsewhere', () => {
  it.each([
    ['one of its own wiki', `<img src="${own}/wiki/files/a">`, false],
    ['one of its own project', `<img src="${own}/images/a">`, false],
    ['one from outside the app', '<img src="https://example.com/a.png">', false],
    ['no image', '<p><a href="/api/teams/t/wiki/files/a">a file</a></p>', false],
    ["one of a team's wiki", '<img src="/api/teams/t/wiki/files/a">', true],
    ["one of another project's", '<img src="/api/projects/q/images/a">', true],
  ])('tells %s', (_, body, elsewhere) => {
    expect(hasImagesFromElsewhere(body, own)).toBe(elsewhere);
  });
});
