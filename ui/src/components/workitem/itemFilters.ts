const fieldRefPattern = /^cf\.[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** whether a name is a custom field's, as 'cf.' and the field's ID */
export const isFieldRef = (name: string): name is `cf.${string}` => fieldRefPattern.test(name);

export const fieldRef = (fieldId: string): `cf.${string}` => `cf.${fieldId}`;

// as many as the server filters by at once
const maxFieldFilters = 10;

/** as long as the server reads a query */
export const maxQueryLength = 1000;

type FixedFilterValues = {
  search: string;
  typeId: string;
  statusId: string;
  priorityId: string;
  assigneeId: string;
  /** who raised the item */
  reporterId: string;
  /** the item whose children are listed */
  parentId: string;
  label: string;
  /** a release, or 'none' for the items in none */
  releaseId: string;
  /** a sprint, or 'none' for the items in none */
  sprintId: string;
  /** 'true' lists the archived items instead of the active ones */
  archived: string;
  /** 'true' lists only the flagged items */
  flagged: string;
  /** 'true' lists only the tech debt */
  techDebt: string;
  /** 'true' lists only the items with acceptance criteria that aren't met */
  unmetAcceptance: string;
  /** lists the requirements in this state of sign-off: draft, in_review, approved or changes_requested */
  approval: string;
  /** 'true' lists only the items with a score, 'false' those without one */
  scored: string;
  /** lists the items scoring at least this */
  minScore: string;
};

/** the filters, and those of custom fields, by the field's name for them: what a text holds, a choice, true or false for a checkbox, and for a number or date one value or a range as 5..10, 5.. or ..10 */
export type ItemFilterValues = FixedFilterValues & { [ref: `cf.${string}`]: string };

export type ItemFilterName = keyof FixedFilterValues;

export const emptyItemFilters = (): ItemFilterValues => ({
  search: '',
  typeId: '',
  statusId: '',
  priorityId: '',
  assigneeId: '',
  reporterId: '',
  parentId: '',
  label: '',
  releaseId: '',
  sprintId: '',
  archived: '',
  flagged: '',
  techDebt: '',
  unmetAcceptance: '',
  approval: '',
  scored: '',
  minScore: '',
  query: '',
});

const filterNames = Object.keys(emptyItemFilters()) as ItemFilterName[];

/** the custom fields a set of values names, which only a page offering every filter has */
const fieldRefsOf = (values: Record<string, unknown>, fields?: ItemFilterName[]) =>
  fields ? [] : Object.keys(values).filter(isFieldRef);

/** the filters of an address's query, those a page doesn't offer left out */
export function filtersFromAddress(search: string, fields?: ItemFilterName[]): ItemFilterValues {
  const query = new URLSearchParams(search);
  const filters = emptyItemFilters();
  for (const name of fields ?? filterNames) {
    filters[name] =
      query
        .get(name)
        ?.trim()
        .slice(0, name === 'query' ? maxQueryLength : 255) ?? '';
  }
  for (const name of fieldRefsOf(Object.fromEntries(query), fields)) {
    const value = query.get(name)?.trim().slice(0, 255) ?? '';
    if (value !== '' && Object.keys(filters).filter(isFieldRef).length < maxFieldFilters) {
      filters[fieldRef(name.slice(3).toLowerCase())] = value;
    }
  }

  return filters;
}

/**
 * Puts the filters in the address, so that the page can be shared and reloaded as it is. What else the address says is
 * kept, and the browser's history gets no new entry for each change.
 */
export function writeFiltersToAddress(filters: ItemFilterValues, fields?: ItemFilterName[]) {
  const url = new URL(window.location.href);
  for (const name of fields ?? filterNames) {
    if (filters[name] === '') {
      url.searchParams.delete(name);
    } else {
      url.searchParams.set(name, filters[name]);
    }
  }
  if (!fields) {
    for (const name of fieldRefsOf(Object.fromEntries(url.searchParams))) {
      url.searchParams.delete(name);
    }
    for (const name of fieldRefsOf(filters)) {
      if (filters[name as `cf.${string}`] !== '') {
        url.searchParams.set(name, filters[name as `cf.${string}`]);
      }
    }
  }
  const address = url.pathname + url.search + url.hash;
  if (address !== window.location.pathname + window.location.search + window.location.hash) {
    window.history.replaceState(window.history.state, '', address);
  }
}

/** the filters that are set, by name */
export function setFilters(filters: ItemFilterValues, fields?: ItemFilterName[]): Record<string, string> {
  const names: string[] = [...(fields ?? filterNames), ...fieldRefsOf(filters, fields)];

  return Object.fromEntries(
    names.map(name => [name, (filters as Record<string, string>)[name] ?? '']).filter(([, value]) => value !== ''),
  );
}

/** the filters of a saved view, those a page doesn't offer left out */
export function filtersOfView(saved: Record<string, string>, fields?: ItemFilterName[]): ItemFilterValues {
  const filters = emptyItemFilters();
  for (const name of fields ?? filterNames) {
    filters[name] = saved[name] ?? '';
  }
  for (const name of fieldRefsOf(saved, fields)) {
    if (saved[name]?.trim()) {
      filters[fieldRef(name.slice(3).toLowerCase())] = saved[name];
    }
  }

  return filters;
}

/** the filters without those of custom fields the project doesn't have, which a view or an old address can still name */
export function withoutUnknownFields(filters: ItemFilterValues, fieldIds: string[]): ItemFilterValues {
  const known = new Set(fieldIds.map(id => fieldRef(id.toLowerCase())));
  const kept = { ...filters };
  for (const name of fieldRefsOf(kept)) {
    if (!known.has(name as `cf.${string}`)) {
      delete kept[name as `cf.${string}`];
    }
  }

  return kept;
}

export function sameFilters(
  saved: Record<string, string>,
  filters: ItemFilterValues,
  fields?: ItemFilterName[],
): boolean {
  const mine = setFilters(filtersOfView(saved, fields), fields);
  const other = setFilters(filters, fields);

  return (
    Object.keys(mine).length === Object.keys(other).length && Object.entries(mine).every(([k, v]) => other[k] === v)
  );
}

/** the open work planned in some days, which the workload page links to: items by their start and end dates */
export type ScheduleWindow = {
  /** YYYY-MM-DD, empty for no limit */
  scheduledFrom: string;
  scheduledTo: string;
  /** 'true' lists only the items with no dates */
  unscheduled: string;
};

const scheduleNames: (keyof ScheduleWindow)[] = ['scheduledFrom', 'scheduledTo', 'unscheduled'];

export const emptyScheduleWindow = (): ScheduleWindow => ({ scheduledFrom: '', scheduledTo: '', unscheduled: '' });

const isDay = (value: string | null): value is string => value !== null && /^\d{4}-\d{2}-\d{2}$/.test(value);

/** the window of an address's query, left empty when it names no valid days */
export function scheduleFromAddress(search: string): ScheduleWindow {
  const query = new URLSearchParams(search);
  const window = emptyScheduleWindow();
  const from = query.get('scheduledFrom');
  const to = query.get('scheduledTo');
  if (isDay(from)) window.scheduledFrom = from;
  if (isDay(to)) window.scheduledTo = to;
  if (query.get('unscheduled') === 'true') window.unscheduled = 'true';

  return window;
}

/** takes the window out of the address, keeping what else it says */
export function clearScheduleFromAddress() {
  const url = new URL(window.location.href);
  for (const name of scheduleNames) {
    url.searchParams.delete(name);
  }
  window.history.replaceState(window.history.state, '', url.pathname + url.search + url.hash);
}
