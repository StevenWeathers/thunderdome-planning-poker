export type RiskBand = 'low' | 'medium' | 'high';

export type RiskResponse = '' | 'avoid' | 'mitigate' | 'transfer' | 'accept';

export type RiskState = 'open' | 'closed' | 'all';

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
};

export type RiskList = {
  risks: Risk[];
  canAdd: boolean;
};

export type RiskOwner = {
  id: string;
  name: string;
};
