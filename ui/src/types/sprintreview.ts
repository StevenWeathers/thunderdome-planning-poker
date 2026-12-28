import type { RetroAction } from './retro';

export type SprintReviewItemStatus = 'pending' | 'shown' | 'skipped';

export type SprintReviewItem = {
  id: string;
  itemKey: string;
  title: string;
  type: string;
  /** HTML the server has sanitized */
  description: string;
  /** where an imported item came from, empty when it was not */
  link: string;
  presenterId: string;
  presenterName: string;
  /** 0 when it isn't timed */
  timeboxMinutes: number;
  status: SprintReviewItemStatus;
};

export type SprintReviewReaction = {
  id: string;
  userId: string;
  reaction: string;
};

export type SprintReviewFeedback = {
  id: string;
  /** empty for feedback on the whole review */
  itemId: string;
  /** the feedback this replies to, empty for one that starts a thread */
  parentId: string;
  userId: string;
  userName: string;
  /** HTML the server has sanitized */
  content: string;
  reactions: SprintReviewReaction[];
  createdDate: string;
  updatedDate: string;
};

export type SprintReviewUser = {
  id: string;
  name: string;
  active: boolean;
  avatar: string;
  gravatarHash: string;
  pictureUrl: string;
};

export type SprintReview = {
  id: string;
  ownerId: string;
  teamId: string;
  teamName: string;
  name: string;
  sprintId: string;
  sprintName: string;
  projectId: string;
  joinCode?: string;
  facilitatorCode?: string;
  notes: string;
  currentItemId: string;
  currentItemStartedAt: string | null;
  completedAt: string | null;
  items: SprintReviewItem[];
  feedback: SprintReviewFeedback[];
  users: SprintReviewUser[];
  /** the action items made from the feedback */
  actions: RetroAction[];
  facilitators: string[];
  createdDate: string;
  updatedDate: string;
};

export type SprintReviewItemLink = {
  itemId: string;
  projectId: string;
  projectItemId: string;
};

/** what is added to a review */
export type SprintReviewAddItems = {
  items: { title: string }[];
  workItemIds: string[];
};
