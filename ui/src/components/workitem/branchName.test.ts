import { describe, expect, it } from 'vitest';
import { branchName, branchNameMaxLength } from './branchName';

describe('branchName', () => {
  it('is the key and the title in plain lower case words', () => {
    expect(branchName('TD-12', 'Add votes to polls')).toBe('td-12-add-votes-to-polls');
  });

  it('drops punctuation and accents', () => {
    expect(branchName('TD-3', "Fix: the user's  café (crash)!")).toBe('td-3-fix-the-user-s-cafe-crash');
  });

  it('is only the key for a title with no letters or digits it can use', () => {
    expect(branchName('TD-4', '日本語 !!!')).toBe('td-4');
    expect(branchName('TD-4', '')).toBe('td-4');
  });

  it('is cut at a whole word within the limit', () => {
    const name = branchName('TD-123', 'Rework the whole voting experience so that results are shown immediately');

    expect(name.length).toBeLessThanOrEqual(branchNameMaxLength);
    expect(name).toBe('td-123-rework-the-whole-voting-experience-so-that');
    expect(name.endsWith('-')).toBe(false);
  });

  it('cuts a single word longer than the limit', () => {
    const name = branchName('TD-1', 'a'.repeat(80));

    expect(name).toHaveLength(branchNameMaxLength);
    expect(name.startsWith('td-1-aaa')).toBe(true);
  });
});
