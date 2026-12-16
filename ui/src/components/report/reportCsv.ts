import { csvCell } from './timesheet';

// a number starting with a minus is still a number, only text can be read as a formula
const cell = (value: string | number | null) =>
  typeof value === 'number' ? String(Math.round(value * 100) / 100) : csvCell(value ?? '');

/** the rows as CSV, the first being the headings */
export const reportCsv = (rows: (string | number | null)[][]) =>
  rows.map(row => row.map(cell).join(',')).join('\r\n') + '\r\n';

/** the viewer's own day of a moment, YYYY-MM-DD */
export function localDay(moment: string | number | Date): string {
  const date = new Date(moment);
  const pad = (value: number) => String(value).padStart(2, '0');

  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

/** saves the rows as a file named for the report and today */
export function downloadReport(name: string, rows: (string | number | null)[][]) {
  const url = URL.createObjectURL(new Blob([reportCsv(rows)], { type: 'text/csv;charset=utf-8' }));
  const link = document.createElement('a');
  link.href = url;
  link.download = `${name}-${localDay(new Date())}.csv`;
  link.click();
  URL.revokeObjectURL(url);
}
