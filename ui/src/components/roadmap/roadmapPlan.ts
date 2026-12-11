import type { RoadmapItem } from '../../types/roadmap';
import { csvCell } from '../report/timesheet';

export type Counted = { done: number; total: number };

/** how much of the work under an epic, or in a release, is done; null for other work items, and when there is none */
export function roadmapItemProgress(item: RoadmapItem): Counted | null {
  if (!item.progress) {
    return null;
  }
  const total = item.progress.toDo + item.progress.inProgress + item.progress.done;

  return total === 0 ? null : { done: item.progress.done, total };
}

/**
 * how many of the roadmap's work items are done. Releases are left out, their work counts on its own, as is work
 * closed without being delivered.
 */
export function roadmapProgress(items: RoadmapItem[]): Counted {
  const counted = items.filter(item => item.kind === 'item' && !item.archived && !item.notDelivered);

  return { done: counted.filter(item => item.statusCategory === 'done').length, total: counted.length };
}

/**
 * the work items that block each one and are to end after it starts, by the item's ID. Work that is done is no
 * problem, and neither is any with a date missing.
 */
export function blockerConflicts(items: RoadmapItem[]): Map<string, RoadmapItem[]> {
  const byId = new Map(items.map(item => [item.id, item]));
  const conflicts = new Map<string, RoadmapItem[]>();

  for (const item of items) {
    const late = (item.blockedBy ?? [])
      .map(id => byId.get(id))
      .filter(
        (blocker): blocker is RoadmapItem =>
          !!blocker &&
          blocker.statusCategory !== 'done' &&
          !!item.startDate &&
          !!(blocker.endDate || blocker.startDate) &&
          (blocker.endDate || blocker.startDate) > item.startDate,
      );
    if (late.length) {
      conflicts.set(item.id, late);
    }
  }

  return conflicts;
}

export type RoadmapCsvLabels = {
  key: string;
  title: string;
  type: string;
  release: string;
  project: string;
  status: string;
  start: string;
  end: string;
  progress: string;
  blockedBy: string;
  /** the names of the status categories, by category */
  categories: Record<string, string>;
};

/**
 * one line for each item, as the viewer is given it, so the work of projects they can't open has only its key, title,
 * dates and status. Spreadsheets get the progress as done of total, and what blocks it as keys.
 */
export function roadmapCsv(items: RoadmapItem[], labels: RoadmapCsvLabels): string {
  const byId = new Map(items.map(item => [item.id, item]));
  const lines = [
    [
      labels.key,
      labels.title,
      labels.type,
      labels.project,
      labels.status,
      labels.start,
      labels.end,
      labels.progress,
      labels.blockedBy,
    ]
      .map(csvCell)
      .join(','),
  ];

  for (const item of items) {
    const counted = roadmapItemProgress(item);
    lines.push(
      [
        item.itemKey,
        item.title,
        item.kind === 'release' ? labels.release : (item.type?.name ?? ''),
        item.projectName ?? '',
        item.kind === 'release' ? '' : (item.status?.name ?? labels.categories[item.statusCategory] ?? ''),
        item.startDate,
        item.endDate,
        counted ? `${counted.done}/${counted.total}` : '',
        (item.blockedBy ?? [])
          .map(id => byId.get(id))
          .filter((blocker): blocker is RoadmapItem => !!blocker)
          .map(blocker => blocker.itemKey || blocker.title)
          .join(' '),
      ]
        .map(csvCell)
        .join(','),
    );
  }

  return lines.join('\r\n') + '\r\n';
}

/** the most projects a roadmap listens to for changes, as each takes a connection */
export const roadmapLiveProjectsMax = 10;

/** the projects whose changes a roadmap follows, with the one that owns it, by ID */
export function roadmapLiveProjects(items: RoadmapItem[], ownProjectId = ''): string[] {
  const ids = new Set<string>(ownProjectId ? [ownProjectId] : []);
  for (const item of items) {
    if (item.projectId) {
      ids.add(item.projectId);
    }
  }

  return [...ids].sort().slice(0, roadmapLiveProjectsMax);
}

/**
 * the order of all the roadmap item IDs once one is moved past its neighbour in what is shown, or null when it is
 * first or last there. What is hidden by a filter keeps its place.
 */
export function moveRoadmapItem(
  items: RoadmapItem[],
  shown: RoadmapItem[],
  id: string,
  direction: -1 | 1,
): string[] | null {
  const at = shown.findIndex(item => item.id === id);
  const neighbour = shown[at + direction];
  if (at === -1 || !neighbour) {
    return null;
  }

  const order = items.map(item => item.id);
  const from = order.indexOf(id);
  const to = order.indexOf(neighbour.id);
  [order[from], order[to]] = [order[to], order[from]];

  return order;
}
