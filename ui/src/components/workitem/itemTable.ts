import { customFieldDisplay } from './customFields';
import { isFieldRef } from './itemFilters';
import type { CustomField, ItemLookups, WorkItem } from '../../types/workitem';

export type ItemLayoutName = 'list' | 'table';
export type ItemSortOrder = 'asc' | 'desc';

export type BuiltInColumn =
  | 'key'
  | 'title'
  | 'type'
  | 'status'
  | 'priority'
  | 'points'
  | 'estimate'
  | 'assignee'
  | 'reporter'
  | 'sprint'
  | 'release'
  | 'parent'
  | 'labels'
  | 'startDate'
  | 'endDate'
  | 'created'
  | 'updated'
  | 'score';

/** a column is one of those, or a custom field by its name for lists: 'cf.' and the field's ID */
export type ItemTableColumn = BuiltInColumn | `cf.${string}`;

/** how the items are shown, apart from the filters */
export type ItemLayout = {
  layout: ItemLayoutName;
  /** a name the server sorts by, empty for the rank */
  sort: string;
  order: ItemSortOrder;
  /** what the items are grouped by, empty for no groups */
  groupBy: string;
  columns: ItemTableColumn[];
};

/** every column, in the order a table shows them */
export const tableColumns: BuiltInColumn[] = [
  'key',
  'title',
  'type',
  'status',
  'priority',
  'points',
  'estimate',
  'assignee',
  'reporter',
  'sprint',
  'release',
  'parent',
  'labels',
  'startDate',
  'endDate',
  'created',
  'updated',
  'score',
];

export const defaultColumns: ItemTableColumn[] = [
  'key',
  'title',
  'type',
  'status',
  'priority',
  'points',
  'assignee',
  'sprint',
];

/** the columns that can be sorted by, with the name the server sorts them by */
export const columnSorts: Partial<Record<BuiltInColumn, string>> = {
  key: 'key',
  title: 'title',
  type: 'type',
  status: 'status',
  priority: 'priority',
  points: 'points',
  estimate: 'estimate',
  assignee: 'assignee',
  sprint: 'sprint',
  release: 'release',
  startDate: 'startDate',
  endDate: 'endDate',
  created: 'created',
  updated: 'updated',
  score: 'score',
};

export const groupings = ['type', 'status', 'priority', 'assignee', 'sprint', 'release', 'parent'] as const;

export const defaultLayout = (): ItemLayout => ({
  layout: 'list',
  sort: '',
  order: 'asc',
  groupBy: '',
  columns: [...defaultColumns],
});

const sortNames = Object.values(columnSorts);

/** the columns of a comma separated list, in table order and without those that don't exist */
export function parseColumns(value: string | null | undefined): ItemTableColumn[] {
  const named = (value ?? '').split(',');
  const fields = [...new Set(named.filter(isFieldRef).map(name => name.toLowerCase() as ItemTableColumn))];
  const columns = [...tableColumns.filter(column => named.includes(column)), ...fields];

  return columns.length ? columns : [...defaultColumns];
}

/** the layout that values by their reserved names describe, as in an address or a saved view */
export function layoutFromValues(get: (name: string) => string | null | undefined): ItemLayout {
  const layout = defaultLayout();
  if (get('layout') !== 'table') {
    return layout;
  }
  const sort = get('sort') ?? '';
  const groupBy = get('groupBy') ?? '';

  return {
    layout: 'table',
    sort: sortNames.includes(sort) || isFieldRef(sort) ? sort.toLowerCase() : '',
    order: get('order') === 'desc' ? 'desc' : 'asc',
    groupBy: (groupings as readonly string[]).includes(groupBy) || isFieldRef(groupBy) ? groupBy.toLowerCase() : '',
    columns: parseColumns(get('columns')),
  };
}

export function layoutFromAddress(search: string): ItemLayout {
  const query = new URLSearchParams(search);

  return layoutFromValues(name => query.get(name));
}

export function layoutFromView(saved: Record<string, string>): ItemLayout {
  return layoutFromValues(name => saved[name]);
}

/** the values that differ from the list as it is, by their reserved names */
export function layoutValues(layout: ItemLayout): Record<string, string> {
  if (layout.layout !== 'table') {
    return {};
  }
  const values: Record<string, string> = { layout: 'table' };
  if (layout.sort) {
    values.sort = layout.sort;
    values.order = layout.order;
  }
  if (layout.groupBy) {
    values.groupBy = layout.groupBy;
  }
  if (layout.columns.join() !== defaultColumns.join()) {
    values.columns = layout.columns.join(',');
  }

  return values;
}

export function sameLayout(a: ItemLayout, b: ItemLayout): boolean {
  const mine = layoutValues(a);
  const other = layoutValues(b);

  return (
    Object.keys(mine).length === Object.keys(other).length && Object.entries(mine).every(([k, v]) => other[k] === v)
  );
}

const layoutNames = ['layout', 'sort', 'order', 'groupBy', 'columns'];

/** puts the layout in the address beside the filters, which are left as they are */
export function writeLayoutToAddress(layout: ItemLayout) {
  const url = new URL(window.location.href);
  for (const name of layoutNames) {
    url.searchParams.delete(name);
  }
  for (const [name, value] of Object.entries(layoutValues(layout))) {
    url.searchParams.set(name, value);
  }
  const address = url.pathname + url.search + url.hash;
  if (address !== window.location.pathname + window.location.search + window.location.hash) {
    window.history.replaceState(window.history.state, '', address);
  }
}

/** what the server is asked for to list the items in this layout */
export function layoutQuery(layout: ItemLayout): Record<string, string> {
  const query: Record<string, string> = {};
  if (layout.layout === 'table' && layout.sort) {
    query.sort = layout.sort;
    query.order = layout.order;
  }
  if (layout.layout === 'table' && layout.groupBy) {
    query.groupBy = layout.groupBy;
  }

  return query;
}

/** the next sort when a column's header is pressed: ascending, then descending, then the rank */
export function nextSort(layout: ItemLayout, sort: string): Pick<ItemLayout, 'sort' | 'order'> {
  if (layout.sort !== sort) {
    return { sort, order: 'asc' };
  }

  return layout.order === 'asc' ? { sort, order: 'desc' } : { sort: '', order: 'asc' };
}

/** the layout without the custom fields the project doesn't have, or can't group by, which a view or an address can still name */
export function withoutUnknownFields(layout: ItemLayout, fields: CustomField[]): ItemLayout {
  const byRef = new Map(fields.map(field => [`cf.${field.id}`, field]));
  const known = (name: string) => !isFieldRef(name) || byRef.has(name);
  const groupable = (name: string) => !isFieldRef(name) || ['select', 'checkbox'].includes(byRef.get(name)?.type ?? '');
  const columns = layout.columns.filter(known);

  return {
    ...layout,
    sort: known(layout.sort) ? layout.sort : '',
    groupBy: known(layout.groupBy) && groupable(layout.groupBy) ? layout.groupBy : '',
    columns: columns.length ? columns : [...defaultColumns],
  };
}

export type ItemGroup = {
  /** items in one group share it */
  key: string;
  /** a name to show, empty when the group has no value, which the table words itself */
  label: string;
  /** which empty group this is, when it is one */
  empty: '' | 'priority' | 'assignee' | 'sprint' | 'release' | 'parent';
};

/** the group an item is in */
export function groupOf(
  item: WorkItem,
  groupBy: string,
  lookups: ItemLookups,
  fields: CustomField[] = [],
  LL?: unknown,
): ItemGroup {
  if (isFieldRef(groupBy)) {
    const field = fields.find(other => `cf.${other.id}` === groupBy);
    const value = item.customFields?.[groupBy.slice(3)];
    const has = value !== undefined && value !== null && value !== '';

    return { key: has ? String(value) : '', label: field && LL ? customFieldDisplay(field, value, LL) : '', empty: '' };
  }

  const named = (kind: keyof ItemLookups, id: string | null): ItemGroup => {
    const entry = lookups[kind].find(other => other.id === id);
    return { key: id ?? '', label: entry?.name ?? '', empty: '' };
  };

  switch (groupBy) {
    case 'type':
      return named('types', item.typeId);
    case 'status':
      return named('statuses', item.statusId);
    case 'priority':
      return item.priorityId ? named('priorities', item.priorityId) : { key: '', label: '', empty: 'priority' };
    case 'assignee': {
      // the server groups by the name that comes first, as does this
      const first = [...(item.assignees ?? [])].sort((a, b) =>
        a.name.toLowerCase().localeCompare(b.name.toLowerCase()),
      )[0];
      return first ? { key: first.id, label: first.name, empty: '' } : { key: '', label: '', empty: 'assignee' };
    }
    case 'sprint':
      return item.sprintId
        ? { key: item.sprintId, label: item.sprintName ?? '', empty: '' }
        : { key: '', label: '', empty: 'sprint' };
    case 'release':
      return item.releaseId
        ? { key: item.releaseId, label: item.releaseName ?? '', empty: '' }
        : { key: '', label: '', empty: 'release' };
    case 'parent':
      return item.parentId
        ? { key: item.parentId, label: `${item.parentKey} ${item.parentTitle ?? ''}`.trim(), empty: '' }
        : { key: '', label: '', empty: 'parent' };
    default:
      return { key: '', label: '', empty: '' };
  }
}
