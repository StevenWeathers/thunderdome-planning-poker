import type { RiskRef } from './risk';
export type Roadmap = {
  id: string;
  name: string;
  description: string;
  /** the owner, only the one it has is set */
  projectId?: string;
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
  /** how the latest status update says it is going, not given when there is none */
  health?: RoadmapHealth;
  itemCount: number;
  createdAt: string;
  updatedAt: string;
};

export type RoadmapLookup = {
  name: string;
  key: string;
  isGlobal: boolean;
  color: string;
};

/** a work item or release on a roadmap, or one that could be put on it */
export type RoadmapItem = {
  /** the place on the roadmap, to take it off again; empty for a candidate */
  id: string;
  kind: 'item' | 'release';
  position: number;
  /** left out when restricted */
  itemId?: string;
  releaseId?: string;
  projectId?: string;
  projectName?: string;
  /** empty for a release */
  itemKey: string;
  title: string;
  /** YYYY-MM-DD, empty when not set */
  startDate: string;
  endDate: string;
  type?: RoadmapLookup;
  status?: RoadmapLookup;
  /** of a work item the viewer can open; the level is lower for a more urgent one */
  priority?: RoadmapLookup;
  priorityLevel?: number;
  labels?: string[];
  /** the names of those a work item is assigned to */
  assignees?: string[];
  /** todo, in_progress or done, empty for a release */
  statusCategory: string;
  /** the work item was closed without being delivered */
  notDelivered?: boolean;
  archived: boolean;
  /** the viewer may change the dates: of a work item as a project member who isn't a viewer, of a release as a project admin */
  canEdit: boolean;
  /** the work items under an epic, or in a release, by status category; not given for other work items */
  progress?: { toDo: number; inProgress: number; done: number };
  /** the places on this roadmap of the work items that block this one */
  blockedBy?: string[];
  releasedAt?: string;
  /** the viewer can't open the project, so only the key, title, dates and status category are given */
  restricted: boolean;
};

/** how a roadmap or a project is going, as its latest status update says */
export type RoadmapHealth = 'on_track' | 'at_risk' | 'off_track' | 'completed' | 'on_hold' | 'cancelled';

export const roadmapHealths: RoadmapHealth[] = [
  'on_track',
  'at_risk',
  'off_track',
  'completed',
  'on_hold',
  'cancelled',
];

export type RoadmapUpdate = {
  /** those behind an At risk update that the viewer can view */
  risks?: RiskRef[];
  id: string;
  health: RoadmapHealth;
  body: string;
  authorName: string;
  createdAt: string;
};

/** a roadmap as anyone with its share link sees it, every item is given as a restricted one */
export type SharedRoadmap = {
  name: string;
  description: string;
  health?: RoadmapHealth;
  latestUpdate?: RoadmapUpdate;
  items: RoadmapItem[];
};

/** a person's named view of a roadmap, by the names its address gives the filters, grouping and layout */
export type RoadmapSavedView = {
  id: string;
  name: string;
  settings: Record<string, string>;
  createdAt: string;
};

/** something a person did to a roadmap */
export type RoadmapEvent = {
  id: string;
  kind: 'created' | 'updated' | 'item_added' | 'item_removed' | 'reordered' | 'health_updated' | 'shared' | 'unshared';
  /** what it was done to: the name, a work item or release, or the health */
  subject: string;
  /** empty when the person has gone */
  actorName: string;
  createdAt: string;
};
