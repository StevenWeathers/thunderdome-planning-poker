export type Roadmap = {
  id: string;
  name: string;
  description: string;
  /** the owner, only the one it has is set */
  projectId?: string;
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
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
  /** todo, in_progress or done, empty for a release */
  statusCategory: string;
  archived: boolean;
  /** the viewer may change the dates: of a work item as a project member who isn't a viewer, of a release as a project admin */
  canEdit: boolean;
  releasedAt?: string;
  /** the viewer can't open the project, so only the key, title, dates and status category are given */
  restricted: boolean;
};
