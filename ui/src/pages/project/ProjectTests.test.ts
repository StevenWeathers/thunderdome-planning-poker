import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectTests from './ProjectTests.svelte';
import { user } from '../../stores';

const answer = (data: unknown, meta: unknown = {}) => Promise.resolve(new Response(JSON.stringify({ data, meta })));

const testCase = (id: string, title: string, folderId: string, priority = 'medium') => ({
  id,
  title,
  folderId,
  priority,
  labels: [],
  archivedAt: null,
});

const server = (role: string) =>
  vi.fn((url: string, _options?: unknown) => {
    if (url.endsWith('/test-cases')) {
      return answer([testCase('1', 'Sign in', 'f2'), testCase('2', 'Check out', '', 'high')]);
    }
    if (url.endsWith('/test-folders')) {
      return answer([
        { id: 'f1', parentId: '', name: 'Accounts', caseCount: 0 },
        { id: 'f2', parentId: 'f1', name: 'Login', caseCount: 1 },
      ]);
    }
    if (url.endsWith('/projects/p1')) {
      return answer({ name: 'Shop' }, { role, disabledFeatures: [] });
    }

    return answer({});
  });

const show = (xfetch: ReturnType<typeof server>) =>
  render(ProjectTests, {
    xfetch: xfetch as any,
    router: { route: vi.fn() },
    notifications: { danger: vi.fn() } as any,
    projectId: 'p1',
  });

describe('ProjectTests', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Ada', rank: 'REGISTERED' } as any);
  });

  it('shows a folder’s cases, those of the folders inside it included', async () => {
    show(server('MEMBER'));

    await expect.element(page.getByText('Check out')).toBeInTheDocument();
    await page.getByRole('button', { name: 'Accounts' }).click();

    await expect.element(page.getByText('Sign in')).toBeInTheDocument();
    expect(page.getByText('Check out').query()).toBeNull();
  });

  it('adds a folder', async () => {
    const xfetch = server('MEMBER');
    show(xfetch);

    await page.getByTestId('test-folder-create').click();
    await page.getByLabelText('Name').fill('Payments');
    await page.getByTestId('test-folder-save').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-folders', {
      method: 'POST',
      body: { name: 'Payments', parentId: '' },
    });
  });

  it('offers a viewer nothing to change', async () => {
    show(server('VIEWER'));

    await expect.element(page.getByText('Check out')).toBeInTheDocument();
    expect(page.getByTestId('test-case-create').query()).toBeNull();
    expect(page.getByTestId('test-folder-create').query()).toBeNull();
  });
});
