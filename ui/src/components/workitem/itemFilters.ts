export type ItemFilterValues = {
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
};

export type ItemFilterName = keyof ItemFilterValues;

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
});

const filterNames = Object.keys(emptyItemFilters()) as ItemFilterName[];

/** the filters of an address's query, those a page doesn't offer left out */
export function filtersFromAddress(search: string, fields?: ItemFilterName[]): ItemFilterValues {
  const query = new URLSearchParams(search);
  const filters = emptyItemFilters();
  for (const name of fields ?? filterNames) {
    filters[name] = query.get(name)?.trim().slice(0, 255) ?? '';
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
  const address = url.pathname + url.search + url.hash;
  if (address !== window.location.pathname + window.location.search + window.location.hash) {
    window.history.replaceState(window.history.state, '', address);
  }
}

/** the filters that are set, by name */
export function setFilters(filters: ItemFilterValues, fields?: ItemFilterName[]): Record<string, string> {
  return Object.fromEntries(
    (fields ?? filterNames).filter(name => filters[name] !== '').map(name => [name, filters[name]]),
  );
}

/** the filters of a saved view, those a page doesn't offer left out */
export function filtersOfView(saved: Record<string, string>, fields?: ItemFilterName[]): ItemFilterValues {
  const filters = emptyItemFilters();
  for (const name of fields ?? filterNames) {
    filters[name] = saved[name] ?? '';
  }

  return filters;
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
