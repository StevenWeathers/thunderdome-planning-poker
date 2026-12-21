export type StoryboardColor = {
  color: string;
  legend: string;
};
export type Storyboard = {
  color_legend: Array<StoryboardColor>;
  createdDate?: Date;
  facilitatorCode: string;
  facilitators: Array<string>;
  goals: Array<StoryboardGoal>;
  id: string;
  joinCode?: string;
  name: string;
  owner_id: string;
  personas: Array<StoryboardPersona>;
  updatedDate?: Date;
  users: Array<StoryboardUser>;
  teamId?: string;
  teamName?: string;
  estimationScaleId?: string;
  estimationScale?: StoryboardEstimationScale | null;
  /** the project the storyboard belongs to, only when it belongs to exactly one */
  projectId?: string;
  releases?: StoryboardRelease[];
  /** the palette of labels stories are given */
  labels?: StoryboardLabel[];
  /** the members of the storyboard's project, who a story can be assigned to as well as its users */
  projectUsers?: StoryboardUser[];
  workshop?: StoryboardWorkshop;
  /** the journey rows shown above the stories when turned on */
  journey?: StoryboardJourney;
  /** new stories start from the "As a, I want, so that" template */
  storyTemplate?: boolean;
  /** anyone with the share link can read the board */
  hasPublicLink?: boolean;
  /** the server tells the person joining they may edit and delete anyone's comments */
  canModerateComments?: boolean;
};

export type StoryboardLabel = {
  id: string;
  name: string;
  color: string;
};

export type StoryboardCriterion = {
  id: string;
  text: string;
  done: boolean;
};

export type StoryboardEstimationScale = {
  id: string;
  name: string;
  values: Array<string>;
};

export type ColumnSelection = {
  columnSelectionMode: boolean;
  selectedColumnIds: string[];
  toggleColumnSelection: (columnId: string) => void;
};

export type StoryboardColumn = {
  default_story_color: string | null;
  id: string;
  name: string;
  personas: Array<StoryboardPersona>;
  sort_order: string;
  stories: Array<StoryboardStory>;
  /** the activity the column is in, null while it is in none */
  activity_id?: string | null;
};

/** a user activity, a heading over neighbouring columns of a goal */
export type StoryboardActivity = {
  id: string;
  name: string;
};

export type StoryboardGoal = {
  columns: Array<StoryboardColumn>;
  /** the headings over the columns, in their order */
  activities?: Array<StoryboardActivity>;
  default_story_color: string | null;
  id: string;
  name: string;
  /** a plain text note of up to 1000 characters, empty when there is none */
  description?: string;
  personas: Array<StoryboardPersona>;
  sort_order: string;
};

export type StoryboardPersona = {
  id: string;
  name: string;
  role?: string;
  description?: string;
};

export type StoryComment = {
  comment: string;
  created_date: string;
  id: string;
  story_id: string;
  updated_date: string;
  user_id: string;
  /** the comment this replies to, null for one that starts a thread */
  parent_id?: string | null;
  reactions?: Array<{ id: string; comment_id: string; user_id: string; reaction: string; created_date: string }>;
};

export type StoryboardStoryStatus = 'todo' | 'in_progress' | 'done';

export type StoryboardStoryNoteKind = 'risk' | 'question' | 'dependency' | 'assumption';

export type StoryboardStoryNote = {
  created_date: string;
  id: string;
  kind: StoryboardStoryNoteKind;
  story_id: string;
  text: string;
  user_id: string;
};

export type StoryboardStory = {
  // derived from status, true when the story is done
  closed: boolean;
  color: string;
  comments: Array<StoryComment>;
  content: string;
  id: string;
  link: string;
  name: string;
  notes: Array<StoryboardStoryNote>;
  points: string;
  sort_order: string;
  status: StoryboardStoryStatus;
  /** the project status the story was given, null for the default statuses */
  status_id?: string | null;
  /** the name of the project status, on a shared storyboard only */
  status_name?: string;
  /** set for a global project status, on a shared storyboard only */
  status_key?: string;
  /** the release the story is scheduled into, null while it is unscheduled */
  release_id?: string | null;
  /** the user the story is assigned to */
  assignee_id?: string | null;
  /** a YYYY-MM-DD date */
  due_date?: string | null;
  label_ids?: string[];
  criteria?: StoryboardCriterion[];
  /** the stories that have to be done before this one */
  depends_on?: string[];
  attachment_count?: number;
  /** added during a brainstorm, hidden from everyone but its author until the facilitator reveals it */
  hidden?: boolean;
  author_id?: string | null;
  /** hidden from the person, so everything but its color is blank */
  masked?: boolean;
  /** the Planning Poker game the story was last sent to */
  poker_game_id?: string | null;
};

export type StoryboardUser = {
  memberDisabled?: boolean;
  abandoned: boolean;
  active: boolean;
  avatar: string;
  gravatarHash: string;
  id: string;
  name: string;
  pictureUrl?: string;
};

export type ColorLegend = {
  color: string;
  legend: string;
};

export type ColorLegendTemplate = {
  id: string;
  name: string;
  description: string;
  colorLegend: Array<ColorLegend>;
  createdAt?: string;
  updatedAt?: string;
  createdBy?: string;
  organizationId?: string;
  teamId?: string;
};

export type PersonaTemplate = {
  id: string;
  name: string;
  description: string;
  personas: Array<Omit<StoryboardPersona, 'id'>>;
  isPublic: boolean;
  createdAt?: string;
  updatedAt?: string;
  createdBy?: string;
  organizationId?: string | null;
  teamId?: string | null;
};

export const storyboardTemplateColors = [
  'gray',
  'red',
  'orange',
  'yellow',
  'green',
  'teal',
  'blue',
  'indigo',
  'purple',
  'pink',
];

export function buildDefaultColorLegendTemplate(): Array<ColorLegend> {
  return storyboardTemplateColors.map(color => ({ color, legend: '' }));
}

export type StoryboardRelease = {
  id: string;
  name: string;
  description: string;
  /** YYYY-MM-DD, empty when the release has no target date */
  targetDate: string;
  sortOrder: string;
};

export type StoryboardDotState = 'off' | 'voting' | 'revealed';

/** what the facilitator has set up for a workshop, as everyone is told it */
export type StoryboardWorkshop = {
  /** an ISO time, null while there is no countdown */
  timerEndsAt: string | null;
  timerSeconds: number;
  /** the server's time when this was sent, so a clock that is wrong still counts down to the same moment */
  serverTime: string;
  editingPaused: boolean;
  brainstorm: boolean;
  hiddenCount: number;
  dotState: StoryboardDotState;
  dotsPerUser: number;
  /** the dots the person has put on each story */
  myDots: Record<string, number>;
  /** the dots each story got, once they are revealed */
  counts: Record<string, number>;
};

export type StoryboardJourneyRow = 'step' | 'emotion' | 'pain_point' | 'opportunity';

/** what is written about a column in one row of the journey */
export type StoryboardJourneyCell = {
  columnId: string;
  row: StoryboardJourneyRow;
  text: string;
  /** 1 (unhappy) to 5 (happy), 0 when none is set */
  emotion: number;
  personaId?: string;
};

export type StoryboardJourney = {
  enabled: boolean;
  cells: Array<StoryboardJourneyCell>;
};

export type StoryboardTemplate = {
  id: string;
  name: string;
  description: string;
  data: {
    journeyEnabled: boolean;
    colorLegend: Array<StoryboardColor>;
    personas: Array<{ name: string; role: string; description: string }>;
    goals: Array<{
      name: string;
      defaultStoryColor: string | null;
      columns: Array<{ name: string; defaultStoryColor: string | null }>;
    }>;
  };
  isPublic: boolean;
  createdBy: string;
  organizationId: string | null;
  teamId: string | null;
  createdAt: string;
  updatedAt: string;
};

/** something someone did on the storyboard, from its activity log */
export type StoryboardEvent = {
  id: number;
  userId: string;
  userName: string;
  type: string;
  storyId?: string;
  subject: string;
  detail: string;
  createdAt: string;
};

/** a named copy of the storyboard that it can be put back to */
export type StoryboardSnapshot = {
  id: string;
  name: string;
  createdBy: string;
  createdByName: string;
  createdAt: string;
  goals: number;
  stories: number;
};

/** a story that was taken off the board and can be restored */
export type StoryboardArchivedStory = {
  id: string;
  name: string;
  goalName: string;
  columnName: string;
  archivedBy: string;
  archivedByName: string;
  archivedAt: string;
};

/** a story of a CSV file to add to a storyboard, in the columns of the CSV export */
export type StoryboardImportRow = {
  goal: string;
  column: string;
  story: string;
  points: string;
  closed: boolean;
  color: string;
  link: string;
  release: string;
  assignee: string;
  due: string;
  labels: string[];
  criteria: { text: string; done: boolean }[];
  /** the activity of the column, empty when it is in none */
  activity?: string;
};

/** something about a row of an import, by its place among the rows of the file */
export type StoryboardImportIssue = { row: number; code: string };

export type StoryboardImportResult = {
  applied: boolean;
  goals: number;
  columns: number;
  stories: number;
  labels: number;
  errors: StoryboardImportIssue[];
  warnings: StoryboardImportIssue[];
};

/** a storyboard stories can be copied or moved to, with the places in it */
export type StoryboardTransferTarget = {
  id: string;
  name: string;
  goals: { id: string; name: string; columns: { id: string; name: string; activity?: string }[] }[];
};

/** a storyboard as its view only link gives it: the map, and nothing about people */
export type SharedStoryboard = {
  name: string;
  goals: (Omit<StoryboardGoal, 'default_story_color' | 'columns'> & {
    columns: (Omit<StoryboardColumn, 'default_story_color' | 'stories'> & {
      stories: Omit<StoryboardStory, 'link' | 'comments' | 'notes'>[];
    })[];
  })[];
  releases: StoryboardRelease[];
  personas: StoryboardPersona[];
  labels: StoryboardLabel[];
  color_legend: ColorLegend[];
  journey?: StoryboardJourney;
};
