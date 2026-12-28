export type TestPriority = 'low' | 'medium' | 'high' | 'critical';

export type TestStep = {
  /** sanitized HTML, as is expected */
  action: string;
  expected: string;
};

export type TestCaseSummary = {
  id: string;
  projectId: string;
  /** empty for a case at the top level */
  folderId: string;
  title: string;
  priority: TestPriority;
  labels: string[];
  archivedAt: string | null;
  createdAt: string;
  updatedAt: string;
};

export type TestCase = TestCaseSummary & {
  preconditions: string;
  steps: TestStep[];
  revision: number;
  createdBy: string;
  changedSinceRun?: boolean;
};

export type TestLinkedItem = {
  id: string;
  itemKey: string;
  title: string;
};

export type TestResultStatus = 'passed' | 'failed' | 'blocked' | 'skipped';

export type TestCounts = Record<TestResultStatus | 'notRun', number>;

export type TestPlan = {
  id: string;
  name: string;
  releaseId: string;
  sprintId: string;
  caseCount: number;
  runCount: number;
};

export type TestRun = {
  id: string;
  planId: string;
  planName: string;
  build: string;
  environment: string;
  closedAt: string | null;
  createdAt: string;
  counts: TestCounts;
};

export type TestPlanDetail = TestPlan & { cases: TestCaseSummary[]; runs: TestRun[] };

export type TestRunCase = {
  caseId: string;
  title: string;
  priority: TestPriority;
  status: TestResultStatus | '';
  assigneeId: string;
  assigneeName: string;
};

export type TestRunDetail = TestRun & { cases: TestRunCase[] };

export type TestFile = { id: string; name: string; size: number };

export type TestResult = {
  id: string;
  status: TestResultStatus;
  note: string;
  title: string;
  preconditions: string;
  steps: TestStep[];
  caseRevision: number;
  recordedByName: string;
  createdAt: string;
  caseFiles: TestFile[];
  files: TestFile[];
  bugs: TestLinkedItem[];
};

export type TestRunCaseDetail = {
  run: TestRun;
  case: TestCase;
  results: TestResult[];
  releaseId: string;
  sprintId: string;
};

export type TestFolder = {
  id: string;
  parentId: string;
  name: string;
  caseCount: number;
};

export type TestSummary = { counts: TestCounts; runs: TestRun[] };
