import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectTestCase from './ProjectTestCase.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';

const answer = (data: unknown, meta: unknown = {}) => Promise.resolve(new Response(JSON.stringify({ data, meta })));

const stored = {
  id: 'c1',
  title: 'Sign in',
  folderId: '',
  priority: 'high',
  labels: ['smoke'],
  archivedAt: null,
  preconditions: '<p>An account</p>',
  steps: [{ action: '<p>Open the page</p>', expected: '<p>A form</p>' }],
  revision: 1,
};

const server = () =>
  vi.fn((url: string, options?: { method?: string }) => {
    if (url.endsWith('/projects/p1')) {
      return answer({ name: 'Shop' }, { role: 'MEMBER', disabledFeatures: [] });
    }
    if (url.includes('/test-cases') && options?.method === 'POST') {
      return answer({ ...stored, id: 'c2' });
    }
    if (url.endsWith('/test-cases/c1')) {
      return answer(stored);
    }

    return answer([]);
  });

const show = (caseId: string, xfetch = server(), router = { route: vi.fn() }) => {
  render(ProjectTestCase, {
    xfetch: xfetch as any,
    router,
    notifications: { danger: vi.fn() } as any,
    projectId: 'p1',
    caseId,
  });

  return { xfetch, router };
};

describe('ProjectTestCase', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Ada', rank: 'REGISTERED' } as any);
  });

  it('shows what the case says', async () => {
    show('c1');

    await expect.element(page.getByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
    await expect.element(page.getByTestId('test-preconditions-text')).toHaveTextContent('An account');
    await expect.element(page.getByTestId('test-step')).toHaveTextContent('Open the page');
    await expect.element(page.getByTestId('test-step')).toHaveTextContent('A form');
  });

  it('lists the files of the case', async () => {
    AppConfig.FeatureProjectAttachments = true;
    const xfetch = server();
    const files = {
      attachments: [{ id: 'a1', name: 'trace.txt', size: 5, createdBy: null, createdAt: '2026-01-01T00:00:00Z' }],
      usedBytes: 5,
      limitBytes: 100,
      maxFileBytes: 50,
      canUpload: true,
    };
    const answerCase = xfetch.getMockImplementation()!;
    xfetch.mockImplementation((url, options) =>
      url.endsWith('/attachments') ? answer(files) : answerCase(url, options),
    );
    show('c1', xfetch);

    await expect.element(page.getByRole('link', { name: 'trace.txt' })).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-cases/c1/attachments');
    AppConfig.FeatureProjectAttachments = false;
  });

  it('writes a new case', async () => {
    const { xfetch, router } = show('new');

    await page.getByLabelText('Title').fill('Check out');
    await page.getByTestId('test-case-save').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-cases', {
      method: 'POST',
      body: expect.objectContaining({ title: 'Check out', priority: 'medium', folderId: '' }),
    });
    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/projects/p1/tests/c2'));
  });

  it('archives a case', async () => {
    const { xfetch } = show('c1');

    await page.getByTestId('test-case-archive').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/test-cases/c1/archive', { method: 'PUT' });
  });
});
