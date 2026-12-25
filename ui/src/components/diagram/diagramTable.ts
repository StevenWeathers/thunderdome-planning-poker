// Reads a table shape's text: the table's name, then a line for each column as name, type and the marks of its keys.
// SQL import, merge and export read the same, in internal/sqlschema.
import { newId } from './diagramEdit';
import type { DiagramData, DiagramEdge, DiagramKey } from '../../types/diagram';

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

/** a column as the table editor has it */
export interface EditColumn {
  /** what it was called when the editor opened, left out for one added there */
  was?: string;
  name: string;
  type: string;
  primary: boolean;
  foreign: boolean;
  unique: string[];
  /** the column of another table it is a foreign key to */
  references?: { table: string; column: string };
}

type Pair = { column: string; references: string };

const sameNames = (a: string[], b: string[]) => a.length === b.length && a.every((name, i) => name === b[i]);

/**
 * the columns a key joins, by the names the tables have them under. Nothing where it names what isn't listed, as such
 * a key is left as it is.
 */
function pairs(key: DiagramKey, parent: Table, child: Table): Pair[] | undefined {
  const references = key.references ?? primaryColumns(parent);
  if (!key.columns.length || key.columns.length !== references.length) return undefined;
  const found = key.columns.map((name, i) => ({
    column: findColumn(child, name)?.name,
    references: findColumn(parent, references[i])?.name,
  }));

  return found.every(pair => pair.column && pair.references) ? (found as Pair[]) : undefined;
}

/** a key of the pairs, the columns referred to left out where they are the primary key */
function toKey(joined: Pair[], parent: Table): DiagramKey {
  const columns = joined.map(pair => pair.column);
  const references = joined.map(pair => pair.references);

  return sameNames(references, primaryColumns(parent)) ? { columns } : { columns, references };
}

const tableTexts = (data: DiagramData) => new Map(data.nodes.filter(n => n.type === 'table').map(n => [n.id, n.text]));

/** a table's columns, each with what it refers to by the connectors that point at the table */
export function editColumns(data: DiagramData, id: string): EditColumn[] {
  const texts = tableTexts(data);
  const table = parseTable(texts.get(id) ?? '');
  const columns: EditColumn[] = table.columns.map(({ row: _, ...column }) => ({ ...column, was: column.name }));
  for (const edge of data.edges) {
    const parent = edge.to === id && texts.has(edge.from) ? parseTable(texts.get(edge.from)!) : undefined;
    if (!parent) continue;
    for (const pair of (edge.keys ?? []).flatMap(key => pairs(key, parent, table) ?? [])) {
      const column = columns.find(c => c.name === pair.column)!;
      column.references = { table: edge.from, column: pair.references };
    }
  }

  return columns;
}

// spaces would be read as the start of the type
export const columnName = (name: string) => name.trim().replace(/\s+/g, '_');

/** the text a table would have, keeping the line that says how many columns it doesn't list */
export function tableText(was: string, name: string, columns: EditColumn[]) {
  const hidden = was
    .split('\n')
    .slice(1)
    .filter(line => hiddenLine.test(line.trim()));
  const lines = columns
    .filter(column => columnName(column.name))
    .map(column => columnLine({ ...column, name: columnName(column.name), type: column.type.trim() }));

  return [name.trim(), ...lines, ...hidden].join('\n');
}

/** the drawing with a table as the editor left it, and the connectors that stand for its foreign keys to match */
export function writeTable(data: DiagramData, id: string, name: string, columns: EditColumn[]): DiagramData {
  const texts = tableTexts(data);
  const was = texts.get(id);
  if (was === undefined) return data;
  const text = tableText(was, name, columns);
  const before = parseTable(was);
  const after = parseTable(text);
  const kept = columns.filter(column => columnName(column.name));
  const renamed = new Map(kept.filter(c => c.was).map(c => [c.was!, columnName(c.name)]));

  // what each column refers to is taken up by the keys already there before new ones are made
  const wanted = new Map<string, Pair[]>();
  for (const column of kept) {
    if (!column.references || !texts.has(column.references.table)) continue;
    const list = wanted.get(column.references.table) ?? [];
    list.push({ column: columnName(column.name), references: column.references.column });
    wanted.set(column.references.table, list);
  }
  const take = (parent: string, joined: Pair[]) => {
    const list = wanted.get(parent) ?? [];
    const found = joined.map(pair => list.find(w => w.column === pair.column && w.references === pair.references));
    if (found.some(w => !w)) return false;
    wanted.set(
      parent,
      list.filter(w => !found.includes(w)),
    );
    return true;
  };

  /** the connector with other keys, its label following where it listed their columns */
  const keyed = (edge: DiagramEdge, keys: DiagramKey[]) => {
    const listed = (of: DiagramKey[]) => of.flatMap(key => key.columns).join(', ');
    const labelled = edge.text && edge.text === listed(edge.keys ?? []);
    return { ...edge, keys, ...(labelled && { text: listed(keys) }) };
  };

  let edges = data.edges.flatMap(edge => {
    const incoming = edge.to === id && texts.has(edge.from);
    const outgoing = edge.from === id && texts.has(edge.to);
    if (!edge.keys?.length || (!incoming && !outgoing)) return [edge];
    const parent = incoming ? parseTable(texts.get(edge.from)!) : before;
    const child = incoming ? before : parseTable(texts.get(edge.to)!);
    const keys = edge.keys.flatMap(key => {
      const joined = pairs(key, parent, child);
      if (!joined) return [key];
      if (incoming) {
        const next = joined.map(pair => ({ ...pair, column: renamed.get(pair.column) ?? '' }));
        return take(edge.from, next) ? [toKey(next, parent)] : [];
      }
      // another table's key to this one follows its columns, and goes with any that is removed
      const next = joined.map(pair => ({ ...pair, references: renamed.get(pair.references) ?? '' }));
      return next.every(pair => pair.references) ? [toKey(next, after)] : [];
    });
    if (!keys.length) return [];
    return JSON.stringify(keys) === JSON.stringify(edge.keys) ? [edge] : [keyed(edge, keys)];
  });

  for (const [parentId, list] of wanted) {
    if (!list.length) continue;
    const parent = parseTable(texts.get(parentId)!);
    const primary = primaryColumns(parent);
    // columns that between them refer to the whole of a primary key are one key
    const whole = primary.map(name => list.find(pair => pair.references === name));
    const together = primary.length > 1 && list.length === primary.length && whole.every(Boolean);
    const keys = together ? [toKey(whole as Pair[], parent)] : list.map(pair => toKey([pair], parent));
    const names = keys.flatMap(key => key.columns);

    // a connector already drawn between the two stands for the key, turned round if need be
    const between = (e: DiagramEdge) => e.from === parentId && e.to === id;
    const drawn =
      edges.find(e => between(e) && e.keys?.length) ??
      edges.find(e => between(e)) ??
      edges.find(e => e.from === id && e.to === parentId && !e.keys?.length);
    if (drawn) {
      const turned = between(drawn)
        ? drawn
        : {
            ...drawn,
            from: parentId,
            to: id,
            fromSide: drawn.toSide,
            toSide: drawn.fromSide,
            startHead: drawn.endHead,
            endHead: drawn.startHead,
            points: drawn.points && [...drawn.points].reverse(),
          };
      for (const field of ['fromSide', 'toSide', 'startHead', 'endHead', 'points'] as const) {
        if (turned[field] === undefined) delete turned[field];
      }
      const next = keyed(turned, [...(turned.keys ?? []), ...keys]);
      edges = edges.map(e => (e === drawn ? next : e));
      continue;
    }
    const once =
      sameNames([...names].sort(), primaryColumns(after).sort()) ||
      (names.length === 1 && findColumn(after, names[0])!.unique.includes('UQ'));
    edges.push({
      id: newId(),
      from: parentId,
      to: id,
      text: names.length > 1 ? names.join(', ') : '',
      route: 'elbow',
      arrows: 'none',
      dashed: false,
      startHead: 'one',
      endHead: once ? 'zeroOrOne' : 'zeroOrMany',
      keys,
    });
  }

  return { nodes: data.nodes.map(n => (n.id === id ? { ...n, text } : n)), edges };
}
