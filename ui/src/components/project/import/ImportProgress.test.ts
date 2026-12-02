import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import ImportProgress from './ImportProgress.svelte';
import ImportReport from './ImportReport.svelte';
import type { ProjectImport } from '../../../types/projectimport';

const imported = (change: Partial<ProjectImport>): ProjectImport => ({
  id: 'i1',
  projectId: 'p1',
  containerKey: 'ABC',
  state: 'scanning',
  reason: '',
  scanned: 0,
  summary: null,
  mapping: null,
  progress: null,
  ...change,
});

describe('ImportProgress', () => {
  it('counts the issues read so far', async () => {
    render(ImportProgress, { projectImport: imported({ scanned: 230 }), oncancel: vi.fn() });

    await expect.element(page.getByRole('status')).toHaveTextContent('230 issues read so far');
    expect(page.getByRole('progressbar').query()).toBeNull();
  });

  it('shows how far the work items have got', async () => {
    render(ImportProgress, {
      projectImport: imported({
        state: 'running',
        summary: { total: 40 } as any,
        progress: { pending: 20, created: 15, skipped: 3, failed: 2 },
      }),
      oncancel: vi.fn(),
    });

    await expect.element(page.getByRole('status')).toHaveTextContent('20 of 40 issues done');
    await expect.element(page.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '50');
  });

  it('can be cancelled', async () => {
    const oncancel = vi.fn();
    render(ImportProgress, { projectImport: imported({}), oncancel });

    await userEvent.click(page.getByTestId('import-cancel'));

    expect(oncancel).toHaveBeenCalled();
  });
});

describe('ImportReport', () => {
  it('counts what was made, skipped and could not be', async () => {
    const onagain = vi.fn();
    render(ImportReport, {
      projectId: 'p1',
      projectImport: imported({ state: 'done', progress: { pending: 0, created: 30, skipped: 4, failed: 1 } }),
      onagain,
    });

    await expect.element(page.getByText('The import is done')).toBeInTheDocument();
    await expect
      .element(page.getByTestId('import-report'))
      .toHaveTextContent('30 made, 4 skipped because they were imported before, 1 could not be imported.');
    await expect
      .element(page.getByTestId('import-view-items'))
      .toHaveAttribute('href', expect.stringContaining('/projects/p1/items'));

    await userEvent.click(page.getByTestId('import-again'));
    expect(onagain).toHaveBeenCalled();
  });

  it.each([
    ['CONNECTION_UNAUTHORIZED', 'turned down the connection token'],
    ['CONNECTION_UNAVAILABLE', 'The connection is no longer there'],
    ['REQUIRES_SUBSCRIBED_USER', 'needs a subscription'],
    ['FAILED', 'Something went wrong'],
  ])('says why it stopped: %s', async (reason, message) => {
    render(ImportReport, { projectId: 'p1', projectImport: imported({ state: 'failed', reason }), onagain: vi.fn() });

    await expect.element(page.getByText('The import stopped')).toBeInTheDocument();
    await expect.element(page.getByRole('alert')).toHaveTextContent(message);
  });

  it('says when it was cancelled', async () => {
    render(ImportReport, {
      projectId: 'p1',
      projectImport: imported({ state: 'cancelled', progress: { pending: 0, created: 3, skipped: 0, failed: 0 } }),
      onagain: vi.fn(),
    });

    await expect.element(page.getByText('The import was cancelled.', { exact: false })).toBeInTheDocument();
    expect(page.getByText('3 made', { exact: false }).query()).toBeNull();
  });
});

describe('ImportProgress files', () => {
  it('says how many files are dealt with while they are copied, as there is no total to count to', async () => {
    render(ImportProgress, {
      projectImport: imported({
        state: 'running',
        summary: { total: 5 } as any,
        progress: {
          pending: 0,
          created: 5,
          skipped: 0,
          failed: 0,
          filesCopied: 4,
          filesSkipped: 1,
          filesFailed: 1,
          copyingFiles: true,
        },
      }),
      oncancel: vi.fn(),
    });

    await expect.element(page.getByRole('heading', { name: 'Copying files' })).toBeVisible();
    await expect.element(page.getByTestId('import-files-progress')).toHaveTextContent('6 files done so far');
    expect(page.getByRole('progressbar').query()).toBeNull();
  });
});

describe('ImportReport files', () => {
  const done = (progress: Partial<NonNullable<ProjectImport['progress']>>) =>
    imported({
      state: 'done',
      progress: { pending: 0, created: 5, skipped: 0, failed: 0, ...progress },
    });

  it('says what became of the files', async () => {
    render(ImportReport, {
      projectImport: done({ filesCopied: 4, filesSkipped: 2, filesFailed: 1 }),
      projectId: 'p1',
      onagain: vi.fn(),
    });

    await expect
      .element(page.getByTestId('import-report-files'))
      .toHaveTextContent('4 files copied, 2 left out and 1 could not be had.');
  });

  it('says nothing about files when there were none', async () => {
    render(ImportReport, { projectImport: done({}), projectId: 'p1', onagain: vi.fn() });

    await expect.element(page.getByTestId('import-report')).toBeVisible();
    expect(page.getByTestId('import-report-files').query()).toBeNull();
  });
});
