import type { PokerStory, PokerUser } from '../../types/poker';

/** Vote values of the session user, keyed by story ID */
export type OwnVotes = Record<string, string>;

/**
 * Live updates during async voting blank every vote value, including the session user's, so the values the
 * user already knows are carried over. A vote that is no longer on the story was retracted or cleared.
 * Pending values are the ones sent but not yet confirmed by the server.
 */
export function syncOwnVotes(
  plans: Array<PokerStory>,
  userId: string,
  known: OwnVotes,
  pending: OwnVotes = {},
): OwnVotes {
  const next: OwnVotes = {};

  for (const story of plans) {
    const own = story.votes.find(v => v.warriorId === userId);
    if (!own) {
      continue;
    }
    const value = pending[story.id] || own.vote || known[story.id];
    if (value) {
      next[story.id] = value;
    }
  }

  return next;
}

export type VoterProgress = {
  id: string;
  name: string;
  voted: number;
};

/** How many stories each participant has voted on, counting people who joined and aren't spectating */
export function voterProgress(plans: Array<PokerStory>, users: Array<PokerUser>): Array<VoterProgress> {
  return users
    .filter(u => !u.spectator && !u.abandoned)
    .map(u => ({
      id: u.id,
      name: u.name,
      voted: plans.filter(story => story.votes.some(v => v.warriorId === u.id)).length,
    }));
}

export type VoteResult = {
  value: string;
  voterIds: Array<string>;
};

/** The values voted for on a story, in the order of the game's point values */
export function voteResults(story: PokerStory, pointValues: Array<string>): Array<VoteResult> {
  const order = (value: string) => {
    const index = pointValues.indexOf(value);
    return index === -1 ? pointValues.length : index;
  };
  const values = [...new Set(story.votes.map(v => v.vote))].sort((a, b) => order(a) - order(b));

  return values.map(value => ({
    value,
    voterIds: story.votes.filter(v => v.vote === value).map(v => v.warriorId),
  }));
}

/** Stories without agreement are worth talking about: no votes, differing votes or someone unsure */
export function needsDiscussion(story: PokerStory): boolean {
  const values = new Set(story.votes.map(v => v.vote));

  return values.size !== 1 || values.has('?');
}

/** Converts a datetime-local input value to a timestamp, null when empty, or undefined if it isn't in the future */
export function parseDeadline(value: string): string | null | undefined {
  if (value === '') {
    return null;
  }
  const date = new Date(value);

  return date.getTime() > Date.now() ? date.toISOString() : undefined;
}
