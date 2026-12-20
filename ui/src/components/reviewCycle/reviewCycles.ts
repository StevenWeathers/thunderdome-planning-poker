import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ReviewPeriod, ReviewResultRow, ReviewStatus } from '../../types/reviewCycle';
import type { ReviewTemplateContent, ReviewType } from '../../types/reviewTemplate';

/** the kinds of review a periodic cycle can run */
export const cycleTypes: ReviewType[] = ['self', 'reporting', 'peer', 'upward'];

export const periods: ReviewPeriod[] = ['quarter', 'midYear', 'annual', 'custom'];

export const periodName = (LL: TranslationFunctions, period: ReviewPeriod) =>
  ({
    quarter: LL.reviewPeriodQuarter(),
    midYear: LL.reviewPeriodMidYear(),
    annual: LL.reviewPeriodAnnual(),
    custom: LL.reviewPeriodCustom(),
  })[period];

export const statusName = (LL: TranslationFunctions, status: ReviewStatus) =>
  ({
    notStarted: LL.reviewStatusNotStarted(),
    draft: LL.reviewStatusDraft(),
    submitted: LL.reviewStatusSubmitted(),
  })[status];

/** the kinds of review a template is meant for and asks something in */
export const askedTypes = (content: ReviewTemplateContent) =>
  cycleTypes.filter(
    type => content.reviewTypes.includes(type) && content.questions.some(q => q.reviewTypes.includes(type)),
  );

/** writes a YYYY-MM-DD date in the reader's language, the same day in every time zone */
export const formatDay = (locale: string, day: string) =>
  new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'UTC' }).format(new Date(`${day}T00:00:00Z`));

/** where someone's results stand, as a list of them says it */
export function resultStanding(LL: TranslationFunctions, row: ReviewResultRow) {
  if (row.canShare) return LL.reviewResultsToShare();
  if (row.acknowledged) return LL.reviewResultsAcknowledged();

  return row.shared ? LL.reviewResultsShared() : LL.reviewResultsNotShared();
}

/** how many peers must answer before anonymous answers are shown, as the server has it */
export const anonymousMinimum = 3;
