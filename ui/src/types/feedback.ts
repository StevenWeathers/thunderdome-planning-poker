import type { ShareLock } from './publicLink';

export type FeedbackStatus = 'under_review' | 'planned' | 'in_progress' | 'shipped' | 'declined';

export const feedbackStatuses: FeedbackStatus[] = ['under_review', 'planned', 'in_progress', 'shipped', 'declined'];

export type FeedbackState = 'pending' | 'open' | 'closed' | 'merged';

export type FeedbackCategory = {
  id: string;
  name: string;
  position: number;
};

/** how a project's portal is set up, as its admins see it */
export type FeedbackPortalSettings = {
  projectId: string;
  enabled: boolean;
  slug: string;
  title: string;
  description: string;
  moderate: boolean;
  /** the portal's own setting */
  requireLogin: boolean;
  /** the instance makes every portal need sign in, which the portal can't change */
  requireLoginLocked: boolean;
  categories: FeedbackCategory[];
  /** an admin's lock, while which the portal isn't public and can't be turned on */
  lock?: ShareLock | null;
  /** posts and votes the checks against bots turned away in the last 30 days, by reason */
  blocked?: Record<string, number>;
};

export type FeedbackLink = {
  itemId?: string;
  itemKey?: string;
  itemTitle?: string;
  releaseId?: string;
  releaseName?: string;
};

/** a post as the admins of the project see it */
export type FeedbackPost = {
  id: string;
  title: string;
  body: string;
  state: FeedbackState;
  status: FeedbackStatus;
  categoryId: string;
  categoryName: string;
  authorName: string;
  authorEmail: string;
  voteCount: number;
  subscribers: number;
  mergedIntoId: string;
  link: FeedbackLink | null;
  createdAt: string;
};

/** what anyone sees of a portal */
export type FeedbackPublicPortal = {
  slug: string;
  projectName: string;
  title: string;
  description: string;
  moderated: boolean;
  /** posting and voting need an account, from the portal or the instance */
  requireLogin: boolean;
  categories: FeedbackCategory[];
  /** signed when the portal loaded, sent back with a post or vote */
  formToken?: string;
  /** how long after the portal loaded a post is taken */
  formMinSeconds?: number;
  /** whether any release notes are published */
  hasReleaseNotes?: boolean;
};

/** what anyone sees of a post */
export type FeedbackPublicPost = {
  id: string;
  title: string;
  body: string;
  status: FeedbackStatus;
  closed: boolean;
  categoryId: string;
  categoryName: string;
  authorName: string;
  voteCount: number;
  voted: boolean;
  createdAt: string;
  /** the release whose published notes say what shipped */
  releaseNotesId?: string;
};

/** published release notes */
export type FeedbackReleaseNotes = {
  releaseId: string;
  title: string;
  /** HTML the server has sanitized */
  body: string;
  releasedAt: string;
  ideas: { id: string; title: string; status: FeedbackStatus }[];
};

export type FeedbackPublicPage = {
  posts: FeedbackPublicPost[];
  total: number;
};

export type FeedbackSubmission = {
  pending: boolean;
  post: FeedbackPublicPost | null;
};

export type FeedbackItemSummary = {
  posts: number;
  votes: number;
  requesters: number;
};
