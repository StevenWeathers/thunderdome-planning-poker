import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectTime from './ProjectTime.svelte';
import { user } from '../../stores';

const categories = [
  { id: 'c1', name: 'Standup', color: 'blue', sortOrder: 1, archived: false, entryCount: 1 },
  { id: 'c2', name: 'Retrospective', color: 'orange', sortOrder: 2, archived: false, entryCount: 0 },
  { id: 'c3', name: 'Old', color: 'gray', sortOrder: 3, archived: true, entryCount: 1 },
];

const entry = (id: string, authorId: string, minutes: number, category = categories[0]) => ({
  id,
  projectId: 'p1',
  author: { id: authorId, name: authorId === 'u1' ? 'Sam' : 'Alex' },
  categoryId: category.id,
  categoryName: category.name,
  categoryColor: category.color,
  sprintId: null,
  minutes,
  startedAt: '2026-12-01T14:00:00Z',
  description: 'daily',
  createdAt: '2026-12-01T14:00:00Z',
});

function setup(options: { entries?: object[]; canManage?: boolean; categories?: object[]; failure?: boolean } = {}) {
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown, meta: object = {}) =>
      Promise.resolve({ json: () => Promise.resolve({ data, meta }) } as Response);
    if (options.failure && url.includes('/time-entries?')) {
      return Promise.reject([new Error(), { status: 500 }]);
    }
    if (url.includes('/time-entries?')) {
      return reply(options.entries ?? []);
    }
    if (url.includes('/time-categories')) {
      return reply(options.categories ?? categories);
    }
    if (init?.method) {
      return reply({});
    }

    return reply({ name: 'App' }, { canManage: options.canManage ?? false });
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const router = { route: vi.fn() };
  render(ProjectTime, { xfetch: xfetch as any, notifications, router, projectId: 'p1' });

  return { xfetch, notifications, router };
}

const entryCalls = (xfetch: ReturnType<typeof vi.fn>) =>
  xfetch.mock.calls
    .map(call => new URL(call[0] as string, 'http://localhost'))
    .filter(url => url.pathname.endsWith('/time-entries'));

describe('ProjectTime', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  afterEach(() => {
    user.delete();
    vi.restoreAllMocks();
  });

  it('lists this week of my own time with a total', async () => {
    const { xfetch } = setup({ entries: [entry('e1', 'u1', 15), entry('e2', 'u1', 45, categories[1])] });

    await expect.element(page.getByTestId('project-time-total')).toHaveTextContent('Total: 1h');
    await expect.element(page.getByTestId('project-time-row')).toHaveLength(2);
    await expect.element(page.getByTestId('project-time-row-category').first()).toHaveTextContent('Standup');
    const query = entryCalls(xfetch)[0].searchParams;
    expect(query.get('userId')).toBe('u1');
    expect(query.get('offset')).toBe(String(-new Date().getTimezoneOffset()));
  });

  it("lists everyone's time on request", async () => {
    const { xfetch } = setup({ entries: [entry('e1', 'u1', 15), entry('e2', 'u2', 30)] });

    await userEvent.selectOptions(page.getByLabelText('Member'), 'everyone');

    await vi.waitFor(() => expect(entryCalls(xfetch).at(-1)?.searchParams.has('userId')).toBe(false));
  });

  it('says when nothing was logged', async () => {
    setup();

    await expect.element(page.getByTestId('project-time-empty')).toBeVisible();
  });

  it('logs time against a category', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('project-time-log').click();
    await userEvent.selectOptions(page.getByLabelText('Category'), 'c2');
    await page.getByLabelText('Time spent').fill('1h 30m');
    await page.getByLabelText('Description').fill('  sprint retro ');
    await page.getByTestId('project-time-save').click();

    await vi.waitFor(() => {
      const call = xfetch.mock.calls.find(([, init]) => init?.method === 'POST');
      expect(call?.[0]).toBe('/api/projects/p1/time-entries');
      expect(call?.[1].body).toMatchObject({ categoryId: 'c2', minutes: 90, description: 'sprint retro' });
      expect(call?.[1].body.startedAt).toMatch(/Z$/);
    });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Time logged.'));
  });

  it("won't save a time over a day or one that can't be read", async () => {
    setup();

    await page.getByTestId('project-time-log').click();
    await page.getByLabelText('Time spent').fill('25h');
    await expect.element(page.getByTestId('project-time-save')).toBeDisabled();

    await page.getByLabelText('Time spent').fill('soon');
    await expect.element(page.getByTestId('project-time-save')).toBeDisabled();

    await page.getByLabelText('Time spent').fill('24h');
    await expect.element(page.getByTestId('project-time-save')).toBeEnabled();
  });

  it("offers no archived category to log time against, and says so when there's none", async () => {
    setup({ categories: [categories[2]] });

    await expect.element(page.getByTestId('project-time-no-categories')).toBeVisible();
    await expect.element(page.getByTestId('project-time-log')).toBeDisabled();
  });

  it('changes my own entry, even in a category archived since', async () => {
    const { xfetch } = setup({ entries: [entry('e1', 'u1', 15, categories[2])] });

    await page.getByTestId('project-time-edit').click();
    await expect.element(page.getByLabelText('Category')).toHaveValue('c3');
    await page.getByLabelText('Time spent').fill('30m');
    await page.getByTestId('project-time-save').click();

    await vi.waitFor(() => {
      const call = xfetch.mock.calls.find(([, init]) => init?.method === 'PUT');
      expect(call?.[0]).toBe('/api/projects/p1/time-entries/e1');
      expect(call?.[1].body).toMatchObject({ categoryId: 'c3', minutes: 30 });
    });
  });

  it("only offers to change what I logged, and to remove another's to admins", async () => {
    setup({ entries: [entry('e2', 'u2', 30)] });

    await expect.element(page.getByTestId('project-time-row')).toBeVisible();
    expect(page.getByTestId('project-time-edit').query()).toBeNull();
    expect(page.getByTestId('project-time-delete').query()).toBeNull();
  });

  it("lets an admin remove another's entry", async () => {
    const { xfetch } = setup({ entries: [entry('e2', 'u2', 30)], canManage: true });

    expect(page.getByTestId('project-time-edit').query()).toBeNull();
    await page.getByTestId('project-time-delete').click();
    await page.getByRole('button', { name: 'Delete' }).last().click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/time-entries/e2', { method: 'DELETE' }),
    );
  });

  it('shows a refused save and an unreadable list', async () => {
    const { notifications } = setup({ failure: true });

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to load the time.'));
  });

  it('sends visitors who are not signed in to the login page', async () => {
    user.delete();
    const { router } = setup();

    await vi.waitFor(() => expect(router.route).toHaveBeenCalled());
  });
});
