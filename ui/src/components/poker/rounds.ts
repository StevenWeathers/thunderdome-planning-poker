import { countedVotes } from './consensus';
import type { PokerStory, PokerStoryVote, PokerUser } from '../../types/poker';

export type RoundSummary = {
  round: number;
  /** the votes cast, lowest point value first; spectators are left out */
  values: Array<string>;
};

function summarize(round: number, votes: Array<PokerStoryVote>, users: Array<PokerUser>, pointValues: Array<string>) {
  const order = (value: string) => {
    const index = pointValues.indexOf(value);
    return index === -1 ? pointValues.length : index;
  };
  const values = countedVotes(votes, users)
    .map(v => v.vote)
    .filter(v => v !== '')
    .sort((a, b) => order(a) - order(b));

  return { round, values };
}

/**
 * The earlier rounds of a story, oldest first, followed by the round in progress or last held.
 * Empty when voting was never restarted, so a single round shows no history.
 */
export function roundHistory(
  story: Pick<PokerStory, 'votes' | 'previousRounds'>,
  users: Array<PokerUser>,
  pointValues: Array<string>,
  includeCurrent = true,
): Array<RoundSummary> {
  const previous = story.previousRounds ?? [];
  if (previous.length === 0) {
    return [];
  }
  const rounds = previous.map(r => summarize(r.round, r.votes, users, pointValues));
  if (includeCurrent) {
    rounds.push(summarize(previous.length + 1, story.votes, users, pointValues));
  }

  return rounds;
}
