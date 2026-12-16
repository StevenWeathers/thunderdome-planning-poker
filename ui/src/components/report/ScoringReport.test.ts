import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ScoringReport from './ScoringReport.svelte';

function setup(scoring: object, items: object[] = []) {
  const xfetch = vi.fn((path: string) => {
    const data = path.endsWith('/scoring') ? scoring : items;

    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ScoringReport, { xfetch, notifications, projectPrefix: '/api/projects/p1', projectId: 'p1' });

  return { xfetch, notifications };
}

const model = {
  model: 'ice',
  inputs: [
    { role: 'impact', fieldId: 'f1', name: 'Impact', weight: 1 },
    { role: 'ease', fieldId: 'f2', name: 'Ease', weight: 1 },
  ],
};

describe('ScoringReport', () => {
  it('lists the open work with the highest scores, and the inputs of the model', async () => {
    const { xfetch } = setup(model, [
      { id: 'i1', itemKey: 'APP-1', title: 'Login', score: 40, customFields: { f1: 8, f2: 5 } },
      { id: 'i2', itemKey: 'APP-2', title: 'Search', score: 12.5, customFields: { f1: 5 } },
    ]);

    await expect.element(page.getByTestId('report-scoring')).toBeVisible();
    await expect.element(page.getByTestId('scoring-report-table')).toHaveTextContent('Impact');
    await expect.element(page.getByTestId('scoring-report-table')).toHaveTextContent('Ease');
    await expect.element(page.getByTestId('scoring-report-table')).toHaveTextContent('APP-1');
    await expect.element(page.getByTestId('scoring-report-table')).toHaveTextContent('12.5');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?open=true&scored=true&sort=score&order=desc&limit=10');
  });

  it('says so when no open work is scored yet', async () => {
    setup(model, []);

    await expect.element(page.getByTestId('report-scoring')).toHaveTextContent('No open work has a score yet');
  });

  it('is left out when the project does not score its work', async () => {
    const { xfetch } = setup({ model: '', inputs: [] });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/scoring'));
    expect(page.getByTestId('report-scoring').query()).toBeNull();
  });
});
