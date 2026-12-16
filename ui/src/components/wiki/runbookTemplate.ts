import type { TranslationFunctions } from '../../i18n/i18n-types';

const escape = (text: string) => text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

/**
 * the sections of a runbook, as the body of a rich text page, in the reader's language. The steps are a checklist,
 * which can be ticked off while the runbook is followed without changing the page.
 */
export function runbookTemplate(text: TranslationFunctions): string {
  const section = (heading: string, hint: string, extra = '') =>
    `<h2>${escape(heading)}</h2><p>${escape(hint)}</p>${extra}`;
  const steps = `<ul><li role="checkbox" tabindex="-1" aria-checked="false" value="1">${escape(
    text.wikiRunbookStepFirst(),
  )}</li></ul>`;

  return [
    section(text.wikiRunbookWhen(), text.wikiRunbookWhenHint()),
    section(text.wikiRunbookImpact(), text.wikiRunbookImpactHint()),
    section(text.wikiRunbookChecks(), text.wikiRunbookChecksHint()),
    section(text.wikiRunbookSteps(), text.wikiRunbookStepsHint(), steps),
    section(text.wikiRunbookRollback(), text.wikiRunbookRollbackHint()),
    section(text.wikiRunbookEscalation(), text.wikiRunbookEscalationHint()),
    section(text.wikiRunbookContacts(), text.wikiRunbookContactsHint()),
  ].join('');
}
