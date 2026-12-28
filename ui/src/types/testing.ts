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
};

export type TestLinkedItem = {
  id: string;
  itemKey: string;
  title: string;
};

export type TestFolder = {
  id: string;
  parentId: string;
  name: string;
  caseCount: number;
};
