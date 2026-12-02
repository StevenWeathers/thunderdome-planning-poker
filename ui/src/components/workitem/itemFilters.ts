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
