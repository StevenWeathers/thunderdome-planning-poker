import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import RoundHistory from './RoundHistory.svelte';

const vote = (warriorId: string, v: string) => ({ warriorId, vote: v });
const earlier = {
  round: 1,
  votes: [vote('a', '13'), vote('b', '3')],
  voteStartTime: new Date(),
  voteEndTime: new Date(),
};

describe('RoundHistory component', () => {
  it('shows nothing for a story voted on once', async () => {
    render(RoundHistory, { story: { votes: [vote('a', '5')], previousRounds: [] }, pointValues: ['3', '5', '13'] });

    expect(page.getByTestId('round-history').elements()).toHaveLength(0);
  });

  it('shows each round with its votes', async () => {
    render(RoundHistory, {
      story: { votes: [vote('a', '5'), vote('b', '5')], previousRounds: [earlier] },
      pointValues: ['3', '5', '13'],
    });

    await expect.element(page.getByTestId('round-history')).toHaveTextContent('Round 1: 3, 13');
    await expect.element(page.getByTestId('round-history')).toHaveTextContent('Round 2: 5, 5');
  });

  it('can leave out the round still being voted on', async () => {
    render(RoundHistory, {
      story: { votes: [vote('a', '5')], previousRounds: [earlier] },
      pointValues: ['3', '5', '13'],
      includeCurrent: false,
    });

    expect(page.getByTestId('round-history-round').elements()).toHaveLength(1);
  });
});
