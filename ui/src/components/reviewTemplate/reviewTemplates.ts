import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ReviewStarter } from '../../types/reviewCycle';
import type { ReviewAnswerType, ReviewQuestion, ReviewType } from '../../types/reviewTemplate';

export const reviewTypes: ReviewType[] = ['self', 'reporting', 'peer', 'upward', 'project'];

export const answerTypes: ReviewAnswerType[] = ['text', 'rating', 'ratingText', 'singleChoice', 'multipleChoice'];

export const isChoice = (type: ReviewAnswerType) => type === 'singleChoice' || type === 'multipleChoice';

export const isRating = (type: ReviewAnswerType) => type === 'rating' || type === 'ratingText';

export const hasText = (type: ReviewAnswerType) => type === 'text' || type === 'ratingText' || type === 'competency';

export const reviewTypeName = (LL: TranslationFunctions, type: ReviewType) =>
  ({
    self: LL.reviewTypeSelf(),
    reporting: LL.reviewTypeReporting(),
    peer: LL.reviewTypePeer(),
    upward: LL.reviewTypeUpward(),
    project: LL.reviewTypeProject(),
  })[type];

export const answerTypeName = (LL: TranslationFunctions, type: ReviewAnswerType) =>
  ({
    text: LL.reviewAnswerText(),
    rating: LL.reviewAnswerRating(),
    ratingText: LL.reviewAnswerRatingText(),
    singleChoice: LL.reviewAnswerSingleChoice(),
    multipleChoice: LL.reviewAnswerMultipleChoice(),
    competency: LL.reviewAnswerCompetency(),
  })[type];

export const newQuestion = (types: ReviewType[], fields: Partial<ReviewQuestion> = {}): ReviewQuestion => ({
  id: '',
  heading: '',
  statement: '',
  example: '',
  answerType: 'text',
  choices: [],
  required: true,
  hiddenFromSubject: false,
  reviewTypes: [...types],
  ...fields,
});

/** a starter goes by its own name, save the blank one which has none */
export const starterName = (LL: TranslationFunctions, starter: ReviewStarter) =>
  starter.content.name || LL.reviewStarterBlank();
