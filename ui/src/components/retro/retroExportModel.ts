import type { RetroAction, RetroGroup, RetroItem, RetroUser, RetroVote } from '../../types/retro';

// what the export needs of a retro beyond its columns
export interface ExportDetails {
  items: RetroItem[];
  actionItems: RetroAction[];
  groups?: Array<Pick<RetroGroup, 'id' | 'name'>>;
  votes?: RetroVote[];
  users?: Array<Pick<RetroUser, 'id' | 'name'>>;
  // who wrote what is left out of a retro that is anonymous
  anonymousItems?: boolean;
}

// comments are sanitized HTML from the rich text editor, an export reads them as text
export function htmlToText(html: string): string {
  const doc = new DOMParser().parseFromString(html ?? '', 'text/html');
  doc.querySelectorAll('script, style').forEach(el => el.remove());
  doc.querySelectorAll('br').forEach(br => br.replaceWith('\n'));
  doc.querySelectorAll('p, div, li, h1, h2, h3, h4, h5, h6, blockquote, pre').forEach(el => el.append('\n'));

  return (doc.body.textContent ?? '')
    .split('\n')
    .map(line => line.trim())
    .filter(Boolean)
    .join(' ');
}

export interface ExportComment {
  author?: string;
  text: string;
}

export interface ExportReaction {
  reaction: string;
  count: number;
}

export interface ExportItem {
  item: RetroItem;
  author?: string;
  reactions: ExportReaction[];
  comments: ExportComment[];
}

const nameOf = (retro: ExportDetails, userId: string): string | undefined =>
  retro.anonymousItems ? undefined : retro.users?.find(u => u.id === userId)?.name;

export function reactionCounts(reactions: Array<{ reaction: string }> = []): ExportReaction[] {
  const counts = new Map<string, number>();
  for (const { reaction } of reactions) {
    counts.set(reaction, (counts.get(reaction) ?? 0) + 1);
  }

  return [...counts].map(([reaction, count]) => ({ reaction, count }));
}

export function exportComments(
  retro: ExportDetails,
  comments: Array<{ comment: string; user_id: string }> = [],
): ExportComment[] {
  return comments
    .map(c => ({ author: nameOf(retro, c.user_id), text: htmlToText(c.comment) }))
    .filter(c => c.text !== '');
}

export function exportItem(retro: ExportDetails, item: RetroItem): ExportItem {
  return {
    item,
    author: nameOf(retro, item.userId),
    reactions: reactionCounts(item.reactions),
    comments: exportComments(retro, item.comments),
  };
}

export interface ExportGroup {
  id: string;
  // the name of the group, or what its first card says when it has none
  title: string;
  votes: number;
  items: RetroItem[];
}

const TITLE_LENGTH = 60;

// the groups worth listing, the most voted first. A card nobody grouped, named or voted for is not a group.
export function exportGroups(retro: ExportDetails): ExportGroup[] {
  const groups = (retro.groups ?? []).map((group, order) => {
    const items = retro.items.filter(item => item.groupId === group.id);
    const votes = (retro.votes ?? []).filter(v => v.groupId === group.id).reduce((sum, v) => sum + v.count, 0);
    const first = items[0]?.content.trim().replace(/\s+/g, ' ') ?? '';
    const title = group.name?.trim() || (first.length > TITLE_LENGTH ? `${first.slice(0, TITLE_LENGTH - 1)}…` : first);

    return {
      order,
      group: { id: group.id, title, votes, items },
      worth: items.length > 1 || votes > 0 || !!group.name,
    };
  });

  return groups
    .filter(g => g.worth && g.group.items.length > 0)
    .sort((a, b) => b.group.votes - a.group.votes || a.order - b.order)
    .map(g => g.group);
}
