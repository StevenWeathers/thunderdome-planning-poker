export type AgreementCategory = 'meetings' | 'communication' | 'work' | 'quality' | 'decisions' | 'other';

/** one thing a team agreed on, whose text is plain */
export type AgreementItem = {
  id: string;
  title: string;
  text: string;
  category: AgreementCategory;
};

export type AgreementPerson = { id: string; name: string; avatar: string; gravatarHash: string; pictureUrl: string };

/** someone asked to acknowledge the agreement, and whether they have the version in force */
export type AgreementMember = AgreementPerson & { acknowledged: boolean; acknowledgedAt: string | null };

/** how a team agreed to work together. The version is 0 until there is an agreement. */
export type TeamAgreement = {
  teamId: string;
  version: number;
  items: AgreementItem[];
  updatedBy: AgreementPerson | null;
  updatedAt: string | null;
  members: AgreementMember[];
  /** months between reviews, 0 for none */
  reviewMonths: number;
  retroPrompt: boolean;
  /** YYYY-MM-DD, empty when no review is planned */
  nextReviewOn: string;
  reviewDue: boolean;
  lastReviewedBy: AgreementPerson | null;
  lastReviewedAt: string | null;
};

export type AgreementChange = {
  kind: 'added' | 'changed' | 'removed';
  item: AgreementItem;
  before?: AgreementItem;
};

/** a version in the history. Without changes it put the agreements in another order. */
export type AgreementVersion = {
  version: number;
  note: string;
  createdBy: AgreementPerson | null;
  createdAt: string;
  changes: AgreementChange[];
};
