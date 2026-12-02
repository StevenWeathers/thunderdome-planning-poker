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
  /** how many files the issues have, and how large they are altogether in bytes */
  attachments?: number;
  attachmentBytes?: number;
  /** how many pictures the descriptions and comments show */
  pictures?: number;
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
  /** have the files attached to the issues copied too */
  includeAttachments?: boolean;
}

export interface ImportProgress {
  pending: number;
  created: number;
  skipped: number;
  failed: number;
  filesCopied?: number;
  filesSkipped?: number;
  filesFailed?: number;
  /** set while the files of the issues written are being copied */
  copyingFiles?: boolean;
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
  attachments?: number;
  attachmentBytes?: number;
  attachmentsLeftOut?: number;
  pictures?: number;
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
