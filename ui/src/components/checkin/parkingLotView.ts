import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ParkingLotSeverity } from '../../types/parkinglot';

export const parkingLotSeverities: ParkingLotSeverity[] = ['low', 'medium', 'high', 'critical'];

/** the most characters of a title, as the server holds it to */
export const parkingLotTitleMax = 200;

/** tailwind classes that colour a severity, to tell them apart by more than colour the label is always shown too */
export const severityClasses: Record<ParkingLotSeverity, string> = {
  low: 'border-slate-300 bg-slate-100 text-slate-700 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-200',
  medium:
    'border-amber-300 bg-amber-50 text-amber-800 dark:border-amber-500/50 dark:bg-amber-500/15 dark:text-amber-200',
  high: 'border-orange-300 bg-orange-50 text-orange-800 dark:border-orange-500/50 dark:bg-orange-500/15 dark:text-orange-200',
  critical: 'border-red-300 bg-red-50 text-red-800 dark:border-red-500/50 dark:bg-red-500/15 dark:text-red-200',
};

/** the plain text of sanitized HTML, with its whitespace collapsed */
export function plainText(html: string): string {
  const doc = new DOMParser().parseFromString(html, 'text/html');
  // block elements are told apart by a space, which textContent doesn't give
  doc.body.querySelectorAll('br, p, div, li, h1, h2, h3, h4, h5, h6, tr').forEach(element => element.append(' '));

  return (doc.body.textContent ?? '').replace(/\s+/g, ' ').trim();
}

/** a title for an item parked from a check-in's text, which is cut short, at a word where it can be, to fit */
export function titleFromText(html: string, max: number = parkingLotTitleMax): string {
  const text = plainText(html);
  if ([...text].length <= max) {
    return text;
  }

  const cut = [...text].slice(0, max - 1).join('');
  const lastSpace = cut.lastIndexOf(' ');

  return `${(lastSpace > max / 2 ? cut.slice(0, lastSpace) : cut).trimEnd()}…`;
}

/** the name of a severity */
export function severityLabel(LL: TranslationFunctions, severity: ParkingLotSeverity): string {
  switch (severity) {
    case 'low':
      return LL.parkingLotSeverityLow();
    case 'high':
      return LL.parkingLotSeverityHigh();
    case 'critical':
      return LL.parkingLotSeverityCritical();
    default:
      return LL.parkingLotSeverityMedium();
  }
}
