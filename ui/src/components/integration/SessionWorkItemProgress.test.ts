import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import Harness from './SessionWorkItemProgressHarness.test.svelte';
import { AppConfig } from '../../config';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const entry = (recordId: string, category: string, restricted = false) => ({
  recordId,
  item: {
    id: restricted ? '' : `i-${recordId}`,
    projectId: 'p1',
    projectName: 'App',
    itemKey: `APP-${recordId}`,
    title: 'A story',
    status: { name: category, key: category, isGlobal: true, color: 'gray', category },
    archived: false,
    restricted,
  },
});

function show(items: object[]) {
  const xfetch = vi.fn(() => json(items));
  render(Harness, { xfetch, notifications: { success: vi.fn(), danger: vi.fn() } });
}

beforeEach(() => {
  (AppConfig as any).FeatureProject = true;
});

describe("the progress of a session's work items", () => {
  it('counts the work items that are done, leaving out those the person cannot open', async () => {
    show([entry('1', 'done'), entry('2', 'in_progress'), entry('3', 'todo'), entry('4', 'done', true)]);

    const progress = page.getByTestId('session-work-item-progress');
    await expect.element(progress).toHaveTextContent('1 of 3 work items done');
    await expect.element(page.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '33');
  });

  it('is not shown without work items, or with only those that can not be opened', async () => {
    show([entry('1', 'done', true)]);

    await vi.waitFor(() => expect(page.getByTestId('session-work-item-progress').query()).toBeNull());
  });
});
