import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import TestSummary from './TestSummary.svelte';

const counts = (passed: number, failed: number) => ({ passed, failed, blocked: 0, skipped: 0, notRun: 1 });

function setup(data: object) {
  const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response));
  render(TestSummary, { xfetch, notifications: { danger: vi.fn() } as any, projectId: 'p1', releaseId: 'r1' });

  return xfetch;
}

describe('TestSummary', () => {
  it('counts a release’s results and links to its runs', async () => {
    const xfetch = setup({
      counts: counts(3, 1),
      runs: [{ id: 'run1', planName: 'Smoke', build: '2.4', environment: '', counts: counts(3, 1) }],
    });

    await expect.element(page.getByTestId('test-summary')).toHaveTextContent('Passed: 3');
    await expect
      .element(page.getByRole('link', { name: 'Smoke · 2.4' }))
      .toHaveAttribute('href', '/projects/p1/tests/runs/run1');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-summary?releaseId=r1');
  });

  it('stays away where nothing is planned', async () => {
    const xfetch = setup({ counts: { passed: 0, failed: 0, blocked: 0, skipped: 0, notRun: 0 }, runs: [] });

    await expect.poll(() => xfetch.mock.calls.length).toBe(1);
    await expect.element(page.getByTestId('test-summary')).not.toBeInTheDocument();
  });
});
