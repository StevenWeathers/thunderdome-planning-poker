import { canMoveStatus } from './itemLookups';
import type { BoardColumn } from './boardColumns';
import type { ItemLookup, ItemLookups, ItemWorkflow, WorkItem } from '../../types/workitem';

/** where a card was put, empty values are left as they are */
export type ItemMove = { statusId: string; afterId: string; beforeId: string };

/**
 * The status a card dropped in a column takes: that of the column, or on a board by category the first offered there,
 * and one the item's workflow lets it move to, when it is dropped. A backlog status would take the card off the board.
 */
export function statusFor(
  column: BoardColumn,
  item: WorkItem | undefined,
  lookups: Pick<ItemLookups, 'statuses'>,
  workflows: ItemWorkflow[],
  backlogStatusIds: string[],
): ItemLookup | undefined {
  if (column.status) {
    const status = column.status;
    // a hidden status is only for the cards that have it
    const offered = !status.hidden || item?.statusId === status.id;

    return offered && (!item || canMoveStatus(workflows, item.typeId, item.statusId, status.id)) ? status : undefined;
  }

  const offered = lookups.statuses.filter(
    status =>
      status.category === column.category &&
      !status.hidden &&
      (!item || canMoveStatus(workflows, item.typeId, item.statusId, status.id)),
  );

  return offered.find(status => !backlogStatusIds.includes(status.id)) ?? offered[0];
}

/** the statuses a card can be moved to, hidden ones only for the card already using one */
export const statusOptions = (item: WorkItem, lookups: Pick<ItemLookups, 'statuses'>, workflows: ItemWorkflow[]) =>
  lookups.statuses.filter(
    status =>
      (!status.hidden || status.id === item.statusId) &&
      canMoveStatus(workflows, item.typeId, item.statusId, status.id),
  );

/**
 * What a drop asks for: the status of the column when the card changed column, and the cards it now sits between. Null
 * when nothing changed, which a drop back in place is.
 */
export function dropMove(
  item: WorkItem,
  droppedId: string,
  dropped: WorkItem[],
  column: BoardColumn,
  laneItems: WorkItem[],
  columnOf: (item: WorkItem) => string,
  status: (column: BoardColumn, item: WorkItem) => ItemLookup | undefined,
): { itemId: string; move: ItemMove } | null {
  const index = dropped.findIndex(each => each.id === droppedId);
  if (index < 0) {
    return null;
  }
  const move: ItemMove = {
    statusId: '',
    afterId: dropped[index - 1]?.id ?? '',
    beforeId: dropped[index + 1]?.id ?? '',
  };
  if (columnOf(item) !== column.key) {
    move.statusId = status(column, item)?.id ?? '';
  } else {
    const before = laneItems.filter(other => columnOf(other) === column.key);
    if (dropped.every((other, position) => other.id === before[position]?.id)) {
      return null;
    }
  }

  return move.statusId || move.afterId || move.beforeId ? { itemId: item.id, move } : null;
}
