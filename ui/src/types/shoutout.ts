export type ShoutoutAudienceType = 'organization' | 'department' | 'team';

export type CompanyValue = { id: string; name: string };

export type ShoutoutAudience = {
  type: ShoutoutAudienceType;
  id: string;
  name: string;
  /** false for a viewer, set in the list of audiences */
  canPost?: boolean;
  /** those a shoutout shared with it can carry, set in the list of audiences */
  values?: CompanyValue[];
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
  /** none where company values are turned off */
  values?: CompanyValue[];
  createdDate: string;
  reactions: { id: string; userId: string; reaction: string }[];
  canReact: boolean;
  canDelete: boolean;
  isRecipient: boolean;
  hidden: boolean;
};
