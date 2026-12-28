import type { CanvasColor } from './sketchboard';
import type { ThreadedComment } from '../components/comments/threads';

export type DiagramNodeType =
  | 'image'
  | 'rectangle'
  | 'rounded'
  | 'ellipse'
  | 'diamond'
  | 'text'
  | 'note'
  | 'group'
  | 'swimlane'
  | 'lane'
  | 'card'
  | 'table'
  | 'database'
  | 'cache'
  | 'queue'
  | 'storage'
  | 'server'
  | 'container'
  | 'function'
  | 'gateway'
  | 'loadbalancer'
  | 'firewall'
  | 'cloud'
  | 'browser'
  | 'mobile'
  | 'user'
  | 'document'
  | 'c4Person'
  | 'c4System'
  | 'c4Container'
  | 'c4Component'
  | 'c4Database'
  | 'c4Queue'
  | 'c4External'
  | 'c4Boundary';

/** a custom color, #rrggbb */
export type HexColor = `#${string}`;
/** a named color, which follows the theme, or a custom one, which looks the same in both */
export type DiagramColor = NamedColor | HexColor;

export type NamedColor =
  | 'default'
  | 'gray'
  | 'red'
  | 'orange'
  | 'yellow'
  | 'green'
  | 'teal'
  | 'blue'
  | 'indigo'
  | 'purple'
  | 'pink';
export type DiagramRoute = 'straight' | 'elbow';
export type DiagramArrows = 'none' | 'end' | 'both';
export type DiagramSide = 'top' | 'right' | 'bottom' | 'left';
export type DiagramHead =
  | 'none'
  | 'arrow'
  | 'open'
  | 'triangle'
  | 'diamond'
  | 'diamondFilled'
  | 'one'
  | 'many'
  | 'oneOrMany'
  | 'zeroOrOne'
  | 'zeroOrMany';

export interface DiagramPoint {
  x: number;
  y: number;
}

/** what of the project a shape is tied to, and what it was called when it was */
export interface DiagramLink {
  type: 'workItem' | 'service' | 'diagram';
  id: string;
  label: string;
}

export interface DiagramNode {
  id: string;
  type: DiagramNodeType;
  x: number;
  y: number;
  w: number;
  h: number;
  text: string;
  color: DiagramColor;
  /** of the border, left out to follow color */
  strokeColor?: DiagramColor;
  /** left out for the usual size and color */
  fontSize?: number;
  textColor?: DiagramColor;
  /** shared by shapes selected and moved as one */
  group?: string;
  link?: DiagramLink;
  /** the project image an image shape shows */
  image?: string;
  /** the image itself, filled only in a copy being drawn somewhere it couldn't be fetched */
  src?: string;
  /** numbers the shape in the order of what is drawn */
  step?: number;
  /** a card's small line below its label, and the description of a C4 element */
  caption?: string;
  /** the technology of a C4 element, or what kind of thing a C4 boundary is around */
  tech?: string;
  /** guards against moving, resizing, changing or deleting it, until anyone who can edit unlocks it */
  locked?: boolean;
  /** what of a data model's table its text doesn't list */
  table?: DiagramTableDetail;
}

export interface DiagramTableDetail {
  /** default values as SQL, by column name */
  defaults?: Record<string, string>;
  checks?: string[];
  indexes?: DiagramIndex[];
  /** the foreign keys to the table itself */
  keys?: DiagramKey[];
}

export interface DiagramIndex {
  columns: string[];
  unique?: boolean;
}

export interface DiagramEdge {
  id: string;
  from: string;
  to: string;
  text: string;
  /** how the two talk, shown under the label */
  tech?: string;
  route: DiagramRoute;
  arrows: DiagramArrows;
  dashed: boolean;
  color?: DiagramColor;
  fontSize?: number;
  textColor?: DiagramColor;
  /** fix where the connector meets its shapes, left out to choose by where they are */
  fromSide?: DiagramSide;
  toSide?: DiagramSide;
  /** bend the connector */
  points?: DiagramPoint[];
  /** left out to follow arrows */
  startHead?: DiagramHead;
  endHead?: DiagramHead;
  /** the foreign keys a connector of a data model stands for, which the drawing doesn't show */
  keys?: DiagramKey[];
  locked?: boolean;
}

export type DiagramKeyAction = 'cascade' | 'restrict' | 'setNull' | 'setDefault';

/** a foreign key of the table a connector points to */
export interface DiagramKey {
  /** left out for no action */
  onDelete?: DiagramKeyAction;
  onUpdate?: DiagramKeyAction;
  columns: string[];
  /** left out for the primary key */
  references?: string[];
}

export type DiagramGrid = '' | 'none' | 'lines';
export type DiagramGridColor = '' | 'blue' | 'green' | 'orange' | 'pink';

/** how the canvas under a drawing looks, a field left out being the default */
export interface DiagramCanvas {
  background?: CanvasColor;
  /** the grid shown while editing, dots when left out */
  grid?: DiagramGrid;
  gridColor?: DiagramGridColor;
}

export interface DiagramData extends DiagramCanvas {
  nodes: DiagramNode[];
  edges: DiagramEdge[];
}

export type DiagramOp =
  | { op: 'add'; node?: DiagramNode; edge?: DiagramEdge; at?: number }
  | { op: 'set'; id: string; fields: Record<string, unknown> }
  | { op: 'remove'; id: string }
  | { op: 'canvas'; fields: Record<string, string> }
  | { op: 'order'; ids: string[] }
  | { op: 'name'; name: string };

export interface Diagram {
  /** what it is about, not part of the drawing or its versions */
  description: string;
  labels: DiagramLabel[];
  id: string;
  /** what owns it, one of these */
  projectId?: string;
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
  /** whether the person may delete and move it */
  canDelete?: boolean;
  name: string;
  data: DiagramData;
  revision: number;
  version: number;
  favorite?: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface DiagramVersion {
  version: number;
  name: string;
  note: string;
  createdBy: string;
  createdAt: string;
  data?: DiagramData;
  /** where its sign-off stands, left out when no one was asked */
  approval?: 'in_review' | 'approved' | 'changes_requested';
}

/** the sign-off of a version */
export interface DiagramApproval {
  /** how many of those asked must approve, 0 for all of them */
  min: number;
  approvers: DiagramApprover[];
}

/** a person asked to approve a version */
export interface DiagramApprover {
  userId: string;
  name: string;
  decision: '' | 'approved' | 'changes_requested';
  note: string;
  decidedAt?: string;
}

/** a diagram a work item has to do with */
export type ItemDiagram = {
  id: string;
  name: string;
  /** what is drawn now, not a published version */
  data: DiagramData;
  /** put on the item, and can be taken off again */
  attached: boolean;
  /** has a shape linked to the item, which is changed in the diagram */
  onShape: boolean;
};

/** a diagram a wiki page can show, with its newest published version, 0 when there is none */
export type WikiDiagram = {
  id: string;
  projectId: string;
  projectName: string;
  /** the team, department or organization it is of, when not a project's */
  ownerName?: string;
  name: string;
  version: number;
};

export type DiagramLabel = { id: string; name: string; color: string };

/** what differs from one drawing to another, shapes and connectors together */
export type DiagramChanges = {
  added: number;
  removed: number;
  changed: number;
  moved: number;
  renamed: boolean;
  canvas?: boolean;
};

/** one person's changes made close together */
export type DiagramHistoryEntry = {
  id: string;
  kind: 'created' | 'edited' | 'restored' | 'baseline';
  createdBy: string;
  startedAt: string;
  updatedAt: string;
  changes: DiagramChanges;
  name: string;
  /** only sent with a single entry */
  data?: DiagramData;
};

/** what someone said about a diagram, or about a shape or connector of it */
export interface DiagramComment extends ThreadedComment {
  user_name: string;
  avatar: string;
  gravatarHash: string;
  pictureUrl: string;
  /** the shape or connector the thread is about, empty for the diagram */
  targetId: string;
  /** what that was when commented on, for when it is no longer drawn */
  targetType: string;
  targetText: string;
}

/** the published version a diagram's public link shows, as anyone with the link reads it */
export type SharedDiagram = { name: string; version: number; publishedAt: string; data: DiagramData };
