import { SvelteMap } from 'svelte/reactivity';

import apiclient from '../../apiclient';

import type { ApiClient } from '../../types/apiclient';
import type { OrganizationProfileSettings } from '../../types/team';

// how each organization, by its API path, uses profiles
const known = new SvelteMap<string, OrganizationProfileSettings>();

// the pages that use this are all under pages that take care of an expired sign in
const defaultFetch: ApiClient = apiclient(() => {});

export function rememberOrgProfiles(prefix: string, settings: OrganizationProfileSettings) {
  known.set(prefix, settings);
}

export function loadOrgProfiles(prefix: string, xfetch: ApiClient = defaultFetch) {
  return xfetch(`${prefix}/profile-settings`)
    .then(res => res.json())
    .then(result => {
      if (result.data) known.set(prefix, result.data);
    })
    .catch(() => {});
}

/** false until the organization is known to use them, so that nothing links to a page that isn't there */
export const orgProfilesEnabled = (prefix: string): boolean => known.get(prefix)?.enabled === true;

/** whether the person signed in has yet to fill theirs in */
export const orgProfilePrompt = (prefix: string): boolean => known.get(prefix)?.prompt === true;
