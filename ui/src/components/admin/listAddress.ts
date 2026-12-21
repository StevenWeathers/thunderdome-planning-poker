/** the page an address asks for, 1 when it asks for none */
export function pageFromAddress(params: URLSearchParams): number {
  const page = Number(params.get('page'));

  return Number.isInteger(page) && page > 0 ? page : 1;
}

/**
 * Keeps the filters and page of a list in the address. onChange is called when something else changes the address while
 * the same page stays shown, such as the link to the list in the side navigation.
 */
export function listAddress(onChange: (params: URLSearchParams) => void) {
  const path = window.location.pathname;
  const events = ['popstate', 'pushstate', 'replacestate'];
  let known = window.location.search;

  function follow() {
    if (window.location.pathname === path && window.location.search !== known) {
      known = window.location.search;
      onChange(new URLSearchParams(known));
    }
  }

  events.forEach(event => window.addEventListener(event, follow));

  return {
    /** puts the filters that are set, and a page after the first, in the address */
    write(filters: Record<string, string>, page: number) {
      const params = new URLSearchParams();
      Object.entries(filters).forEach(([name, value]) => value && params.set(name, value));
      if (page > 1) {
        params.set('page', String(page));
      }
      const search = params.size ? `?${params}` : '';
      if (search !== window.location.search) {
        // known first, the router hears of the change while it is being made
        known = search;
        window.history.replaceState(window.history.state, '', path + search + window.location.hash);
      }
    },
    stop() {
      events.forEach(event => window.removeEventListener(event, follow));
    },
  };
}
