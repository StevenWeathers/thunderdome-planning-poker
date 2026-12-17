import { isFieldSwimlane } from './boardView';
import { customFieldDisplay } from './customFields';
import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { BoardSwimlane, CustomField, WorkItem } from '../../types/workitem';

/** a row of the board: the cards of one assignee or epic, or all of them */
export type Lane = { key: string; name: string; items: WorkItem[] };

/** the names of the rows that hold what the others don't */
export type LaneNames = {
  unassigned: string;
  noEpic: string;
  noField: (name: string) => string;
  yes: string;
};

const single = (items: WorkItem[]): Lane[] => [{ key: '', name: '', items }];

/**
 * The rows of a board by a choice or checkbox field: a row for each choice in the order the field lists them, and
 * one for the cards that have none. A choice nobody has takes no room.
 */
export function fieldLanes(fieldId: string, items: WorkItem[], customFields: CustomField[], names: LaneNames): Lane[] {
  const field = customFields.find(entry => entry.id === fieldId);
  if (!field) {
    return single(items);
  }
  const choices = field.type === 'checkbox' ? ['true'] : field.options;
  const groups = new Map<string, Lane>();
  for (const choice of choices) {
    groups.set(choice, { key: choice, name: field.type === 'checkbox' ? names.yes : choice, items: [] });
  }
  const none: Lane = { key: 'none', name: names.noField(field.name), items: [] };
  for (const item of items) {
    const value = item.customFields?.[fieldId];
    const lane = value === undefined || value === null ? undefined : groups.get(String(value));
    (lane ?? none).items.push(item);
  }
  const filled = [...groups.values()].filter(lane => lane.items.length > 0);

  return none.items.length ? [...filled, none] : filled;
}

/** whether the board has rows, which a field the project doesn't have can't make */
export const hasRows = (swimlane: BoardSwimlane, customFields: CustomField[]) =>
  Boolean(swimlane) && (!isFieldSwimlane(swimlane) || customFields.some(field => `cf.${field.id}` === swimlane));

/**
 * The rows of a board. A card with more than one assignee is in the row of the first, the rest that of nobody or of
 * no epic. A field the project doesn't have makes no rows.
 */
export function boardLanes(
  items: WorkItem[],
  swimlane: BoardSwimlane,
  customFields: CustomField[],
  names: LaneNames,
): Lane[] {
  if (!hasRows(swimlane, customFields)) {
    return single(items);
  }
  if (isFieldSwimlane(swimlane)) {
    return fieldLanes(swimlane.slice(3), items, customFields, names);
  }
  const groups = new Map<string, Lane>();
  const none: Lane = { key: 'none', name: '', items: [] };
  for (const item of items) {
    const owner = swimlane === 'assignee' ? item.assignees[0] : null;
    const key = swimlane === 'assignee' ? owner?.id : item.parentId;
    if (!key) {
      none.items.push(item);
      continue;
    }
    if (!groups.has(key)) {
      const name = owner ? owner.name : `${item.parentKey}${item.parentTitle ? ` ${item.parentTitle}` : ''}`;
      groups.set(key, { key, name, items: [] });
    }
    groups.get(key)?.items.push(item);
  }
  const named = [...groups.values()].sort((a, b) => a.name.localeCompare(b.name));
  none.name = swimlane === 'assignee' ? names.unassigned : names.noEpic;

  return none.items.length ? [...named, none] : named;
}

/** how full a column is against its limit: at it, over it, or neither */
export function limitState(count: number, limit: number | undefined): '' | 'at' | 'over' {
  if (!limit) {
    return '';
  }

  return count > limit ? 'over' : count === limit ? 'at' : '';
}

/** the custom fields a card shows, in the order they were chosen, those it has a value for */
export function cardFieldValues(
  item: WorkItem,
  cardFields: string[],
  customFields: CustomField[],
  LL: TranslationFunctions,
) {
  return cardFields.flatMap(id => {
    const field = customFields.find(entry => entry.id === id);
    const value = item.customFields?.[id];
    if (!field || value === undefined || value === null || value === '') {
      return [];
    }

    return [{ id, name: field.name, text: customFieldDisplay(field, value, LL) }];
  });
}
