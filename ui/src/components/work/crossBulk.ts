import { apiErrorCode } from '../workitem/itemLookups';
import { emptyLookups } from '../workitem/projectItems';

import type { ApiClient } from '../../types/apiclient';
import type { CrossItem, ItemAssignee, ItemLookup, ItemLookups } from '../../types/workitem';

/** the most items one request changes, as the server allows */
const bulkMaxItems = 500;

/** what a project offers for its items, lookups are null when they couldn't be read */
export type CrossProject = { lookups: ItemLookups | null; users: ItemAssignee[] };

/** the changes to make, left out to keep what each item has. Types, statuses and priorities are given by name. */
export type CrossChange = {
  status?: string;
  type?: string;
  /** empty takes the priority off */
  priority?: string;
  assigneeIds?: string[];
  startDate?: string;
  endDate?: string;
  addLabels?: string[];
  removeLabels?: string[];
};

export type Named = 'status' | 'type' | 'priority';

const named: [Named, keyof ItemLookups, string][] = [
  ['status', 'statuses', 'statusId'],
  ['type', 'types', 'typeId'],
  ['priority', 'priorities', 'priorityId'],
];

/** items of one project that were not changed, and why */
export type CrossFailure = {
  projectId: string;
  projectName: string;
  itemKeys: string[];
  /** what the project has nothing of that name for */
  missing?: Named;
  /** the server's error, empty when there is none */
  code: string;
};

export type CrossResult = { changed: number; failures: CrossFailure[] };

function byProject(items: CrossItem[]): CrossItem[][] {
  const projects = new Map<string, CrossItem[]>();
  for (const item of items) {
    projects.set(item.projectId, [...(projects.get(item.projectId) ?? []), item]);
  }

  return [...projects.values()];
}

/** what the projects of the items offer, by project ID */
export async function loadCrossProjects(xfetch: ApiClient, items: CrossItem[]): Promise<Record<string, CrossProject>> {
  const data = (path: string) =>
    xfetch(path)
      .then(res => res.json())
      .then(result => result.data);
  const loaded = await Promise.all(
    byProject(items).map(async ([{ projectId }]) => {
      const prefix = `/api/projects/${projectId}`;
      const [lookups, users] = await Promise.all([
        data(`${prefix}/item-options`).catch(() => null),
        data(`${prefix}/assignable-users`).catch(() => []),
      ]);

      return [projectId, { lookups, users: users ?? [] }] as const;
    }),
  );

  return Object.fromEntries(loaded);
}

// as the query compares names: standard entries are named in_progress and sub-task but shown as In progress and Sub-task
const lookupWord = (name: string) => name.trim().toLowerCase().replace(/[ -]/g, '_');
const same = (a: string, b: string) => lookupWord(a) === lookupWord(b);

// by name or key, as the query matches them
const findEntry = (entries: ItemLookup[], name: string) =>
  entries.filter(entry => !entry.hidden).find(entry => same(entry.name, name) || same(entry.key, name));

/** the entries of a kind the projects have between them, one for each name */
export function lookupChoices(projects: Record<string, CrossProject>, kind: keyof ItemLookups): ItemLookup[] {
  const choices = new Map<string, ItemLookup>();
  for (const { lookups } of Object.values(projects)) {
    for (const entry of (lookups ?? emptyLookups())[kind]) {
      const key = lookupWord(entry.name);
      if (!entry.hidden && !choices.has(key)) choices.set(key, entry);
    }
  }

  return [...choices.values()];
}

// errors that are about the project or the request as a whole, which trying item by item would only repeat
const wholeProject = (status: number, code: string) =>
  status === 403 || status >= 500 || code === 'PROJECT_ARCHIVED' || code === 'ITEM_ASSIGNEE_INVALID';

/**
 * Makes the changes project by project, each by that project's own rules. What can't be changed is reported and holds
 * back nothing else.
 */
export async function applyCrossChange(
  xfetch: ApiClient,
  items: CrossItem[],
  projects: Record<string, CrossProject>,
  change: CrossChange,
): Promise<CrossResult> {
  const result: CrossResult = { changed: 0, failures: [] };

  const fail = (failed: CrossItem[], code: string, missing?: Named) => {
    const { projectId, projectName } = failed[0];
    const known = result.failures.find(f => f.projectId === projectId && f.code === code && f.missing === missing);
    const itemKeys = failed.map(item => item.itemKey);
    if (known) known.itemKeys.push(...itemKeys);
    else result.failures.push({ projectId, projectName, itemKeys, code, ...(missing ? { missing } : {}) });
  };

  for (const projectItems of byProject(items)) {
    const { projectId } = projectItems[0];
    const { status, type, priority, ...rest } = change;
    const names = { status, type, priority };
    const body: Record<string, unknown> = {};
    const lookups = projects[projectId]?.lookups;
    let missing: Named | undefined;
    let unread = false;
    for (const [field, kind, idField] of named) {
      const name = names[field];
      if (name === undefined) continue;
      if (name === '') {
        body[idField] = '';
      } else if (!lookups) {
        unread = true;
      } else {
        const entry = findEntry(lookups[kind], name);
        if (entry) body[idField] = entry.id;
        else missing ??= field;
      }
    }
    if (unread || missing) {
      fail(projectItems, '', missing);
      continue;
    }

    const send = async (chosen: CrossItem[]): Promise<{ status: number; code: string } | null> => {
      try {
        await xfetch(`/api/projects/${projectId}/item-bulk`, {
          method: 'PUT',
          body: { itemIds: chosen.map(item => item.id), ...body, ...rest },
        });
        result.changed += chosen.length;
        return null;
      } catch (error: unknown) {
        const response = (error as [unknown, Response?] | undefined)?.[1];
        return { status: response?.status ?? 500, code: await apiErrorCode(error) };
      }
    };

    for (let start = 0; start < projectItems.length; start += bulkMaxItems) {
      const chunk = projectItems.slice(start, start + bulkMaxItems);
      const rejected = await send(chunk);
      if (!rejected) continue;
      if (chunk.length === 1 || wholeProject(rejected.status, rejected.code)) {
        fail(chunk, rejected.code);
        continue;
      }
      // all or none were changed, so each is tried alone to find those that can't be
      for (const item of chunk) {
        const alone = await send([item]);
        if (alone) fail([item], alone.code);
      }
    }
  }

  return result;
}
