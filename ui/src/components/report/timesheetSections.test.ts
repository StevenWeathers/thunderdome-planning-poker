import { describe, expect, it } from 'vitest';
import { buildSections, grandTotal, timesheetCsv } from './timesheet';
import type { Timesheet } from '../../types/report';

const labels = {
  member: 'Member',
  type: 'Type',
  typeItem: 'Work item',
  typeCategory: 'Time category',
  ticket: 'Ticket',
  title: 'Title',
  date: 'Date',
  hours: 'Hours',
};

const timesheet: Timesheet = {
  from: '2026-12-01',
  to: '2026-12-07',
  members: [
    { id: 'sam', name: 'Sam', totalMinutes: 90 },
    { id: 'alex', name: 'Alex', totalMinutes: 45 },
  ],
  rows: [{ userId: 'sam', itemId: 'i1', itemKey: 'APP-1', itemTitle: 'Login', date: '2026-12-01', minutes: 60 }],
  categoryRows: [
    {
      entryId: 'e1',
      userId: 'sam',
      categoryId: 'c1',
      categoryName: 'Standup',
      categoryColor: 'blue',
      description: '',
      date: '2026-12-01',
      minutes: 15,
    },
    {
      entryId: 'e2',
      userId: 'sam',
      categoryId: 'c1',
      categoryName: 'Standup',
      categoryColor: 'blue',
      description: '',
      date: '2026-12-02',
      minutes: 15,
    },
    {
      entryId: 'e3',
      userId: 'alex',
      categoryId: 'c2',
      categoryName: 'Retro',
      categoryColor: 'orange',
      description: 'What went\nwell, mostly',
      date: '2026-12-03',
      minutes: 45,
    },
  ],
};

describe('buildSections with time on categories', () => {
  it('lays them out beside the tickets and adds them to the days and totals', () => {
    const sections = buildSections(timesheet);

    expect(sections.map(section => section.name)).toEqual(['Sam', 'Alex']);
    expect(sections[0].tickets).toHaveLength(1);
    expect(sections[0].entries).toEqual([
      { entryId: 'e1', name: 'Standup', color: 'blue', description: '', date: '2026-12-01', minutes: 15 },
      { entryId: 'e2', name: 'Standup', color: 'blue', description: '', date: '2026-12-02', minutes: 15 },
    ]);
    expect(sections[0].dayTotals).toEqual({ '2026-12-01': 75, '2026-12-02': 15 });
    expect(sections[0].total).toBe(90);
    expect(grandTotal(sections)).toBe(135);
  });

  it('keeps a member who only logged time on a category', () => {
    const sections = buildSections(timesheet);

    expect(sections[1].tickets).toHaveLength(0);
    expect(sections[1].entries).toHaveLength(1);
  });

  it('reads a timesheet that has no category time', () => {
    const { categoryRows, ...older } = timesheet;

    expect(categoryRows).toBeDefined();
    expect(buildSections({ ...older, members: [timesheet.members[0]] })).toHaveLength(1);
  });

  it('drops a member with nothing in the rows shown', () => {
    const sections = buildSections({ ...timesheet, rows: [], categoryRows: [timesheet.categoryRows![2]] });

    expect(sections.map(section => section.name)).toEqual(['Alex']);
  });
});

describe('buildSections with entries alike', () => {
  it('keeps each on its own, even of the same category, description and day', () => {
    const entry = timesheet.categoryRows![0];
    const sections = buildSections({ ...timesheet, rows: [], categoryRows: [entry, { ...entry, entryId: 'e9' }] });

    expect(sections[0].entries.map(e => e.entryId)).toEqual(['e1', 'e9']);
    expect(sections[0].total).toBe(30);
  });
});

describe('timesheetCsv with time on categories', () => {
  it('has a type column, and a line for each entry with no ticket, its category and description as the title', () => {
    const lines = timesheetCsv(buildSections(timesheet), labels).trimEnd().split('\r\n');

    expect(lines[0]).toBe('Member,Type,Ticket,Title,Date,Hours');
    expect(lines).toContain('Sam,Work item,APP-1,Login,2026-12-01,1.00');
    expect(lines).toContain('Sam,Time category,,Standup,2026-12-01,0.25');
    expect(lines).toContain('Sam,Time category,,Standup,2026-12-02,0.25');
    expect(lines).toContain('Alex,Time category,,"Retro - What went well, mostly",2026-12-03,0.75');
    expect(lines).toHaveLength(1 + 4);
  });

  it('makes a category name that starts as a formula text', () => {
    const sections = buildSections({
      ...timesheet,
      rows: [],
      categoryRows: [{ ...timesheet.categoryRows![0], categoryName: '=1+1' }],
    });

    expect(timesheetCsv(sections, labels).split('\r\n')).toContain("Sam,Time category,,'=1+1,2026-12-01,0.25");
  });
});
