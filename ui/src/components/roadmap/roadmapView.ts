import type { RoadmapItem } from '../../types/roadmap';

export const roadmapGroupings = ['none', 'status', 'project', 'type', 'priority', 'assignee'] as const;
export type RoadmapGrouping = (typeof roadmapGroupings)[number];

export const roadmapDisplays = ['timeline', 'calendar', 'board', 'table'] as const;
export type RoadmapDisplay = (typeof roadmapDisplays)[number];

/** how a roadmap is looked at: what is shown, and how it is grouped. It is kept in the address, to share. */
export type RoadmapView = {
  /** text in the key or title, ignoring case */
  search: string;
  /** todo, in_progress or done, empty for all. Releases have no status, so a status leaves them out, except open, which
   * is whatever is not done: work items not done, and releases not yet released. */
  status: '' | 'todo' | 'in_progress' | 'done' | 'open';
  kind: '' | 'item' | 'release';
  /** a project's ID, empty for all. Restricted items are of no project the viewer knows. */
  projectId: string;
  /** a priority's name, or an assignee's, empty for all */
  priority: string;
  assignee: string;
  /** a label, empty for all */
  label: string;
  group: RoadmapGrouping;
  /** the timeline, a calendar of months, a board of now, next and later, or a table */
  display: RoadmapDisplay;
};

export const emptyRoadmapView = (): RoadmapView => ({
  search: '',
  status: '',
  kind: '',
  projectId: '',
  priority: '',
  assignee: '',
  label: '',
  group: 'none',
  display: 'timeline',
});

const statuses = ['todo', 'in_progress', 'done', 'open'];
const kinds = ['item', 'release'];

/** the view the address has, ignoring values that aren't ones */
export function roadmapViewFromAddress(search: string): RoadmapView {
  const query = new URLSearchParams(search);
  const status = query.get('status') ?? '';
  const kind = query.get('kind') ?? '';
  const group = query.get('group') ?? '';
  const display = query.get('display') ?? '';

  return {
    search: query.get('q') ?? '',
    status: statuses.includes(status) ? (status as RoadmapView['status']) : '',
    kind: kinds.includes(kind) ? (kind as RoadmapView['kind']) : '',
    projectId: query.get('projectId') ?? '',
    priority: query.get('priority') ?? '',
    assignee: query.get('assignee') ?? '',
    label: query.get('label') ?? '',
    group: (roadmapGroupings as readonly string[]).includes(group) ? (group as RoadmapGrouping) : 'none',
    display: (roadmapDisplays as readonly string[]).includes(display) ? (display as RoadmapDisplay) : 'timeline',
  };
}

/** the values of the view by the names the address gives them, empty for what is as it is by default */
const viewValues = (view: RoadmapView): Record<string, string> => ({
  q: view.search,
  status: view.status,
  kind: view.kind,
  projectId: view.projectId,
  priority: view.priority,
  assignee: view.assignee,
  label: view.label,
  group: view.group === 'none' ? '' : view.group,
  display: view.display === 'timeline' ? '' : view.display,
});

/** what a view sets, to save it: the values by the names of the address, those that aren't the default */
export function roadmapViewSettings(view: RoadmapView): Record<string, string> {
  return Object.fromEntries(Object.entries(viewValues(view)).filter(([, value]) => value.trim() !== ''));
}

/** the view that saved settings make, ignoring values that aren't ones */
export const roadmapViewFromSettings = (settings: Record<string, string>): RoadmapView =>
  roadmapViewFromAddress(new URLSearchParams(settings).toString());

/** puts the view in the address, keeping what else it says */
export function writeRoadmapViewToAddress(view: RoadmapView) {
  const url = new URL(window.location.href);
  const values = viewValues(view);
  for (const [name, value] of Object.entries(values)) {
    if (value === '') {
      url.searchParams.delete(name);
    } else {
      url.searchParams.set(name, value);
    }
  }
  const address = url.pathname + url.search + url.hash;
  if (address !== window.location.pathname + window.location.search + window.location.hash) {
    window.history.replaceState(window.history.state, '', address);
  }
}

export const isRoadmapViewFiltered = (view: RoadmapView) =>
  view.search.trim() !== '' ||
  view.status !== '' ||
  view.kind !== '' ||
  view.projectId !== '' ||
  view.priority !== '' ||
  view.assignee !== '' ||
  view.label !== '';

/** the items the view shows, in their order */
export function filterRoadmapItems(items: RoadmapItem[], view: RoadmapView): RoadmapItem[] {
  const text = view.search.trim().toLowerCase();

  return items.filter(
    item =>
      (text === '' || `${item.itemKey} ${item.title}`.toLowerCase().includes(text)) &&
      (view.kind === '' || item.kind === view.kind) &&
      (view.status === '' ||
        (view.status === 'open'
          ? item.kind === 'release'
            ? !item.releasedAt
            : item.statusCategory !== 'done'
          : item.statusCategory === view.status)) &&
      (view.projectId === '' || item.projectId === view.projectId) &&
      (view.priority === '' || item.priority?.name === view.priority) &&
      (view.assignee === '' || (item.assignees ?? []).includes(view.assignee)) &&
      (view.label === '' || (item.labels ?? []).includes(view.label)),
  );
}

/** the projects of the items that can be filtered by, by name */
export function roadmapProjects(items: RoadmapItem[]): { id: string; name: string }[] {
  const projects = new Map<string, string>();
  for (const item of items) {
    if (item.projectId && item.projectName) {
      projects.set(item.projectId, item.projectName);
    }
  }

  return [...projects].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name));
}

/** the priorities of the items, the most urgent first, and the people they are assigned to, by name */
export function roadmapPeopleAndPriorities(items: RoadmapItem[]): {
  priorities: string[];
  assignees: string[];
  labels: string[];
} {
  const levels = new Map<string, number>();
  const assignees = new Set<string>();
  const labels = new Set<string>();
  for (const item of items) {
    if (item.priority) {
      levels.set(
        item.priority.name,
        Math.min(levels.get(item.priority.name) ?? Infinity, item.priorityLevel ?? Infinity),
      );
    }
    for (const name of item.assignees ?? []) {
      assignees.add(name);
    }
    for (const name of item.labels ?? []) {
      labels.add(name);
    }
  }

  return {
    priorities: [...levels]
      .sort((a, b) => (a[1] === b[1] ? a[0].localeCompare(b[0]) : a[1] < b[1] ? -1 : 1))
      .map(([name]) => name),
    assignees: [...assignees].sort((a, b) => a.localeCompare(b)),
    labels: [...labels].sort((a, b) => a.localeCompare(b)),
  };
}

export type RoadmapGroupNames = {
  todo: string;
  in_progress: string;
  done: string;
  release: string;
  restricted: string;
  /** a work item with no priority, or nobody assigned */
  noPriority: string;
  unassigned: string;
  /** a work item with no known status or type */
  other: string;
};

const cmp = (a: number, b: number) => (a === b ? 0 : a < b ? -1 : 1);
const statusOrder = ['todo', 'in_progress', 'done'];

/** the name of the group an item is in under the grouping, empty when it isn't grouped */
export function roadmapGroupOf(item: RoadmapItem, grouping: RoadmapGrouping, names: RoadmapGroupNames): string {
  switch (grouping) {
    case 'status':
      return item.kind === 'release'
        ? names.release
        : (names[item.statusCategory as keyof RoadmapGroupNames] ?? names.other);
    case 'project':
      return item.restricted ? names.restricted : (item.projectName ?? names.other);
    case 'type':
      return item.kind === 'release'
        ? names.release
        : item.restricted
          ? names.restricted
          : (item.type?.name ?? names.other);
    case 'priority':
      return item.kind === 'release'
        ? names.release
        : item.restricted
          ? names.restricted
          : (item.priority?.name ?? names.noPriority);
    case 'assignee':
      return item.kind === 'release'
        ? names.release
        : item.restricted
          ? names.restricted
          : (item.assignees?.[0] ?? names.unassigned);
    default:
      return '';
  }
}

/** the items with those of a group together, groups in a steady order, items in theirs within it */
export function groupRoadmapItems(
  items: RoadmapItem[],
  grouping: RoadmapGrouping,
  names: RoadmapGroupNames,
): { name: string; items: RoadmapItem[] }[] {
  if (grouping === 'none') {
    return [{ name: '', items }];
  }

  const groups = new Map<string, RoadmapItem[]>();
  for (const item of items) {
    const name = roadmapGroupOf(item, grouping, names);
    groups.set(name, [...(groups.get(name) ?? []), item]);
  }
  const rank = (name: string) => {
    if (grouping === 'status') {
      const at = statusOrder.findIndex(category => names[category as keyof RoadmapGroupNames] === name);
      return at === -1 ? statusOrder.length : at;
    }

    if (grouping === 'priority') {
      // the most urgent first, then those with none
      const levels = (groups.get(name) ?? []).map(item => item.priorityLevel ?? Infinity);
      return Math.min(...levels);
    }

    return 0;
  };

  return [...groups]
    .map(([name, grouped]) => ({ name, items: grouped }))
    .sort((a, b) => cmp(rank(a.name), rank(b.name)) || a.name.localeCompare(b.name));
}

export const roadmapBuckets = ['now', 'next', 'later', 'done'] as const;
export type RoadmapBucket = (typeof roadmapBuckets)[number];

/** how many days ahead something starting is next, rather than later */
export const roadmapNextDays = 60;

/**
 * the bucket an item is in on the board, by its status and dates: done is done or released; now is under way,
 * started, or past its end; next starts within roadmapNextDays; the rest, undated included, is later
 */
export function roadmapBucketOf(item: RoadmapItem, today: string): RoadmapBucket {
  if (item.kind === 'release' ? Boolean(item.releasedAt) : item.statusCategory === 'done') {
    return 'done';
  }
  const start = item.startDate || item.endDate;
  if (
    item.statusCategory === 'in_progress' ||
    (start !== '' && start <= today) ||
    (item.endDate && item.endDate < today)
  ) {
    return 'now';
  }
  const limit = new Date(`${today}T00:00:00Z`);
  limit.setUTCDate(limit.getUTCDate() + roadmapNextDays);

  return start !== '' && start <= limit.toISOString().slice(0, 10) ? 'next' : 'later';
}
