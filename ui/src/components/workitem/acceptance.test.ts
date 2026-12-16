import { describe, expect, it } from 'vitest';
import { formatCriterion, parseCriterion } from './acceptance';

describe('acceptance criteria as template lines', () => {
  it('reads the text and the steps parted by |', () => {
    expect(parseCriterion(' Sign in | a user | they submit | they see home ')).toEqual({
      text: 'Sign in',
      given: 'a user',
      when: 'they submit',
      then: 'they see home',
    });
    expect(parseCriterion('Just text')).toEqual({ text: 'Just text', given: '', when: '', then: '' });
  });

  it('writes only the steps that are needed', () => {
    expect(formatCriterion({ text: 'Plain', given: '', when: '', then: '' })).toBe('Plain');
    expect(formatCriterion({ text: 'Sign in', given: '', when: 'they submit', then: '' })).toBe(
      'Sign in |  | they submit',
    );
  });

  it('gives back what it wrote', () => {
    const criterion = { text: 'Sign in', given: 'a user', when: '', then: 'home' };

    expect(parseCriterion(formatCriterion(criterion))).toEqual(criterion);
  });
});
