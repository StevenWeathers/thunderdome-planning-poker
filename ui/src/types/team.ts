import type { Sprint } from './sprint';
import type { LinkedItem } from './workitem';

export type Team = {
  createdDate: string;
  id: string;
  name: string;
  /** one of the label colors, gray when none was chosen */
  color?: string;
  /** when the logo was uploaded in milliseconds, 0 when there is none */
  logoVersion?: number;
  updatedDate: string;
  organization_id?: string;
  department_id?: string;
  /** named only in the administrator's list of every team */
  organizationName?: string;
  departmentName?: string;
};

export type TeamUser = {
  /** disabled at this level, rather than only above it */
  disabledHere?: boolean;
  disabled?: boolean;
  avatar: string;
  email: string;
  gravatarHash: string;
  id: string;
  name: string;
  role: string;
  pictureUrl?: string;
  country?: string;
  title?: string;
  notes?: string;
  inheritedTitle?: string;
  inheritedTitleSource?: 'department' | 'organization';
};

export type TeamCheckin = {
  blockers: string;
  checkinDate: string;
  comments: Array<CheckinComment>;
  createdDate: string;
  discuss: string;
  goalsMet: boolean;
  id: string;
  today: string;
  updatedDate: string;
  user: Array<TeamUser>;
  yesterday: string;
  /** the work items named under yesterday, today and blockers, as the person looking may see them */
  workItems?: Array<CheckinWorkItem>;
  /** the teammates who offered to help with the blockers, the first to offer first */
  helpOffers?: Array<CheckinHelpOffer>;
};

export type CheckinHelpOffer = {
  userId: string;
  userName: string;
  createdDate: string;
};

export type CheckinWorkItem = {
  field: 'yesterday' | 'today' | 'blockers';
  item: LinkedItem;
};

export type CheckinComment = {
  checkin_id: string;
  comment: string;
  created_date: string;
  id: string;
  updated_date: string;
  user_id: string;
  /** the comment this replies to, null for one that starts a thread */
  parent_id?: string | null;
  reactions?: Array<{ id: string; comment_id: string; user_id: string; reaction: string; created_date: string }>;
};

export type InviteUserRequest = {
  email: string;
  role: string;
};

export type AddUserRequest = {
  user_id: string;
  role: string;
};

export type UserTitle = {
  id: string;
  organizationId: string;
  name: string;
  createdAt: string;
  updatedAt: string;
};

export type DirectoryProfile = {
  skills: string[];
  timezone: string;
  askMeAbout: string;
  showTitle: boolean;
  showSkills: boolean;
  showTimezone: boolean;
  showAskMeAbout: boolean;
};

export type DirectoryEntry = {
  id: string;
  name: string;
  avatar: string;
  gravatarHash: string;
  pictureUrl?: string;
  /** only the fields the person chose to share are filled in */
  title: string;
  /** primary organization role, always shown */
  orgRole: string;
  skills: string[];
  timezone: string;
  askMeAbout: string;
  teams: { id: string; name: string }[];
  /** the contact details the person looking may see */
  contacts?: { fieldId: string; name: string; type: ContactFieldType; value: string; section?: ContactSection }[];
  canEditContacts?: boolean;
  canEditAbout?: boolean;
};

export type ContactFieldType = 'text' | 'phone' | 'email' | 'link';

/** where a field shows on a profile */
export type ContactSection = 'contact' | 'about';

export type ContactField = {
  id: string;
  name: string;
  type: ContactFieldType;
  visibility: 'members' | 'admins';
  memberEditable: boolean;
  section: ContactSection;
};

export type MemberContacts = {
  fields: (ContactField & {
    value: string;
    hidden: boolean;
    editable: boolean;
    updatedByName: string;
    updatedAt: string | null;
  })[];
  externalId: string;
  isAdmin: boolean;
};

export type OrganizationTreeNode = DirectoryEntry & {
  /** org role names, the primary one first */
  roles: string[];
  leads: {
    id: string;
    name: string;
    roleName: string;
    roleKind: OrganizationRoleKind;
    isPrimary: boolean;
    disabled?: boolean;
  }[];
  reportCount: number;
  /** listed under a lead who isn't their primary one */
  secondary: boolean;
};

export type OrganizationTreeBranch = {
  nodes: OrganizationTreeNode[];
  total: number;
  unassignedTotal: number;
};

export type OrganizationImportResult = {
  rows: number;
  roleChanges: number;
  linksAdded: number;
  primaryChanged: number;
  contactChanges: number;
  ignoredColumns: string[];
  errors: { row: number; code: string; value: string }[];
  applied: boolean;
};

export type OrganizationReportingSuggestion = {
  userId: string;
  userName: string;
  leadId: string;
  leadName: string;
  teamName: string;
};

export type DirectorySkill = {
  /** its place in the organization catalog, empty outside one */
  id: string;
  name: string;
  count: number;
};

export type DigestSetting = {
  enabled: boolean;
  /** a bitmask of the weekdays it is sent on, Sunday is 1, Monday 2, Tuesday 4 and so on */
  weekdays: number;
  sendHour: number;
  /** blank follows the team's check-in time zone */
  timezone: string;
};

export type DigestCheckin = {
  name: string;
  checkinDate: string;
  yesterday: string;
  today: string;
  blockers: string;
  goalsMet: boolean;
};

export type DigestItem = {
  id: string;
  key: string;
  title: string;
  projectId: string;
  projectName: string;
  status: string;
};

export type DigestItems = {
  total: number;
  items: DigestItem[];
};

export type TeamDigest = {
  teamId: string;
  teamName: string;
  since: string;
  until: string;
  checkins: DigestCheckin[];
  checkinTotal: number;
  goalsMetTotal: number;
  blockerTotal: number;
  itemsCompleted: DigestItems;
  itemsStarted: DigestItems;
  itemsBlocked: DigestItems;
  itemsAdded: DigestItems;
};

export type OrganizationRoleKind = 'reporting' | 'support';

export type OrganizationRoleReviewAccess = 'none' | 'direct' | 'all';

export type OrganizationRole = {
  id: string;
  organizationId: string;
  name: string;
  group: string;
  kind: OrganizationRoleKind;
  position: number;
  canRequestFeedback: boolean;
  canWriteReviews: boolean;
  reviewAccess: OrganizationRoleReviewAccess;
  memberCount: number;
  /** set for a role only its department uses */
  departmentId?: string;
  departmentName?: string;
};

export type OrganizationRoleMerge = {
  departments: string[];
  members: number;
  gains: { userName: string; departmentName: string; writeReviews: boolean; reviewAccess: string }[];
};

export type OrganizationReportingLink = {
  id: string;
  userId: string;
  userName: string;
  leadId: string;
  leadName: string;
  roleId: string;
  roleName: string;
  roleKind: OrganizationRoleKind;
  isPrimary: boolean;
  startedAt: string;
  /** the lead reads reviews from before the line too */
  reviewHistory: boolean;
  /** set while that end is disabled, and the line grants nothing; only given to those who manage members */
  userDisabled?: boolean;
  leadDisabled?: boolean;
};

export type OrganizationStructureLogEntry = {
  id: string;
  action: string;
  actorName: string;
  userName: string;
  leadName: string;
  roleName: string;
  createdAt: string;
};

export type OrganizationUserRole = {
  userId: string;
  roleId: string;
  name: string;
  isPrimary: boolean;
  departmentId?: string;
};

export type MemberProfile = DirectoryEntry & {
  bio: string;
  /** YYYY-MM-DD, empty when not recorded */
  startDate: string;
  /** these two are only filled in for the person themselves */
  showBio: boolean;
  showAskMeAbout: boolean;
  updatedAt: string | null;
  roles: string[];
  leads: OrganizationTreeNode['leads'];
  reports: { id: string; name: string; roleName: string; roleKind: OrganizationRoleKind; disabled?: boolean }[];
  isSelf: boolean;
  isAdmin: boolean;
  accountAskMeAbout: string;
  showSkills: boolean;
  skillEntries: MemberSkill[];
  accountSkills: string[];
  showCredentials: boolean;
  credentials: MemberCredential[];
};

export type CredentialKind = 'certification' | 'course' | 'other';

export type CredentialSkill = { id: string; name: string };

export interface ProfileImportResult {
  rows: number;
  added: number;
  updated: number;
  unchanged: number;
  errors: OrganizationImportResult['errors'];
  applied: boolean;
}

export interface ExpiringCredential {
  id: string;
  userId: string;
  userName: string;
  name: string;
  issuer: string;
  expiryDate: string;
  expired: boolean;
  verified: boolean;
}

export type SkillMatrixSkill = { id: string; name: string; category: string; holders: number; learners: number };

export type SkillMatrixCell = { skillId: string; learning: boolean; level: string; mentor: boolean };

export type SkillMatrix = {
  skills: SkillMatrixSkill[];
  people: { id: string; name: string; cells: SkillMatrixCell[] }[];
  skillTotal: number;
  peopleTotal: number;
  categories: string[];
  manyLearners: number;
  canExport: boolean;
};

export type OrganizationCredential = { id: string; kind: CredentialKind; name: string; issuer: string };

export type MemberCredential = {
  id: string;
  kind: CredentialKind;
  name: string;
  issuer: string;
  /** dates are YYYY-MM-DD, empty when not recorded */
  earnedDate: string;
  expiryDate: string;
  credentialNumber: string;
  url: string;
  skills: CredentialSkill[];
  expired: boolean;
  verifiedAt: string | null;
  addedByAdmin: boolean;
  /** admins see it even while the section is hidden */
  adminVisible: boolean;
};

export type DirectoryOption = { id: string; name: string };

export type DirectoryFilterOptions = {
  teams: DirectoryOption[];
  departments: DirectoryOption[];
  roles: DirectoryOption[];
  certifications: string[];
};

export type SkillPerson = {
  id: string;
  name: string;
  avatar: string;
  gravatarHash: string;
  pictureUrl: string;
  level: MemberSkillLevel;
  mentor: boolean;
};

export type MemberSkillLevel = '' | 'beginner' | 'intermediate' | 'advanced' | 'expert';

export type MemberSkill = {
  skillId: string;
  name: string;
  category: string;
  /** wanted to be learned, not held */
  learning: boolean;
  level: MemberSkillLevel;
  mentor: boolean;
  pending: boolean;
  retired: boolean;
};

export type OrganizationProfileSettings = { enabled: boolean; reviewMonths: number; prompt: boolean };

export type OrganizationProfileCompletion = {
  members: number;
  filledIn: number;
  withBio: number;
  withAskMeAbout: number;
};

export type OrganizationSkill = {
  id: string;
  name: string;
  category: string;
  status: 'active' | 'pending' | 'retired';
  suggestedByName?: string;
};

export type OrganizationSkillCatalog = { openCatalog: boolean; isAdmin: boolean; skills: OrganizationSkill[] };

/** the guided stand-up a team is stepping through */
export interface Standup {
  date: string;
  userIds: string[];
  /** whose turn it is, one past the last person being the parking lot */
  position: number;
  timerSeconds: number;
  /** how long the turn had been going when this was read */
  elapsedSeconds: number;
}

/** an active sprint of a team as its check-in page shows it */
export interface TeamSprintSummary {
  projectName: string;
  sprint: Sprint;
  /** the unfinished items that need attention */
  items: {
    item: { id: string; projectId: string; itemKey: string; title: string };
    flagged: boolean;
    flagReason: string;
    blocked: boolean;
    /** days in progress without its status changing, zero when not long enough to tell of */
    staleDays: number;
  }[];
}

/** What is needed of a team to load the default settings of its sessions */
export type DefaultsTeam = Pick<Team, 'id' | 'name' | 'organization_id' | 'department_id'> & { subscribed?: boolean };
