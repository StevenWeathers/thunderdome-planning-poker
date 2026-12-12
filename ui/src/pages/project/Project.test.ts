import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import Project from './Project.svelte';
import ProjectSessions from './ProjectSessions.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';

const item = (id: string) => ({
  id,
  itemKey: `APP-${id}`,
  title: `Item ${id}`,
  typeId: 'story',
  statusId: 'todo',
  priorityId: null,
  assignees: [],
  updatedAt: '2026-05-01T10:00:00Z',
});

const progress = { toDo: 3, inProgress: 1, done: 2, points: 0, donePoints: 0, unestimated: 6 };

function respond({ role = 'MEMBER', sprints = [] as any[], games = 1, updates = [] as any[] } = {}) {
  const list = (count: number) => Array.from({ length: count }, (_, i) => ({ id: `g${i}`, name: `Game ${i}` }));

  return vi.fn((url: string, config?: any) => {
    let body: any = { data: [], meta: { count: 0 } };
    if (url === '/api/projects/p1') {
      body = { data: { name: 'App', teamId: 't1' }, meta: { role } };
    } else if (url.endsWith('/item-options')) {
      body = { data: { types: [], statuses: [], priorities: [] } };
    } else if (url.endsWith('/updates')) {
      body = { data: updates };
    } else if (url.endsWith('/work-summary')) {
      body = { data: progress };
    } else if (url.endsWith('/sprints')) {
      body = { data: sprints };
    } else if (url.includes('assigneeId=u1')) {
      body = { data: [item('1')], meta: { count: 7 } };
    } else if (url.includes('sort=updated')) {
      body = { data: [item('2')], meta: { count: 1 } };
    } else if (url.includes('/poker?')) {
      const query = new URLSearchParams(url.split('?')[1]);
      const offset = Number(query.get('offset'));
      body = { data: list(games).slice(offset, offset + Number(query.get('limit'))) };
    }
    if (config) {
      body = { data: {} };
    }

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
}

const props = (xfetch: any) => ({
  xfetch,
  notifications: { success: vi.fn(), danger: vi.fn() } as any,
  router: { route: vi.fn() },
  projectId: 'p1',
});

describe('Project', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
    Object.assign(AppConfig, { FeaturePoker: true, FeatureRetro: true, FeatureStoryboard: true });
  });

  it('shows the work, my open items and what changed recently', async () => {
    const xfetch = respond({
      sprints: [{ id: 's1', name: 'Sprint 1', goal: 'Ship it', state: 'active', endDate: '', progress }],
    });
    render(Project, props(xfetch));

    await expect.element(page.getByTestId('overview-work')).toHaveTextContent('2 of 6 done');
    await expect.element(page.getByTestId('overview-sprint').getByRole('link', { name: 'Sprint 1' })).toBeVisible();
    await expect.element(page.getByTestId('overview-mine').getByRole('link', { name: 'APP-1 Item 1' })).toBeVisible();
    await expect.element(page.getByTestId('overview-mine').getByRole('heading')).toHaveTextContent('7');
    await expect.element(page.getByTestId('overview-recent').getByRole('link', { name: 'APP-2 Item 2' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?assigneeId=u1&open=true&limit=5');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items?sort=updated&limit=5');
  });

  it('shows the latest status update to a member, who cannot post one', async () => {
    const update = {
      id: 'u1',
      health: 'on_hold',
      body: 'Waiting on legal',
      authorName: 'Sam',
      createdAt: '2027-01-12T10:00:00Z',
    };
    render(Project, props(respond({ updates: [update] })));

    await expect.element(page.getByTestId('project-update')).toHaveTextContent('Waiting on legal');
    await expect.element(page.getByTestId('project-update')).toHaveTextContent('On hold');
    expect(page.getByTestId('project-update-open').elements()).toHaveLength(0);
  });

  it('offers a project admin the chance to post a status update', async () => {
    render(Project, props(respond({ role: 'ADMIN' })));

    await expect.element(page.getByTestId('project-update-open')).toBeVisible();
  });

  it('says when no sprint is active', async () => {
    render(Project, props(respond()));

    await expect.element(page.getByText('No sprint is active.')).toBeVisible();
  });

  it('shows only the newest of each kind of session, with a link to the rest', async () => {
    const xfetch = respond({ games: 3 });
    render(Project, props(xfetch));

    await expect.element(page.getByTestId('battle-name')).toHaveTextContent('Game 0');
    expect(page.getByTestId('battle-name').elements()).toHaveLength(1);
    await expect.element(page.getByTestId('project-poker-all')).toHaveAttribute('href', '/projects/p1/poker');
    await expect.element(page.getByTestId('project-retros-all')).toBeVisible();
    await expect.element(page.getByTestId('project-storyboards-all')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/poker?limit=2&offset=0');
  });
});

describe('ProjectSessions', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('lists the games a page at a time', async () => {
    const xfetch = respond({ games: 25 });
    render(ProjectSessions, { ...props(xfetch), kind: 'poker' });

    await expect.poll(() => page.getByTestId('battle-name').elements().length).toBe(20);
    await userEvent.click(page.getByTestId('load-more'));

    await expect.poll(() => page.getByTestId('battle-name').elements().length).toBe(25);
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/poker?limit=21&offset=20');
    expect(page.getByTestId('load-more').query()).toBeNull();
  });

  it('offers nothing to change to a viewer', async () => {
    render(ProjectSessions, { ...props(respond({ role: 'VIEWER' })), kind: 'poker' });

    await expect.element(page.getByTestId('battle-name')).toBeVisible();
    expect(page.getByTestId('poker-add-existing').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Create Game' }).query()).toBeNull();
  });
});
