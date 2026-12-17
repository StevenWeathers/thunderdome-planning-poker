import type { OrganizationReportingLink } from '../../types/team';

/** counts everyone below each person, following primary reporting links only */
export function countBelow(links: OrganizationReportingLink[]): (userId: string) => number {
  const reports = new Map<string, string[]>();
  for (const link of links.filter(l => l.isPrimary)) {
    reports.set(link.leadId, [...(reports.get(link.leadId) ?? []), link.userId]);
  }

  return userId => {
    const seen = new Set<string>();
    const queue = [userId];
    while (queue.length > 0) {
      for (const next of reports.get(queue.pop()!) ?? []) {
        if (!seen.has(next)) {
          seen.add(next);
          queue.push(next);
        }
      }
    }
    return seen.size;
  };
}
