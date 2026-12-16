import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import TechDebtReport from './TechDebtReport.svelte';

const report = {
  completed: { total: 8, debt: 2 },
  backlog: { total: 10, debt: 5 },
  sprints: [
    { id: 's1', name: 'Sprint 1', completedAt: '2026-11-01T00:00:00Z', completed: { total: 4, debt: 1 } },
    { id: 's2', name: 'Sprint 2', completedAt: '2026-11-15T00:00:00Z', completed: { total: 4, debt: 1 } },
  ],
  months: [
    { month: '2026-11', completed: { total: 4, debt: 1 }, backlog: { total: 9, debt: 3 } },
    { month: '2026-12', completed: { total: 4, debt: 1 }, backlog: { total: 10, debt: 5 } },
  ],
  ages: [
    { fromDays: 0, toDays: 30, items: 3 },
    { fromDays: 30, toDays: 90, items: 1 },
    { fromDays: 90, toDays: 180, items: 0 },
    { fromDays: 180, toDays: 365, items: 0 },
    { fromDays: 365, toDays: 0, items: 1 },
  ],
  oldestAgeDays: 400,
  open: [{ id: 'i1', itemKey: 'APP-3', title: 'Replace the parser', impact: 'high', effort: '', ageDays: 400 }],
};

function setup(data: unknown = report) {
  const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data }) }));
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(TechDebtReport, {
    xfetch: xfetch as any,
    notifications: notifications as any,
    projectPrefix: '/api/projects/p1',
    projectId: 'p1',
  });

  return { xfetch, notifications };
}

describe('TechDebtReport', () => {
  it("asks for the last six months in the viewer's time zone", async () => {
    const { xfetch } = setup();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    const [url] = xfetch.mock.calls[0] as unknown as [string];
    expect(url).toMatch(/^\/api\/projects\/p1\/tech-debt\?months=6&offset=-?\d+$/);
  });

  it('shows what share of the delivered work and the open backlog is debt', async () => {
    setup();

    await expect.element(page.getByTestId('tech-debt-completed')).toHaveTextContent('25%');
    await expect.element(page.getByTestId('tech-debt-completed')).toHaveTextContent('2 of 8');
    await expect.element(page.getByTestId('tech-debt-backlog')).toHaveTextContent('50%');
    await expect.element(page.getByTestId('tech-debt-oldest')).toHaveTextContent('400 days');
  });

  it('shows the share of each sprint and lists the open debt with a link', async () => {
    setup();

    await expect.element(page.getByTestId('tech-debt-sprints')).toHaveTextContent('Sprint 1');
    await expect.element(page.getByTestId('tech-debt-sprints')).toHaveTextContent('25% (1/4)');
    const link = page.getByRole('link', { name: 'APP-3' });
    await expect.element(link).toHaveAttribute('href', expect.stringContaining('/projects/p1/items/i1'));
    await expect.element(page.getByTestId('tech-debt-open')).toHaveTextContent('Not rated');
  });

  it('reloads for another period', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByTestId('tech-debt-completed')).toBeVisible();

    await userEvent.selectOptions(page.getByTestId('tech-debt-period'), '12');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(2));
    const [url] = xfetch.mock.calls[1] as unknown as [string];
    expect(url).toContain('months=12');
  });

  it('says so when there is no debt and no work', async () => {
    setup({
      ...report,
      completed: { total: 0, debt: 0 },
      backlog: { total: 0, debt: 0 },
      sprints: [],
      open: [],
      oldestAgeDays: 0,
    });

    await expect.element(page.getByText('No work was delivered or is open in this period.')).toBeVisible();
    await expect.element(page.getByText('No open tech debt.')).toBeVisible();
  });

  it('reports a failure to load', async () => {
    const xfetch = vi.fn(() => Promise.reject(new Error('x')));
    const notifications = { danger: vi.fn(), success: vi.fn() };
    render(TechDebtReport, {
      xfetch: xfetch as any,
      notifications: notifications as any,
      projectPrefix: '/api/projects/p1',
      projectId: 'p1',
    });

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to load the report.'));
  });
});
