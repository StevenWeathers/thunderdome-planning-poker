import { describe, it, expect, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import AffinityVote from './AffinityVote.svelte';

const users = ['a', 'b', 'c'].map(id => ({ id, name: id, spectator: false })) as any;
const vote = (warriorId: string, value: string) => ({ warriorId, vote: value });
const story = (votes = []) =>
  ({ id: 's1', name: 'Login page', affinityColumn: '1', votes, previousRounds: [], active: true }) as any;
const props = (overrides = {}) => ({
  story: story(),
  votingLocked: false,
  users,
  points: ['1', '3', '5', '?'],
  isFacilitator: true,
  sendSocketEvent: vi.fn(),
  ...overrides,
});

describe('AffinityVote', () => {
  it('lets the facilitator reveal an open vote', async () => {
    const sendSocketEvent = vi.fn();
    render(AffinityVote, props({ sendSocketEvent }));

    await expect.element(page.getByTestId('affinity-vote')).toHaveTextContent('Voting on Login page');
    await page.getByTestId('affinity-vote-end').click();
    expect(sendSocketEvent).toHaveBeenCalledWith('end_voting', 's1');
  });

  it('preselects the most common vote for the facilitator to place the card', async () => {
    const sendSocketEvent = vi.fn();
    const votes = [vote('a', '5'), vote('b', '5'), vote('c', '3')] as any;
    render(AffinityVote, props({ story: story(votes), votingLocked: true, sendSocketEvent }));

    await expect.element(page.getByRole('combobox', { name: 'Column for this card' })).toHaveValue('5');
    await page.getByTestId('affinity-vote-place').click();
    expect(sendSocketEvent).toHaveBeenCalledWith('affinity_vote_column', '{"planId":"s1","column":"5"}');
  });

  it('preselects the higher of tied votes, as the results do', async () => {
    const votes = [vote('a', '3'), vote('b', '5')] as any;
    render(AffinityVote, props({ story: story(votes), votingLocked: true }));

    await expect.element(page.getByRole('combobox', { name: 'Column for this card' })).toHaveValue('5');
  });

  it('keeps the card where it is when nobody voted, and can vote again', async () => {
    const sendSocketEvent = vi.fn();
    render(AffinityVote, props({ votingLocked: true, sendSocketEvent }));

    await expect.element(page.getByRole('combobox', { name: 'Column for this card' })).toHaveValue('1');
    await page.getByTestId('affinity-vote-again').click();
    expect(sendSocketEvent).toHaveBeenCalledWith('affinity_vote', 's1');
  });

  it('leaves the controls to the facilitator', async () => {
    render(AffinityVote, props({ isFacilitator: false }));

    expect(page.getByTestId('affinity-vote-end').query()).toBeNull();
  });
});
