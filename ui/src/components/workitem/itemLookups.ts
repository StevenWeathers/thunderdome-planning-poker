import type { TranslationFunctions } from '../../i18n/i18n-types';
import { customFieldRefName } from './customFields';
import { askDefinitionOverride } from './definitionOverride';
import type {
  CustomField,
  ItemCategory,
  ItemLookup,
  ItemLookupKind,
  ItemProgress,
  ItemWorkflow,
  ItemWorkflowField,
} from '../../types/workitem';

export const ITEM_LOOKUP_NAME_MAX_LENGTH = 50;

// written out in full so Tailwind keeps the classes
export const itemColorClasses: Record<string, string> = {
  red: 'bg-red-500',
  orange: 'bg-orange-500',
  amber: 'bg-amber-500',
  yellow: 'bg-yellow-400',
  lime: 'bg-lime-500',
  green: 'bg-green-500',
  emerald: 'bg-emerald-500',
  teal: 'bg-teal-500',
  cyan: 'bg-cyan-500',
  sky: 'bg-sky-500',
  blue: 'bg-blue-500',
  indigo: 'bg-indigo-500',
  violet: 'bg-violet-500',
  purple: 'bg-purple-500',
  fuchsia: 'bg-fuchsia-500',
  pink: 'bg-pink-500',
  rose: 'bg-rose-500',
};

export const itemColors = Object.keys(itemColorClasses);

export function itemColorName(color: string, LL: TranslationFunctions): string {
  const names: Record<string, () => string> = {
    red: LL.colorRed,
    orange: LL.colorOrange,
    amber: LL.colorAmber,
    yellow: LL.colorYellow,
    lime: LL.colorLime,
    green: LL.colorGreen,
    emerald: LL.colorEmerald,
    teal: LL.colorTeal,
    cyan: LL.colorCyan,
    sky: LL.colorSky,
    blue: LL.colorBlue,
    indigo: LL.colorIndigo,
    violet: LL.colorViolet,
    purple: LL.colorPurple,
    fuchsia: LL.colorFuchsia,
    pink: LL.colorPink,
    rose: LL.colorRose,
  };

  return names[color]?.() ?? color;
}

/** global entries are translated, custom ones keep the name they were given */
export function itemLookupName(entry: ItemLookup, kind: ItemLookupKind, LL: TranslationFunctions): string {
  if (!entry.isGlobal) {
    return entry.name;
  }

  const names: Record<ItemLookupKind, Record<string, () => string>> = {
    types: {
      epic: LL.workItemTypeEpic,
      story: LL.workItemTypeStory,
      spike: LL.workItemTypeSpike,
      bug: LL.workItemTypeBug,
      task: LL.workItemTypeTask,
      'sub-task': LL.workItemTypeSubTask,
      requirement: LL.workItemTypeRequirement,
      incident: LL.workItemTypeIncident,
      pitch: LL.workItemTypePitch,
    },
    statuses: {
      'not-started': LL.workItemStatusNotStarted,
      backlog: LL.workItemStatusBacklog,
      'to-do': LL.workItemStatusToDo,
      'in-progress': LL.workItemStatusInProgress,
      'in-review': LL.workItemStatusInReview,
      blocked: LL.workItemStatusBlocked,
      done: LL.workItemStatusDone,
      completed: LL.workItemStatusCompleted,
      canceled: LL.workItemStatusCanceled,
      'wont-do': LL.workItemStatusWontDo,
      duplicate: LL.workItemStatusDuplicate,
      draft: LL.workItemStatusDraft,
      approved: LL.workItemStatusApproved,
      implemented: LL.workItemStatusImplemented,
      verified: LL.workItemStatusVerified,
      investigating: LL.workItemStatusInvestigating,
      mitigated: LL.workItemStatusMitigated,
      resolved: LL.workItemStatusResolved,
    },
    priorities: {
      lowest: LL.workItemPriorityLowest,
      low: LL.workItemPriorityLow,
      medium: LL.workItemPriorityMedium,
      high: LL.workItemPriorityHigh,
      highest: LL.workItemPriorityHighest,
      urgent: LL.workItemPriorityUrgent,
      blocker: LL.workItemPriorityBlocker,
    },
  };

  return names[kind][entry.key]?.() ?? entry.name;
}

export const itemCategories: ItemCategory[] = ['todo', 'in_progress', 'done'];

export function itemCategoryName(category: ItemCategory, LL: TranslationFunctions): string {
  const names: Record<ItemCategory, () => string> = {
    todo: LL.workItemStatusToDo,
    in_progress: LL.workItemStatusInProgress,
    done: LL.workItemStatusDone,
  };

  return names[category]();
}

/** the code of the error an xfetch rejection carries */
export async function apiErrorCode(error: any): Promise<string> {
  const body = await error?.[1]?.json?.().catch(() => null);

  return body?.error ?? '';
}

/** how many of the items counted are in the category, whether or not they have been loaded */
export function categoryCount(progress: ItemProgress, category: (typeof itemCategories)[number]): number {
  return { todo: progress.toDo, in_progress: progress.inProgress, done: progress.done }[category];
}

/** the fields a workflow can require, in the order they are listed */
export const workflowFields: ItemWorkflowField[] = [
  'assignee',
  'storyPoints',
  'priority',
  'description',
  'labels',
  'startDate',
  'endDate',
  'acceptanceCriteria',
];

export function workflowFieldName(
  field: ItemWorkflowField,
  LL: TranslationFunctions,
  customFields: CustomField[] = [],
): string {
  if (field.startsWith('cf.')) {
    return customFieldRefName(field, LL, customFields);
  }
  const names: Record<(typeof workflowFields)[number], () => string> = {
    assignee: LL.workItemAssignees,
    storyPoints: LL.workItemStoryPoints,
    priority: LL.workItemPriority,
    description: LL.description,
    labels: LL.workItemLabels,
    startDate: LL.workItemStartDate,
    endDate: LL.workItemEndDate,
    acceptanceCriteria: LL.workItemWorkflowAcceptanceCriteria,
  };

  return names[field as (typeof workflowFields)[number]]();
}

/** whether the workflow of the item's type lets it move between the statuses, staying put is always allowed */
export function canMoveStatus(
  workflows: ItemWorkflow[],
  typeId: string,
  fromStatusId: string | null,
  toStatusId: string,
): boolean {
  if (!fromStatusId || fromStatusId === toStatusId) {
    return true;
  }
  const leaving = workflows
    .find(workflow => workflow.typeId === typeId)
    ?.transitions.filter(t => t.fromStatusId === fromStatusId);

  return !leaving?.length || leaving.some(t => t.toStatusId === toStatusId);
}

/** what to tell the person about a rejected move or save under a workflow, empty for other errors */
export function workflowErrorMessage(code: string, LL: TranslationFunctions): string {
  if (code === 'ITEM_TRANSITION_NOT_ALLOWED') {
    return LL.workItemTransitionNotAllowed();
  }
  const unmet = parseDefinitionUnmet(code);
  if (unmet) {
    const message = definitionUnmetText(unmet, LL);

    return unmet.mode === 'block' ? LL.definitionBlocked({ message }) : message;
  }
  if (code === 'ITEM_LOCKED') {
    return LL.workItemInUse();
  }
  const full = /^BOARD_COLUMN_FULL:(\d+):(.*)$/s.exec(code);
  if (full) {
    return LL.workItemBoardColumnFull({ limit: Number(full[1]), board: full[2] });
  }
  if (code.startsWith('ITEM_FIELDS_REQUIRED:')) {
    const required = code.slice('ITEM_FIELDS_REQUIRED:'.length).split(',');
    const fields = required
      .filter(field => field !== 'acceptanceCriteria')
      .filter(field => workflowFields.includes(field as ItemWorkflowField) || field.startsWith('cf.'))
      .map(field => workflowFieldName(field as ItemWorkflowField, LL));
    // the criteria are met rather than filled in
    const messages = [
      ...(fields.length ? [LL.workItemFieldsRequired({ fields: fields.join(', ') })] : []),
      ...(required.includes('acceptanceCriteria') ? [LL.workItemAcceptanceRequired()] : []),
    ];

    return messages.join(' ');
  }

  return '';
}

export type DefinitionUnmet = { kind: 'done' | 'ready'; mode: 'warn' | 'block'; count: number };

/** reads the error of a move that leaves criteria of a definition unticked, null for other errors */
export function parseDefinitionUnmet(code: string): DefinitionUnmet | null {
  const match = /^ITEM_DEFINITION_UNMET:(done|ready):(warn|block):(\d+)$/.exec(code);

  return match
    ? { kind: match[1] as 'done' | 'ready', mode: match[2] as 'warn' | 'block', count: Number(match[3]) }
    : null;
}

function definitionUnmetText(unmet: DefinitionUnmet, LL: TranslationFunctions): string {
  return unmet.kind === 'done'
    ? LL.definitionUnmetDone({ count: unmet.count })
    : LL.definitionUnmetReady({ count: unmet.count });
}

/** the header that asks the server to go past the criteria left unticked, which only a project admin can for a block */
export const definitionOverrideHeaders = { 'X-Definition-Override': 'true' };

/** asks whether to try again going past the unticked criteria: an admin is needed to override a block */
export async function confirmDefinitionOverride(
  code: string,
  isAdmin: boolean,
  LL: TranslationFunctions,
): Promise<boolean> {
  const unmet = parseDefinitionUnmet(code);
  if (!unmet || (unmet.mode === 'block' && !isAdmin)) {
    return false;
  }

  return askDefinitionOverride(definitionUnmetText(unmet, LL), unmet.mode);
}

/** sends a change, and sends it again going past the unticked criteria of a definition if the person confirms */
export async function sendWithDefinitionOverride(
  send: (headers?: Record<string, string>) => Promise<Response>,
  isAdmin: boolean,
  LL: TranslationFunctions,
): Promise<Response> {
  try {
    return await send();
  } catch (error: any) {
    const response = error?.[1];
    // read from a copy, so the error can still be read by whoever gets it
    const code = response?.clone ? await apiErrorCode([error[0], response.clone()]) : '';
    if (await confirmDefinitionOverride(code, isAdmin, LL)) {
      return send(definitionOverrideHeaders);
    }
    throw error;
  }
}
