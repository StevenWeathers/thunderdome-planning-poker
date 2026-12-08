// the ROTI (return on time invested) scale and what a set of scores adds up to
export const ROTI_SCORES = [1, 2, 3, 4, 5];

export type Roti = { counts: number[]; mine: number };

export function rotiSummary(counts: number[] = []): { total: number; average: string } {
  const total = counts.reduce((sum, n) => sum + n, 0);
  if (total === 0) {
    return { total, average: '' };
  }
  const points = counts.reduce((sum, n, i) => sum + n * (i + 1), 0);

  return { total, average: (points / total).toFixed(1) };
}
