import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import IncidentRunbooks from './IncidentRunbooks.svelte';

import type { IncidentRunbook } from '../../types/incident';

const base = '/api/projects/p1/items/i1/incident';

const runbook = (overrides: Partial<IncidentRunbook> = {}): IncidentRunbook => ({
  id: 'r1',
  title: 'Restart checkout',
  severity: 'sev2',
  lastTestedOn: '2026-12-01',
  verification: 'verified',
  wikiOwner: '/team/t1',
  forServices: true,
  ...overrides,
});

function setup(used: IncidentRunbook[], options: IncidentRunbook[], readOnly = false) {
  const xfetch = vi.fn((url: string) =>
    Promise.resolve({ json: () => Promise.resolve({ data: url === `${base}/runbooks` ? options : {} }) }),
  );
  const onSave = vi.fn();
  render(IncidentRunbooks, {
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    base,
    runbooks: used,
    readOnly,
    onSave,
  });

  return { xfetch, onSave };
}

describe('the runbooks used in an incident', () => {
  it('lists them with their severity, when they were tested and whether they can be trusted', async () => {
    setup([runbook()], []);

    await expect.element(page.getByTestId('incident-runbook')).toHaveTextContent('Restart checkout');
    await expect.element(page.getByTestId('incident-runbook')).toHaveTextContent('SEV2');
    await expect.element(page.getByTestId('incident-runbook')).toHaveTextContent('Tested');
    await expect.element(page.getByTestId('wiki-verify-badge')).toHaveAttribute('data-status', 'verified');
    await expect.element(page.getByTestId('incident-runbook-link')).toHaveAttribute('href', '/team/t1/wiki/r1');
  });

  it('says so when none were used', async () => {
    setup([], []);

    await expect.element(page.getByTestId('incident-runbooks-none')).toBeVisible();
    await expect.element(page.getByText('There are no runbooks to choose from.')).toBeVisible();
  });

  it('adds a runbook chosen from those offered, those for the services it affects first', async () => {
    const { onSave } = setup(
      [runbook()],
      [
        runbook({ id: 'r2', title: 'Flush the cache', forServices: false }),
        runbook({ id: 'r3', title: 'Fail over the database', forServices: true }),
      ],
    );

    await vi.waitFor(() =>
      expect([...document.querySelectorAll('optgroup')].map(group => group.label)).toEqual([
        'For the services it affects',
        'Other runbooks',
      ]),
    );
    await userEvent.selectOptions(page.getByTestId('incident-runbook-select'), 'r3');

    expect(onSave).toHaveBeenCalledWith(['r1', 'r3']);
  });

  it('does not offer a runbook that was used already', async () => {
    setup([runbook()], [runbook(), runbook({ id: 'r2', title: 'Flush the cache' })]);

    await expect.element(page.getByRole('option', { name: 'Flush the cache' })).toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'Restart checkout' })).not.toBeInTheDocument();
  });

  it('takes a runbook off', async () => {
    const { onSave } = setup([runbook(), runbook({ id: 'r2', title: 'Flush the cache' })], []);

    await page.getByRole('button', { name: 'Remove runbook Restart checkout' }).click();

    expect(onSave).toHaveBeenCalledWith(['r2']);
  });

  it('is read only for an incident that can not be changed', async () => {
    setup([runbook()], [runbook({ id: 'r2', title: 'Flush the cache' })], true);

    await expect.element(page.getByTestId('incident-runbook')).toBeVisible();
    expect(page.getByTestId('incident-runbook-select').query()).toBeNull();
    expect(page.getByTestId('incident-runbook-remove').query()).toBeNull();
  });
});
