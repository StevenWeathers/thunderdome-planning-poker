import { roadmapOwner, type RoadmapOwnerIds, type RoadmapOwnerKind } from '../roadmap/roadmapScope';

import type { ApiClient } from '../../types/apiclient';

export type WikiOwner = {
  kind: RoadmapOwnerKind;
  /** the API path of the owner, its wiki is under it */
  apiPrefix: string;
  /** the address of the owner's wiki */
  basePath: string;
  /**
   * the API path that images are uploaded to and read from. A page keeps the address of its images, so a team's is the
   * one that still works when the team moves to another department.
   */
  imagePrefix: string;
};

/** where an owner's wiki is, from the IDs the route gives. The narrowest owner named is the one. */
export function wikiOwner(ids: RoadmapOwnerIds): WikiOwner {
  // owners and their addresses are those of roadmaps
  const { kind, apiPrefix, route } = roadmapOwner(ids);

  return {
    kind,
    apiPrefix,
    basePath: route.replace(/roadmaps$/, 'wiki'),
    imagePrefix: kind === 'team' ? `/api/teams/${ids.teamId}` : apiPrefix,
  };
}

export type WikiOwnerInfo = {
  name: string;
  canWrite: boolean;
  /** admins may delete pages others made */
  isAdmin: boolean;
  /** whether the owner has a subscription, which its paid features need */
  subscribed: boolean;
};

/** the name of a team, department or organization, and what the signed in user may do with its wiki */
export async function loadWikiOwner(xfetch: ApiClient, owner: WikiOwner, globalAdmin: boolean): Promise<WikiOwnerInfo> {
  const { data } = await xfetch(owner.apiPrefix).then(res => res.json());

  // admins of what the owner is in are its admins too, otherwise the nearest of the user's roles applies
  let name: string;
  let roles: (string | undefined)[];
  let subscribed: boolean;
  if (owner.kind === 'team') {
    name = data.team.name;
    subscribed = !!(data.team.subscribed || data.organization?.subscribed);
    roles = [data.teamRole, data.departmentRole, data.organizationRole];
  } else if (owner.kind === 'department') {
    name = data.department.name;
    subscribed = !!data.organization?.subscribed;
    roles = [data.departmentRole, data.organizationRole];
  } else {
    name = data.organization.name;
    subscribed = !!data.organization.subscribed;
    roles = [data.role];
  }
  const isAdmin = globalAdmin || roles.includes('ADMIN');

  return { name, isAdmin, subscribed, canWrite: isAdmin || roles.find(Boolean) !== 'VIEWER' };
}
