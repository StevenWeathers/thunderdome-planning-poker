import { cooldownSprint } from '../sprint/cooldown';
import type { CustomFieldValue, DebtRating, ItemTemplate } from '../../types/workitem';

type Entry = { id: string };
type Type = Entry & { isRequirement?: boolean; isIncident?: boolean };
type Status = Entry & { isGlobal?: boolean; key?: string };

/** the status a new item of the type starts with: draft for a requirement, investigating for an incident */
const sprintChange = (value: string) =>
  cooldownSprint(value) ? { cooldownSprintId: cooldownSprint(value) } : { sprintId: value };

export function defaultStatusFor(type: Type | undefined, statuses: Status[]): string {
  const start = type?.isRequirement ? 'draft' : type?.isIncident ? 'investigating' : '';
  const first = start ? statuses.find(entry => entry.isGlobal && entry.key === start) : undefined;

  return (first ?? statuses[0])?.id ?? '';
}

/** what a template fills in, the fields it says nothing of are left out */
export type TemplateFill = {
  title: string;
  typeId?: string;
  priorityId?: string;
  storyPoints?: string;
  labels?: string[];
  customValues?: Record<string, CustomFieldValue>;
  description?: string;
};

/**
 * What choosing a template changes. A prefix of the template chosen before gives way to this one, a type, priority or
 * custom field the project doesn't offer is skipped as it would only be refused, and labels are added without
 * repeating one already there.
 */
export function mergeTemplate(
  chosen: ItemTemplate,
  previous: Pick<ItemTemplate, 'titlePrefix'> | undefined,
  now: {
    title: string;
    typeId: string;
    labels: string[];
    types: Entry[];
    priorities: Entry[];
    /** the fields asked for an item of the type, which the template's own type may change */
    customFieldIdsFor: (typeId: string) => string[];
  },
): TemplateFill {
  const typed =
    previous && now.title.startsWith(previous.titlePrefix) ? now.title.slice(previous.titlePrefix.length) : now.title;
  const fill: TemplateFill = { title: chosen.titlePrefix + typed };
  if (chosen.typeId && chosen.typeId !== now.typeId && now.types.some(entry => entry.id === chosen.typeId)) {
    fill.typeId = chosen.typeId;
  }
  if (chosen.priorityId && now.priorities.some(entry => entry.id === chosen.priorityId)) {
    fill.priorityId = chosen.priorityId;
  }
  if (chosen.storyPoints) {
    fill.storyPoints = chosen.storyPoints;
  }
  if (chosen.labels.length) {
    const known = new Set(now.labels.map(label => label.toLowerCase()));
    fill.labels = [...now.labels, ...chosen.labels.filter(label => !known.has(label.toLowerCase()))];
  }
  const asked = now.customFieldIdsFor(fill.typeId ?? now.typeId);
  const preset = Object.entries(chosen.customFields ?? {}).filter(([id]) => asked.includes(id));
  if (preset.length) {
    fill.customValues = Object.fromEntries(preset);
  }
  if (chosen.description) {
    fill.description = chosen.description;
  }

  return fill;
}

export type CreateForm = {
  title: string;
  typeId: string;
  statusId: string;
  priorityId: string;
  parentId: string;
  description: string;
  storyPoints: string;
  originalEstimate: string;
  techDebt: boolean;
  debtImpact: DebtRating;
  debtEffort: DebtRating;
  startDate: string;
  endDate: string;
  externalReferenceId: string;
  externalReferenceLink: string;
  assigneeIds: string[];
  labels: string[];
  reporterId: string;
  customValues: Record<string, CustomFieldValue>;
  templateId: string;
  /** null leaves it to the server, which keeps or inherits it */
  releaseId: string | null;
  sprintId: string | null;
};

/** the request that creates the item, leaving out what only counts when chosen */
export const buildCreateBody = (form: CreateForm) => ({
  title: form.title,
  typeId: form.typeId,
  statusId: form.statusId,
  priorityId: form.priorityId,
  parentId: form.parentId,
  description: form.description,
  storyPoints: form.storyPoints,
  originalEstimateHours: form.originalEstimate === '' ? 0 : Number(form.originalEstimate),
  ...(form.techDebt ? { techDebt: form.techDebt, debtImpact: form.debtImpact, debtEffort: form.debtEffort } : {}),
  startDate: form.startDate,
  endDate: form.endDate,
  externalReferenceId: form.externalReferenceId,
  externalReferenceLink: form.externalReferenceLink,
  assigneeIds: form.assigneeIds,
  labels: form.labels,
  reporterId: form.reporterId,
  ...(Object.keys(form.customValues).length ? { customFields: form.customValues } : {}),
  ...(form.templateId ? { templateId: form.templateId } : {}),
  ...(form.releaseId === null ? {} : { releaseId: form.releaseId }),
  ...(form.sprintId === null ? {} : sprintChange(form.sprintId)),
});
