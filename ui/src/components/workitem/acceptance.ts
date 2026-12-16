import type { ItemAcceptanceInput } from '../../types/workitem';

/** an acceptance criterion as a line of a template's text: the text, then Given, When and Then, parted by | */
export function formatCriterion(criterion: ItemAcceptanceInput): string {
  const parts = [criterion.text, criterion.given, criterion.when, criterion.then];
  while (parts.length > 1 && parts[parts.length - 1] === '') {
    parts.pop();
  }

  return parts.join(' | ');
}

/** the criterion a line of a template's text says, which has no steps beyond those it lists */
export function parseCriterion(line: string): ItemAcceptanceInput {
  const [text = '', given = '', when = '', then = ''] = line.split('|').map(part => part.trim());

  return { text, given, when, then };
}
