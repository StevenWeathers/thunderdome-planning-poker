import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import WorkingAgreementCard from './WorkingAgreementCard.svelte';
import { user } from '../../stores';

const item = (id: number) => ({ id: `${id}`, title: `Agreement ${id}`, text: '', category: 'other' });

function setup(data: Record<string, any>, canWrite = true) {
  const xfetch = vi.fn(() =>
    Promise.resolve({ json: () => Promise.resolve({ data: { items: [], members: [], ...data } }) }),
  );
  render(WorkingAgreementCard, {
    xfetch: xfetch as any,
    api: '/api/teams/t1/agreement',
    path: '/team/t1/agreement',
    canWrite,
  });

  return xfetch;
}

describe('WorkingAgreementCard', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('asks a member who has not acknowledged the agreement to', async () => {
    setup({ items: [1, 2, 3, 4, 5, 6, 7].map(item), members: [{ id: 'u1', acknowledged: false }], reviewDue: true });

    await expect.element(page.getByTestId('team-agreement-asked')).toHaveAttribute('href', '/team/t1/agreement');
    await expect.element(page.getByTestId('team-agreement')).toHaveTextContent('Agreement 5 and 2 more');
    await expect.element(page.getByTestId('team-agreement-due')).toBeVisible();
  });

  it('only links to it once acknowledged', async () => {
    setup({ items: [item(1)], members: [{ id: 'u1', acknowledged: true }] });

    await expect.element(page.getByTestId('team-agreement-open')).toBeVisible();
    expect(page.getByTestId('team-agreement-asked').query()).toBeNull();
  });

  it('offers members to create one', async () => {
    setup({});
    await expect.element(page.getByTestId('team-agreement-create')).toBeVisible();
  });

  it('shows viewers nothing when there is none', async () => {
    const xfetch = setup({}, false);
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());

    expect(page.getByTestId('team-agreement').query()).toBeNull();
  });
});
