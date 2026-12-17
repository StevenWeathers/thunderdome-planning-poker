import type { WorkItem } from '../../types/workitem';

export type TextField = 'storyPoints' | 'externalReferenceId' | 'externalReferenceLink';
export type DateField = 'startDate' | 'endDate';

/** the changes a new type makes: a parent only fits the level it was chosen for, so a type of another level drops it */
export const typeChange = (typeId: string, sameLevel: boolean): Record<string, unknown> =>
  sameLevel ? { typeId } : { typeId, parentId: '' };

/** a typed value is saved trimmed, and only when it differs from what is stored */
export function textChange(
  field: TextField,
  typed: string,
  item: Pick<WorkItem, TextField>,
): Record<string, unknown> | null {
  const value = typed.trim();

  return value === (item[field] ?? '') ? null : { [field]: value };
}

/** hours as typed: nothing for what isn't a valid number, 0 clears, and nothing when it is what is stored */
export function estimateChange(
  typed: string,
  valid: boolean,
  item: Pick<WorkItem, 'originalEstimateHours'>,
): Record<string, unknown> | null {
  if (!valid) {
    return null;
  }
  const hours = typed === '' ? 0 : Number(typed);

  return hours === (item.originalEstimateHours ?? 0) ? null : { originalEstimateHours: hours };
}

/** a date as typed, where a half typed one has no value yet and must not clear the saved one */
export function dateChange(
  field: DateField,
  typed: string,
  badInput: boolean,
  item: Pick<WorkItem, DateField>,
): Record<string, unknown> | null {
  if (badInput) {
    return null;
  }

  return typed === (item[field] ?? '') ? null : { [field]: typed };
}
