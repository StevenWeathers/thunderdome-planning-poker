import { describe, expect, it } from 'vitest';

import { entityColorClasses, initialsOf } from './entityColor';
import { labelColorClasses } from '../workitem/labelColors';

describe('initialsOf', () => {
  it.each([
    ['Platform Engineering', 'PE'],
    ['Platform Engineering Group', 'PE'],
    ['  spaced   out  ', 'SO'],
    ['Acme', 'AC'],
    ['X', 'X'],
    ['élan vital', 'ÉV'],
    ['東京 チーム', '東チ'],
    ['', '?'],
    ['   ', '?'],
  ])('shows %j as %j', (name, initials) => {
    expect(initialsOf(name)).toBe(initials);
  });
});

describe('entityColorClasses', () => {
  it('uses the label color', () => {
    expect(entityColorClasses('teal')).toBe(labelColorClasses.teal);
  });

  it.each([undefined, '', 'mauve', '#ff0000'])('falls back to gray for %j', color => {
    expect(entityColorClasses(color)).toBe(labelColorClasses.gray);
  });
});
