import { roadmapOwner, type RoadmapOwnerIds } from '../roadmap/roadmapScope';

import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { AgreementCategory, AgreementItem } from '../../types/agreement';

// the limits the server has
export const maxAgreements = 50;
export const maxTitle = 200;
export const maxText = 2000;
export const maxNote = 500;

export const agreementCategories: AgreementCategory[] = [
  'meetings',
  'communication',
  'work',
  'quality',
  'decisions',
  'other',
];

/** the months there can be between reviews */
export const reviewMonths = [0, 1, 3, 6, 12];

export function categoryLabel(LL: TranslationFunctions, category: AgreementCategory) {
  return {
    meetings: LL.agreementCategoryMeetings(),
    communication: LL.agreementCategoryCommunication(),
    work: LL.agreementCategoryWork(),
    quality: LL.agreementCategoryQuality(),
    decisions: LL.agreementCategoryDecisions(),
    other: LL.agreementCategoryOther(),
  }[category];
}

export function reviewMonthsLabel(LL: TranslationFunctions, months: number) {
  return (
    {
      1: LL.agreementReviewMonthly(),
      3: LL.agreementReviewQuarterly(),
      6: LL.agreementReviewHalfYearly(),
      12: LL.agreementReviewYearly(),
    }[months] ?? LL.agreementReviewNever()
  );
}

/** agreements many teams have, in the reader's language, for a team to make its own */
export function starterSet(LL: TranslationFunctions): Omit<AgreementItem, 'id'>[] {
  return [
    { category: 'meetings', title: LL.agreementStarterMeetingsTitle(), text: LL.agreementStarterMeetingsText() },
    { category: 'meetings', title: LL.agreementStarterHoursTitle(), text: LL.agreementStarterHoursText() },
    {
      category: 'communication',
      title: LL.agreementStarterMessagesTitle(),
      text: LL.agreementStarterMessagesText(),
    },
    { category: 'quality', title: LL.agreementStarterReviewsTitle(), text: LL.agreementStarterReviewsText() },
    { category: 'work', title: LL.agreementStarterReadyTitle(), text: LL.agreementStarterReadyText() },
    { category: 'decisions', title: LL.agreementStarterDisagreeTitle(), text: LL.agreementStarterDisagreeText() },
  ];
}

/** where the working agreement of a team is, in the app and the API */
export function agreementLocation(ids: RoadmapOwnerIds) {
  const { apiPrefix, route } = roadmapOwner(ids);

  return { path: route.replace(/roadmaps$/, 'agreement'), api: `${apiPrefix}/agreement` };
}
