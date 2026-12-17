import { SvelteMap } from 'svelte/reactivity';

import apiclient from '../../apiclient';

import type { ApiClient } from '../../types/apiclient';

// whether each organization, by its API path, uses org roles and reporting lines
const known = new SvelteMap<string, boolean>();

// the pages that use this are all under pages that take care of an expired sign in
const defaultFetch: ApiClient = apiclient(() => {});

export function rememberOrgStructure(prefix: string, enabled: boolean) {
  known.set(prefix, enabled);
}

/** gets whether the organization uses them, taking it that it does when that can't be told */
export function loadOrgStructure(prefix: string, xfetch: ApiClient = defaultFetch): Promise<boolean> {
  return xfetch(`${prefix}/structure`)
    .then(res => res.json())
    .then(result => {
      const enabled = result.data?.enabled !== false;
      known.set(prefix, enabled);
      return enabled;
    })
    .catch(() => true);
}

/** true until the organization is known to have switched them off */
export const orgStructureEnabled = (prefix: string): boolean => known.get(prefix) !== false;
