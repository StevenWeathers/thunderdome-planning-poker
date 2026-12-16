import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import RetroAgreementPrompt from './RetroAgreementPrompt.svelte';

const item = { id: 'a', title: 'Be on time', text: '', category: 'meetings' };

function setup(data: Record<string, any>, team: Record<string, string> = { id: 't1' }) {
  const xfetch = vi.fn(() =>
    Promise.resolve({
      json: () =>
        Promise.resolve({ data: { items: [item], retroPrompt: true, reviewMonths: 3, reviewDue: true, ...data } }),
    }),
  );
  render(RetroAgreementPrompt, { xfetch: xfetch as any, team: team as any });

  return xfetch;
}

describe('RetroAgreementPrompt', () => {
  it('links to the agreement of the team when a review is due', async () => {
    const xfetch = setup({}, { id: 't1', organization_id: 'o1', department_id: 'd1' });

    const link = page.getByTestId('retro-agreement-open');
    await expect.element(link).toHaveAttribute('href', '/organization/o1/department/d1/team/t1/agreement');
    await expect.element(link).toHaveAttribute('target', '_blank');
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/departments/d1/teams/t1/agreement');
  });

  it('asks at every retro when no reviews are planned', async () => {
    setup({ reviewMonths: 0, reviewDue: false });

    await expect.element(page.getByTestId('retro-agreement')).toBeVisible();
  });

  it.each([
    ['the team did not turn it on', { retroPrompt: false }],
    ['no review is due yet', { reviewDue: false }],
    ['there is nothing to review', { items: [] }],
  ])('shows nothing when %s', async (_, data) => {
    const xfetch = setup(data);
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());

    expect(page.getByTestId('retro-agreement').query()).toBeNull();
  });
});
