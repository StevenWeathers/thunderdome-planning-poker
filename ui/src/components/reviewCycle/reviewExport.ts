import { reviewTypeName } from '../reviewTemplate/reviewTemplates';

import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ReviewAnswer, ReviewExport } from '../../types/reviewCycle';
import type { ReviewQuestion } from '../../types/reviewTemplate';

/** formatted text as plain, a line for each block */
export function plainText(html: string): string {
  const broken = html.replace(/<\/(p|li|h[1-6]|pre|blockquote|tr)>|<br\s*\/?>/g, '$&\n');

  // a parsed document runs and loads nothing
  return (new DOMParser().parseFromString(broken, 'text/html').body.textContent ?? '').replace(/\n{2,}/g, '\n').trim();
}

/** one's own reviews as rows of a CSV, the first being the headings */
export function reviewExportRows(LL: TranslationFunctions, exported: ReviewExport[]): string[][] {
  const rows: string[][] = [
    [
      LL.reviewExportCycle(),
      LL.organization(),
      LL.reviewExportFrom(),
      LL.reviewExportTo(),
      LL.reviewExportType(),
      LL.reviewExportReviewer(),
      LL.reviewExportQuestion(),
      LL.reviewExportRating(),
      LL.reviewExportAnswer(),
    ],
  ];

  for (const review of exported) {
    const cycle = [review.cycleName, review.organizationName, review.periodStart, review.periodEnd];
    const rating = (question: ReviewQuestion, answer: ReviewAnswer) => {
      if (!answer.rating) return '';

      return question.answerType === 'competency'
        ? `${LL.competencyLevel()} ${answer.rating}: ${question.choices[answer.rating - 1]}`
        : (review.ratingScale[answer.rating - 1] ?? '');
    };
    const add = (type: string, reviewer: string, question: ReviewQuestion, answer: ReviewAnswer) =>
      rows.push([
        ...cycle,
        type,
        reviewer,
        question.heading,
        rating(question, answer),
        [answer.choices?.join(', '), answer.text && plainText(answer.text)].filter(Boolean).join('\n'),
      ]);

    for (const question of review.questions) {
      for (const written of review.reviews) {
        const answer = written.answers[question.id];
        if (answer) {
          add(reviewTypeName(LL, written.type), written.reviewer.name || LL.commentDeletedUser(), question, answer);
        }
      }
      for (const group of review.combined.filter(c => question.reviewTypes.includes(c.type))) {
        const type = reviewTypeName(LL, group.type);
        if (group.withheld) {
          const withheld = LL.reviewResultsWithheld({ type, minimum: review.minimum });
          rows.push([...cycle, type, '', question.heading, '', withheld]);
          continue;
        }
        for (const answer of group.answers[question.id] ?? []) {
          add(type, '', question, answer);
        }
      }
    }
    if (review.response) {
      const heading = LL.reviewResultsResponse({ name: review.subject.name });
      rows.push([...cycle, '', review.subject.name, heading, '', plainText(review.response)]);
    }
  }

  return rows;
}
