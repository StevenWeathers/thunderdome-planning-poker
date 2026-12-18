export type ShoutoutAudienceType = 'organization' | 'department' | 'team';

export type ShoutoutAudience = {
  type: ShoutoutAudienceType;
  id: string;
  name: string;
  /** false for a viewer, set in the list of audiences */
  canPost?: boolean;
};

export type ShoutoutUser = {
  id: string;
  name: string;
  avatar: string;
  gravatarHash: string;
  pictureUrl: string;
};

/** an entry of the feed, a shoutout or a check-in kudo */
export type Shoutout = {
  id: string;
  kind: 'shoutout' | 'kudo';
  audience: ShoutoutAudience;
  /** null once their account is gone */
  author: ShoutoutUser | null;
  recipients: ShoutoutUser[];
  /** plain text for a shoutout, sanitized HTML for a kudo */
  message: string;
  createdDate: string;
  reactions: { id: string; userId: string; reaction: string }[];
  canReact: boolean;
  canDelete: boolean;
  isRecipient: boolean;
  hidden: boolean;
};
