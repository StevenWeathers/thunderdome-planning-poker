import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { TestFolder, TestResultStatus, TestPriority } from '../../types/testing';

/** as deep as the API lets folders go */
export const folderMaxDepth = 5;

export const priorities: TestPriority[] = ['low', 'medium', 'high', 'critical'];

export const priorityName = (LL: TranslationFunctions, priority: TestPriority) =>
  ({
    low: LL.testPriorityLow,
    medium: LL.testPriorityMedium,
    high: LL.testPriorityHigh,
    critical: LL.testPriorityCritical,
  })[priority]();

export type FolderOption = TestFolder & { depth: number };

/** the folders in the order a tree shows them, each with how deep it is, the top level being 1 */
export function folderTree(folders: TestFolder[]): FolderOption[] {
  const under = (parentId: string, depth: number): FolderOption[] =>
    folders
      .filter(folder => folder.parentId === parentId)
      .flatMap(folder => [{ ...folder, depth }, ...under(folder.id, depth + 1)]);

  return under('', 1);
}

/** a folder's option in a list, indented to show where it is */
export const folderLabel = (folder: FolderOption) => `${'\u00a0\u00a0'.repeat(folder.depth - 1)}${folder.name}`;

/** the folder and every folder inside it */
export function withSubfolders(folders: TestFolder[], folderId: string): Set<string> {
  const ids = new Set([folderId]);
  for (const folder of folderTree(folders)) {
    if (ids.has(folder.parentId)) {
      ids.add(folder.id);
    }
  }

  return ids;
}

export const resultStatuses: TestResultStatus[] = ['passed', 'failed', 'blocked', 'skipped'];

export function resultName(LL: TranslationFunctions, status: TestResultStatus | 'notRun' | ''): string {
  return {
    passed: LL.testPassed,
    failed: LL.testFailed,
    blocked: LL.testBlocked,
    skipped: LL.testSkipped,
    notRun: LL.testNotRun,
  }[status || 'notRun']();
}
