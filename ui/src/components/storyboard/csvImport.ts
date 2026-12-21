import type { StoryboardImportRow } from '../../types/storyboard';

/** how many stories one import adds, the same as the server allows */
export const StoryboardImportMaxRows = 1000;

/** reads CSV text into rows of fields: quoted fields may hold commas, quotes (doubled) and line breaks */
export function parseCsv(text: string): string[][] {
  const rows: string[][] = [];
  let row: string[] = [];
  let field = '';
  let quoted = false;
  const source = text.replace(/^﻿/, '');

  for (let i = 0; i < source.length; i++) {
    const char = source[i];
    if (quoted) {
      if (char === '"' && source[i + 1] === '"') {
        field += '"';
        i++;
      } else if (char === '"') {
        quoted = false;
      } else {
        field += char;
      }
    } else if (char === '"') {
      quoted = true;
    } else if (char === ',') {
      row.push(field);
      field = '';
    } else if (char === '\n' || char === '\r') {
      if (char === '\r' && source[i + 1] === '\n') {
        i++;
      }
      row.push(field);
      field = '';
      rows.push(row);
      row = [];
    } else {
      field += char;
    }
  }
  if (field !== '' || row.length > 0) {
    row.push(field);
    rows.push(row);
  }

  // blank lines, such as at the end of the file, are not rows
  return rows.filter(fields => fields.some(value => value.trim() !== ''));
}

const truthy = new Set(['true', 'yes', 'y', '1', 'done', 'closed']);

/** an acceptance criterion as the CSV export writes it: "[x] text" when done, "[ ] text" when not */
function parseCriterion(value: string) {
  const match = /^\[([ xX]?)\]\s*(.*)$/.exec(value.trim());

  return match ? { text: match[2].trim(), done: match[1].toLowerCase() === 'x' } : { text: value.trim(), done: false };
}

const splitList = (value: string) =>
  value
    .split(';')
    .map(part => part.trim())
    .filter(part => part !== '');

export type ParsedImport = { rows: StoryboardImportRow[] } | { error: 'columns' | 'empty' | 'invalid' };

/**
 * Turns the text of a CSV file, in the columns of the CSV export, into the rows to import. The columns are found by
 * their names in the first line, in any order, and only Goal, Column and Story must be there.
 */
export function parseStoryboardCsv(text: string): ParsedImport {
  const table = parseCsv(text);
  if (table.length === 0) {
    return { error: 'empty' };
  }
  const header = table[0].map(name => name.trim().toLowerCase());
  const at = (name: string) => header.indexOf(name);
  if (at('goal') < 0 || at('column') < 0 || at('story') < 0) {
    return { error: 'columns' };
  }
  if (table.length === 1) {
    return { error: 'empty' };
  }

  const value = (fields: string[], name: string) => (at(name) >= 0 ? (fields[at(name)] ?? '').trim() : '');

  return {
    rows: table.slice(1).map(fields => ({
      goal: value(fields, 'goal'),
      column: value(fields, 'column'),
      story: value(fields, 'story'),
      points: value(fields, 'points'),
      closed: truthy.has(value(fields, 'closed').toLowerCase()),
      color: value(fields, 'color'),
      link: value(fields, 'link'),
      release: value(fields, 'release'),
      assignee: value(fields, 'assignee'),
      due: value(fields, 'due'),
      activity: value(fields, 'activity'),
      labels: splitList(value(fields, 'labels')),
      criteria: splitList(value(fields, 'criteria'))
        .map(parseCriterion)
        .filter(criterion => criterion.text !== ''),
    })),
  };
}
