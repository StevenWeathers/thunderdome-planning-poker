import type { RetroAction, RetroItem, RetroTemplateFormat } from '../../types/retro';
import { rotiSummary } from './roti';

export interface ExportableRetro {
  name: string;
  items: RetroItem[];
  actionItems: RetroAction[];
  template: { format: RetroTemplateFormat };
  // how many gave each score, from 1 up
  roti?: { counts: number[] };
}

// user text must read the same in a wiki as it did in the retro, so neutralize anything Markdown would interpret
const escapeLine = (line: string) =>
  line
    .trim()
    .replace(/[\\`*_[\]<>~|&]/g, '\\$&')
    .replace(/^[#+=-]/, '\\$&')
    .replace(/^(\d+)([.)])/, '$1\\$2');

// continuation lines are indented to stay in the same list item, with a hard break to keep them on their own line
const escapeText = (text: string) => text.split('\n').map(escapeLine).filter(Boolean).join('\\\n  ');

export interface ActionLabels {
  dueDate: string;
  fromGroup: string;
  // the ROTI section is left out unless it has both its title and a way to say how the scores add up
  rotiTitle?: string;
  rotiSummary?: (average: string, count: number) => string;
}

export function retroToMarkdown(
  retro: ExportableRetro,
  actionItemsTitle: string,
  labels: ActionLabels = { dueDate: 'Due date', fromGroup: 'From group' },
): string {
  const sections = retro.template.format.columns.map(column => ({
    title: column.label,
    lines: retro.items
      .filter(item => item.type === column.name)
      .map(item => {
        const tags = (item.tags ?? []).map(tag => ` ${escapeText(`[${tag}]`)}`).join('');
        return `- ${escapeText(item.content)}${tags}`;
      }),
  }));

  sections.push({
    title: actionItemsTitle,
    lines: retro.actionItems.map(action => {
      const assignees = (action.assignees ?? []).map(assignee => escapeText(assignee.name)).join(', ');
      const details = [
        action.dueDate && `${labels.dueDate}: ${action.dueDate}`,
        action.groupName && `${labels.fromGroup}: ${action.groupName}`,
      ].filter(Boolean) as string[];
      const detail = details.length ? ` (${escapeText(details.join('; '))})` : '';
      return `- [${action.completed ? 'x' : ' '}] ${escapeText(action.content)}${assignees && ` — ${assignees}`}${detail}`;
    }),
  });

  const blocks = [`# ${escapeText(retro.name)}`];
  for (const { title, lines } of sections) {
    blocks.push(`## ${escapeText(title)}`);
    if (lines.length) blocks.push(lines.join('\n'));
  }

  const roti = rotiSummary(retro.roti?.counts);
  if (labels.rotiTitle && labels.rotiSummary && roti.total > 0) {
    blocks.push(`## ${escapeText(labels.rotiTitle)}`);
    blocks.push(escapeText(labels.rotiSummary(roti.average, roti.total)));
  }

  return `${blocks.join('\n\n')}\n`;
}

export function retroExportFilename(name: string, extension: string): string {
  // keep letters from any alphabet, retro names aren't always Latin
  const base = name.replace(/[^\p{L}\p{M}\p{N}-]+/gu, '_').replace(/^_|_$/g, '');
  return `${base || 'retro'}-retro.${extension}`;
}
