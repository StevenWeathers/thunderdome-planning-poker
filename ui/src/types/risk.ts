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
};

export type RiskList = {
  risks: Risk[];
  canAdd: boolean;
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
