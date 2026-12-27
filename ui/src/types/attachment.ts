export type AttachmentKind = 'wiki_page' | 'diagram' | 'sketchboard';

export interface SessionAttachment {
  /** empty for what is listed without having been attached, which can't be taken off */
  id: string;
  kind: AttachmentKind;
  targetId: string;
  title: string;
  ownerName: string;
  path: string;
}

export interface AttachmentTarget {
  kind: AttachmentKind;
  id: string;
  title: string;
  ownerName: string;
  near: boolean;
}
