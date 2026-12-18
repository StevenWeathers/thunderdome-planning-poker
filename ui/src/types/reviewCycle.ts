import type { ReviewQuestion, ReviewTemplateContent, ReviewType } from './reviewTemplate';

export type ReviewStarter = { key: string; content: ReviewTemplateContent };

export type ReviewPeriod = 'quarter' | 'midYear' | 'annual' | 'custom';

export type ReviewPerson = { id: string; name: string };

export type ReviewCycle = {
  id: string;
  scope: 'organization' | 'department' | 'team';
  scopeName: string;
  name: string;
  periodKind: ReviewPeriod;
  startDate: string;
  endDate: string;
  dueDates: Partial<Record<ReviewType, string>>;
  templateName: string;
  hrReviewers: ReviewPerson[];
  pairingCount: number;
  submittedCount: number;
  closedDate: string | null;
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

export type ReviewCycleDetail = ReviewCycle & { pairings: ReviewPairing[]; available: ReviewPairing[] };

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
  organizationName: string;
  closed: boolean;
  reviews: ReviewTask[];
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
};
