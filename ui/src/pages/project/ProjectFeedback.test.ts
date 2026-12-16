import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectFeedback from './ProjectFeedback.svelte';
import { user } from '../../stores';

const portal = (extra: Record<string, any> = {}) => ({
  projectId: 'p1',
  enabled: true,
  slug: 'acme',
  title: 'Acme ideas',
  description: '',
  moderate: true,
  categories: [{ id: 'c1', name: 'Reports', position: 0 }],
  ...extra,
});

const post = (id: string, extra: Record<string, any> = {}) => ({
  id,
  title: `Idea ${id}`,
  body: 'Because it helps',
  state: 'pending',
  status: 'under_review',
  categoryId: '',
  categoryName: '',
  authorName: 'Ana',
  authorEmail: 'ana@example.com',
  voteCount: 2,
  subscribers: 1,
  mergedIntoId: '',
  link: null,
  createdAt: '2027-01-02T10:00:00Z',
  ...extra,
});

function setup(posts: any[] = [post('a')], settings = portal()) {
  const xfetch = vi.fn((url: string, init?: any) => {
    const path = url.split('?')[0];
    const method = init?.method ?? 'GET';
    const responses: Record<string, any> = {
      '/api/projects/p1': { data: { name: 'App' }, meta: { canManage: true } },
      '/api/projects/p1/item-options': {
        data: {
          types: [{ id: 't1', name: 'Task', key: 'task', hierarchyLevel: 1, isGlobal: true, hidden: false }],
          statuses: [{ id: 's1', name: 'To do', key: 'todo', isGlobal: true, hidden: false }],
          priorities: [],
        },
      },
      '/api/projects/p1/assignable-users': { data: [] },
      '/api/projects/p1/item-labels': { data: [] },
      '/api/projects/p1/releases': { data: [] },
      '/api/projects/p1/sprints': { data: [] },
      '/api/projects/p1/feedback/portal': { data: settings },
      '/api/projects/p1/feedback/posts': { data: posts },
    };
    let body = responses[path];
    if (path === '/api/projects/p1/feedback/posts/a' && method === 'PUT') {
      body = { data: post('a', { ...(init.body.state ? { state: init.body.state } : {}) }) };
    }
    if (path === '/api/projects/p1/feedback/portal' && method === 'PUT') {
      body = { data: { ...settings, ...init.body } };
    }
    if (path === '/api/projects/p1/feedback/categories' && method === 'POST') {
      body = { data: { id: 'c2', name: init.body.name, position: 1 } };
    }
    if (path === '/api/projects/p1/feedback/posts/a' && method === 'DELETE') {
      body = { data: {} };
    }
    if (path === '/api/projects/p1/feedback/posts/a/work-item') {
      body = {
        data: {
          item: { id: 'i9', itemKey: 'APP-9', title: init.body.title },
          post: post('a', {
            state: 'pending',
            status: 'planned',
            link: { itemId: 'i9', itemKey: 'APP-9', itemTitle: init.body.title },
          }),
        },
      };
    }
    if (path === '/api/projects/p1/feedback/posts/a/merge') {
      body = { data: post('b') };
    }

    return Promise.resolve({ json: () => Promise.resolve(body) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectFeedback, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });

  return { xfetch, notifications };
}

describe('ProjectFeedback', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('shows how the portal is set up and its public link', async () => {
    setup();

    await expect.element(page.getByTestId('feedback-slug')).toHaveValue('acme');
    await expect
      .element(page.getByTestId('feedback-link'))
      .toHaveAttribute('href', expect.stringContaining('/feedback/acme'));
  });

  it('saves the portal with the address trimmed', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('feedback-slug').fill(' acme-ideas ');
    await page.getByTestId('feedback-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/projects/p1/feedback/portal',
        expect.objectContaining({
          method: 'PUT',
          body: expect.objectContaining({ enabled: true, slug: 'acme-ideas', moderate: true }),
        }),
      ),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('says when the address is taken', async () => {
    const xfetch = vi.fn((url: string, init?: any) =>
      init?.method === 'PUT' && url.endsWith('/feedback/portal')
        ? Promise.reject([new Error('taken'), { status: 409 }])
        : Promise.resolve({
            json: () =>
              Promise.resolve(
                url.endsWith('/feedback/portal')
                  ? { data: portal() }
                  : url.includes('/feedback/posts')
                    ? { data: [] }
                    : url === '/api/projects/p1'
                      ? { data: { name: 'App' }, meta: { canManage: true } }
                      : { data: url.endsWith('item-options') ? { types: [], statuses: [], priorities: [] } : [] },
              ),
          } as Response),
    );
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    render(ProjectFeedback, { xfetch, notifications, router: { route: vi.fn() }, projectId: 'p1' });

    await page.getByTestId('feedback-save').click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('Another portal already has that address'),
    );
  });

  it('adds a category', async () => {
    const { xfetch } = setup();

    await page.getByTestId('feedback-category-name').fill('Billing');
    await page.getByTestId('feedback-category-add').click();

    await expect.element(page.getByTestId('feedback-category-item')).toHaveLength(2);
    expect(xfetch).toHaveBeenCalledWith(
      '/api/projects/p1/feedback/categories',
      expect.objectContaining({ method: 'POST', body: { name: 'Billing' } }),
    );
  });

  it('lists the posts waiting for approval first, with who posted them', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByTestId('feedback-admin-post')).toHaveLength(1);
    await expect.element(page.getByTestId('feedback-admin-post')).toHaveTextContent('Idea a');
    await expect.element(page.getByTestId('feedback-admin-post')).toHaveTextContent('ana@example.com');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/feedback/posts?state=pending&search=');
  });

  it('approves a post, which leaves the waiting list', async () => {
    const { xfetch } = setup();

    await page.getByTestId('feedback-approve').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/projects/p1/feedback/posts/a',
        expect.objectContaining({ method: 'PUT', body: { state: 'open' } }),
      ),
    );
    await expect.element(page.getByTestId('feedback-moderation-empty')).toBeVisible();
  });

  it('looks at the open posts', async () => {
    const { xfetch } = setup();

    await page.getByTestId('feedback-tab-open').click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/feedback/posts?state=open&search='));
  });

  it('deletes a post once it is confirmed', async () => {
    const { xfetch } = setup();

    await page.getByTestId('feedback-delete').click();
    expect(xfetch).not.toHaveBeenCalledWith('/api/projects/p1/feedback/posts/a', expect.anything());
    await page.getByRole('button', { name: 'Delete' }).last().click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/projects/p1/feedback/posts/a',
        expect.objectContaining({ method: 'DELETE' }),
      ),
    );
    await expect.element(page.getByTestId('feedback-moderation-empty')).toBeVisible();
  });

  it('leaves the status of a post tied to work to that work', async () => {
    setup([
      post('a', { state: 'open', status: 'planned', link: { itemId: 'i1', itemKey: 'APP-1', itemTitle: 'Dark mode' } }),
    ]);
    await page.getByTestId('feedback-tab-open').click();

    await expect.element(page.getByTestId('feedback-status-select')).toBeDisabled();
    await expect.element(page.getByTestId('feedback-linked-item')).toHaveAttribute('href', '/projects/p1/items/i1');
  });

  it('sets the status of a post that is not tied to work', async () => {
    const { xfetch } = setup([post('a', { state: 'pending' })]);

    await userEvent.selectOptions(page.getByTestId('feedback-status-select'), 'planned');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/projects/p1/feedback/posts/a',
        expect.objectContaining({ method: 'PUT', body: { status: 'planned' } }),
      ),
    );
  });

  it('creates a work item from a post, which then shows its linked item', async () => {
    const { xfetch, notifications } = setup([post('a', { categoryName: 'Reports', body: 'Because <b>it</b> helps' })]);

    await page.getByTestId('feedback-create-item').click();

    // the form starts from the post
    await expect.element(page.getByLabelText('Title', { exact: true })).toHaveValue('Idea a');
    await page.getByLabelText('Title', { exact: true }).fill('Dark mode for reports');
    await page.getByTestId('item-save').click();

    await vi.waitFor(() => {
      const call = xfetch.mock.calls.find(([url]) => url === '/api/projects/p1/feedback/posts/a/work-item');
      expect(call).toBeTruthy();
      const body = (call![1] as any).body;
      expect(call![1]).toEqual(expect.objectContaining({ method: 'POST' }));
      expect(body.title).toBe('Dark mode for reports');
      expect(body.typeId).toBe('t1');
      expect(body.description).toContain('&lt;b&gt;it&lt;/b&gt; helps');
      expect(body.description).toContain('Category: Reports');
      expect(body.description).toContain('Submitted by Ana');
      expect(body.description).not.toContain('ana@example.com');
    });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    await expect.element(page.getByTestId('feedback-linked-item')).toHaveTextContent('APP-9');
    // a post that has work no longer offers to create it
    expect(page.getByTestId('feedback-create-item').query()).toBeNull();
  });

  it('offers Change link, not Create, for a post that is linked', async () => {
    setup([post('a', { link: { itemId: 'i1', itemKey: 'APP-1', itemTitle: 'Dark mode' } })]);

    await expect.element(page.getByTestId('feedback-link-open')).toHaveTextContent('Change link');
    expect(page.getByTestId('feedback-create-item').query()).toBeNull();
  });
});
