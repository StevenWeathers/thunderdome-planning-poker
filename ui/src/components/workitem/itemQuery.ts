import type { CustomField, ItemAssignee, ItemLookups } from '../../types/workitem';

/** the fields every project's query knows, by the name a person writes */
export const queryFields = [
  'type',
  'status',
  'statusCategory',
  'priority',
  'assignee',
  'reporter',
  'parent',
  'label',
  'release',
  'sprint',
  'cooldown',
  'key',
  'title',
  'text',
  'created',
  'updated',
  'startDate',
  'endDate',
  'points',
  'estimate',
  'score',
  'flagged',
  'techDebt',
  'archived',
];

const operators = ['=', '!=', 'in', 'not in', '~', 'is empty', 'is not empty', '<', '<=', '>', '>='];

const dateValues = ['today()', 'startOfWeek()', 'endOfWeek()', 'startOfMonth()', 'endOfMonth()', '-7d', '-1m', '+2w'];

/** what a query can be completed from */
export type QuerySource = {
  lookups: ItemLookups;
  users: ItemAssignee[];
  labels?: string[];
  sprints?: { name: string }[];
  releases?: { name: string }[];
  customFields?: CustomField[];
};

export type QuerySuggestions = {
  /** the part of the text the choice replaces, as positions in it */
  from: number;
  to: number;
  options: string[];
};

const quoted = (value: string) => (/^[\w.-]+$/.test(value) ? value : `"${value.replaceAll('"', '\\"')}"`);

const unique = (values: string[]) => [...new Set(values)];

// the standard entries are named in_progress, which the server reads as In progress
const nameOf = (entry: { name: string; isGlobal?: boolean }) =>
  entry.isGlobal ? entry.name.replaceAll('_', ' ') : entry.name;

function valuesOf(field: string, source: QuerySource): string[] {
  const custom = source.customFields?.find(f => f.name.toLowerCase() === field.toLowerCase());
  if (custom) {
    if (custom.type === 'select' || custom.type === 'multiselect') return custom.options;
    if (custom.type === 'checkbox') return ['true', 'false'];
    if (custom.type === 'person') return ['me()', ...source.users.map(u => u.name)];
    if (custom.type === 'date') return dateValues;
    return [];
  }
  switch (field.toLowerCase()) {
    case 'type':
      return source.lookups.types.map(nameOf);
    case 'status':
      return source.lookups.statuses.map(nameOf);
    case 'priority':
      return source.lookups.priorities.map(nameOf);
    case 'statuscategory':
      return ['todo', 'in_progress', 'done'];
    case 'assignee':
    case 'reporter':
      return ['me()', ...source.users.map(u => u.name)];
    case 'label':
      return source.labels ?? [];
    case 'sprint':
      return ['activeSprint()', ...(source.sprints ?? []).map(s => s.name)];
    case 'cooldown':
      return ['activeCooldown()', ...(source.sprints ?? []).map(s => s.name)];
    case 'release':
      return ['unreleased()', ...(source.releases ?? []).map(r => r.name)];
    case 'created':
    case 'updated':
    case 'startdate':
    case 'enddate':
      return dateValues;
    case 'flagged':
    case 'techdebt':
    case 'archived':
      return ['true', 'false'];
  }
  return [];
}

/**
 * What the word at the caret can be completed to: a field name where a condition starts, an operator after a field,
 * and a value, by the names the project has, after an operator.
 */
export function suggestQuery(text: string, caret: number, source: QuerySource): QuerySuggestions | null {
  const before = text.slice(0, caret);
  // a word in an open quote runs to the quote, otherwise to the last space or bracket
  const inQuote = (before.match(/(?<!\\)"/g)?.length ?? 0) % 2 === 1;
  const word = inQuote ? before.slice(before.lastIndexOf('"')) : (/[^\s(),]*$/.exec(before)?.[0] ?? '');
  const from = caret - word.length;
  const rest = before.slice(0, from);
  const typed = word.replace(/^"/, '').toLowerCase();
  const pick = (candidates: string[], wrap: (value: string) => string) => {
    const options = unique(candidates)
      .filter(c => c.toLowerCase().startsWith(typed) && c.toLowerCase() !== typed)
      .slice(0, 8)
      .map(wrap);
    return options.length ? { from, to: caret, options } : null;
  };
  const customNames = (source.customFields ?? []).map(f => f.name);

  // a value, after an operator and perhaps other values of a list
  const afterOperator =
    /(?:^|[\s(])("[^"]+"|[^\s(),"]+)\s*(?:=|!=|<=|>=|<|>|~|\bin|\bnot\s+in)\s*\(?(?:(?:[^(),]|\(\))*,\s*)?$/i.exec(
      rest,
    );
  if (afterOperator) {
    const field = afterOperator[1].replace(/^"|"$/g, '');
    return pick(valuesOf(field, source), quoted);
  }

  const lastWord = /([^\s(),]+)\s*$/.exec(rest)?.[1] ?? '';
  const startsCondition = rest.trim() === '' || /\($/.test(rest.trimEnd()) || /^(and|or|not)$/i.test(lastWord);
  if (startsCondition) {
    return pick([...queryFields, ...customNames], quoted);
  }
  const knownField = [...queryFields, ...customNames].some(
    f => f.toLowerCase() === lastWord.replace(/"/g, '').toLowerCase(),
  );
  if (knownField && word !== '') {
    return pick(operators, v => v);
  }
  if (knownField) {
    return { from, to: caret, options: operators.slice(0, 8) };
  }
  // after a whole condition
  return pick(['AND', 'OR', 'ORDER BY'], v => v);
}

/** the text with a choice put where the word was, and where the caret goes after it */
export function applySuggestion(text: string, suggestions: QuerySuggestions, option: string) {
  const insert = `${option} `;
  return {
    text: text.slice(0, suggestions.from) + insert + text.slice(suggestions.to),
    caret: suggestions.from + insert.length,
  };
}
