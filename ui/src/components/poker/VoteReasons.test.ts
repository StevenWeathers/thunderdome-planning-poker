import { describe, it, expect } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import VoteReasons from './VoteReasons.svelte';

const users = [
  { id: 'u1', name: 'Ada' },
  { id: 'u2', name: 'Grace' },
] as any;

describe('VoteReasons', () => {
  it('lists the reasons of revealed votes with who gave them', async () => {
    render(VoteReasons, {
      votes: [
        { warriorId: 'u1', vote: '3', comment: 'looks small' },
        { warriorId: 'u2', vote: '13', comment: 'touches billing' },
      ],
      users,
    });

    const items = page.getByTestId('vote-reason');
    await expect.element(items.nth(0)).toHaveTextContent('3 Ada: looks small');
    await expect.element(items.nth(1)).toHaveTextContent('13 Grace: touches billing');
  });

  it('leaves out the names when voters are hidden', async () => {
    render(VoteReasons, {
      votes: [{ warriorId: 'u1', vote: '3', comment: 'looks small' }],
      users,
      hideVoterIdentity: true,
    });

    const item = page.getByTestId('vote-reason');
    await expect.element(item).toHaveTextContent('3: looks small');
    await expect.element(item).not.toHaveTextContent('Ada');
  });

  it('shows nothing for votes without a reason or that are still hidden', () => {
    render(VoteReasons, {
      votes: [
        { warriorId: 'u1', vote: '3' },
        { warriorId: 'u2', vote: '', comment: 'not yet' },
      ],
      users,
    });

    expect(page.getByTestId('vote-reasons').query()).toBeNull();
  });
});
