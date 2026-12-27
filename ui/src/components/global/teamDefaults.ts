import { AppConfig } from '../../config';

import type { ApiClient } from '../../types/apiclient';
import type { DefaultsTeam } from '../../types/team';

type Values = Record<string, unknown>;

async function fetchTeam(xfetch: ApiClient, teamId: string): Promise<DefaultsTeam | undefined> {
  try {
    const res = await xfetch(`/api/teams/${teamId}`);
    return (await res.json()).data?.team;
  } catch {
    return undefined;
  }
}

/**
 * The teams to offer on a form opened for one team, adding it for an admin who isn't a member of it. A team the user
 * may only view stays left out.
 */
export async function withOpenedTeam(
  xfetch: ApiClient,
  teams: DefaultsTeam[],
  memberships: DefaultsTeam[],
  teamId: string,
): Promise<DefaultsTeam[]> {
  if (memberships.some(team => team.id === teamId)) {
    return teams;
  }
  const team = await fetchTeam(xfetch, teamId);
  return team ? [...teams, team] : teams;
}

const isGroup = (value: unknown): value is Values => typeof value === 'object' && value !== null;

// moves each setting from the default applied before to the next one, unless the user has ever been seen to change it
function merge(
  current: Values,
  builtIn: Values,
  applied: Values,
  next: Values,
  changed: Set<string>,
  path = '',
): Values {
  const result = { ...current };
  for (const [key, fallback] of Object.entries(builtIn)) {
    const id = path + key;
    if (isGroup(fallback)) {
      const group = (values: Values) => (values[key] ?? {}) as Values;
      result[key] = merge(group(current), fallback, group(applied), group(next), changed, `${id}.`);
      continue;
    }
    if (current[key] !== (applied[key] ?? fallback)) {
      changed.add(id);
    }
    if (!changed.has(id)) {
      result[key] = next[key] ?? fallback;
    }
  }
  return result;
}

interface Options {
  xfetch: ApiClient;
  kind: 'poker-settings' | 'retro-settings';
  /** the form's settings that can have defaults, as they are without any */
  builtIn: object;
  isAdmin: () => boolean;
  onError: () => void;
  /** the names the form uses, where the settings' differ */
  fromSettings?: (settings: Values) => Values;
  /** puts the defaults in the form: `update` gives what its values become */
  apply: (update: <T extends object>(form: T) => T, settings: Values) => void;
}

/**
 * Keeps a create form on the effective default settings of the team it is for: the team's over its department's over
 * its organization's. The returned function is called with the team, or its ID, whenever that changes.
 */
export function teamDefaults({ xfetch, kind, builtIn, isAdmin, onError, fromSettings, apply }: Options) {
  let applied: Values = {};
  const changed = new Set<string>();
  // counts the teams asked for, so a late answer for an earlier one is dropped
  let request = 0;

  function use(next: Values) {
    apply(<T extends object>(form: T) => merge(form as Values, builtIn as Values, applied, next, changed) as T, next);
    applied = next;
  }

  async function get(prefix: string): Promise<Values> {
    try {
      const res = await xfetch(`${prefix}/${kind}`);
      return (await res.json()).data ?? {};
    } catch (error: unknown) {
      // a level the user may not read, or that isn't paid for, simply has nothing to offer
      if ((error as [unknown, Response?])?.[1]?.status !== 403) {
        onError();
      }
      return {};
    }
  }

  async function fetchSettings(team: DefaultsTeam): Promise<Values> {
    const org = team.organization_id ? `/api/organizations/${team.organization_id}` : '';
    const levels = await Promise.all([
      org ? get(org) : {},
      org && team.department_id ? get(`${org}/departments/${team.department_id}`) : {},
      get(`/api/teams/${team.id}`),
    ]);
    // a setting a level leaves null, such as a retro's template, isn't a default
    const settings = Object.fromEntries(
      Object.entries(Object.assign({}, ...levels) as Values).filter(([, value]) => value !== null),
    );
    return fromSettings ? fromSettings(settings) : settings;
  }

  return async function load(team: DefaultsTeam | string | undefined) {
    const mine = ++request;
    use({});
    if (!team) {
      return;
    }
    const known = typeof team === 'string' ? await fetchTeam(xfetch, team) : team;
    if (!known || (AppConfig.SubscriptionsEnabled && !isAdmin() && known.subscribed === false)) {
      return;
    }
    const settings = await fetchSettings(known);
    if (mine === request) {
      use(settings);
    }
  };
}
