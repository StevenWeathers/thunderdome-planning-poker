/** where a page is in being signed off */
export type WikiApprovalStatus = '' | 'draft' | 'in_review' | 'approved' | 'changes_requested';

export type WikiApprovalDecisionKind = 'approved' | 'changes_requested';

export type WikiApprovalReviewer = {
  userId: string;
  name: string;
  /** what they last decided, empty when they haven't */
  decision: WikiApprovalDecisionKind | '';
  /** whether the page changed since by enough to need the decision again */
  stale: boolean;
};

export type WikiApprovalDecision = {
  id: string;
  userId: string;
  name: string;
  version: number;
  decision: WikiApprovalDecisionKind;
  comment: string;
  createdAt: string;
  /** whether it still counts */
  current: boolean;
};

export type WikiApproval = {
  /** false for a requirement of a project that does not ask for sign-off, left out for a page */
  enabled?: boolean;
  status: WikiApprovalStatus;
  rule: 'all' | 'min';
  min: number;
  tolerance: number;
  requested: boolean;
  changed: boolean;
  version: number;
  reviewers: WikiApprovalReviewer[];
  history: WikiApprovalDecision[];
};

/** whether a page was checked and found right, and whether that still stands */
export type WikiVerificationStatus = 'unverified' | 'verified' | 'expiring' | 'expired';

export type WikiVerification = {
  status: WikiVerificationStatus;
  /** empty when no one is, or their account is gone */
  verifiedById: string;
  verifiedByName: string;
  /** when it was verified, empty when it is not */
  verifiedAt: string;
  /** the last day, as YYYY-MM-DD, it stands, empty for one that does not end */
  verifiedUntil: string;
};

/** how a wiki's verifications behave */
export type WikiVerifySettings = {
  /** how far an edit may change a verified page, in characters, before it is not verified, null for no limit */
  clearChars: number | null;
  /** whether a page must be approved to be verified */
  requiresApproval: boolean;
};

/** a page of the stale content report */
export type WikiVerifyReportRow = {
  id: string;
  title: string;
  icon: string;
  ownerName: string;
  status: WikiVerificationStatus;
  verifiedUntil: string;
  verifiedByName: string;
  /** days since it was verified, or when it never was, since it was changed */
  ageDays: number;
  labels: string[];
};

/** a page's place in the tree */
export type WikiPageSummary = {
  id: string;
  /** null for a page at the top */
  parentId: string | null;
  title: string;
  position: number;
  /** an emoji shown with the title, empty for none */
  icon: string;
  /** the labels the page has, which a wiki's list of them names */
  labelIds?: string[];
  /** whether the day the page is to be reviewed by has passed */
  reviewOverdue?: boolean;
  /** whether the page was verified, and whether that still stands */
  verification?: WikiVerificationStatus;
  /** when the page was last saved, which the pages under it are ordered by when they are ordered by change */
  updatedAt?: string;
  /** how the pages under this one are ordered, by hand when it isn't said */
  childrenSort?: WikiChildrenSort;
  /** whether the pages under this one are listed below its text */
  showChildren?: boolean;
  /** whether the page limits who can read or change it, by itself or by a page above it */
  restricted?: boolean;
  /** whether the page has a restriction of its own, which the pages under it are held to while they are under it */
  restrictedHere?: boolean;
  /** whether the person can read the page but not change it, because of a restriction */
  readOnly?: boolean;
  /** where the page is in being signed off, empty when it has no reviewers */
  approvalStatus?: WikiApprovalStatus;
  /** whether the page changed since it was approved */
  approvalChanged?: boolean;
};

/** someone a restricted page lets in */
export type WikiRestrictionPerson = {
  userId: string;
  name: string;
  /** whether they may change the page, and not only read it */
  canEdit: boolean;
};

/** who can read and change a page, of those who can open the wiki */
export type WikiRestriction = {
  readRestricted: boolean;
  editRestricted: boolean;
  people: WikiRestrictionPerson[];
  /** the page above that restricts this one, which this one can only narrow */
  inherited: { id: string; title: string } | null;
};

export type WikiChildrenSort = 'manual' | 'title' | 'changed';

/** where a wiki opens, and what is pinned above its tree */
export type WikiHome = {
  /** empty for none */
  homePageId: string;
  pinnedIds: string[];
};

/** a page the person opened lately */
export type WikiRecentPage = {
  id: string;
  title: string;
  icon: string;
  viewedAt: string;
};

/** a label of a wiki, which its pages may have */
export type WikiLabel = {
  id: string;
  name: string;
  /** how many pages have it */
  pages?: number;
};

export type WikiFormat = 'rich' | 'markdown';

/** a stored file, as a page links to it */
export type UploadedFile = {
  url: string;
  name: string;
};

export type WikiFileSettings = {
  canUpload: boolean;
  maxFileBytes: number;
};

/** what a page is written as: rich text's HTML, or a Markdown page's source */
export type WikiContent = {
  format: WikiFormat;
  bodyHtml: string;
  markdown: string;
};

export type WikiPage = Omit<WikiPageSummary, 'verification'> & {
  /** who verified the page and until when */
  verification?: WikiVerification;
  /** color: and a name, or an uploaded image's address, empty for none */
  cover: string;
  format: WikiFormat;
  /** the source of a Markdown page, empty for a rich text one */
  markdown: string;
  /** HTML the server has sanitized */
  bodyHtml: string;
  /** goes up with each save, which says the one it started from */
  version: number;
  /** whether the page has a public link */
  shared?: boolean;
  createdById: string;
  labels?: WikiLabel[];
  /** who the page belongs to, its creator until someone else is chosen */
  ownerId?: string;
  ownerName?: string;
  /** the day, as YYYY-MM-DD, the page is to be reviewed by, empty for none */
  reviewBy?: string;
  updatedByName: string;
  updatedAt: string;
  /** the other pages of the wiki that link to this one */
  backlinks?: { id: string; title: string }[];
  /** the work items the page names by key, of those the reader can open */
  items?: WikiLinkedItem[] | null;
  /** how each link to a page, work item, retro, storyboard or poker game reads to the reader */
  links?: WikiResolvedLink[] | null;
  /** where each embed of content from another service is shown from, those the instance allows */
  embeds?: WikiEmbed[] | null;
  /** set when the page is a decision record */
  decision?: WikiDecision | null;
  /** set when the page is a runbook */
  runbook?: WikiRunbook | null;
};

export type WikiLinkedItem = {
  id: string;
  key: string;
  title: string;
  projectId: string;
  status: string;
  /** todo, in_progress or done */
  statusCategory: string;
  /** a global entry is shown translated by its key, not by its name */
  statusKey: string;
  statusGlobal: boolean;
  type: string;
  typeKey: string;
  typeGlobal: boolean;
  priority: string;
  priorityKey: string;
  priorityGlobal: boolean;
  assignees: string[];
};

/** a work item as a table in a page shows it */
export type WikiEmbeddedItem = Omit<WikiLinkedItem, 'statusCategory'> & {
  statusCategory: string;
  sprint: string;
  release: string;
};

/** a wiki page found by a search, with the IDs that say where it is */
export type WikiSearchResult = WikiItemPage & {
  verification?: WikiVerificationStatus;
  ownerName: string;
  /** the words around those found, which are between U+E000 and U+E001, empty when only the title has them */
  snippet: string;
};

/** a wiki page that names a work item, with the IDs that say where it is */
export type WikiItemPage = {
  id: string;
  title: string;
  projectId: string;
  teamId: string;
  departmentId: string;
  organizationId: string;
};

export type WikiPageVersionSummary = {
  version: number;
  title: string;
  createdByName: string;
  createdAt: string;
};

export type WikiPageVersion = WikiPageVersionSummary & {
  format: WikiFormat;
  markdown: string;
  /** HTML the server has sanitized */
  bodyHtml: string;
};

/** the last thing that happened to a page */
export type WikiChange = {
  id: string;
  title: string;
  icon: string;
  kind: 'created' | 'edited' | 'moved' | 'restored' | 'deleted';
  version: number;
  /** empty when their account is gone */
  userName: string;
  changedAt: string;
};

export type WikiTrashedPage = {
  id: string;
  title: string;
  /** it and those deleted with it */
  pages: number;
  createdById: string;
  deletedByName: string;
  deletedAt: string;
};

/** the owner of a wiki that a page can be sent to */
export type WikiTarget = {
  kind: 'project' | 'team' | 'department' | 'organization';
  id: string;
  name: string;
  departmentId: string;
  organizationId: string;
  /** where the owner is in the API, which the wiki's routes are under */
  apiPrefix: string;
  /** where its wiki is in the app, without the instance's path prefix */
  wikiPath: string;
};

/** where a page sent to another wiki went */
export type WikiTransferResult = {
  id: string;
  target: WikiTarget;
};

/** what a table of work items in a page can be made from */
export type WikiEmbedOptions = {
  projects: { key: string; name: string }[];
  /** matched by name, shown translated when global */
  statuses: { name: string; key: string; isGlobal: boolean }[];
  types: { name: string; key: string; isGlobal: boolean }[];
  sprints: string[];
  releases: string[];
  labels: string[];
  assignees: string[];
};

/** a question asked in a wiki, as a list of them shows it */
export type WikiQuestionSummary = {
  id: string;
  title: string;
  /** empty when the account is gone */
  askerId: string;
  askerName: string;
  /** the page it is about, empty for none */
  pageId: string;
  pageTitle: string;
  labelIds: string[];
  answerCount: number;
  /** whether an answer was chosen */
  accepted: boolean;
  closed: boolean;
  /** whether the person is told of the answers */
  watching: boolean;
  createdDate: string;
  updatedDate: string;
};

export type WikiAnswer = {
  id: string;
  userId: string;
  userName: string;
  avatar: string;
  gravatarHash: string;
  pictureUrl: string;
  /** HTML the server has sanitized */
  bodyHtml: string;
  votes: number;
  /** whether the person voted it up */
  voted: boolean;
  accepted: boolean;
  /** the page it was made into or added to, empty for none */
  promotedPageId: string;
  promotedPageTitle: string;
  createdDate: string;
  updatedDate: string;
};

export type WikiQuestion = WikiQuestionSummary & {
  bodyHtml: string;
  acceptedAnswerId: string;
  closedByName: string;
  answers: WikiAnswer[];
};

export type WikiQuestionFilter = 'all' | 'unanswered' | 'answered' | 'mine';

/** what asking or changing a question holds */
export type WikiQuestionInput = { title: string; bodyHtml: string; pageId: string; labelIds: string[] };

export type WikiDecisionStatus = 'proposed' | 'accepted' | 'rejected' | 'deprecated' | 'superseded';

export const WIKI_DECISION_STATUSES: WikiDecisionStatus[] = [
  'proposed',
  'accepted',
  'rejected',
  'deprecated',
  'superseded',
];

/** a decision record another is linked to */
export type WikiDecisionLink = {
  pageId: string;
  number: number;
  title: string;
  status: WikiDecisionStatus;
};

/** what makes a page a decision record */
export type WikiDecision = {
  number: number;
  status: WikiDecisionStatus;
  /** the day it was decided, as YYYY-MM-DD, empty for none */
  decidedOn: string;
  supersedes: WikiDecisionLink | null;
  /** the records that replace it, the latest first */
  supersededBy: WikiDecisionLink[];
};

/** a record as the decision log shows it */
export type WikiDecisionRow = {
  pageId: string;
  number: number;
  title: string;
  icon: string;
  status: WikiDecisionStatus;
  date: string;
  ownerName: string;
  labels: string[];
  /** the number of the latest record that replaces it, 0 for none */
  supersededByNumber: number;
};

/** how a link in a page reads to the person looking at it, a restricted one says nothing of what it is called */
export type WikiResolvedLink = {
  kind: 'page' | 'item' | 'retro' | 'storyboard' | 'game';
  id: string;
  projectId?: string;
  /** what the page calls the link */
  text: string;
  state: 'ok' | 'deleted' | 'restricted';
  /** empty unless the link can be opened */
  title: string;
};

/** a link in a page whose target has been deleted */
export type WikiBrokenLink = {
  pageId: string;
  pageTitle: string;
  kind: WikiResolvedLink['kind'];
  id: string;
  text: string;
};

export type WikiRunbookSeverity = 'sev1' | 'sev2' | 'sev3' | 'sev4';

export const WIKI_RUNBOOK_SEVERITIES: WikiRunbookSeverity[] = ['sev1', 'sev2', 'sev3', 'sev4'];

/** a service of the catalog that a runbook is for */
export type WikiRunbookService = {
  id: string;
  name: string;
  lifecycle: string;
  /** where the service is in the app */
  path: string;
};

/** an incident a runbook was used in */
export type WikiRunbookIncident = {
  itemId: string;
  projectId: string;
  key: string;
  title: string;
  severity: WikiRunbookSeverity;
};

/** what makes a page a runbook */
export type WikiRunbook = {
  /** the worst incident it is for, empty for any */
  severity: WikiRunbookSeverity | '';
  /** the day it was last followed through, as YYYY-MM-DD, empty for never */
  lastTestedOn: string;
  services: WikiRunbookService[];
  incidents: WikiRunbookIncident[];
};

/** a runbook as the list shows it */
export type WikiRunbookRow = {
  pageId: string;
  title: string;
  icon: string;
  severity: WikiRunbookSeverity | '';
  lastTestedOn: string;
  /** how many days ago it was tested, -1 for never */
  testedDays: number;
  verification: WikiVerificationStatus;
  verifiedUntil: string;
  ownerName: string;
  labels: string[];
  services: WikiRunbookService[];
};

/** a link of an allowed service a page embeds, with the address the server says it is shown from */
export interface WikiEmbed {
  service: string;
  name: string;
  url: string;
  embedUrl: string;
}

/** a service the instance lets pages embed, with the names a link of it has */
export interface WikiEmbedService {
  Key: string;
  Name: string;
  Hosts: string[];
}
