import { describe, expect, it } from 'vitest';
import { dateChange, estimateChange, textChange, typeChange } from './itemFieldChanges';

const item = {
  storyPoints: '3',
  externalReferenceId: '',
  externalReferenceLink: undefined,
  originalEstimateHours: 2,
  startDate: '2026-01-01',
  endDate: '',
} as any;

describe('typeChange', () => {
  it('keeps the parent for a type of the same level and drops it otherwise', () => {
    expect(typeChange('t', true)).toEqual({ typeId: 't' });
    expect(typeChange('t', false)).toEqual({ typeId: 't', parentId: '' });
  });
});

describe('textChange', () => {
  it('trims and saves what differs', () => {
    expect(textChange('storyPoints', ' 5 ', item)).toEqual({ storyPoints: '5' });
  });

  it('saves nothing when unchanged, treating a missing value as empty', () => {
    expect(textChange('storyPoints', '3 ', item)).toBeNull();
    expect(textChange('externalReferenceLink', '  ', item)).toBeNull();
  });

  it('saves an emptied value', () => {
    expect(textChange('storyPoints', '', item)).toEqual({ storyPoints: '' });
  });
});

describe('estimateChange', () => {
  it('saves nothing for an invalid number', () => {
    expect(estimateChange('abc', false, item)).toBeNull();
  });

  it('saves hours that differ, and 0 for empty', () => {
    expect(estimateChange('4.5', true, item)).toEqual({ originalEstimateHours: 4.5 });
    expect(estimateChange('', true, item)).toEqual({ originalEstimateHours: 0 });
  });

  it('saves nothing when it is what is stored, a missing estimate being 0', () => {
    expect(estimateChange('2', true, item)).toBeNull();
    expect(estimateChange('', true, {})).toBeNull();
  });
});

describe('dateChange', () => {
  it('does not clear the saved date with a half typed one', () => {
    expect(dateChange('startDate', '', true, item)).toBeNull();
  });

  it('saves a date that differs, and an emptied one', () => {
    expect(dateChange('endDate', '2026-02-01', false, item)).toEqual({ endDate: '2026-02-01' });
    expect(dateChange('startDate', '', false, item)).toEqual({ startDate: '' });
  });

  it('saves nothing when unchanged', () => {
    expect(dateChange('startDate', '2026-01-01', false, item)).toBeNull();
    expect(dateChange('endDate', '', false, item)).toBeNull();
  });
});
