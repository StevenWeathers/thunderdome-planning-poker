import { apiErrorCode } from './itemLookups';
import type { ApiClient } from '../../types/apiclient';
import type { ProjectMeta } from '../../types/project';
import type { Release } from '../../types/release';
import type { Sprint } from '../../types/sprint';
import type { ItemAssignee, ItemLookups } from '../../types/workitem';

export type ProjectItemContext = {
  projectName: string;
  meta: Partial<ProjectMeta>;
  lookups: ItemLookups;
  users: ItemAssignee[];
  /** the labels already used */
  labels: string[];
  releases: Release[];
  sprints: Sprint[];
};

export const emptyLookups = (): ItemLookups => ({ types: [], statuses: [], priorities: [] });

/** what the work item pages need to know about their project */
export async function loadProjectItemContext(xfetch: ApiClient, projectPrefix: string): Promise<ProjectItemContext> {
  const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());
  const [project, options, users, labels, releases, sprints] = await Promise.all([
    data(''),
    data('/item-options'),
    data('/assignable-users'),
    data('/item-labels'),
    data('/releases'),
    data('/sprints'),
  ]);

  return {
    projectName: project.data.name,
    meta: project.meta ?? {},
    lookups: options.data,
    users: users.data,
    labels: labels.data,
    releases: releases.data,
    sprints: sprints.data,
  };
}

/** which of the project's items are blocked */
export async function loadBlockedItems(xfetch: ApiClient, projectPrefix: string): Promise<Set<string>> {
  const result = await xfetch(`${projectPrefix}/blocked-items`).then(res => res.json());

  return new Set<string>(result.data);
}

/** whether loading failed for want of a subscription */
export async function needsSubscription(error: any): Promise<boolean> {
  return (await apiErrorCode(error)).includes('SUBSCRIPTION_REQUIRED');
}
