import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import VotePhase from './VotePhase.svelte';

const group = (votes: Array<{ userId: string; count: number }>) => ({
  id: 'group-1',
  name: 'Deploys',
  items: [{ id: 'item-1', content: 'Ship it', type: 'worked', comments: [], reactions: [], tags: [], userId: 'u' }],
  votes,
  voteCount: votes.reduce((sum, v) => sum + v.count, 0),
});

const setup = (props: Record<string, unknown>) => {
  user.create({ id: 'user-1', name: 'Alex', rank: 'REGISTERED', locale: 'en' } as any);
  return render(VotePhase, { phase: 'vote', columns: [], ...props } as any);
};

describe('VotePhase component', () => {
  it('shows the votes remaining', async () => {
    setup({ voteLimit: 3, groups: [group([{ userId: 'user-1', count: 1 }])] });

    await expect.element(page.getByTestId('vote-summary')).toHaveTextContent('2 of 3 votes remaining');
    expect(page.getByTestId('vote-over-limit').elements().length).toBe(0);
  });

  it('shows how far over the limit a lowered limit leaves the user', async () => {
    setup({ voteLimit: 1, allowCumulativeVoting: true, groups: [group([{ userId: 'user-1', count: 3 }])] });

    await expect
      .element(page.getByTestId('vote-over-limit'))
      .toHaveTextContent('You are 2 over the vote limit. Remove votes to vote again.');
    await expect.element(page.getByTestId('vote-summary')).toHaveTextContent('0 of 1 votes remaining');
  });

  it('does not count another user as over the limit', async () => {
    setup({ voteLimit: 1, groups: [group([{ userId: 'user-2', count: 5 }])] });

    expect(page.getByTestId('vote-over-limit').elements().length).toBe(0);
  });
});
