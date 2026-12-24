import type { WikiApprovalStatus } from './wiki';
export type ItemLookupKind = 'types' | 'statuses' | 'priorities';

export type ItemCategory = 'todo' | 'in_progress' | 'done';

/** an item type, status or priority */
export type ItemLookup = {
  id: string;
  name: string;
  key: string;
  description: string;
  color: string;
  sortOrder: number;
  /** a status's category, empty for types and priorities */
  category: ItemCategory | '';
  /** a done status that closes work without delivering it, such as Canceled */
  notDelivered?: boolean;
  /** a type's level: 0 epic, 1 standard, 2 sub-task */
  hierarchyLevel: number;
  /** the type requirements are made with */
  isRequirement?: boolean;
  /** the type incidents are made with */
  isIncident?: boolean;
  /** the type pitches are made with */
  isPitch?: boolean;
  isGlobal: boolean;
  inherited: boolean;
  /** hidden entries are not offered for new use */
  hidden: boolean;
  hiddenByParent: boolean;
};

export type ItemLookups = Record<ItemLookupKind, ItemLookup[]>;

export type ItemAssignee = {
  disabled?: boolean;
  id: string;
  name: string;
  avatar: string;
  gravatarHash: string;
  pictureUrl: string;
};

export type ItemCommentReaction = {
  id: string;
  /** the emoji */
  reaction: string;
  userId: string;
  userName: string;
};

export type ItemComment = {
  id: string;
  itemId: string;
  parentId: string | null;
  /** null for deleted comments and users */
  author: ItemAssignee | null;
  /** the name written on a comment imported from another tool, whose author has no account here */
  importedAuthor?: string;
  /** sanitized HTML */
  content: string;
  isDeleted: boolean;
  isEdited: boolean;
  createdAt: string;
  /** oldest first, none for a deleted comment */
  reactions: ItemCommentReaction[];
  /** only on top level comments */
  replies: ItemComment[];
};

export type ItemRelationType =
  | 'blocks'
  | 'blockedBy'
  | 'duplicates'
  | 'duplicatedBy'
  | 'relatesTo'
  | 'satisfies'
  | 'satisfiedBy'
  | 'verifies'
  | 'verifiedBy'
  | 'derivedFrom'
  | 'parentOf';

/** the other end of a link, which may be in another project. Restricted ones only give their key */
export type LinkedItem = {
  id: string;
  projectId: string;
  projectName: string;
  itemKey: string;
  title: string;
  status: {
    name: string;
    key: string;
    isGlobal: boolean;
    color: string;
    category: ItemCategory;
    notDelivered?: boolean;
  };
  archived: boolean;
  /** the viewer can't open it */
  restricted?: boolean;
};

export type ItemRelation = {
  id: string;
  relation: ItemRelationType;
  item: LinkedItem;
};

/** how much tech debt hurts, or how much work it takes to pay down */
export type DebtRating = '' | 'low' | 'medium' | 'high';

export type ItemHistoryBuiltInField =
  | 'links'
  | 'attachments'
  | 'webLinks'
  | 'checklist'
  | 'checklistChecked'
  | 'acceptance'
  | 'acceptanceMet'
  | 'codeLinks'
  | 'statusSkipped'
  | 'flag'
  | 'flagCleared'
  | 'techDebt'
  | 'debtImpact'
  | 'debtEffort'
  | 'created'
  | 'imported'
  | 'archived'
  | 'restored'
  | 'project'
  | 'title'
  | 'description'
  | 'type'
  | 'status'
  | 'priority'
  | 'parent'
  | 'release'
  | 'sprint'
  | 'cooldown'
  | 'storyPoints'
  | 'originalEstimate'
  | 'startDate'
  | 'endDate'
  | 'assignees'
  | 'reporter'
  | 'labels'
  | 'skills'
  | 'externalReferenceId'
  | 'externalReferenceLink'
  | 'solution'
  | 'rabbitHoles'
  | 'noGos'
  | 'appetite'
  | 'betState'
  | 'niceToHave';

/** a custom field's value is recorded under its reference, cf.<fieldId> */
export type ItemHistoryField = ItemHistoryBuiltInField | `cf.${string}`;

/** one value a field had; text fields and labels only have a name, a link's key is its relation */
export type ItemHistoryValue = {
  id?: string;
  /** empty for people whose accounts are gone */
  name?: string;
  key?: string;
  isGlobal?: boolean;
  category?: ItemCategory;
};

/** a change to one field, fields changed together share their user and time */
export type ItemHistoryEntry = {
  id: number;
  field: ItemHistoryField;
  from: ItemHistoryValue[];
  to: ItemHistoryValue[];
  user: ItemAssignee | null;
  /** what made the change when it wasn't a person */
  source?: 'codeHost' | 'automation';
  createdAt: string;
};

/** a group of items counted by the category of their status */
export type ItemProgress = {
  toDo: number;
  inProgress: number;
  done: number;
  /** the story points that are numbers, added up */
  points: number;
  donePoints: number;
  /** how many items have no story points that are a number */
  unestimated: number;
};

type LookupSummary = { name: string; key: string; isGlobal: boolean; color: string };

/** a work item listed from across projects */
export type FoundItem = {
  id: string;
  projectId: string;
  projectName: string;
  itemKey: string;
  title: string;
  type: LookupSummary;
  status: LookupSummary & { category: ItemCategory };
  priority: LookupSummary | null;
  sprintName: string;
  /** YYYY-MM-DD, empty when not set */
  endDate: string;
  archived: boolean;
};

export type ItemSearchResult = FoundItem & {
  matchedIn: 'title' | 'reference' | 'description' | 'comment';
  /** the text around a match outside the key and title */
  snippet: string;
};

export type WorkView = 'assigned' | 'reported' | 'watching';

/** a catalog skill a work item needs */
export type ItemSkill = {
  id: string;
  name: string;
  category: string;
  /** takes no new use, items that have it keep it */
  retired: boolean;
};

export type ItemSkillCatalog = {
  /** false without an organization, or with profiles off */
  enabled: boolean;
  skills: ItemSkill[];
};

/** what someone shares about one of the skills an item needs */
export type ItemSkillHolder = {
  userId: string;
  skillId: string;
  learning: boolean;
  level: string;
};

export type PitchState = 'shaping' | 'ready' | 'notBet' | 'bet';
export type PitchAppetite = '' | 'small' | 'big';

/** what a pitch has beside its description, which is its problem */
export type ItemPitch = {
  /** empty in lists, as the other texts */
  solution: string;
  rabbitHoles: string;
  noGos: string;
  appetite: PitchAppetite;
  state: PitchState;
  /** when work first began under the pitch since it was bet on */
  startedAt?: string;
};

export type WorkItem = {
  /** set on a scope of a pitch that can be cut */
  niceToHave?: boolean;
  /** where its dot is on the hill chart, 0 to 100 */
  hillPosition?: number;
  pitch?: ItemPitch;
  id: string;
  /** only given for a single item */
  skills?: ItemSkill[];
  projectId: string;
  parentId: string | null;
  parentKey: string;
  parentTitle?: string;
  itemKey: string;
  title: string;
  description: string;
  typeId: string;
  statusId: string;
  priorityId: string | null;
  storyPoints: string;
  /** hours the work was first expected to take, 0 when nobody estimated it */
  originalEstimateHours: number;
  /** whether the work pays down tech debt, with how much the debt hurts and how much work it takes to pay down */
  techDebt?: boolean;
  debtImpact?: DebtRating;
  debtEffort?: DebtRating;
  /** what the project's scoring model gives the item, empty when there is no model or an input is missing */
  score?: number | null;
  /** when it was flagged as tech debt */
  techDebtAt?: string | null;
  rank: string;
  /** YYYY-MM-DD, empty when not set */
  startDate: string;
  endDate: string;
  createdBy: string | null;
  externalReferenceId: string;
  externalReferenceLink: string;
  assignees: ItemAssignee[];
  /** who raised the item, null when their account is gone */
  reporter: ItemAssignee | null;
  /** the names written on the issue an item was imported from, for people with no account here */
  importedReporter?: string;
  importedAssignee?: string;
  labels: string[];
  /** null when in no release */
  releaseId?: string | null;
  releaseName?: string;
  /** the sprint whose cooldown the item is in, never set along with a sprint */
  cooldownSprintId?: string | null;
  cooldownSprintName?: string;
  sprintId?: string | null;
  sprintName?: string;
  /** null when the item isn't flagged */
  flag?: ItemFlag | null;
  /** where a requirement is in its sign-off, empty without reviewers */
  approvalStatus?: WikiApprovalStatus;
  /** whether the requirement changed since it was approved */
  approvalChanged?: boolean;
  /** how many entries the item's checklist has, and how many are checked */
  checklistTotal?: number;
  checklistDone?: number;
  /** how many acceptance criteria the item has, and how many are met */
  acceptanceTotal?: number;
  acceptanceMet?: number;
  /** the values of the organization's custom fields that are set, by field ID */
  customFields?: Record<string, string | number | boolean>;
  /** set while archived: kept with its history, left out of listings and read only */
  archivedAt?: string | null;
  createdAt: string;
  updatedAt: string;
};

/** says an item needs attention, and why */
export type ItemFlag = {
  reason: string;
  flaggedAt: string;
  /** null when their account is gone */
  flaggedBy: string | null;
  flaggedByName: string;
};

/** a file attached to a work item */
export type ItemAttachment = {
  id: string;
  itemId: string;
  name: string;
  contentType: string;
  size: number;
  createdAt: string;
  /** null when their account is gone */
  createdBy: ItemAssignee | null;
};

/** a link to a page on the web that is useful for a work item */
export type ItemChecklistEntry = {
  id: string;
  itemId: string;
  text: string;
  checked: boolean;
  /** the criterion of the project definitions the entry comes from, empty for the item's own */
  criterionId: string;
  /** from 0 */
  position: number;
  createdAt: string;
};

/** an acceptance criterion of a work item: a test of what done means */
export type ItemAcceptanceCriterion = {
  id: string;
  itemId: string;
  text: string;
  /** the optional Given / When / Then form, empty for none */
  given: string;
  when: string;
  then: string;
  met: boolean;
  /** who met it, null when it isn't met or their account is gone */
  metBy: string | null;
  metByName: string;
  metAt: string | null;
  /** from 0 */
  position: number;
  createdAt: string;
};

export type ItemAcceptanceInput = { text: string; given: string; when: string; then: string };

export type ItemWebLink = {
  id: string;
  itemId: string;
  url: string;
  title: string;
  createdAt: string;
  /** null when their account is gone */
  createdBy: ItemAssignee | null;
};

/** a commit or pull request, from any code host, that mentions a work item */
export type ItemCodeLink = {
  id: string;
  itemId: string;
  kind: 'commit' | 'pullRequest';
  repository: string;
  /** the commit hash, or the number of the pull request */
  reference: string;
  url: string;
  title: string;
  /** open, merged or closed for a pull request, empty for a commit */
  status: '' | 'open' | 'merged' | 'closed';
  author: string;
  branch: string;
  createdAt: string;
  updatedAt: string;
};

/** time someone spent working on an item */
export type ItemWorklogEntry = {
  id: string;
  itemId: string;
  /** null when their account is gone */
  author: ItemAssignee | null;
  timeSpentMinutes: number;
  /** what the author estimated was left on the item after this work */
  remainingMinutes: number | null;
  /** when the work began, a UTC moment */
  startedAt: string;
  /** plain text, line breaks kept */
  description: string;
  createdAt: string;
};

/** the work logged on an item, the latest first, with the time it adds up to and the latest estimate of what is left */
export type ItemWorklog = {
  entries: ItemWorklogEntry[];
  totalMinutes: number;
  remainingMinutes: number | null;
};

/** an item's attachments with how much of the project's room is used, in bytes */
export type ItemAttachmentList = {
  attachments: ItemAttachment[];
  usedBytes: number;
  limitBytes: number;
  maxFileBytes: number;
  /** false where subscriptions are on and the project isn't subscribed, whose files stay listed */
  canUpload: boolean;
};

/** a work item made from a record of a retro or storyboard: an action item or a story */
export type SessionWorkItem = {
  recordId: string;
  item: LinkedItem;
};

/** what a type, status or priority of the moved items becomes in the target project */
export type ItemMoveChoice = {
  /** the entry of the target to use, none for a priority going without */
  id: string;
  /** makes a copy of the original in the target instead */
  create: boolean;
};

/** a type, status or priority the moved items use, with the entry of the target under the same key */
export type ItemMoveUsed = ItemLookup & {
  count: number;
  suggestedId: string;
};

export type ItemMovePreview = {
  /** who and what a clone into the target would be without */
  droppedAssignees?: string[];
  droppedSkills?: string[];
  count: number;
  types: ItemMoveUsed[];
  statuses: ItemMoveUsed[];
  priorities: ItemMoveUsed[];
  canCreate: boolean;
  target: ItemLookups;
};

/** where an item is now */
export type ItemLocation = {
  projectId: string;
  itemId: string;
  itemKey: string;
};

/** a named set of filters for a project's work items, a person's own or shared with the project */
export type ItemView = {
  id: string;
  projectId: string;
  name: string;
  /** everyone who can open the project sees it, and its admins change it */
  shared: boolean;
  /** the values of the filters that are set, by the names of the list's address */
  filters: Record<string, string>;
  createdAt: string;
  updatedAt: string;
};

/** a field a workflow can require before an item enters a status */
export type ItemWorkflowField =
  | 'assignee'
  | 'storyPoints'
  | 'priority'
  | 'description'
  | 'labels'
  | 'startDate'
  | 'endDate'
  /** every acceptance criterion of the item is met */
  | 'acceptanceCriteria'
  /** a custom field, by its reference */
  | `cf.${string}`;

/** the rules for the items of one type: where each status can lead, and what a status needs */
export type ItemWorkflow = {
  typeId: string;
  transitions: { fromStatusId: string; toStatusId: string }[];
  requirements: { statusId: string; fields: ItemWorkflowField[] }[];
  /** the rules belong to a parent of the scope listed */
  inherited: boolean;
};

/**
 * the most cards a board column should hold, by the column: a category (todo, in_progress or done) or, on a board with
 * a column for each status, the status's ID. A column without a limit is left out.
 */
export type BoardLimits = Record<string, number>;

/** a board has a column for each category of status, or for each status */
export type BoardColumnMode = 'category' | 'status';

/** how a project's board is laid out */
export type BoardSettings = {
  columnMode: BoardColumnMode;
  /** how many days a done card stays on the board, 0 for always; left as it is when not sent */
  hideDoneAfterDays?: number;
  /** the To do statuses of work not yet committed to, which the board leaves out; left as they are when not sent */
  backlogStatusIds?: string[];
  /** whether a card can't be moved into a column at its limit; left as it is when not sent */
  blockFullColumns?: boolean;
};

/** how the board's cards are grouped into rows, empty for none */
/** a choice or checkbox custom field's rows are named by its reference, cf.<fieldId> */
export type BoardSwimlane = '' | 'assignee' | 'epic' | `cf.${string}`;

export type CustomFieldType = 'text' | 'number' | 'date' | 'select' | 'checkbox' | 'person' | 'multiselect' | 'url';

/** what a custom field holds: text, a number, a day, a choice, a person's ID, a web address, several choices or a checkbox */
export type CustomFieldValue = string | number | boolean | string[];

/** a field an organization adds to the work items of its projects */
export interface CustomField {
  id: string;
  name: string;
  type: CustomFieldType;
  /** the choices of a select or multiple choice field */
  options: string[];
  sortOrder: number;
  /** the item types the field is limited to, empty for all of them */
  typeIds?: string[];
  /** the project that defined the field, left out for those of an organization or team */
  projectId?: string;
}

export type CodeStatusEvent = 'opened' | 'merged' | 'closed';

/** the status an item moves to when a pull request that names it is opened, merged or closed, by event */
export type CodeStatusRules = Partial<Record<CodeStatusEvent, string>>;

/** what a new work item of a project can start with */
export interface ItemTemplate {
  id: string;
  projectId: string;
  name: string;
  /** empty for none */
  typeId: string;
  priorityId: string;
  titlePrefix: string;
  description: string;
  labels: string[];
  storyPoints: string;
  /** the titles of the sub-items added with the item */
  subItems: string[];
  /** the text of the checklist entries added with the item */
  checklist: string[];
  /** the acceptance criteria added with the item, none of them met */
  acceptanceCriteria?: ItemAcceptanceInput[];
  /** offered as an intake form, which any member of the project can fill in */
  isForm: boolean;
  formIntro: string;
  /** what the form asks for besides the title */
  formFields: ItemFormField[];
  /** the values of custom fields a new item starts with, by field ID */
  customFields: Record<string, string | number | boolean>;
  createdAt: string;
  updatedAt: string;
}

export type ItemTemplateInput = Pick<
  ItemTemplate,
  | 'name'
  | 'typeId'
  | 'priorityId'
  | 'titlePrefix'
  | 'description'
  | 'labels'
  | 'storyPoints'
  | 'subItems'
  | 'isForm'
  | 'formIntro'
  | 'formFields'
  | 'customFields'
>;

/** a custom field is asked for by its reference, cf.<fieldId> */
export type ItemFormField = 'description' | 'priority' | 'labels' | 'storyPoints' | 'techDebt' | `cf.${string}`;

/** what a person fills in on an intake form */
export interface ItemFormSubmission {
  title: string;
  description?: string;
  priorityId?: string;
  labels?: string[];
  storyPoints?: string;
  /** whether the work is tech debt, when the form asks */
  techDebt?: boolean;
  /** the values of the custom fields the form asks for, by field ID */
  customFields?: Record<string, string | number | boolean>;
}

/** what a project does on its own, each thing off until it is set */
export interface ProjectAutomation {
  /** done work is archived after this many days, null for off */
  archiveDoneAfterDays: number | null;
  /** a parent gets a done status once everything under it is done */
  closeParentWhenDone: boolean;
  /** who new work is assigned to when nobody is named, empty for nobody */
  defaultAssigneeId: string;
}

/** a label a project offers its work items, which hold its name */
export type ProjectLabel = {
  id: string;
  name: string;
  /** gray or one of the item colors */
  color: string;
  itemCount: number;
  createdAt: string;
};

export type DefinitionKind = 'done' | 'ready';
export type DefinitionMode = 'warn' | 'block';

/** one thing every work item has to meet, ticked on each item */
export type DefinitionCriterion = {
  id: string;
  kind: DefinitionKind;
  /** empty for every type */
  typeId: string;
  text: string;
  position: number;
};

/** what happens when an item enters the status, or a sprint for a definition of ready, with criteria unticked */
export type DefinitionRule = {
  kind: DefinitionKind;
  /** empty for a definition of ready */
  statusId: string;
  mode: DefinitionMode;
};

export type ScoringModelName = 'rice' | 'ice' | 'wsjf' | 'moscow' | 'custom';

/** a field a scoring model reads, and what it counts for */
export type ScoringInput = {
  /** what the field is for in the model, 'weighted' for the fields of a custom model */
  role: string;
  fieldId: string;
  name?: string;
  /** what a custom model multiplies the field by */
  weight: number;
  /** the choices a MoSCoW model scores by their order */
  options?: string[];
};

/** how a project scores its work items, the model empty when it doesn't */
export type ScoringModel = {
  model: ScoringModelName | '';
  inputs: ScoringInput[];
};

export type ProjectDefinition = {
  criteria: DefinitionCriterion[];
  rules: DefinitionRule[];
};

/** a work item in a dependency graph, which may be in another project */
export type DependencyNode = LinkedItem & {
  type: string;
  assignees: ItemAssignee[];
  labels: string[];
  storyPoints: string;
  /** its original estimate, 0 for none */
  estimateHours: number;
  done: boolean;
  /** the unfinished items that block it */
  blockedBy: string[];
  /** how many unfinished items wait on it, directly or through a chain */
  blocksCount: number;
  inCycle: boolean;
  onCriticalPath: boolean;
};

/** the blocks links between work items, an edge reads from the item that blocks to the one that is blocked */
export type DependencyGraph = {
  nodes: DependencyNode[];
  edges: { from: string; to: string }[];
  cycles: string[][];
  criticalPath: string[];
  criticalPathHours: number;
  criticalPathUnestimated: number;
  truncated: boolean;
};

export type DependencyScopeKind = 'project' | 'release' | 'sprint' | 'item';

/** a work item found across projects, with its project and what its type, status and priority are called there */
export type CrossItem = WorkItem & {
  projectName: string;
  projectKey: string;
  type: LookupSummary;
  status: LookupSummary & { category: ItemCategory };
  priority: LookupSummary | null;
};

export type QueryViewScope = 'personal' | 'team' | 'department' | 'organization';

export type QueryViewGroup = 'project' | 'type' | 'status' | 'priority' | 'assignee' | 'sprint' | 'release';

/** a query over the work items of every project a person can open */
export type QueryView = {
  id: string;
  name: string;
  query: string;
  groupBy: QueryViewGroup | '';
  includeArchivedProjects: boolean;
  scope: QueryViewScope;
  scopeId?: string;
  scopeName?: string;
  /** the views everyone has, which are My work, and can't be changed */
  system: boolean;
  canEdit: boolean;
};

/** a skill needed by unfinished work that nobody, only learners or one person has */
export type SkillGap = ItemSkill & {
  coverage: 'none' | 'learners' | 'one';
  items: { id: string; itemKey: string; title: string }[];
};

export type SkillGaps = {
  enabled: boolean;
  /** how many different skills the unfinished items need */
  needed: number;
  gaps: SkillGap[];
};
