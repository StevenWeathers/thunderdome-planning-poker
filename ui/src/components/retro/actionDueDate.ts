// An action item's due date is a YYYY-MM-DD day without a time, so it is compared and shown by the calendar day
// of whoever is looking rather than being moved by a time zone.

const pad = (n: number) => String(n).padStart(2, '0');

/** today as YYYY-MM-DD in the viewer's time zone */
export function today(now: Date = new Date()): string {
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

/** an open action item is overdue once its due day has passed */
export function isOverdue(dueDate: string | undefined, completed: boolean, now: Date = new Date()): boolean {
  return !!dueDate && !completed && dueDate < today(now);
}

/** the due day written the way the viewer's locale does */
export function formatDueDate(dueDate: string, locale?: string): string {
  const [year, month, day] = dueDate.split('-').map(Number);
  if (!year || !month || !day) {
    return dueDate;
  }

  return new Date(year, month - 1, day).toLocaleDateString(locale, { dateStyle: 'medium' });
}
