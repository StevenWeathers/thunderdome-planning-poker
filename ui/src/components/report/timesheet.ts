import type { Timesheet } from '../../types/report';

/** the most days the page lays out as columns, the server allows far more to those who ask for them */
export const maxTimesheetDays = 62;

const dayMs = 86400000;

// days are dates with no time zone, so they are worked with as UTC and never move with daylight saving
const toMs = (day: string) => Date.parse(`${day}T00:00:00Z`);
const toDay = (ms: number) => new Date(ms).toISOString().slice(0, 10);

/** a day some days after, or before, another */
export const addDays = (day: string, count: number) => toDay(toMs(day) + count * dayMs);

/** how many days from the first to the last, counting both */
export const spanDays = (from: string, to: string) => Math.round((toMs(to) - toMs(from)) / dayMs) + 1;

/** every day from the first to the last */
export function daysBetween(from: string, to: string): string[] {
  const days: string[] = [];
  for (let day = from; day <= to && days.length < maxTimesheetDays; day = addDays(day, 1)) {
    days.push(day);
  }

  return days;
}

/** the Monday to Sunday week a day is in */
export function weekOf(day: string): { from: string; to: string } {
  // 0 is Sunday
  const weekday = new Date(toMs(day)).getUTCDay();
  const from = addDays(day, -((weekday + 6) % 7));

  return { from, to: addDays(from, 6) };
}

/** keys such as APP-9 come before APP-10 */
export function compareKeys(a: string, b: string): number {
  return a.localeCompare(b, undefined, { numeric: true, sensitivity: 'base' });
}

export type TimesheetTicket = {
  itemId: string;
  itemKey: string;
  itemTitle: string;
  /** minutes by day */
  minutes: Record<string, number>;
  total: number;
};

/** one member's time on a time category, which is time that is not on a work item */
export type TimesheetCategory = {
  categoryId: string;
  name: string;
  color: string;
  /** minutes by day */
  minutes: Record<string, number>;
  total: number;
};

/** one member's work, the tickets they worked on, the time that was not on a ticket and what each day came to */
export type TimesheetSection = {
  /** empty for work whose author's account is gone */
  memberId: string;
  name: string;
  tickets: TimesheetTicket[];
  categories: TimesheetCategory[];
  dayTotals: Record<string, number>;
  total: number;
};

/** the rows of a timesheet laid out by member, those who logged the most first being as the server lists them */
export function buildSections(timesheet: Timesheet): TimesheetSection[] {
  const sections = new Map<string, TimesheetSection>();
  for (const member of timesheet.members) {
    sections.set(member.id, {
      memberId: member.id,
      name: member.name,
      tickets: [],
      categories: [],
      dayTotals: {},
      total: 0,
    });
  }

  const sectionOf = (userId: string) => {
    let section = sections.get(userId);
    if (!section) {
      section = { memberId: userId, name: '', tickets: [], categories: [], dayTotals: {}, total: 0 };
      sections.set(userId, section);
    }

    return section;
  };

  const tickets = new Map<string, TimesheetTicket>();
  for (const row of timesheet.rows) {
    const section = sectionOf(row.userId);

    const key = `${row.userId}/${row.itemId}`;
    let ticket = tickets.get(key);
    if (!ticket) {
      ticket = { itemId: row.itemId, itemKey: row.itemKey, itemTitle: row.itemTitle, minutes: {}, total: 0 };
      tickets.set(key, ticket);
      section.tickets.push(ticket);
    }
    ticket.minutes[row.date] = (ticket.minutes[row.date] ?? 0) + row.minutes;
    ticket.total += row.minutes;
    section.dayTotals[row.date] = (section.dayTotals[row.date] ?? 0) + row.minutes;
    section.total += row.minutes;
  }

  const categories = new Map<string, TimesheetCategory>();
  for (const row of timesheet.categoryRows ?? []) {
    const section = sectionOf(row.userId);

    const key = `${row.userId}/${row.categoryId}`;
    let category = categories.get(key);
    if (!category) {
      category = {
        categoryId: row.categoryId,
        name: row.categoryName,
        color: row.categoryColor,
        minutes: {},
        total: 0,
      };
      categories.set(key, category);
      section.categories.push(category);
    }
    category.minutes[row.date] = (category.minutes[row.date] ?? 0) + row.minutes;
    category.total += row.minutes;
    section.dayTotals[row.date] = (section.dayTotals[row.date] ?? 0) + row.minutes;
    section.total += row.minutes;
  }

  // those who logged nothing in the rows shown have nothing to lay out, as when one member is looked at
  return [...sections.values()]
    .filter(section => section.tickets.length || section.categories.length)
    .map(section => ({ ...section, tickets: section.tickets.sort((a, b) => compareKeys(a.itemKey, b.itemKey)) }));
}

/** all the time in the sections */
export const grandTotal = (sections: TimesheetSection[]) => sections.reduce((sum, section) => sum + section.total, 0);

// a cell that starts as a formula would be run by a spreadsheet, so it is made text
export const csvCell = (value: string) => {
  const text = /^[=+\-@\t\r]/.test(value) ? `'${value}` : value;

  return /[",\n\r]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text;
};

/**
 * one line for each member, ticket or time category and day, with the time in hours, which is what spreadsheets and
 * payroll add up. Time on a category has no ticket, and its name is the title.
 */
export function timesheetCsv(
  sections: TimesheetSection[],
  labels: {
    member: string;
    type: string;
    typeItem: string;
    typeCategory: string;
    ticket: string;
    title: string;
    date: string;
    hours: string;
  },
): string {
  const lines = [
    [labels.member, labels.type, labels.ticket, labels.title, labels.date, labels.hours].map(csvCell).join(','),
  ];
  for (const section of sections) {
    for (const ticket of section.tickets) {
      for (const date of Object.keys(ticket.minutes).sort()) {
        lines.push(
          [
            section.name,
            labels.typeItem,
            ticket.itemKey,
            ticket.itemTitle,
            date,
            (ticket.minutes[date] / 60).toFixed(2),
          ]
            .map(csvCell)
            .join(','),
        );
      }
    }
    for (const category of section.categories) {
      for (const date of Object.keys(category.minutes).sort()) {
        lines.push(
          [section.name, labels.typeCategory, '', category.name, date, (category.minutes[date] / 60).toFixed(2)]
            .map(csvCell)
            .join(','),
        );
      }
    }
  }

  return lines.join('\r\n') + '\r\n';
}
