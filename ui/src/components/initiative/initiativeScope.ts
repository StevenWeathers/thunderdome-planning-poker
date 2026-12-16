import { appRoutes } from '../../config';
import { roadmapOwner, type RoadmapOwner, type RoadmapOwnerIds } from '../roadmap/roadmapScope';
import { quarterRange } from '../objective/objectiveScope';

import type { Initiative, InitiativeFilter, InitiativeRoadmapLayout, InitiativeStatus } from '../../types/initiative';

export { currentQuarter, quarterOptions, quarterRange, percent } from '../objective/objectiveScope';

export const initiativeStatuses: InitiativeStatus[] = ['planned', 'on_track', 'at_risk', 'off_track', 'done'];

export type InitiativeOwner = RoadmapOwner;

/** where the initiatives are, from the IDs the route gives: the same owners the roadmaps have, with a page of their own */
export function initiativeOwner(ids: RoadmapOwnerIds): InitiativeOwner {
  const owner = roadmapOwner(ids);

  return { ...owner, route: owner.route.replace(/\/roadmaps$/, '/initiatives') };
}

/** the API path and page path of the scope that owns an initiative, whichever it is */
export function initiativeScopeOf(initiative: Pick<Initiative, 'teamId' | 'departmentId' | 'organizationId'>): {
  apiPrefix: string;
  route: string;
} {
  if (initiative.teamId) {
    return {
      apiPrefix: `/api/teams/${initiative.teamId}`,
      route: `${appRoutes.team}/${initiative.teamId}/initiatives`,
    };
  }
  if (initiative.departmentId) {
    return {
      apiPrefix: `/api/organizations/${initiative.organizationId}/departments/${initiative.departmentId}`,
      route: `${appRoutes.organization}/${initiative.organizationId}/department/${initiative.departmentId}/initiatives`,
    };
  }

  return {
    apiPrefix: `/api/organizations/${initiative.organizationId}`,
    route: `${appRoutes.organization}/${initiative.organizationId}/initiatives`,
  };
}

/** the page of an initiative, whichever the owner it is in */
export function initiativeHref(
  initiative: Pick<Initiative, 'id' | 'teamId' | 'departmentId' | 'organizationId'>,
): string {
  return `${initiativeScopeOf(initiative).route}/${initiative.id}`;
}

/** the page of a work item an initiative groups */
export function initiativeItemHref(item: { id: string; projectId: string }): string {
  return `${appRoutes.projects}/${item.projectId}/items/${item.id}`;
}

/** the query string of the filters set */
export function initiativeQuery(filter: InitiativeFilter): string {
  const params = new URLSearchParams();
  const range = quarterRange(filter.period);
  if (range) {
    params.set('periodFrom', range.from);
    params.set('periodTo', range.to);
  }
  if (filter.ownerId) params.set('ownerId', filter.ownerId);
  if (filter.status) params.set('status', filter.status);
  const query = params.toString();

  return query ? `?${query}` : '';
}

/** the period of a planning board that is two dates picked, not a quarter */
export const CUSTOM_PERIOD = 'custom';

/** whether two picked dates are a period: both given, and the end not before the start */
export function validPeriod(from: string, to: string): boolean {
  return from !== '' && to !== '' && from <= to;
}

/** the query string of a planning board for a quarter, or for the dates picked when the period is a custom one */
export function initiativePlanQuery(quarter: string, custom?: { from: string; to: string }): string {
  const range = quarter === CUSTOM_PERIOD ? custom : quarterRange(quarter);
  if (!range || !validPeriod(range.from, range.to)) return '';

  return `?periodFrom=${range.from}&periodTo=${range.to}`;
}

const day = (value: string) =>
  Date.UTC(Number(value.slice(0, 4)), Number(value.slice(5, 7)) - 1, Number(value.slice(8, 10)));
const DAY = 86_400_000;

/**
 * the initiatives as bars on one time axis, from the first start to the last end. The axis is cut into months, and a
 * bar covers its first and last day.
 */
export function initiativeRoadmapLayout(initiatives: Initiative[]): InitiativeRoadmapLayout {
  if (initiatives.length === 0) return { from: '', to: '', months: [], bars: [] };

  let from = initiatives[0].startDate;
  let to = initiatives[0].endDate;
  for (const initiative of initiatives) {
    if (initiative.startDate < from) from = initiative.startDate;
    if (initiative.endDate > to) to = initiative.endDate;
  }
  const origin = day(`${from.slice(0, 7)}-01`);
  const last = new Date(day(to));
  const end = Date.UTC(last.getUTCFullYear(), last.getUTCMonth() + 1, 1);
  const span = end - origin;
  const place = (start: number, finish: number) => ({
    left: ((start - origin) / span) * 100,
    width: ((finish - start) / span) * 100,
  });

  const months = [];
  for (
    let at = new Date(origin);
    at.getTime() < end;
    at = new Date(Date.UTC(at.getUTCFullYear(), at.getUTCMonth() + 1, 1))
  ) {
    const next = Date.UTC(at.getUTCFullYear(), at.getUTCMonth() + 1, 1);
    months.push({
      key: `${at.getUTCFullYear()}-${String(at.getUTCMonth() + 1).padStart(2, '0')}`,
      ...place(at.getTime(), next),
    });
  }

  return {
    from,
    to,
    months,
    bars: initiatives.map(initiative => ({
      initiative,
      ...place(day(initiative.startDate), day(initiative.endDate) + DAY),
    })),
  };
}
