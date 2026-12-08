import type { RetroTemplateFormat } from '../../types/retro';
import { exportComments, exportGroups, exportItem, reactionCounts, type ExportDetails } from './retroExportModel';
import { rotiSummary } from './roti';

export interface ExportableRetro extends ExportDetails {
  name: string;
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
  // what the groups, reactions and comments are called, the groups and what they hold are left out without them
  groupsTitle?: string;
  votes?: (count: number) => string;
  cards?: (count: number) => string;
  reactionsLabel?: string;
  commentsLabel?: string;
}

// a card, then what was said about it
function itemLines(retro: ExportableRetro, item: ExportableRetro['items'][number], labels: ActionLabels): string {
  const detail = exportItem(retro, item);
  const tags = (item.tags ?? []).map(tag => ` ${escapeText(`[${tag}]`)}`).join('');
  const author = detail.author ? ` — ${escapeText(detail.author)}` : '';
  const lines = [`- ${escapeText(item.content)}${tags}${author}`];
  lines.push(...detailLines(detail.reactions, detail.comments, labels));

  return lines.join('\n');
}

function detailLines(
  reactions: ReturnType<typeof reactionCounts>,
  comments: ReturnType<typeof exportComments>,
  labels: ActionLabels,
): string[] {
  const lines: string[] = [];
  if (labels.reactionsLabel && reactions.length) {
    const counts = reactions.map(r => `${r.reaction} ${r.count}`).join(', ');
    lines.push(`  - ${escapeText(labels.reactionsLabel)}: ${counts}`);
  }
  if (labels.commentsLabel) {
    for (const comment of comments) {
      const author = comment.author ? `${escapeText(comment.author)}: ` : '';
      lines.push(`  - ${escapeText(labels.commentsLabel)} — ${author}${escapeText(comment.text)}`);
    }
  }

  return lines;
}

export function retroToMarkdown(
  retro: ExportableRetro,
  actionItemsTitle: string,
  labels: ActionLabels = { dueDate: 'Due date', fromGroup: 'From group' },
): string {
  const sections = retro.template.format.columns.map(column => ({
    title: column.label,
    lines: retro.items.filter(item => item.type === column.name).map(item => itemLines(retro, item, labels)),
  }));

  // the cards by group with what each got in votes, the most voted first
  const groups = labels.groupsTitle && labels.votes && labels.cards ? exportGroups(retro) : [];
  if (groups.length > 0) {
    sections.push({
      title: labels.groupsTitle!,
      lines: groups.map((group, i) => {
        const heading = `### ${escapeText(group.title)} — ${escapeText(labels.votes!(group.votes))}, ${escapeText(labels.cards!(group.items.length))}`;
        const cards = group.items.map(item => `- ${escapeText(item.content)}`).join('\n');

        return `${heading}\n\n${cards}${i < groups.length - 1 ? '\n' : ''}`;
      }),
    });
  }

  sections.push({
    title: actionItemsTitle,
    lines: retro.actionItems.map(action => {
      const assignees = (action.assignees ?? []).map(assignee => escapeText(assignee.name)).join(', ');
      const details = [
        action.dueDate && `${labels.dueDate}: ${action.dueDate}`,
        action.groupName && `${labels.fromGroup}: ${action.groupName}`,
      ].filter(Boolean) as string[];
      const detail = details.length ? ` (${escapeText(details.join('; '))})` : '';
      const line = `- [${action.completed ? 'x' : ' '}] ${escapeText(action.content)}${assignees && ` — ${assignees}`}${detail}`;

      return [line, ...detailLines([], exportComments(retro, action.comments), labels)].join('\n');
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
