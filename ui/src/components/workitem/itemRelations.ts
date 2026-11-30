import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ItemRelationType } from '../../types/workitem';

/** in the order they are listed and offered */
export const itemRelations: ItemRelationType[] = ['blockedBy', 'blocks', 'duplicates', 'duplicatedBy', 'relatesTo'];

export function itemRelationName(relation: ItemRelationType, LL: TranslationFunctions): string {
  return {
    blocks: LL.workItemLinkBlocks,
    blockedBy: LL.workItemLinkBlockedBy,
    duplicates: LL.workItemLinkDuplicates,
    duplicatedBy: LL.workItemLinkDuplicatedBy,
    relatesTo: LL.workItemLinkRelatesTo,
  }[relation]();
}
