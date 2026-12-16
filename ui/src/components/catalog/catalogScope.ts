import { appRoutes } from '../../config';
import { roadmapOwner, type RoadmapOwner, type RoadmapOwnerIds } from '../roadmap/roadmapScope';

import type { ApiClient } from '../../types/apiclient';
import type {
  CatalogFilter,
  CatalogLifecycle,
  CatalogLinkKind,
  CatalogRelatedKind,
  CatalogService,
} from '../../types/catalog';

export const catalogLifecycles: CatalogLifecycle[] = ['experimental', 'production', 'deprecated'];
export const catalogLinkKinds: CatalogLinkKind[] = ['repository', 'dashboard', 'on_call', 'documentation', 'other'];
export const catalogRelatedKinds: CatalogRelatedKind[] = ['projects', 'wiki-pages', 'items', 'releases'];
export const catalogTiers = [1, 2, 3, 4];

export type CatalogOwner = RoadmapOwner;

/** where the services are, from the IDs the route gives: the same owners the roadmaps have, with a page of their own */
export function catalogOwner(ids: RoadmapOwnerIds): CatalogOwner {
  const owner = roadmapOwner(ids);

  return { ...owner, route: owner.route.replace(/\/roadmaps$/, '/services') };
}

export type CatalogTeam = { id: string; name: string };

/** the teams a service can be owned by in the owner: the team itself, or the teams of a department or organization */
export async function loadCatalogTeams(
  xfetch: ApiClient,
  owner: CatalogOwner,
  self?: { id: string; name: string },
): Promise<CatalogTeam[]> {
  if (owner.kind === 'team') {
    return self ? [self] : [];
  }
  if (owner.kind !== 'department' && owner.kind !== 'organization') {
    return [];
  }

  const { data } = await xfetch(`${owner.apiPrefix}/teams?limit=100`).then(res => res.json());

  return (data ?? []).map((team: CatalogTeam) => ({ id: team.id, name: team.name }));
}

/** the query string of the filters set */
export function catalogQuery(filter: CatalogFilter): string {
  const params = new URLSearchParams();
  if (filter.q.trim()) params.set('q', filter.q.trim());
  if (filter.ownerTeamId) params.set('ownerTeamId', filter.ownerTeamId);
  if (filter.tier) params.set('tier', filter.tier);
  if (filter.lifecycle) params.set('lifecycle', filter.lifecycle);
  if (filter.label.trim()) params.set('label', filter.label.trim());
  if (filter.unowned) params.set('unowned', 'true');
  const query = params.toString();

  return query ? `?${query}` : '';
}

/** the page of a service, whichever the owner it is in */
export function catalogServiceHref(service: CatalogService): string {
  if (service.teamId) {
    return `${appRoutes.team}/${service.teamId}/services/${service.id}`;
  }
  if (service.departmentId) {
    return `${appRoutes.organization}/${service.organizationId}/department/${service.departmentId}/services/${service.id}`;
  }

  return `${appRoutes.organization}/${service.organizationId}/services/${service.id}`;
}

/** the page of what a service is linked to, empty when it can't be told */
export function catalogRelatedHref(
  kind: CatalogRelatedKind,
  related: { id: string; projectId?: string; wikiOwner?: string },
): string {
  switch (kind) {
    case 'projects':
      return `${appRoutes.projects}/${related.id}`;
    case 'items':
      return related.projectId ? `${appRoutes.projects}/${related.projectId}/items/${related.id}` : '';
    case 'releases':
      return related.projectId ? `${appRoutes.projects}/${related.projectId}/releases/${related.id}` : '';
    default:
      return related.wikiOwner ? `${related.wikiOwner}/wiki/${related.id}` : '';
  }
}
