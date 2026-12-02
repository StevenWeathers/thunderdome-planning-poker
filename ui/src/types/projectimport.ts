import type { ItemLookup } from './workitem';

export type ImportState = 'scanning' | 'ready' | 'running' | 'done' | 'failed' | 'cancelled';

export interface ImportCount {
  name: string;
  count: number;
  isSubTask?: boolean;
  category?: string;
}

export interface ImportPerson {
  id: string;
  name: string;
  email: string;
  count: number;
}

export interface ImportFinding {
  code: string;
  count: number;
}

export interface ImportGroupCount {
  name: string;
  /** a sprint's: future, active or closed, and a release's: released or upcoming */
  state: string;
  count: number;
}

export interface ImportSummary {
  total: number;
  comments: number;
  sprints: ImportGroupCount[];
  releases: ImportGroupCount[];
  truncated: boolean;
  types: ImportCount[];
  statuses: ImportCount[];
  priorities: ImportCount[];
  people: ImportPerson[];
  findings: ImportFinding[];
}

export interface ImportMapping {
  types: Record<string, string>;
  statuses: Record<string, string>;
  priorities: Record<string, string>;
  people: Record<string, string>;
}

export interface ImportProgress {
  pending: number;
  created: number;
  skipped: number;
  failed: number;
}

export interface ProjectImport {
  id?: string;
  projectId: string;
  containerKey: string;
  state: ImportState;
  reason: string;
  scanned: number;
  summary: ImportSummary | null;
  mapping: ImportMapping | null;
  progress: ImportProgress | null;
}

export interface ImportPreview {
  create: number;
  comments: number;
  newSprints: number;
  newReleases: number;
  parentDropped: number;
  peopleMatched: number;
  peopleAsText: number;
  newTypes: number;
  newStatuses: number;
  newPriorities: number;
}

export interface ImportUser {
  id: string;
  name: string;
}

export interface ImportMappingOptions {
  suggested: ImportMapping;
  saved: ImportMapping | null;
  types: ItemLookup[];
  statuses: ItemLookup[];
  priorities: ItemLookup[];
  users: ImportUser[];
  /** whether the person may have the import make types, statuses and priorities that are missing */
  canCreate: boolean;
}

/** the Jira name of a person is the id, or the name when there is none */
export const personKey = (person: Pick<ImportPerson, 'id' | 'name'>) => person.id || person.name;
