import type { SprintReviewAddItems } from '../../types/sprintreview';

/** what the form's typed lines and picked work items add */
export function itemsToAdd(typed: string, workItemIds: string[]): SprintReviewAddItems {
  return {
    items: typed
      .split('\n')
      .map(line => line.trim())
      .filter(line => line !== '')
      .map(title => ({ title })),
    workItemIds,
  };
}
