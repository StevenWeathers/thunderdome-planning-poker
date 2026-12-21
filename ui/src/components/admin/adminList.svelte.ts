import { listAddress, pageFromAddress } from './listAddress';

import type { ApiClient } from '../../types/apiclient';

const searchMinLength = 3;

interface Options {
  xfetch: ApiClient;
  endpoint: string;
  limit: number;
  /** the filters besides the search that are set, named as both the address and the API name them */
  filters?: () => Record<string, string>;
  readFilters?: (params: URLSearchParams) => void;
  clearFilters?: () => void;
  onSearchTooShort: () => void;
  onError: () => void;
}

/** A searched, filtered and paged list in the administration, with all of that kept in the address */
export function adminList<T>(options: Options) {
  let items = $state<T[]>([]);
  let count = $state(0);
  let page = $state(1);
  let search = $state('');
  let loaded = $state(false);
  let latestRequest = 0;
  let address: ReturnType<typeof listAddress> | undefined;

  function values(): Record<string, string> {
    return { search, ...options.filters?.() };
  }

  function read(params: URLSearchParams) {
    // one too short to ask for, as a typed address can have, is left out
    const term = params.get('search')?.trim() ?? '';
    search = term.length < searchMinLength ? '' : term;
    page = pageFromAddress(params);
    options.readFilters?.(params);
  }

  function load() {
    const request = ++latestRequest;
    const params = new URLSearchParams({ limit: String(options.limit), offset: String((page - 1) * options.limit) });
    Object.entries(values()).forEach(([name, value]) => value && params.set(name, value));

    options
      .xfetch(`${options.endpoint}?${params}`)
      .then(res => res.json())
      .then(function (result) {
        // an earlier filter's answer can arrive after a later one's
        if (request !== latestRequest) return;

        const lastPage = Math.ceil(result.meta.count / options.limit);
        if (result.data.length === 0 && lastPage > 0 && page > lastPage) {
          showPage(lastPage);
          return;
        }

        items = result.data;
        count = result.meta.count;
        loaded = true;
      })
      .catch(options.onError);
  }

  function showPage(wanted: number) {
    page = wanted;
    address?.write(values(), page);
    load();
  }

  return {
    get items() {
      return items;
    },
    get count() {
      return count;
    },
    get page() {
      return page;
    },
    set page(value: number) {
      page = value;
    },
    get search() {
      return search;
    },
    /** whether there has been an answer, before which an empty list means nothing */
    get loaded() {
      return loaded;
    },
    load,
    showPage,
    submitSearch(term: string) {
      const wanted = term.trim();
      if (wanted !== '' && wanted.length < searchMinLength) {
        options.onSearchTooShort();
        return;
      }
      search = wanted;
      showPage(1);
    },
    clear() {
      search = '';
      options.clearFilters?.();
      showPage(1);
    },
    /** loads what the address asks for and follows it from then on, returning what stops that */
    start() {
      address = listAddress(params => {
        read(params);
        load();
      });
      read(new URLSearchParams(window.location.search));
      load();

      return () => address?.stop();
    },
  };
}
