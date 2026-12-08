// templates the user used in their latest retros come first, newest first, and the rest keep the order they had
export function orderTemplatesByRecent<T extends { id: string }>(templates: T[], recentIds: string[]): T[] {
  const rank = new Map<string, number>();
  for (const id of recentIds) {
    if (!rank.has(id)) {
      rank.set(id, rank.size);
    }
  }

  const used = templates.filter(t => rank.has(t.id)).sort((a, b) => rank.get(a.id)! - rank.get(b.id)!);

  return [...used, ...templates.filter(t => !rank.has(t.id))];
}
