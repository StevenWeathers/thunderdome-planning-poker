import { loadLabelColors } from './labelColors';
import { featureEnabled } from '../project/projectFeatures';
import type { ApiClient } from '../../types/apiclient';
import type { ProjectMeta } from '../../types/project';
import type { Release } from '../../types/release';
import type { Sprint } from '../../types/sprint';
import type { ItemAssignee, ItemLookups, ItemWorkflow, LinkedItem } from '../../types/workitem';

export type ProjectItemContext = {
  projectName: string;
  meta: Partial<ProjectMeta>;
  lookups: ItemLookups;
  /** the rules for moving items between statuses, none when the project has no workflow */
  workflows: ItemWorkflow[];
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
  // a missing workflow only means every move is offered, the server still checks
  const workflow = async (): Promise<ItemWorkflow[]> => {
    try {
      const result = await xfetch(`${projectPrefix}/item-workflow`).then(res => res.json());

      return Array.isArray(result?.data) ? result.data : [];
    } catch {
      return [];
    }
  };
  // only colors the labels, so the pages don't wait for it
  void loadLabelColors(xfetch, projectPrefix);
  const [project, options, workflows, users, labels, releases, sprints] = await Promise.all([
    data(''),
    data('/item-options'),
    workflow(),
    data('/assignable-users'),
    data('/item-labels'),
    data('/releases'),
    data('/sprints'),
  ]);

  const meta: Partial<ProjectMeta> = project.meta ?? {};

  return {
    projectName: project.data.name,
    meta,
    lookups: options.data,
    workflows,
    users: users.data,
    labels: labels.data,
    releases: featureEnabled(meta.disabledFeatures, 'releases') ? releases.data : [],
    sprints: featureEnabled(meta.disabledFeatures, 'sprints') ? sprints.data : [],
  };
}

/** the unfinished items that block each of the project's blocked items, by item ID */
export async function loadItemBlockers(
  xfetch: ApiClient,
  projectPrefix: string,
): Promise<Record<string, LinkedItem[]>> {
  const result = await xfetch(`${projectPrefix}/item-blockers`).then(res => res.json());

  return result.data ?? {};
}
