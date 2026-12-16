import { describe, expect, it } from 'vitest';
import { applySuggestion, suggestQuery, type QuerySource } from './itemQuery';

const entry = (name: string) => ({ id: name, name }) as any;
const source: QuerySource = {
  lookups: {
    types: [entry('Bug'), entry('Story'), entry('Sub task')],
    statuses: [entry('To do'), entry('In review')],
    priorities: [entry('High')],
  } as any,
  users: [{ id: 'u1', name: 'Ada Lovelace' } as any],
  labels: ['web'],
  customFields: [{ id: 'f1', name: 'Customer tier', type: 'select', options: ['Gold', 'Silver'] } as any],
};

describe('suggestQuery', () => {
  it('completes a field where a condition starts', () => {
    expect(suggestQuery('sta', 3, source)?.options).toEqual(['status', 'statusCategory', 'startDate']);
    expect(suggestQuery('type = Bug AND cu', 17, source)?.options).toEqual(['"Customer tier"']);
  });

  it('offers operators after a field', () => {
    expect(suggestQuery('status ', 7, source)?.options).toContain('is empty');
    expect(suggestQuery('status i', 8, source)?.options).toEqual(['in', 'is empty', 'is not empty']);
  });

  it('offers the names the project has after an operator, quoted when needed', () => {
    expect(suggestQuery('type = ', 7, source)?.options).toEqual(['Bug', 'Story', '"Sub task"']);
    expect(suggestQuery('status = In', 11, source)?.options).toEqual(['"In review"']);
    expect(suggestQuery('assignee in (me(), A', 20, source)?.options).toEqual(['"Ada Lovelace"']);
    expect(suggestQuery('"Customer tier" = G', 19, source)?.options).toEqual(['Gold']);
  });

  it('offers dates after a date field', () => {
    expect(suggestQuery('updated >= ', 11, source)?.options).toContain('-7d');
  });

  it('offers what can follow a whole condition', () => {
    expect(suggestQuery('type = Bug ', 11, source)?.options).toEqual(['AND', 'OR', 'ORDER BY']);
    expect(suggestQuery('type = Bug O', 12, source)?.options).toEqual(['OR', 'ORDER BY']);
  });

  it('offers nothing for a word already complete', () => {
    expect(suggestQuery('type = Bug', 10, source)).toBeNull();
  });
});

describe('applySuggestion', () => {
  it('replaces the word and moves the caret after it', () => {
    const found = suggestQuery('status = In', 11, source)!;
    expect(applySuggestion('status = In', found, '"In review"')).toEqual({
      text: 'status = "In review" ',
      caret: 21,
    });
  });
});
