import { apiErrorCode } from './itemLookups';
import type { ApiClient } from '../../types/apiclient';
import type { ProjectMeta } from '../../types/project';
import type { ItemAssignee, ItemLookups } from '../../types/workitem';

export type ProjectItemContext = {
  projectName: string;
  meta: Partial<ProjectMeta>;
  lookups: ItemLookups;
  users: ItemAssignee[];
};

export const emptyLookups = (): ItemLookups => ({ types: [], statuses: [], priorities: [] });

/** what the work item pages need to know about their project */
export async function loadProjectItemContext(xfetch: ApiClient, projectPrefix: string): Promise<ProjectItemContext> {
  const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());
  const [project, options, users] = await Promise.all([data(''), data('/item-options'), data('/assignable-users')]);

  return {
    projectName: project.data.name,
    meta: project.meta ?? {},
    lookups: options.data,
    users: users.data,
  };
}

/** whether loading failed for want of a subscription */
export async function needsSubscription(error: any): Promise<boolean> {
  return (await apiErrorCode(error)).includes('SUBSCRIPTION_REQUIRED');
}
