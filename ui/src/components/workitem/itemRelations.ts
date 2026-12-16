import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ItemRelationType } from '../../types/workitem';

/** in the order they are listed */
export const itemRelations: ItemRelationType[] = [
  'blockedBy',
  'blocks',
  'duplicates',
  'duplicatedBy',
  'relatesTo',
  'derivedFrom',
  'parentOf',
  'satisfiedBy',
  'verifiedBy',
  'satisfies',
  'verifies',
];

const requirementRelations: ItemRelationType[] = ['derivedFrom', 'parentOf', 'satisfiedBy', 'verifiedBy'];
const workRelations: ItemRelationType[] = ['satisfies', 'verifies'];

/** the relations offered for an item, which for requirements and the work that builds them include their own */
export function offeredRelations(isRequirement: boolean): ItemRelationType[] {
  const own = isRequirement ? requirementRelations : workRelations;

  return itemRelations.filter(
    relation =>
      own.includes(relation) || (!requirementRelations.includes(relation) && !workRelations.includes(relation)),
  );
}

export function itemRelationName(relation: ItemRelationType, LL: TranslationFunctions): string {
  return {
    blocks: LL.workItemLinkBlocks,
    blockedBy: LL.workItemLinkBlockedBy,
    duplicates: LL.workItemLinkDuplicates,
    duplicatedBy: LL.workItemLinkDuplicatedBy,
    relatesTo: LL.workItemLinkRelatesTo,
    satisfies: LL.workItemLinkSatisfies,
    satisfiedBy: LL.workItemLinkSatisfiedBy,
    verifies: LL.workItemLinkVerifies,
    verifiedBy: LL.workItemLinkVerifiedBy,
    derivedFrom: LL.workItemLinkDerivedFrom,
    parentOf: LL.workItemLinkParentOf,
  }[relation]();
}
