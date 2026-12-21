export type PublicLinkType = 'wiki_page' | 'storyboard' | 'roadmap';

export type ShareLock = {
  reason: string;
  lockedAt: string;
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
};
