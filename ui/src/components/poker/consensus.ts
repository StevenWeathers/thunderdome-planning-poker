export interface ConsensusVote {
  warriorId: string;
  vote: string;
}

export interface ConsensusUser {
  id: string;
  spectator?: boolean;
}

export interface Consensus {
  value: string;
  count: number;
  total: number;
  percentage: number;
}

const NON_ESTIMATES = ['?', '☕️'];

// Votes from spectators never count. Users no longer in the game are treated as participants.
export function countedVotes<V extends ConsensusVote>(votes: V[], users: ConsensusUser[]): V[] {
  const spectators = new Set(users.filter(u => u.spectator).map(u => u.id));
  return votes.filter(v => !spectators.has(v.warriorId));
}

// Tie rule: the most voted value wins; on a tie the highest point value wins, then "?" and the coffee card.
// pointValues are expected in ascending order. Votes outside pointValues are ignored.
export function getConsensus(votes: ConsensusVote[], pointValues: string[], users: ConsensusUser[]): Consensus {
  const counted = countedVotes(votes, users);
  const total = counted.length;
  const priority = [
    ...pointValues.filter(p => !NON_ESTIMATES.includes(p)).reverse(),
    ...NON_ESTIMATES.filter(p => pointValues.includes(p)),
  ];
  let value = '';
  let count = 0;

  for (const p of priority) {
    const c = counted.filter(v => v.vote === p).length;
    if (c > count) {
      value = p;
      count = c;
    }
  }

  return { value, count, total, percentage: total > 0 ? Math.round((count / total) * 100) : 0 };
}

// Parses a story's points for totalling; "1/2" is 0.5, anything non numeric is NaN.
export function parsePoints(points: string): number {
  if (points === '1/2') {
    return 0.5;
  }
  return parseFloat(points);
}

export function sumPoints(plans: { points: string }[]): number {
  const total = plans.reduce((sum, p) => {
    const n = parsePoints(p.points);
    return isNaN(n) ? sum : sum + n;
  }, 0);
  // avoid float noise such as 0.1 + 0.2
  return Math.round(total * 100) / 100;
}
