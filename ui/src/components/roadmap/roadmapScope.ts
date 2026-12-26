import { appRoutes } from '../../config';

import type { ApiClient } from '../../types/apiclient';
import type { ProjectFeature } from '../../types/project';
import type { RoadmapItem } from '../../types/roadmap';
import { roadmapItemProgress } from './roadmapPlan';
import type { TimelineRow } from '../timeline/Timeline.svelte';

export type RoadmapOwnerIds = {
  projectId?: string;
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
};

export type RoadmapOwnerKind = 'project' | 'team' | 'department' | 'organization';

export type RoadmapOwner = {
  kind: RoadmapOwnerKind;
  /** the API path of the owner, roadmaps are under it */
  apiPrefix: string;
  /** the page path of the owner's roadmaps */
  route: string;
};

/** where the roadmaps are, from the IDs the route gives. The narrowest owner named is the one. */
export function roadmapOwner({ projectId, teamId, departmentId, organizationId }: RoadmapOwnerIds): RoadmapOwner {
  if (projectId) {
    return {
      kind: 'project',
      apiPrefix: `/api/projects/${projectId}`,
      route: `${appRoutes.projects}/${projectId}/roadmaps`,
    };
  }
  if (teamId) {
    if (departmentId) {
      return {
        kind: 'team',
        apiPrefix: `/api/organizations/${organizationId}/departments/${departmentId}/teams/${teamId}`,
        route: `${appRoutes.organization}/${organizationId}/department/${departmentId}/team/${teamId}/roadmaps`,
      };
    }
    if (organizationId) {
      return {
        kind: 'team',
        apiPrefix: `/api/organizations/${organizationId}/teams/${teamId}`,
        route: `${appRoutes.organization}/${organizationId}/team/${teamId}/roadmaps`,
      };
    }

    return { kind: 'team', apiPrefix: `/api/teams/${teamId}`, route: `${appRoutes.team}/${teamId}/roadmaps` };
  }
  if (departmentId) {
    return {
      kind: 'department',
      apiPrefix: `/api/organizations/${organizationId}/departments/${departmentId}`,
      route: `${appRoutes.organization}/${organizationId}/department/${departmentId}/roadmaps`,
    };
  }

  return {
    kind: 'organization',
    apiPrefix: `/api/organizations/${organizationId}`,
    route: `${appRoutes.organization}/${organizationId}/roadmaps`,
  };
}

export type RoadmapOwnerInfo = {
  name: string;
  /** may create and change roadmaps */
  canManage: boolean;
  /** a viewer of the project, or of one that is archived, who changes nothing in it */
  readOnly?: boolean;
  /** the features a project has turned off */
  disabledFeatures?: ProjectFeature[];
  /** the names of what the owner is in, for the page heading */
  organization?: { id: string; name: string };
  department?: { id: string; name: string };
  team?: { id: string; name: string };
};

/** the name of the owner of the roadmaps, and whether the signed in user manages them, as a global admin does */
export async function loadRoadmapOwner(
  xfetch: ApiClient,
  owner: RoadmapOwner,
  globalAdmin: boolean,
): Promise<RoadmapOwnerInfo> {
  const { data, meta } = await xfetch(owner.apiPrefix).then(res => res.json());

  switch (owner.kind) {
    case 'project':
      return {
        name: data.name,
        canManage: globalAdmin || meta?.role === 'ADMIN' || !!meta?.canManage,
        readOnly: (!globalAdmin && meta?.role === 'VIEWER') || !!data.archivedAt,
        disabledFeatures: meta?.disabledFeatures,
      };
    case 'team':
      return {
        name: data.team.name,
        canManage:
          globalAdmin ||
          data.organizationRole === 'ADMIN' ||
          data.departmentRole === 'ADMIN' ||
          data.teamRole === 'ADMIN',
        organization: data.organization,
        department: data.department,
      };
    case 'department':
      return {
        name: data.department.name,
        canManage: globalAdmin || data.organizationRole === 'ADMIN' || data.departmentRole === 'ADMIN',
        organization: data.organization,
      };
    default:
      return { name: data.organization.name, canManage: globalAdmin || data.role === 'ADMIN' };
  }
}

// the bar of an item is its status, of a release whether it is released
const categoryColor: Record<string, string> = {
  todo: 'bg-gray-400',
  in_progress: 'bg-blue-500',
  done: 'bg-green-500',
};

/** the page of what a roadmap item refers to, empty when the viewer can't open its project */
export function roadmapItemHref(item: RoadmapItem): string {
  if (item.restricted || !item.projectId) {
    return '';
  }

  return item.kind === 'release'
    ? `${appRoutes.projects}/${item.projectId}/releases/${item.releaseId}`
    : `${appRoutes.projects}/${item.projectId}/items/${item.itemId}`;
}

/**
 * what the timeline draws for the roadmap's items. Dates can be changed of those the viewer may change, when editable.
 * groupOf names the group of an item, when they are grouped.
 */
export function roadmapRows(
  items: RoadmapItem[],
  { editable = false, groupOf }: { editable?: boolean; groupOf?: (item: RoadmapItem) => string } = {},
): TimelineRow[] {
  return items.map(item => ({
    id: item.id,
    start: item.startDate,
    end: item.endDate,
    label: item.itemKey ? `${item.itemKey} ${item.title}` : item.title,
    href: roadmapItemHref(item),
    color:
      item.kind === 'release'
        ? item.releasedAt
          ? 'bg-green-500'
          : 'bg-violet-500'
        : (categoryColor[item.statusCategory] ?? categoryColor.todo),
    title: [item.startDate, item.endDate].filter(Boolean).join(' – '),
    editable: editable && item.canEdit && !item.restricted && !item.archived,
    group: groupOf?.(item),
    progress: progressOf(item),
    blockedBy: item.blockedBy,
    done: item.statusCategory === 'done',
  }));
}

/** the share of the work done under an item, 0 to 1, left out when there is none */
function progressOf(item: RoadmapItem): number | undefined {
  const counted = roadmapItemProgress(item);

  return counted ? counted.done / counted.total : undefined;
}
