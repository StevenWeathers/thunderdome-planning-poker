import type { TranslationFunctions } from '../../i18n/i18n-types';

/** the messages for the codes the server refuses a work item's fields with, which form and detail share */
export const itemSaveErrors = (LL: TranslationFunctions): Record<string, () => string> => ({
  ITEM_DATES_INVALID: () => LL.workItemDatesInvalid(),
  ITEM_LINK_INVALID: () => LL.workItemLinkUrlInvalid(),
  ITEM_PARENT_INVALID: () => LL.workItemParentInvalid(),
  ITEM_CHILDREN_INVALID: () => LL.workItemChildrenInvalid(),
  ITEM_ASSIGNEE_INVALID: () => LL.workItemAssigneeInvalid(),
  ITEM_LABEL_INVALID: () => LL.workItemLabelInvalid(),
  ITEM_SKILL_INVALID: () => LL.workItemSkillInvalid(),
  ITEM_REPORTER_INVALID: () => LL.workItemReporterInvalid(),
  RELEASE_RELEASED: () => LL.releaseReleasedError(),
  SPRINT_COMPLETED: () => LL.sprintClosedError(),
  PITCH_IN_CYCLE: () => LL.pitchInCycleError(),
  PITCH_NOT_READY: () => LL.pitchNotReadyError(),
  REQUEST_TOO_LARGE: () => LL.workItemTooLarge(),
});
