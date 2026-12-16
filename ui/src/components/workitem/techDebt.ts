import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { DebtRating } from '../../types/workitem';

/** the ratings of tech debt, lowest first */
export const debtRatings: Exclude<DebtRating, ''>[] = ['low', 'medium', 'high'];

/** a rating in words, "not rated" for none */
export function debtRatingName(LL: TranslationFunctions, rating?: string): string {
  switch (rating) {
    case 'low':
      return LL.techDebtRatingLow();
    case 'medium':
      return LL.techDebtRatingMedium();
    case 'high':
      return LL.techDebtRatingHigh();
    default:
      return LL.techDebtNotRated();
  }
}
