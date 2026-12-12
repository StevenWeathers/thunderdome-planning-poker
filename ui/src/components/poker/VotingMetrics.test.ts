import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import VotingMetrics from './VotingMetrics.svelte';

const pointValues = ['1', '2', '3', '5', '8', '?'];
const users = [
  { id: 'a', name: 'Ann' },
  { id: 'b', name: 'Bo' },
  { id: 'c', name: 'Cy' },
  { id: 'd', name: 'Di' },
];
const vote = (warriorId: string, v: string) => ({ warriorId, vote: v });
const split = [vote('a', '1'), vote('b', '3'), vote('c', '5'), vote('d', '8')];

describe('VotingMetrics outlier prompt', () => {
  it('asks the lowest and the highest voter to explain first when agreement is low', async () => {
    render(VotingMetrics, { votes: split, pointValues, users });

    const prompt = page.getByTestId('voteresult-outliers');
    await expect.element(prompt).toHaveTextContent('Ann');
    await expect.element(prompt).toHaveTextContent('Di');
  });

  it('names no one when voters are hidden', async () => {
    render(VotingMetrics, { votes: split, pointValues, users, hideVoterIdentity: true });

    const prompt = page.getByTestId('voteresult-outliers');
    await expect.element(prompt).toHaveTextContent('lowest vote (1)');
    await expect.element(prompt).not.toHaveTextContent('Ann');
  });

  it('stays quiet when the team agrees', () => {
    render(VotingMetrics, {
      votes: [vote('a', '3'), vote('b', '3'), vote('c', '3'), vote('d', '5')],
      pointValues,
      users,
    });

    expect(page.getByTestId('voteresult-outliers').query()).toBeNull();
  });
});
