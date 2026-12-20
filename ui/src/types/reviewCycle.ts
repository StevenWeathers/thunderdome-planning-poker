import type { ReviewQuestion, ReviewTemplateContent, ReviewType } from './reviewTemplate';

export type ReviewStarter = { key: string; content: ReviewTemplateContent };

export type ReviewPeriod = 'quarter' | 'midYear' | 'annual' | 'custom';

export type ReviewPerson = { id: string; name: string };

export type ReviewCycle = {
  id: string;
  scope: 'organization' | 'department' | 'team' | 'project';
  scopeName: string;
  name: string;
  periodKind: ReviewPeriod;
  startDate: string;
  endDate: string;
  dueDates: Partial<Record<ReviewType, string>>;
  peerCount: number;
  peerCap: number;
  templateName: string;
  hrReviewers: ReviewPerson[];
  pairingCount: number;
  submittedCount: number;
  closedDate: string | null;
  releasedDate: string | null;
  /** keeps the names of peers from the person reviewed */
  anonymous: boolean;
  createdDate: string;
};

export type ReviewPairing = {
  /** none for one that could be added */
  id?: string;
  type: ReviewType;
  reviewer: ReviewPerson;
  subject: ReviewPerson;
  /** not told for upward reviews */
  status?: ReviewStatus;
  overdue?: boolean;
};

export type ReviewCycleDetail = ReviewCycle & {
  pairings: ReviewPairing[];
  available: ReviewPairing[];
  /** who can be given a peer reviewer and who can be one, none unless the cycle runs peer reviews */
  peerSubjects: ReviewPerson[];
  peerChoices: ReviewPeer[];
  /** named peers awaiting approval */
  peerPending: ReviewPairing[];
  /** who has been given their results, once released */
  sharing: ReviewSharing[];
  /** null while reviews are off */
  completion: ReviewCompletion | null;
};

export type ReviewSharing = {
  subject: ReviewPerson;
  /** who can share them */
  leads: ReviewPerson[];
  shared: boolean;
  acknowledged: boolean;
};

export type ReviewPeer = ReviewPerson & {
  /** peer reviews they are named or set to write in the cycle */
  load: number;
  approved: boolean;
};

export type ReviewPeers = {
  cycleName: string;
  closed: boolean;
  count: number;
  cap: number;
  canName: boolean;
  named: ReviewPeer[];
  choices: ReviewPeer[];
  toApprove: { subject: ReviewPerson; peers: ReviewPeer[] }[];
};

export type ReviewStatus = 'notStarted' | 'draft' | 'submitted';

export type ReviewTask = {
  id: string;
  type: ReviewType;
  subject: ReviewPerson;
  dueDate: string;
  status: ReviewStatus;
  overdue: boolean;
};

export type ReviewParticipation = Pick<ReviewCycle, 'id' | 'name' | 'startDate' | 'endDate' | 'hrReviewers'> & {
  organizationId: string;
  organizationName: string;
  project: boolean;
  closed: boolean;
  reviews: ReviewTask[];
  peers: boolean;
  peersToApprove: number;
};

export type ReviewAnswer = { rating?: number; text?: string; choices?: string[] };

export type ReviewForm = ReviewTask & {
  cycleName: string;
  organizationName: string;
  instructions: string;
  ratingScale: string[];
  questions: ReviewQuestion[];
  answers: Record<string, ReviewAnswer>;
  hrReviewers: ReviewPerson[];
  closed: boolean;
  revision: number;
  project: boolean;
  anonymous: boolean;
};

export type ReviewResultRow = ReviewPerson & {
  own: boolean;
  shared: boolean;
  acknowledged: boolean;
  canShare: boolean;
};

export type ReviewResultCycle = {
  id: string;
  name: string;
  organizationName: string;
  /** YYYY-MM-DD, the days the cycle looks back over */
  periodStart: string;
  periodEnd: string;
  /** one is its HR reviewer */
  canReport: boolean;
  people: ReviewResultRow[];
};

/** of upward reviews only total and submitted are told */
export type ReviewCompletion = {
  types: {
    type: ReviewType;
    total: number;
    submitted: number;
    inProgress: number;
    notStarted: number;
    overdue: number;
  }[];
  waiting: (ReviewPerson & { count: number; overdue: number })[];
};

export type ReviewRatings = {
  cycleName: string;
  minimum: number;
  groups: {
    questionId: string;
    heading: string;
    type: ReviewType;
    withheld: boolean;
    people: number;
    labels: string[];
    counts: number[];
  }[];
};

/** one's own results of a cycle, to keep a copy of */
export type ReviewExport = ReviewResults & { organizationName: string; periodStart: string; periodEnd: string };

export type ReviewWritten = { type: ReviewType; reviewer: ReviewPerson; answers: Record<string, ReviewAnswer> };

export type ReviewCombined = {
  type: ReviewType;
  withheld: boolean;
  count: number;
  answers: Record<string, ReviewAnswer[]>;
};

export type ReviewResults = {
  cycleName: string;
  subject: ReviewPerson;
  own: boolean;
  released: boolean;
  shared: boolean;
  acknowledgedDate: string | null;
  response: string;
  /** how many responses are needed before they are shown without names */
  minimum: number;
  canShare: boolean;
  canAcknowledge: boolean;
  canRead: boolean;
  ratingScale: string[];
  questions: ReviewQuestion[];
  reviews: ReviewWritten[];
  combined: ReviewCombined[];
};
