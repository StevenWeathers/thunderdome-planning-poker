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

/** a row of a CSV or Jira XML file, as the Planning Poker import reads them */
export type ImportedPlan = {
  planName?: string;
  type?: string;
  referenceId?: string;
  link?: string;
  description?: string;
};

// half of an HTML description could be anything, so one too long is left out
const maxDescription = 20000;
const cut = (value: string | undefined, length: number) =>
  Array.from((value ?? '').trim())
    .slice(0, length)
    .join('');

/** the review item a file's row makes, within what an item holds; only web addresses are kept as its link */
export function planToItem(plan: ImportedPlan) {
  const itemKey = cut(plan.referenceId, 100);
  const link = (plan.link ?? '').trim();
  const description = (plan.description ?? '').trim();

  return {
    itemKey,
    title: cut(plan.planName, 256) || itemKey,
    type: cut(plan.type, 100),
    description: description.length <= maxDescription ? description : '',
    link: /^https?:\/\/[^/]/i.test(link) && link.length <= 2048 ? link : '',
  };
}
