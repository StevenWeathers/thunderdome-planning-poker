export interface PhaseUser {
  id: string;
  active: boolean;
}

interface PhaseVote {
  userId: string;
  count: number;
}

export interface VotingState {
  items: { groupId: string }[];
  votes: PhaseVote[];
  maxVotes: number;
  allowCumulativeVoting: boolean;
}

interface PhaseState extends VotingState {
  phase: string;
  users: PhaseUser[];
  readyUsers: string[];
}

// Never true without active users, otherwise an empty room would count as everyone being done
function everyActiveUser(users: PhaseUser[], isDone: (user: PhaseUser) => boolean): boolean {
  const activeUsers = users.filter(u => u.active);

  return activeUsers.length > 0 && activeUsers.every(isDone);
}

// Without cumulative voting each group takes one vote, so there may be fewer to cast than the limit
export function votesAvailablePerUser({ items, maxVotes, allowCumulativeVoting }: VotingState): number {
  const groupCount = new Set(items.map(item => item.groupId)).size;

  return allowCumulativeVoting && groupCount > 0 ? maxVotes : Math.min(maxVotes, groupCount);
}

export function votesCast({ votes }: VotingState, userId: string): number {
  return votes.reduce((total, v) => (v.userId === userId ? total + v.count : total), 0);
}

export function hasFinishedVoting(state: VotingState, userId: string): boolean {
  const required = votesAvailablePerUser(state);

  return required > 0 && votesCast(state, userId) >= required;
}

/**
 * Whether every active user has finished the current phase, for phases that can auto advance.
 */
export function isPhaseComplete(state: PhaseState): boolean {
  switch (state.phase) {
    case 'brainstorm':
      return everyActiveUser(state.users, user => state.readyUsers.includes(user.id));
    case 'vote':
      // votes are checked per user so those from users who have left don't count for anyone else
      return everyActiveUser(state.users, user => hasFinishedVoting(state, user.id));
    default:
      return false;
  }
}
