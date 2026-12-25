// Reads a table shape's text: the table's name, then a line for each column as name, type and the marks of its keys.
// SQL import, merge and export read the same, in internal/sqlschema.
import type { DiagramKey } from '../../types/diagram';

export interface TableColumn {
  /** the line of the text it is on, counting the first under the name as 0 */
  row: number;
  name: string;
  type: string;
  primary: boolean;
  foreign: boolean;
  /** UQ for unique by itself, and a numbered one for those unique together */
  unique: string[];
}

export interface Table {
  name: string;
  columns: TableColumn[];
}

// the line saying how many columns were too many to list
export const hiddenLine = /^… \+\d+$/;

export function parseTable(text: string): Table {
  const [name = '', ...lines] = text.split('\n');
  const columns: TableColumn[] = [];
  lines.forEach((each, row) => {
    const line = each.trim();
    const parts = line.split(/\s+/);
    if (!line || hiddenLine.test(line)) return;
    const column: TableColumn = { row, name: parts.shift()!, type: '', primary: false, foreign: false, unique: [] };
    for (let mark = parts.at(-1); mark !== undefined; mark = parts.at(-1)) {
      if (mark === 'PK') column.primary = true;
      else if (mark === 'FK') column.foreign = true;
      else if (/^UQ\d*$/.test(mark)) column.unique.unshift(mark);
      else break;
      parts.pop();
    }
    column.type = parts.join(' ');
    columns.push(column);
  });

  return { name: name.trim(), columns };
}

export const columnLine = ({ name, type, primary, foreign, unique }: Omit<TableColumn, 'row'>) =>
  [name, type, primary && 'PK', foreign && 'FK', ...unique].filter(Boolean).join(' ');

export const findColumn = (table: Table, name: string) =>
  table.columns.find(c => c.name === name) ?? table.columns.find(c => c.name.toLowerCase() === name.toLowerCase());

export const primaryColumns = (table: Table) => table.columns.filter(c => c.primary).map(c => c.name);

/**
 * the rows a foreign key connector is about: those referred to in the table it comes from, and the referring ones in
 * the table it points to. An end is empty where a column it names isn't listed.
 */
export function keyRows(keys: DiagramKey[] | undefined, fromText: string, toText: string) {
  if (!keys?.length) return { from: [] as number[], to: [] as number[] };
  const parent = parseTable(fromText);
  const rows = (table: Table, names: string[]) => {
    const found = names.map(name => findColumn(table, name)?.row);
    return found.length && found.every(row => row !== undefined)
      ? [...new Set(found as number[])].sort((a, b) => a - b)
      : [];
  };

  return {
    from: rows(
      parent,
      keys.flatMap(key => key.references ?? primaryColumns(parent)),
    ),
    to: rows(
      parseTable(toText),
      keys.flatMap(key => key.columns),
    ),
  };
}
