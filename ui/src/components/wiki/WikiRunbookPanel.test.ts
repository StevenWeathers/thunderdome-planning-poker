import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiRunbookPanel from './WikiRunbookPanel.svelte';

import type { WikiRunbook } from '../../types/wiki';

const path = '/api/teams/1/wiki/pages/p1/runbook';
const servicesPath = '/api/teams/1/wiki/runbooks/services';

const runbook = (overrides: Partial<WikiRunbook> = {}): WikiRunbook => ({
  severity: 'sev2',
  lastTestedOn: '2026-12-01',
  services: [{ id: 's1', name: 'Checkout', lifecycle: 'production', path: '/team/1/services/s1' }],
  incidents: [{ itemId: 'i1', projectId: 'pr1', key: 'INC-4', title: 'Checkout is down', severity: 'sev2' }],
  ...overrides,
});

function setup(
  value: WikiRunbook | null,
  options: { canManage?: boolean; fail?: number; progress?: { done: number; total: number } | null } = {},
) {
  const xfetch = vi.fn((url: string, init?: any) => {
    if (url === servicesPath) {
      return Promise.resolve({
        json: () =>
          Promise.resolve({
            data: [
              { id: 's1', name: 'Checkout', lifecycle: 'production', path: '/team/1/services/s1' },
              { id: 's2', name: 'Payments', lifecycle: 'production', path: '/team/1/services/s2' },
            ],
          }),
      });
    }
    if (init?.method && options.fail) {
      return Promise.reject([new Error('no'), { status: options.fail }]);
    }
    return Promise.resolve({ json: () => Promise.resolve({ data: {} }) });
  });
  const notifications = { danger: vi.fn(), success: vi.fn() };
  const onChange = vi.fn();
  const onReset = vi.fn();
  render(WikiRunbookPanel, {
    path,
    servicesPath,
    runbook: value,
    canManage: options.canManage ?? true,
    progress: options.progress ?? null,
    onReset,
    xfetch: xfetch as any,
    notifications: notifications as any,
    onChange,
  });

  return { xfetch, notifications, onChange, onReset };
}

describe('a runbook on a page', () => {
  it('shows its severity, when it was tested, its services and the incidents that used it', async () => {
    setup(runbook());

    await expect.element(page.getByTestId('wiki-runbook-severity')).toHaveTextContent('SEV2');
    await expect.element(page.getByTestId('wiki-runbook-tested')).toHaveTextContent('Tested');
    await expect.element(page.getByTestId('wiki-runbook-service')).toHaveAttribute('href', '/team/1/services/s1');
    await expect.element(page.getByTestId('wiki-runbook-incidents')).toHaveTextContent('INC-4 Checkout is down');
    await expect
      .element(page.getByRole('link', { name: 'INC-4 Checkout is down' }))
      .toHaveAttribute('href', '/projects/pr1/items/i1');
  });

  it('says so when it was never tested', async () => {
    setup(runbook({ lastTestedOn: '', severity: '' }));

    await expect.element(page.getByTestId('wiki-runbook-tested')).toHaveTextContent('Never tested');
    expect(page.getByTestId('wiki-runbook-severity').query()).toBeNull();
  });

  it('shows how many steps are done, and starts over', async () => {
    const { onReset } = setup(runbook(), { progress: { done: 2, total: 5 } });

    await expect.element(page.getByTestId('wiki-runbook-progress')).toHaveTextContent('2 of 5 steps done');
    await page.getByTestId('wiki-runbook-reset').click();
    expect(onReset).toHaveBeenCalled();
  });

  it('has no progress to show for a runbook without steps', async () => {
    setup(runbook(), { progress: null });

    expect(page.getByTestId('wiki-runbook-progress').query()).toBeNull();
  });

  it('marks it tested today without touching its services', async () => {
    const { xfetch, onChange } = setup(runbook());

    await page.getByTestId('wiki-runbook-tested-today').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(path, {
        method: 'PUT',
        body: { severity: 'sev2', lastTestedOn: expect.stringMatching(/^\d{4}-\d{2}-\d{2}$/) },
      }),
    );
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('changes the severity, the day and the services', async () => {
    const { xfetch, onChange } = setup(runbook());

    await page.getByTestId('wiki-runbook-edit').click();
    await page.getByTestId('wiki-runbook-severity-input').selectOptions('sev1');
    await page.getByRole('checkbox', { name: 'Payments' }).click();
    await page.getByTestId('wiki-runbook-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(path, {
        method: 'PUT',
        body: { severity: 'sev1', lastTestedOn: '2026-12-01', serviceIds: ['s1', 's2'] },
      }),
    );
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('makes a plain page a runbook', async () => {
    const { xfetch } = setup(null);

    await page.getByTestId('wiki-runbook-make').click();
    await page.getByTestId('wiki-runbook-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(path, {
        method: 'PUT',
        body: { severity: '', lastTestedOn: '', serviceIds: [] },
      }),
    );
  });

  it('only lets those who can write change it', async () => {
    setup(runbook(), { canManage: false });

    await expect.element(page.getByTestId('wiki-runbook')).toBeVisible();
    expect(page.getByTestId('wiki-runbook-edit').query()).toBeNull();
    expect(page.getByTestId('wiki-runbook-tested-today').query()).toBeNull();
  });

  it('says why a service can not take another page', async () => {
    const { notifications } = setup(runbook(), { fail: 409 });

    await page.getByTestId('wiki-runbook-edit').click();
    await page.getByTestId('wiki-runbook-save').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('as many pages')));
  });

  it('stops being a runbook when asked', async () => {
    const { xfetch, onChange } = setup(runbook());

    await page.getByTestId('wiki-runbook-edit').click();
    await page.getByTestId('wiki-runbook-remove').click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(path, { method: 'DELETE' }));
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });
});
