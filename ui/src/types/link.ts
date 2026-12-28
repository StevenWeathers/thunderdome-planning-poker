export type SessionLinkKind = 'wiki_page' | 'diagram' | 'sketchboard';

export interface SessionLink {
  /** empty for what is listed without having been linked, which can't be taken off */
  id: string;
  kind: SessionLinkKind;
  targetId: string;
  title: string;
  ownerName: string;
  path: string;
}

export interface SessionLinkTarget {
  kind: SessionLinkKind;
  id: string;
  title: string;
  ownerName: string;
  near: boolean;
}

export interface SessionLinkUse {
  type: 'retro' | 'storyboard' | 'poker';
  id: string;
  name: string;
  /** those of the storyboard or Planning Poker story it is on */
  storyId?: string;
  storyName?: string;
  /** without the path prefix */
  path: string;
}
