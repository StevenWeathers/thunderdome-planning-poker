import { reviewTypeName } from '../reviewTemplate/reviewTemplates';

import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ReviewAnswer, ReviewExport } from '../../types/reviewCycle';
import type { ReviewQuestion } from '../../types/reviewTemplate';

/** formatted text as plain, a line for each block and each link's address after it */
export function textLines(html: string): string {
  const broken = html.replace(/<\/(p|li|h[1-6]|pre|blockquote|tr)>|<br\s*\/?>/g, '$&\n');
  // a parsed document runs and loads nothing
  const { body } = new DOMParser().parseFromString(broken, 'text/html');
  body.querySelectorAll('a[href]').forEach(link => {
    const href = link.getAttribute('href')!;
    if (link.textContent !== href) link.append(` (${href})`);
  });

  return (body.textContent ?? '').replace(/\n{2,}/g, '\n').trim();
}

/** a rating in words: the competency's level, or the point of the scale */
export function ratingLabel(
  LL: TranslationFunctions,
  question: ReviewQuestion,
  rating: number,
  scale: string[],
): string {
  return question.answerType === 'competency'
    ? `${LL.competencyLevel()} ${rating}: ${question.choices[rating - 1]}`
    : (scale[rating - 1] ?? '');
}

/** one's own reviews as rows of a CSV, the first being the headings */
export function reviewExportRows(LL: TranslationFunctions, exported: ReviewExport[]): string[][] {
  const rows: string[][] = [
    [
      LL.reviewExportCycle(),
      LL.reviewExportScope(),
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
    const asked = (question: ReviewQuestion) => [question.heading, question.statement].filter(Boolean).join('\n');
    const add = (type: string, reviewer: string, question: ReviewQuestion, answer: ReviewAnswer) =>
      rows.push([
        ...cycle,
        type,
        reviewer,
        asked(question),
        answer.rating ? ratingLabel(LL, question, answer.rating, review.ratingScale) : '',
        [answer.choices?.join(', '), answer.text && textLines(answer.text)].filter(Boolean).join('\n'),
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
          rows.push([...cycle, type, '', asked(question), '', withheld]);
          continue;
        }
        for (const answer of group.answers[question.id] ?? []) {
          add(LL.reviewResultsCombined({ type, count: group.count }), '', question, answer);
        }
      }
    }
    if (review.acknowledgedDate) {
      const heading = LL.reviewResultsAcknowledgedOn({ date: review.acknowledgedDate.slice(0, 10) });
      rows.push([...cycle, '', review.subject.name, heading, '', textLines(review.response)]);
    }
  }

  return rows;
}
