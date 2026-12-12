import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import GameSummary from './GameSummary.svelte';

const result = (id: string, name: string, agreement: number, timeSpentSec: number | null) =>
  ({ id, name, agreement, timeSpentSec }) as any;

const summary = {
  pointed: 4,
  skipped: 1,
  unpointed: 2,
  totalPoints: 13.5,
  lowestAgreement: [result('1', 'Login', 40, 600), result('2', 'Billing', 67, 90)],
  longest: [result('1', 'Login', 40, 600), result('2', 'Billing', 67, 90)],
};

describe('GameSummary', () => {
  it('shows the counts and the total', async () => {
    render(GameSummary, { summary, onDownloadCsv: vi.fn(), onCopyMarkdown: vi.fn() });

    await expect.element(page.getByTestId('summary-pointed')).toHaveTextContent('4');
    await expect.element(page.getByTestId('summary-skipped')).toHaveTextContent('1');
    await expect.element(page.getByTestId('summary-unpointed')).toHaveTextContent('2');
    await expect.element(page.getByTestId('summary-points')).toHaveTextContent('13.5');
  });

  it('lists the lowest agreement and the longest discussions', async () => {
    render(GameSummary, { summary, onDownloadCsv: vi.fn(), onCopyMarkdown: vi.fn() });

    await expect.element(page.getByTestId('summary-lowest')).toHaveTextContent('Login 40%');
    await expect.element(page.getByTestId('summary-lowest')).toHaveTextContent('Billing 67%');
    await expect.element(page.getByTestId('summary-longest')).toHaveTextContent('Login 10m 0s');
  });

  it('leaves out a list with nothing in it', () => {
    render(GameSummary, {
      summary: { ...summary, lowestAgreement: [], longest: [] },
      onDownloadCsv: vi.fn(),
      onCopyMarkdown: vi.fn(),
    });

    expect(page.getByTestId('summary-lowest').query()).toBeNull();
    expect(page.getByTestId('summary-longest').query()).toBeNull();
  });

  it('exports with the buttons', async () => {
    const onDownloadCsv = vi.fn();
    const onCopyMarkdown = vi.fn();
    render(GameSummary, { summary, onDownloadCsv, onCopyMarkdown });

    await page.getByTestId('summary-download-csv').click();
    await page.getByTestId('summary-copy-markdown').click();

    expect(onDownloadCsv).toHaveBeenCalledOnce();
    expect(onCopyMarkdown).toHaveBeenCalledOnce();
  });
});
