import { afterEach, describe, expect, it, vi } from 'vitest';

import { CODE_ALPHABET, CODE_LENGTH, generateCode } from './codeUtils';

describe('generateCode', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('returns a code of the expected length using only unambiguous characters', () => {
    for (let i = 0; i < 100; i++) {
      const code = generateCode();

      expect(code).toHaveLength(CODE_LENGTH);
      expect([...code].every(char => CODE_ALPHABET.includes(char))).toBe(true);
    }
    expect(CODE_ALPHABET).not.toMatch(/[01OIL]/);
  });

  it('redraws bytes that would bias the result', () => {
    // 248 is the first byte past the last full run through the 31 character alphabet
    const bytes = [255, 248, 247, 0, 1, 2, 3, 4, 5, 6];
    vi.spyOn(crypto, 'getRandomValues').mockImplementation(array => {
      (array as Uint8Array)[0] = bytes.shift() as number;
      return array;
    });

    expect(generateCode()).toBe('9ABCDEFG');
  });
});
