import { AppConfig } from '../../config';
import { apiErrorCode } from '../workitem/itemLookups';

import type { ApiClient } from '../../types/apiclient';

export type DefaultsTeam = {
  id: string;
  name: string;
  organization_id?: string;
  department_id?: string;
  subscribed?: boolean;
};

export type SettingsLevel = 'team' | 'organization' | 'department';

type Values = Record<string, unknown>;

export async function fetchTeam(xfetch: ApiClient, teamId: string): Promise<DefaultsTeam | undefined> {
  const res = await xfetch(`/api/teams/${teamId}`);
  return (await res.json()).data?.team;
}

// a level the user may not read, or that isn't paid for, simply has nothing to offer
async function isNothingToOffer(error: any): Promise<boolean> {
  return error?.[1]?.status === 403 || (await apiErrorCode(error))?.endsWith('_SUBSCRIPTION_REQUIRED') === true;
}

/** A team's effective default settings: its own over its department's over its organization's */
export async function fetchTeamDefaults(
  xfetch: ApiClient,
  team: DefaultsTeam,
  kind: 'poker-settings' | 'retro-settings',
  onError: (level: SettingsLevel) => void,
): Promise<Values> {
  const get = async (level: SettingsLevel, prefix: string): Promise<Values> => {
    try {
      const res = await xfetch(`${prefix}/${kind}`);
      return (await res.json()).data ?? {};
    } catch (error) {
      if (!(await isNothingToOffer(error))) {
        onError(level);
      }
      return {};
    }
  };
  const org = team.organization_id ? `/api/organizations/${team.organization_id}` : '';

  const levels = await Promise.all([
    org ? get('organization', org) : {},
    org && team.department_id ? get('department', `${org}/departments/${team.department_id}`) : {},
    get('team', `/api/teams/${team.id}`),
  ]);

  // a setting a level leaves null, such as a retro's template, isn't a default
  return Object.fromEntries(Object.entries(Object.assign({}, ...levels)).filter(([, value]) => value !== null));
}

/** Whether a team's settings may be asked for, which takes a subscription where there are subscriptions */
export const mayHaveDefaults = (team: DefaultsTeam, isAdmin: boolean) =>
  !AppConfig.SubscriptionsEnabled || isAdmin || team.subscribed !== false;

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/**
 * Moves a form from the defaults applied before to the next ones, leaving alone what the user has changed since.
 * A setting neither has goes back to the built-in value.
 */
export function applyDefaults<T extends S, S extends object>(
  current: T,
  builtIn: S,
  applied: Partial<S>,
  next: Partial<S>,
): T {
  const result: S = { ...current };
  for (const key of Object.keys(builtIn) as (keyof S)[]) {
    if (same(current[key], applied[key] ?? builtIn[key])) {
      // a copy, so editing the form doesn't change what it is compared against
      result[key] = JSON.parse(JSON.stringify(next[key] ?? builtIn[key]));
    }
  }
  return result as T;
}
