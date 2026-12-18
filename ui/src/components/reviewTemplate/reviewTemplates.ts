import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ReviewAnswerType, ReviewQuestion, ReviewTemplateContent, ReviewType } from '../../types/reviewTemplate';

export const reviewTypes: ReviewType[] = ['self', 'reporting', 'peer', 'upward', 'project'];

export const answerTypes: ReviewAnswerType[] = ['text', 'rating', 'ratingText', 'singleChoice', 'multipleChoice'];

export const isChoice = (type: ReviewAnswerType) => type === 'singleChoice' || type === 'multipleChoice';

export const isRating = (type: ReviewAnswerType) => type === 'rating' || type === 'ratingText';

export const hasText = (type: ReviewAnswerType) => type === 'text' || type === 'ratingText';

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

export type Starter = 'blank' | 'soia' | 'sbi' | 'startStopContinue' | 'self' | 'upward';

export const starters: Starter[] = ['blank', 'soia', 'sbi', 'startStopContinue', 'self', 'upward'];

export const starterName = (LL: TranslationFunctions, starter: Starter) =>
  ({
    blank: LL.reviewStarterBlank(),
    soia: 'SOIA',
    sbi: 'SBI',
    startStopContinue: LL.reviewStarterStartStopContinue(),
    self: LL.reviewStarterSelf(),
    upward: LL.reviewStarterUpward(),
  })[starter];

/** what a new template starts with, in the reader's language */
export function starterContent(LL: TranslationFunctions, starter: Starter): ReviewTemplateContent {
  const types: ReviewType[] =
    starter === 'self' ? ['self'] : starter === 'upward' ? ['upward'] : ['self', 'reporting', 'peer'];
  const ask = (heading: string, statement: string, fields: Partial<ReviewQuestion> = {}) =>
    newQuestion(types, { heading, statement, ...fields });
  const situation = () => ask(LL.reviewSituation(), LL.reviewSituationStatement());
  const behavior = () => ask(LL.reviewBehavior(), LL.reviewBehaviorStatement());
  const impact = () => ask(LL.reviewImpact(), LL.reviewImpactStatement());

  const questions: Record<Starter, () => ReviewQuestion[]> = {
    blank: () => [ask('', '')],
    soia: () => [
      situation(),
      ask(LL.reviewObservation(), LL.reviewObservationStatement()),
      impact(),
      ask(LL.reviewAction(), LL.reviewActionStatement()),
    ],
    sbi: () => [situation(), behavior(), impact()],
    startStopContinue: () => [
      ask(LL.reviewStart(), LL.reviewStartStatement()),
      ask(LL.reviewStop(), LL.reviewStopStatement()),
      ask(LL.reviewContinue(), LL.reviewContinueStatement()),
    ],
    self: () => [
      ask(LL.reviewAccomplishments(), LL.reviewAccomplishmentsStatement()),
      ask(LL.reviewGrowth(), LL.reviewGrowthStatement()),
      ask(LL.reviewOverall(), LL.reviewOverallStatement(), { answerType: 'ratingText' }),
    ],
    upward: () => [
      ask(LL.reviewSupport(), LL.reviewSupportStatement(), { answerType: 'ratingText' }),
      ask(LL.reviewCommunication(), LL.reviewCommunicationStatement(), { answerType: 'ratingText' }),
      ask(LL.reviewChange(), LL.reviewChangeStatement(), { required: false }),
    ],
  };

  return {
    name: starter === 'blank' ? '' : starterName(LL, starter),
    description: '',
    instructions: LL.reviewStarterInstructions(),
    reviewTypes: types,
    ratingScale: [LL.reviewScaleLow(), LL.reviewScaleMid(), LL.reviewScaleHigh()],
    questions: questions[starter](),
  };
}
