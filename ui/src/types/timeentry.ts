import type { ItemAssignee } from './workitem';

/** what time that isn't on a work item is logged against, such as a standup */
export type TimeCategory = {
  id: string;
  name: string;
  color: string;
  sortOrder: number;
  /** archived categories keep their time but take no more */
  archived: boolean;
  /** how many entries are logged against it */
  entryCount: number;
};

/** time someone spent on a project that isn't on a work item */
export type TimeEntry = {
  id: string;
  projectId: string;
  /** null when their account is gone */
  author: ItemAssignee | null;
  categoryId: string;
  categoryName: string;
  categoryColor: string;
  sprintId: string | null;
  minutes: number;
  /** when the time began, a UTC moment */
  startedAt: string;
  /** plain text, line breaks kept */
  description: string;
  createdAt: string;
};
