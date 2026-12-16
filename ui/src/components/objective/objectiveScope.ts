import { appRoutes } from '../../config';
import { roadmapOwner, type RoadmapOwner, type RoadmapOwnerIds } from '../roadmap/roadmapScope';

import type { ApiClient } from '../../types/apiclient';
import type {
  KeyResultSource,
  Objective,
  ObjectiveFilter,
  ObjectiveStatus,
  ObjectiveTreeNode,
} from '../../types/objective';

export const objectiveStatuses: ObjectiveStatus[] = ['on_track', 'at_risk', 'off_track'];
export const keyResultSources: KeyResultSource[] = ['manual', 'items', 'epics', 'releases', 'initiatives'];

export type ObjectiveOwner = RoadmapOwner;

/** where the objectives are, from the IDs the route gives: the same owners the roadmaps have, with a page of their own */
export function objectiveOwner(ids: RoadmapOwnerIds): ObjectiveOwner {
  const owner = roadmapOwner(ids);

  return { ...owner, route: owner.route.replace(/\/roadmaps$/, '/objectives') };
}

/** the API path and page path of the scope that owns an objective, whichever it is */
export function objectiveScopeOf(objective: Pick<Objective, 'teamId' | 'departmentId' | 'organizationId'>): {
  apiPrefix: string;
  route: string;
} {
  if (objective.teamId) {
    return {
      apiPrefix: `/api/teams/${objective.teamId}`,
      route: `${appRoutes.team}/${objective.teamId}/objectives`,
    };
  }
  if (objective.departmentId) {
    return {
      apiPrefix: `/api/organizations/${objective.organizationId}/departments/${objective.departmentId}`,
      route: `${appRoutes.organization}/${objective.organizationId}/department/${objective.departmentId}/objectives`,
    };
  }

  return {
    apiPrefix: `/api/organizations/${objective.organizationId}`,
    route: `${appRoutes.organization}/${objective.organizationId}/objectives`,
  };
}

/** the page of an objective, whichever the owner it is in */
export function objectiveHref(objective: Objective): string {
  return `${objectiveScopeOf(objective).route}/${objective.id}`;
}

/** the page of what a key result counts, empty when it can't be told */
export function objectiveRelatedHref(
  source: KeyResultSource,
  related: { id: string; projectId?: string; teamId?: string; departmentId?: string; organizationId?: string },
): string {
  if (source === 'initiatives') {
    if (related.teamId) return `${appRoutes.team}/${related.teamId}/initiatives/${related.id}`;
    if (related.departmentId && related.organizationId) {
      return `${appRoutes.organization}/${related.organizationId}/department/${related.departmentId}/initiatives/${related.id}`;
    }

    return related.organizationId
      ? `${appRoutes.organization}/${related.organizationId}/initiatives/${related.id}`
      : '';
  }
  if (!related.projectId) return '';

  return source === 'releases'
    ? `${appRoutes.projects}/${related.projectId}/releases/${related.id}`
    : `${appRoutes.projects}/${related.projectId}/items/${related.id}`;
}

/** the first and last day of a quarter named YYYY-Q1 to YYYY-Q4 */
export function quarterRange(quarter: string): { from: string; to: string } | null {
  const match = /^(\d{4})-Q([1-4])$/.exec(quarter);
  if (!match) return null;

  const year = Number(match[1]);
  const first = (Number(match[2]) - 1) * 3;
  const pad = (value: number) => String(value).padStart(2, '0');
  // the day before the next quarter starts
  const last = new Date(Date.UTC(year, first + 3, 0));

  return {
    from: `${year}-${pad(first + 1)}-01`,
    to: `${last.getUTCFullYear()}-${pad(last.getUTCMonth() + 1)}-${pad(last.getUTCDate())}`,
  };
}

/** the quarters around a day, from a year before to a year after, to choose a period from */
export function quarterOptions(today = new Date(), years = 1): string[] {
  const options: string[] = [];
  for (let year = today.getFullYear() - years; year <= today.getFullYear() + years; year++) {
    for (let quarter = 1; quarter <= 4; quarter++) {
      options.push(`${year}-Q${quarter}`);
    }
  }

  return options;
}

/** the quarter that is the day's, as YYYY-Q1 to YYYY-Q4 */
export function currentQuarter(today = new Date()): string {
  return `${today.getFullYear()}-Q${Math.floor(today.getMonth() / 3) + 1}`;
}

/** the quarter a period is exactly, empty when it is not one */
export function periodQuarter(start: string, end: string): string {
  const year = Number(start.slice(0, 4));
  for (let quarter = 1; quarter <= 4; quarter++) {
    const range = quarterRange(`${year}-Q${quarter}`);
    if (range && range.from === start && range.to === end) return `${year}-Q${quarter}`;
  }

  return '';
}

/** the query string of the filters set */
export function objectiveQuery(filter: ObjectiveFilter): string {
  const params = new URLSearchParams();
  const range = quarterRange(filter.period);
  if (range) {
    params.set('periodFrom', range.from);
    params.set('periodTo', range.to);
  }
  if (filter.ownerId) params.set('ownerId', filter.ownerId);
  if (filter.teamId) params.set('teamIdFilter', filter.teamId);
  if (filter.status) params.set('status', filter.status);
  const query = params.toString();

  return query ? `?${query}` : '';
}

/**
 * the objectives as trees: each under the one it rolls up to, and those whose parent isn't listed, as the person can't
 * open it, as roots. An objective that would make a loop is a root as well.
 */
export function objectiveTree(objectives: Objective[]): ObjectiveTreeNode[] {
  const nodes = new Map<string, ObjectiveTreeNode>(
    objectives.map(objective => [objective.id, { objective, children: [] }]),
  );
  const roots: ObjectiveTreeNode[] = [];

  const loops = (objective: Objective): boolean => {
    const seen = new Set<string>([objective.id]);
    let parent = objective.parentId ? nodes.get(objective.parentId) : undefined;
    while (parent) {
      if (seen.has(parent.objective.id)) return true;
      seen.add(parent.objective.id);
      parent = parent.objective.parentId ? nodes.get(parent.objective.parentId) : undefined;
    }

    return false;
  };

  for (const node of nodes.values()) {
    const parent = node.objective.parentId ? nodes.get(node.objective.parentId) : undefined;
    if (parent && !loops(node.objective)) {
      parent.children.push(node);
    } else {
      roots.push(node);
    }
  }

  return roots;
}

/** how far along, as a whole percentage */
export function percent(progress: number): number {
  return Math.round(Math.min(1, Math.max(0, progress)) * 100);
}

/** a value of a key result as it is written, without the noise of a float */
export function formatValue(value: number): string {
  return String(Math.round(value * 100) / 100);
}

export type ObjectiveTeam = { id: string; name: string };
export type ObjectivePerson = { id: string; name: string };

/** the people of the owner, to choose the one accountable from */
export async function loadObjectivePeople(xfetch: ApiClient, apiPrefix: string): Promise<ObjectivePerson[]> {
  const { data } = await xfetch(`${apiPrefix}/users?limit=1000&offset=0`).then(res => res.json());

  return (data ?? []).map((person: ObjectivePerson) => ({ id: person.id, name: person.name }));
}
