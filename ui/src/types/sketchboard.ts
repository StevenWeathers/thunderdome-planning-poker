import type { SketchElement } from '../components/sketchboard/sketchModel';

/** the colors a canvas may have, the usual one being empty */
export type CanvasColor = '' | 'gray' | 'blue' | 'yellow' | 'pink';

export type Sketchboard = {
  background?: CanvasColor;
  id: string;
  name: string;
  description: string;
  /** goes up each time the elements are saved */
  revision: number;
  elementCount: number;
  updatedAt: string;
  /** whether the viewer made it or admins its owner */
  canDelete: boolean;
  /** only given when one sketchboard is read, back to front */
  elements?: SketchElement[];
  /** the IDs of its labels, and whether the viewer marked it, only given in lists */
  labels?: string[];
  favorite?: boolean;
};

export type SketchboardLabel = {
  id: string;
  name: string;
  color: string;
  /** belongs to an owner above, where it is changed */
  inherited?: boolean;
};

export type SketchboardTemplate = {
  id: string;
  name: string;
  inherited?: boolean;
};

export type SketchboardTemplates = {
  templates: SketchboardTemplate[];
  canSave: boolean;
  canDelete: boolean;
};

export type SketchboardContent = {
  background?: CanvasColor;
  elements: import('../components/sketchboard/sketchModel').SketchElement[];
};

export type SketchboardHistoryEntry = {
  id: string;
  kind: 'created' | 'edited' | 'restored';
  createdBy: string;
  startedAt: string;
  updatedAt: string;
  changes: { added: number; removed: number; changed: number; moved: number; background: boolean };
  /** the board as the entry left it, only with a single one */
  content?: SketchboardContent;
};

export type SketchboardVersion = {
  /** where its sign-off stands, left out when no one was asked */
  approvalStatus?: 'in_review' | 'approved' | 'changes_requested';
  version: number;
  name: string;
  note: string;
  createdBy: string;
  createdAt: string;
  /** only with a single one */
  content?: SketchboardContent;
};

export type SketchboardComment = {
  id: string;
  user_id: string;
  user_name: string;
  avatar: string;
  gravatarHash: string;
  pictureUrl: string;
  comment: string;
  created_date: string;
  updated_date: string;
  parent_id: string | null;
  reactions: { id: string; user_id: string; reaction: string }[];
  /** the element the thread is about, empty for the board, with what it was when commented on */
  targetId: string;
  targetType: string;
  targetText: string;
  resolvedAt: string | null;
  resolvedByName: string;
};

export type SketchboardApprover = {
  userId: string;
  name: string;
  decision: '' | 'approved' | 'changes_requested';
  note: string;
  decidedAt?: string;
};

export type SketchboardApproval = {
  /** how many must approve, 0 for all asked */
  min: number;
  approvers: SketchboardApprover[];
};

export type SharedSketchboard = {
  name: string;
  version: number;
  publishedAt: string;
  content: { elements: SketchElement[]; background?: CanvasColor };
};

export type WikiSketchboard = {
  id: string;
  ownerName: string;
  name: string;
  /** the newest published one, 0 when none has been */
  version: number;
};

export type ItemSketchboard = {
  id: string;
  name: string;
  attached: boolean;
  /** an element of it links to the item */
  onShape: boolean;
};

export type SketchboardTarget = {
  kind: 'project' | 'team' | 'department' | 'organization';
  id: string;
  name: string;
};
