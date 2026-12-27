// minutes each timed phase may take, 0 is untimed
export type RetroPhaseLimits = {
  brainstorm: number;
  group: number;
  vote: number;
  discuss: number;
  action: number;
};

export type Retro = {
  actionItems: Array<RetroAction>;
  allowCumulativeVoting: boolean;
  brainstormVisibility: string;
  createdDate: string;
  facilitatorCode: string;
  facilitators: Array<string>;
  format: string;
  hideVotesDuringVoting: boolean;
  groups: Array<RetroGroup>;
  id: string;
  items: Array<RetroItem>;
  anonymousItems: boolean;
  discussionPhase: boolean;
  // the group everyone looks at while discussing, empty when none is
  focusGroupId: string;
  joinCode: string;
  maxVotes: number;
  name: string;
  ownerId: string;
  phase: string;
  phaseTimeLimits: RetroPhaseLimits;
  readyUsers: Array<string>;
  tagOptions: Array<string>;
  teamId: string;
  teamName: string;
  template: { id?: string; name?: string; format: RetroTemplateFormat };
  updatedDate: string;
  users: Array<RetroUser>;
  votes: Array<RetroVote>;
};

export type RetroAction = {
  comments: Array<RetroActionComment>;
  completed: boolean;
  content: string;
  // YYYY-MM-DD, empty when the action has no due date
  dueDate?: string;
  // the group of feedback the action came out of, empty when it came from none
  groupId?: string;
  groupName?: string;
  assignees: Array<RetroUser>;
  id: string;
  retroId: string;
  // set instead of retroId for an action item made in a Sprint Review, with the feedback it came from
  sprintReviewId?: string;
  feedbackId?: string;
  teamId?: string;
  teamName?: string;
};

export type RetroActionCommentReaction = {
  comment_id: string;
  created_date: string;
  id: string;
  reaction: string;
  updated_date: string;
  user_id: string;
};

export type RetroActionComment = {
  parent_id?: string | null;
  comment: string;
  created_date: string;
  id: string;
  reactions?: Array<RetroActionCommentReaction>;
  retro_id: string;
  updated_date: string;
  user_id: string;
};

export type RetroItemCommentReaction = {
  comment_id: string;
  created_date: string;
  id: string;
  reaction: string;
  updated_date: string;
  user_id: string;
};

export type RetroItemComment = {
  parent_id?: string | null;
  comment: string;
  created_date: string;
  id: string;
  item_id: string;
  reactions?: Array<RetroItemCommentReaction>;
  updated_date: string;
  user_id: string;
};

export type RetroItemReaction = {
  created_date: string;
  id: string;
  item_id: string;
  reaction: string;
  updated_date: string;
  user_id: string;
};

export type RetroGroup = {
  id: string;
  name: string;
  discussed?: boolean;
  voteCount?: number;
  votes?: Array<RetroVote>;
  items?: Array<RetroItem>;
};

export type RetroItem = {
  comments?: Array<RetroItemComment>;
  content: string;
  groupId: string;
  id: string;
  reactions?: Array<RetroItemReaction>;
  tags?: Array<string>;
  type: string;
  userId: string;
};

export type RetroTag = {
  id: string;
  name: string;
  isPublic: boolean;
  organizationId: string | null;
  teamId: string | null;
};

export type RetroUser = {
  memberDisabled?: boolean;
  active: boolean;
  avatar: string;
  gravatarHash: string;
  id: string;
  name: string;
  pictureUrl?: string;
};

export type RetroVote = {
  groupId: string;
  userId: string;
  count: number;
};

export type RetroTemplateColumn = {
  name: string;
  label: string;
  color: 'red' | 'blue' | 'green' | 'yellow' | 'purple' | 'teal' | 'orange' | '';
  icon: 'smiley' | 'frown' | 'question' | 'angry' | '';
};
export type RetroTemplateFormat = {
  columns: RetroTemplateColumn[];
};

export type RetroTrendPoint = {
  retroId: string;
  name: string;
  date: string;
  participants: number;
  joined: number;
  itemsByColumn: Record<string, number>;
  actionsTotal: number;
  actionsDone: number;
  rotiAverage: number;
  rotiCount: number;
};

export type RetroTrendTag = {
  tag: string;
  retros: number;
  items: number;
};

export type RetroTrends = {
  retros: RetroTrendPoint[];
  tags: RetroTrendTag[];
  teamMembers: number;
};

export type RetroFollowThroughPoint = {
  retroId: string;
  name: string;
  date: string;
  created: number;
  completed: number;
  carriedOver: number;
  overdue: number;
};

export type RetroFollowThroughPerson = {
  disabled?: boolean;
  id: string;
  name: string;
  avatar: string;
  gravatarHash: string;
};

export type RetroFollowThroughAction = {
  id: string;
  retroId: string;
  retroName: string;
  content: string;
  // YYYY-MM-DD, empty when the action has no due date
  dueDate: string;
  overdue: boolean;
  ageDays: number;
  carriedOver: boolean;
  assignees: RetroFollowThroughPerson[];
};

export type RetroFollowThrough = {
  retros: RetroFollowThroughPoint[];
  summary: { created: number; completed: number; open: number; carriedOver: number; overdue: number };
  open: RetroFollowThroughAction[];
  openTotal: number;
  people: RetroFollowThroughPerson[];
  openRetros: { id: string; name: string }[];
};
