import type { InitiativeStatus } from './initiative';

export type RiskBand = 'low' | 'medium' | 'high';

export type RiskResponse = '' | 'avoid' | 'mitigate' | 'transfer' | 'accept';

export type RiskState = 'open' | 'closed' | 'all';

/** where a risk is registered, or may be moved to */
export type RiskSource = {
  kind: 'organization' | 'department' | 'team' | 'project';
  id: string;
  name: string;
  /** what a department or team is in */
  organizationId?: string;
  departmentId?: string;
  /** how many linked work items moving there would remove */
  linksRemoved?: number;
  /** how many of its labels moving there would remove */
  labelsRemoved?: number;
  initiativesRemoved?: number;
};

export interface RiskRating {
  likelihood: number;
  impact: number;
  score: number;
  band: RiskBand;
  /** empty for the rating a risk had when history began, and for those since deleted */
  userName: string;
  createdAt: string;
}

/** a risk as told of on what it is tied to */
export interface RiskRef {
  id: string;
  title: string;
  likelihood: number;
  impact: number;
  score: number;
  band: RiskBand;
  closed: boolean;
  source: RiskSource;
}

export interface RiskInitiative {
  id: string;
  title: string;
  status: InitiativeStatus;
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
}

export interface RiskInitiatives {
  items: RiskInitiative[];
  /** how many linked initiatives the viewer can't open */
  hiddenCount: number;
  canLink: boolean;
}

export type RiskLabel = {
  id: string;
  name: string;
  color: string;
  /** what defines it */
  kind: RiskSource['kind'];
  /** whether the register listing it defines it, rather than what is above */
  own: boolean;
};

export type RiskLabelList = {
  labels: RiskLabel[];
  canManage: boolean;
};

/** the retro or storyboard a risk was raised in */
export type RiskOrigin = {
  type: 'retro' | 'storyboard';
  name: string;
  path: string;
};

export type RiskImportError = {
  row: number;
  code: string;
  value?: string;
};

export type RiskImportResult = {
  imported: number;
  errors: RiskImportError[];
};

export type RiskItem = {
  id: string;
  key: string;
  title: string;
  project: string;
  projectId: string;
};

export type RiskItems = {
  items: RiskItem[];
  hiddenCount: number;
  canLink: boolean;
};

export type RiskInput = {
  title: string;
  description: string;
  likelihood: number;
  impact: number;
  response: RiskResponse;
  mitigationPlan: string;
  ownerId: string;
  reviewDate: string;
  /** left out, a saved risk keeps its labels */
  labelIds?: string[];
};

export type Risk = RiskInput & {
  id: string;
  score: number;
  band: RiskBand;
  ownerName: string;
  /** false for an owner who has since left, been disabled or become a viewer */
  ownerHasAccess: boolean;
  closedAt: string | null;
  closedByName: string;
  createdAt: string;
  updatedAt: string;
  canEdit: boolean;
  canReopen: boolean;
  canDelete: boolean;
  canMove: boolean;
  source: RiskSource;
  /** registered below what lists it, and changed there */
  rolledUp: boolean;
  /** whether the person is told of changes to it */
  watching: boolean;
  labels: RiskLabel[];
};

export type RiskList = {
  risks: Risk[];
  canAdd: boolean;
  canManageLabels: boolean;
};

export type RiskOwner = {
  id: string;
  name: string;
};

export type RiskComment = {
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
};
