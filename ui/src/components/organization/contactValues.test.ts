import { describe, expect, it } from 'vitest';

import { normalizeContactValue, validContactValue } from './contactValues';
import cases from '../../../../thunderdome/testdata/contact_values.json';

import type { ContactFieldType } from '../../types/team';

describe('contact values', () => {
  it('accepts, tidies and refuses what the server does', () => {
    const results = (cases as [ContactFieldType, string, string | null][]).map(([type, input]) => {
      const value = normalizeContactValue(type, input);
      return [type, input, validContactValue(type, value) ? value : null];
    });

    expect(results).toEqual(cases);
  });
});
