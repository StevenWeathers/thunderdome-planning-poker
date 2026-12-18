import type { ReviewTemplateContent, ReviewType } from './reviewTemplate';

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
  createdDate: string;
};

export type ReviewPairing = {
  /** none for one that could be added */
  id?: string;
  type: ReviewType;
  reviewer: ReviewPerson;
  subject: ReviewPerson;
};

export type ReviewCycleDetail = ReviewCycle & { pairings: ReviewPairing[]; available: ReviewPairing[] };

export type ReviewParticipation = Pick<
  ReviewCycle,
  'id' | 'name' | 'startDate' | 'endDate' | 'dueDates' | 'hrReviewers'
> & { organizationName: string };
