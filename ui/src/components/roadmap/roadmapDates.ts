import type { ApiClient } from '../../types/apiclient';
import type { RoadmapItem } from '../../types/roadmap';

/**
 * saves the dates of what is on a roadmap in its project: a work item's start and end, a release's start and target.
 * Either may be empty. A release is replaced as a whole, so it is read first to keep its name and description.
 */
export async function saveRoadmapItemDates(xfetch: ApiClient, item: RoadmapItem, start: string, end: string) {
  if (item.restricted || !item.projectId) {
    throw new Error('the project is not open to the viewer');
  }
  const projectPrefix = `/api/projects/${item.projectId}`;

  if (item.kind === 'release') {
    const { data } = await xfetch(`${projectPrefix}/releases/${item.releaseId}`).then(res => res.json());

    return xfetch(`${projectPrefix}/releases/${item.releaseId}`, {
      method: 'PUT',
      body: { name: data.name, description: data.description, startDate: start, targetDate: end },
    });
  }

  return xfetch(`${projectPrefix}/items/${item.itemId}`, { method: 'PATCH', body: { startDate: start, endDate: end } });
}
