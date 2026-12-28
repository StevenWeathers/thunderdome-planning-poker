import type { WikiApprovalStatus } from './wiki';
import type { LinkedItem } from './workitem';
import type { TestResultStatus } from './testing';

export type TraceWork = LinkedItem & {
  /** whether it builds the requirement or proves it is met */
  kind: 'satisfies' | 'verifies';
};

export type TraceCoverage = {
  requirements: number;
  withWork: number;
  workDone: number;
  verified: number;
  /** the share of requirements whose work is done */
  percent: number;
};

export type TraceReleaseCoverage = TraceCoverage & {
  /** empty for requirements in no release */
  releaseId: string;
  releaseName: string;
};

export type TraceRequirement = LinkedItem & {
  releaseId: string;
  releaseName: string;
  work: TraceWork[];
  workTotal: number;
  workDone: number;
  progress: number;
  verified: boolean;
  tests?: { id: string; title: string; status: TestResultStatus | ''; changedSinceRun: boolean }[];
  /** what those cases say together, empty without any */
  verdict?: '' | 'passed' | 'failed' | 'notRun';
  /** where its sign-off is, empty without reviewers */
  approvalStatus?: WikiApprovalStatus;
  /** requirements derived from it */
  children: number;
  gap: '' | 'noWork' | 'workNotDone';
};

export type Traceability = {
  coverage: TraceCoverage;
  releases: TraceReleaseCoverage[];
  requirements: TraceRequirement[];
  withoutRequirement: LinkedItem[];
  withoutRequirementTruncated: boolean;
};

export type TraceabilityView = 'all' | 'noWork' | 'workNotDone' | 'noRequirement';
