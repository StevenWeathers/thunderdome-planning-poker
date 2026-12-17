import type { CrossItem, QueryViewGroup } from '../../types/workitem';

/** what an item is grouped under, empty when it has no value for it */
export function groupOf(item: CrossItem, group: QueryViewGroup | ''): string {
  switch (group) {
    case 'project':
      return item.projectName;
    case 'type':
      return item.type.name;
    case 'status':
      return item.status.name;
    case 'priority':
      return item.priority ? item.priority.name : '';
    case 'assignee':
      return item.assignees[0]?.name ?? '';
    case 'sprint':
      return item.sprintName ?? '';
    case 'release':
      return item.releaseName ?? '';
  }

  return '';
}

// a cell that starts like a formula would be run by a spreadsheet, so it is made text
const csvCell = (value: unknown) => {
  let text = String(value ?? '');
  if (/^[=+\-@\t\r]/.test(text)) {
    text = `'${text}`;
  }

  return /[",\n\r]/.test(text) ? `"${text.replaceAll('"', '""')}"` : text;
};

const csvColumns: [string, (item: CrossItem) => unknown][] = [
  ['Key', item => item.itemKey],
  ['Title', item => item.title],
  ['Project', item => item.projectName],
  ['Type', item => item.type.name],
  ['Status', item => item.status.name],
  ['Priority', item => (item.priority ? item.priority.name : '')],
  ['Assignees', item => item.assignees.map(a => a.name).join('; ')],
  ['Story points', item => item.storyPoints],
  ['Sprint', item => item.sprintName ?? ''],
  ['Release', item => item.releaseName ?? ''],
  ['Labels', item => item.labels.join('; ')],
  ['Start date', item => item.startDate],
  ['End date', item => item.endDate],
  ['Created', item => item.createdAt],
  ['Updated', item => item.updatedAt],
];

/** the items as CSV, one row each */
export function crossItemsCsv(items: CrossItem[]): string {
  const rows = [csvColumns.map(([name]) => name), ...items.map(item => csvColumns.map(([, value]) => value(item)))];

  return rows.map(row => row.map(csvCell).join(',')).join('\r\n');
}

export function downloadCsv(filename: string, csv: string) {
  const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  link.click();
  URL.revokeObjectURL(url);
}
