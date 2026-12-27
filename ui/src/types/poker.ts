export type PokerGame = {
  activePlanId?: string;
  autoFinishVoting: boolean;
  voteTimeLimitSec?: number;
  voteTimeAutoEnd?: boolean;
  createdDate: Date;
  hideVoterIdentity: boolean;
  id: string;
  joinCode?: string;
  leaderCode?: string;
  leaders: Array<String>;
  name: string;
  plans: Array<PokerStory>;
  pointAverageRounding: string;
  pointValuesAllowed: Array<string>;
  estimationScale?: { values: Array<string> | null };
  updatedDate: Date;
  users: Array<PokerUser>;
  votingLocked: boolean;
  teamId?: string;
  endTime?: Date;
  endReason?: string;
  votingMode?: 'sync' | 'async' | 'affinity';
  asyncPhase?: 'setup' | 'voting' | 'review';
  votingDeadline?: string | null;
  affinityPhase?: 'setup' | 'sorting' | 'review' | 'confirmed';
  affinityConfirmed?: boolean;
  affinityTurn?: AffinityTurn;
};

export type PokerStory = {
  id: string;
  name: string;
  type: string;
  referenceId?: string;
  link?: string;
  description?: string;
  acceptanceCriteria?: string;
  active: boolean;
  points: string;
  priority: number;
  skipped: boolean;
  voteEndTime: Date;
  voteStartTime: Date;
  voteTimeExtensionSec?: number;
  previousRounds?: Array<PokerStoryRound>;
  votes: Array<PokerStoryVote>;
  position: number;
  /** the facilitator's discussion notes, sanitized HTML */
  notes?: string;
  /** why the story was given its points */
  finalRationale?: string;
  /** the story lacks information to be pointed */
  needsInfo?: boolean;
  /** what is missing */
  needsInfoNote?: string;
  /** the Affinity Estimation column the story is in, empty while unsized */
  affinityColumn?: string;
  /** the team kept moving the story between columns */
  contested?: boolean;
};

export type PokerStoryVote = {
  vote: string;
  warriorId: string;
  /** why the user voted this way, once the votes are revealed */
  comment?: string;
};

export type PokerUser = {
  abandoned: boolean;
  active: boolean;
  avatar: string;
  gravatarHash: string;
  id: string;
  name: string;
  rank: string;
  spectator: boolean;
};

export type PokerStoryRound = {
  round: number;
  votes: Array<PokerStoryVote>;
  voteStartTime: Date;
  voteEndTime: Date;
};

/** how an Affinity Estimation game is sorted, and whose turn it is when in turns */
export type AffinityTurn = {
  style: 'free' | 'turns';
  userId: string;
  allPassed: boolean;
  /** grows with every change, so one arriving late can be dropped */
  seq?: number;
};
