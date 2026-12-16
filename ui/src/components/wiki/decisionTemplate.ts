import type { TranslationFunctions } from '../../i18n/i18n-types';

const escape = (text: string) => text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

/** the sections of an architecture decision record, as the body of a rich text page, in the reader's language */
export function decisionTemplate(text: TranslationFunctions): string {
  return [
    [text.wikiDecisionContext(), text.wikiDecisionContextHint()],
    [text.wikiDecisionDecision(), text.wikiDecisionDecisionHint()],
    [text.wikiDecisionOptions(), text.wikiDecisionOptionsHint()],
    [text.wikiDecisionConsequences(), text.wikiDecisionConsequencesHint()],
    [text.wikiDecisionRelated(), text.wikiDecisionRelatedHint()],
  ]
    .map(([heading, hint]) => `<h2>${escape(heading)}</h2><p>${escape(hint)}</p>`)
    .join('');
}
