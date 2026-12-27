import { describe, it, expect, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import GameSummary from './GameSummary.svelte';
import { buildResults, summarize } from './gameResults';

const plans = [
  { id: '1', name: 'Login', points: '5', affinityColumn: '5', contested: true, votes: [] },
  { id: '2', name: 'Search', points: '', affinityColumn: '', votes: [] },
] as any;

describe('GameSummary of an Affinity Estimation game', () => {
  it("lists each story's column and whether it was contested", async () => {
    const results = buildResults(plans, [], ['1', '5'], true);
    render(GameSummary, {
      summary: summarize(results),
      sorted: results,
      onDownloadCsv: vi.fn(),
      onCopyMarkdown: vi.fn(),
    });

    const table = page.getByTestId('summary-sorted');
    await expect.element(table.getByRole('row', { name: 'Login 5 Yes' })).toBeVisible();
    await expect.element(table.getByRole('row', { name: 'Search Unsized' })).toBeVisible();
    await expect.element(page.getByTestId('summary-skipped')).not.toBeInTheDocument();
  });
});
