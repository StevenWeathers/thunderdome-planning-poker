export type CatalogLifecycle = 'experimental' | 'production' | 'deprecated';
export type CatalogLinkKind = 'repository' | 'dashboard' | 'on_call' | 'documentation' | 'other';
export type CatalogRelatedKind = 'projects' | 'wiki-pages' | 'items' | 'releases';

export type CatalogLink = {
  kind: CatalogLinkKind;
  name: string;
  url: string;
};

export type CatalogService = {
  id: string;
  name: string;
  description: string;
  lifecycle: CatalogLifecycle;
  /** 1 is the most critical, 0 when none was chosen */
  tier: number;
  ownerTeamId?: string;
  ownerTeamName?: string;
  labels: string[];
  /** the owner, only the one it has is set; a department's organization is given as well */
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
  dependsOnCount: number;
  usedByCount: number;
  createdAt: string;
  updatedAt: string;
};

export type CatalogServiceRef = {
  id: string;
  name: string;
  lifecycle: CatalogLifecycle;
};

export type CatalogRelated = {
  id: string;
  title: string;
  key?: string;
  detail?: string;
  projectId?: string;
  /** the page path of the owner of a wiki page's wiki */
  wikiOwner?: string;
};

/** a linked wiki page that is a runbook */
export type CatalogRunbook = {
  id: string;
  title: string;
  severity: string;
  lastTestedOn: string;
  verification: string;
  wikiOwner: string;
};

export type CatalogServiceDetail = CatalogService & {
  links: CatalogLink[];
  dependsOn: CatalogServiceRef[];
  usedBy: CatalogServiceRef[];
  projects: CatalogRelated[];
  wikiPages: CatalogRelated[];
  runbooks?: CatalogRunbook[];
  items: CatalogRelated[];
  releases: CatalogRelated[];
};

export type CatalogFilter = {
  q: string;
  ownerTeamId: string;
  tier: string;
  lifecycle: string;
  label: string;
  unowned: boolean;
};
