import type { TestResult } from '../../types/testing';

type Headings = { preconditions: string; steps: string; expected: string; note: string };

/** what a bug raised from a failure starts with: the case as the tester followed it, and what they noted */
export function bugDescription(result: TestResult, headings: Headings): string {
  const section = (heading: string, html: string) => (html ? `<h3>${heading}</h3>${html}` : '');
  const steps = result.steps
    .map(
      step =>
        `<li>${step.action || '<p></p>'}${step.expected ? `<p><em>${headings.expected}</em></p>${step.expected}` : ''}</li>`,
    )
    .join('');

  return (
    section(headings.preconditions, result.preconditions) +
    section(headings.steps, steps && `<ol>${steps}</ol>`) +
    section(headings.note, result.note)
  );
}
