import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import ScoreBadge from './ScoreBadge.svelte';
import { formatScore } from './scoring';

describe('ScoreBadge', () => {
  it('shows a score with at most two decimals', async () => {
    render(ScoreBadge, { score: 5.3333 });

    await expect.element(page.getByTestId('item-score-badge')).toHaveTextContent('Score: 5.33');
  });

  it('shows a score of zero', async () => {
    render(ScoreBadge, { score: 0 });

    await expect.element(page.getByTestId('item-score-badge')).toHaveTextContent('0');
  });

  it('shows nothing for an item without a score', async () => {
    render(ScoreBadge, { score: null });

    expect(page.getByTestId('item-score-badge').query()).toBeNull();
  });

  it('formats scores', () => {
    expect(formatScore(1200)).toBe(new Intl.NumberFormat().format(1200));
    expect(formatScore(0.005)).not.toContain('005');
  });
});
