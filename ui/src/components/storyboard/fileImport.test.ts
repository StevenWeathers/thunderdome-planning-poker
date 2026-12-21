import { describe, it, expect } from 'vitest';

import {
  csvExample,
  jsonExample,
  parseStoryboardFile,
  parseStoryboardJson,
  parseStoryboardXml,
  xmlExample,
} from './fileImport';

const first = {
  goal: 'Onboarding',
  column: 'Sign up',
  activity: 'Join',
  story: 'Create an account',
  points: '3',
  closed: false,
  color: 'blue',
  link: 'https://example.com/spec',
  release: 'MVP',
  assignee: 'Ada Lovelace',
  due: '2027-03-01',
  labels: ['backend', 'auth'],
  criteria: [
    { text: 'Email is checked', done: true },
    { text: 'Password rules shown', done: false },
  ],
};

describe('fileImport', () => {
  it('reads the three examples shown to people as the same story', () => {
    expect(parseStoryboardFile('a.csv', csvExample)).toEqual({ rows: [first] });
    expect(parseStoryboardFile('a.json', jsonExample)).toEqual({ rows: [first] });
    expect(parseStoryboardFile('a.xml', xmlExample)).toEqual({ rows: [first] });
  });

  it('finds the kind of a file from how it starts when its name does not say', () => {
    expect(parseStoryboardFile('export', jsonExample)).toEqual({ rows: [first] });
    expect(parseStoryboardFile('export', xmlExample)).toEqual({ rows: [first] });
    expect(parseStoryboardFile('export', csvExample)).toEqual({ rows: [first] });
  });

  describe('JSON', () => {
    it('resolves the ids of the JSON export to names', () => {
      const result = parseStoryboardJson(
        JSON.stringify({
          releases: [{ id: 'r1', name: 'MVP' }],
          labels: [{ id: 'l1', name: 'ux' }],
          projectUsers: [{ id: 'u1', name: 'Grace' }],
          goals: [
            {
              name: 'G',
              columns: [
                {
                  name: 'C',
                  stories: [
                    { name: 'S', closed: true, release_id: 'r1', assignee_id: 'u1', label_ids: ['l1', 'gone'] },
                  ],
                },
              ],
            },
          ],
        }),
      );

      expect(result).toMatchObject({
        rows: [{ story: 'S', closed: true, release: 'MVP', assignee: 'Grace', labels: ['ux'] }],
      });
    });

    it('reads a plain list of rows', () => {
      expect(parseStoryboardJson('[{"goal":"G","column":"C","story":"S","labels":["a"]}]')).toMatchObject({
        rows: [{ goal: 'G', column: 'C', story: 'S', labels: ['a'] }],
      });
      expect(parseStoryboardJson('{"rows":[{"goal":"G","column":"C","story":"S"}]}')).toMatchObject({
        rows: [{ story: 'S' }],
      });
    });

    it('reports a file that is not JSON, not a board, or has no stories', () => {
      expect(parseStoryboardJson('{nope')).toEqual({ error: 'invalid' });
      expect(parseStoryboardJson('{"name":"x"}')).toEqual({ error: 'invalid' });
      expect(parseStoryboardJson('{"goals":[]}')).toEqual({ error: 'empty' });
    });
  });

  describe('XML', () => {
    it('resolves a release id of the XML export to its name', () => {
      const result = parseStoryboardXml(
        '<storyboard><releases><release id="r1" name="MVP"/></releases>' +
          '<goal name="G"><column name="C"><story name="S" release="r1" closed="true"/></column></goal></storyboard>',
      );

      expect(result).toMatchObject({ rows: [{ story: 'S', release: 'MVP', closed: true }] });
    });

    it('reports a file that is not XML, not a board, or has no stories', () => {
      expect(parseStoryboardXml('<storyboard>')).toEqual({ error: 'invalid' });
      expect(parseStoryboardXml('<other/>')).toEqual({ error: 'invalid' });
      expect(parseStoryboardXml('<storyboard/>')).toEqual({ error: 'empty' });
    });
  });
});
