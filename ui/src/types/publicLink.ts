export type PublicLinkType = 'wiki_page' | 'storyboard' | 'roadmap' | 'diagram' | 'sketchboard' | 'feedback_portal';

export type ShareLock = {
  reason: string;
  lockedAt: string;
};

/** what is told of a feedback portal, which is named after its project */
export type PublicLinkPortal = {
  title: string;
  requireLogin: boolean;
  moderated: boolean;
  posts: number;
};

export type PublicLink = {
  type: PublicLinkType;
  id: string;
  name: string;
  ownerType: 'organization' | 'department' | 'team' | 'user';
  ownerName: string;
  token: string;
  subpages: boolean;
  lock: ShareLock | null;
  lockedByName: string;
  portal?: PublicLinkPortal;
};
