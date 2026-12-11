import { itemCategories, itemCategoryName, itemLookupName } from './itemLookups';
import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { BoardColumnMode, ItemCategory, ItemLookup, ItemLookups, WorkItem } from '../../types/workitem';

/** a board column: a category, named as the key, or a status, whose ID is the key */
export type BoardColumn = { key: string; category: ItemCategory; name: string; status?: ItemLookup };

// a status that has no category can't be put under one, which can't happen to those a project offers
const categoryRank = (status: ItemLookup) => Math.max(itemCategories.indexOf(status.category as ItemCategory), 0);

/**
 * The columns of a board. By category they are always the three, by status they are the statuses the project offers,
 * and a hidden or backlog one a card still has, in the order the work goes through them: by category, then as ordered
 * in it.
 */
export function boardColumns(
  mode: BoardColumnMode,
  lookups: Pick<ItemLookups, 'statuses'>,
  items: Pick<WorkItem, 'statusId'>[],
  LL: TranslationFunctions,
  backlogStatusIds: string[] = [],
): BoardColumn[] {
  if (mode !== 'status') {
    return itemCategories.map(category => ({ key: category, category, name: itemCategoryName(category, LL) }));
  }
  const used = new Set(items.map(item => item.statusId));

  return lookups.statuses
    .filter(status => (!status.hidden && !backlogStatusIds.includes(status.id)) || used.has(status.id))
    .sort((a, b) => categoryRank(a) - categoryRank(b) || a.sortOrder - b.sortOrder || a.name.localeCompare(b.name))
    .map(status => ({
      key: status.id,
      category: (status.category || 'todo') as ItemCategory,
      name: itemLookupName(status, 'statuses', LL),
      status,
    }));
}
