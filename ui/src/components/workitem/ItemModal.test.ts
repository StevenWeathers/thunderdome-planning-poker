import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ItemDetail from './ItemDetail.svelte';
import ItemModal from './ItemModal.svelte';
import { itemOfClick, modalItem, openItem, parseItemPath } from './itemModal';
import { installLeaveGuard } from '../../leaveGuard';
import { user } from '../../stores';

const item = {
  id: 'item-1',
  projectId: 'p1',
  parentId: null,
  parentKey: '',
  itemKey: 'APP-2',
  title: 'Sign in page',
  description: '',
  typeId: 'story',
  statusId: 'todo',
  priorityId: null,
  storyPoints: '3',
  startDate: '',
  endDate: '',
  createdBy: 'author',
  externalReferenceId: '',
  externalReferenceLink: '',
  assignees: [],
  labels: [],
};

const lookups = {
  types: [{ id: 'story', name: 'story', key: 'story', isGlobal: true, hierarchyLevel: 1 }],
  statuses: [
    { id: 'todo', name: 'to_do', key: 'to-do', isGlobal: true, category: 'todo' },
    { id: 'done', name: 'done', key: 'done', isGlobal: true, category: 'done' },
  ],
  priorities: [],
};

function stub() {
  const responses: Record<string, any> = {
    '/api/projects/p1': { data: { name: 'App' }, meta: { role: 'MEMBER' } },
    '/api/projects/p1/item-options': { data: lookups },
    '/api/projects/p1/assignable-users': { data: [{ id: 'u1', name: 'Sam' }] },
    '/api/projects/p1/item-labels': { data: [] },
    '/api/projects/p1/releases': { data: [] },
    '/api/projects/p1/sprints': { data: [] },
    '/api/projects/p1/items/item-1': { data: item },
    '/api/projects/p1/items?parentId=item-1&limit=1000': { data: [], meta: { count: 0 } },
    '/api/projects/p1/items?limit=1000': { data: [] },
    '/api/projects/p1/items/item-1/comments': { data: [] },
    '/api/projects/p1/items/item-1/links': { data: [] },
    '/api/projects/p1/items/item-1/watch': { data: { watching: false } },
  };
  // saving answers with the item as changed
  const xfetch = vi.fn((url: string, config?: any) =>
    Promise.resolve({
      json: () => Promise.resolve(config?.method === 'PATCH' ? { data: { ...item, ...config.body } } : responses[url]),
    } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;

  return { xfetch, notifications };
}

const patch = (body: Record<string, unknown>) => ['/api/projects/p1/items/item-1', { method: 'PATCH', body }];

beforeEach(() => {
  user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
});

afterEach(() => {
  user.delete();
});

describe('editing a work item in place', () => {
  function setup() {
    const { xfetch, notifications } = stub();
    const onChanged = vi.fn();
    const onDirty = vi.fn();
    render(ItemDetail, {
      projectId: 'p1',
      itemId: 'item-1',
      onDeleted: vi.fn(),
      onChanged,
      onDirty,
      xfetch: xfetch as any,
      notifications,
    });

    return { xfetch, notifications, onChanged, onDirty };
  }

  it('saves each field alone as it is chosen', async () => {
    const { xfetch, onChanged } = setup();

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Status' }), 'done');
    expect(xfetch).toHaveBeenCalledWith(...patch({ statusId: 'done' }));
    await vi.waitFor(() => expect(onChanged).toHaveBeenCalled());

    await userEvent.fill(page.getByRole('textbox', { name: 'Story points' }), '8');
    expect(xfetch).not.toHaveBeenCalledWith(...patch({ storyPoints: '8' }));
    await userEvent.keyboard('{Enter}');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(...patch({ storyPoints: '8' })));
  });

  it('saves the assignees once their list is closed', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('item-assignees'));
    await userEvent.click(page.getByRole('checkbox', { name: 'Sam' }));
    await userEvent.keyboard('{Escape}');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(...patch({ assigneeIds: ['u1'] })));
  });

  it('saves the title on request, and Escape leaves it as it was', async () => {
    const { xfetch, onDirty } = setup();

    await userEvent.click(page.getByTestId('item-title-edit'));
    await userEvent.fill(page.getByRole('textbox', { name: 'Title' }), 'Log in page');
    expect(onDirty).toHaveBeenLastCalledWith(true);
    await userEvent.keyboard('{Escape}');
    await expect.element(page.getByTestId('item-title')).toHaveTextContent('APP-2 Sign in page');
    expect(onDirty).toHaveBeenLastCalledWith(false);

    await userEvent.click(page.getByTestId('item-title-edit'));
    await userEvent.fill(page.getByRole('textbox', { name: 'Title' }), 'Log in page');
    await userEvent.keyboard('{Enter}');

    await expect.element(page.getByTestId('item-title')).toHaveTextContent('APP-2 Log in page');
    expect(xfetch).toHaveBeenCalledWith(...patch({ title: 'Log in page' }));
  });

  it('puts the saved value back when a change is refused', async () => {
    const { xfetch, notifications } = setup();
    await expect.element(page.getByRole('textbox', { name: 'Story points' })).toHaveValue('3');
    xfetch.mockImplementationOnce(() => Promise.reject([new Error(), { json: () => Promise.resolve({}) }]));

    await userEvent.fill(page.getByRole('textbox', { name: 'Story points' }), '13');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    await expect.element(page.getByRole('textbox', { name: 'Story points' })).toHaveValue('3');
  });
});

describe('ItemModal', () => {
  it('asks before closing on unsaved text, and offers the full page', async () => {
    const { xfetch, notifications } = stub();
    const onClose = vi.fn();
    render(ItemModal, { projectId: 'p1', itemId: 'item-1', onClose, xfetch: xfetch as any, notifications });

    await expect.element(page.getByTestId('item-full-page')).toHaveAttribute('href', '/projects/p1/items/item-1');

    await userEvent.click(page.getByTestId('item-title-edit'));
    await userEvent.fill(page.getByRole('textbox', { name: 'Title' }), 'Log in page');
    await userEvent.click(page.getByRole('button', { name: 'Close modal' }).first());

    await expect.element(page.getByText('Discard your unsaved changes?')).toBeVisible();
    expect(onClose).not.toHaveBeenCalled();
    await userEvent.click(page.getByTestId('confirm-confirm'));
    expect(onClose).toHaveBeenCalled();
  });

  it('asks before the back button leaves unsaved text', async () => {
    const start = window.location.pathname + window.location.search;
    const uninstall = installLeaveGuard();
    window.history.pushState(null, '', '/projects/p1/board');
    openItem({ projectId: 'p1', itemId: 'item-1' });
    const { xfetch, notifications } = stub();
    render(ItemModal, { projectId: 'p1', itemId: 'item-1', onClose: vi.fn(), xfetch: xfetch as any, notifications });
    await userEvent.click(page.getByTestId('item-title-edit'));
    await userEvent.fill(page.getByRole('textbox', { name: 'Title' }), 'Log in page');

    window.history.back();

    await expect.element(page.getByText('Discard your unsaved changes?')).toBeVisible();
    expect(modalItem(window.location.search)?.itemId).toBe('item-1');
    await userEvent.click(page.getByTestId('confirm-confirm'));
    await vi.waitFor(() => expect(modalItem(window.location.search)).toBeNull());

    window.history.replaceState(null, '', start);
    uninstall();
  });
});

describe('item links', () => {
  afterEach(() => {
    window.history.replaceState(null, '', '/');
  });

  const click = (href: string, attributes: Record<string, string> = {}, init: MouseEventInit = {}) => {
    const anchor = document.createElement('a');
    anchor.href = href;
    Object.entries(attributes).forEach(([name, value]) => anchor.setAttribute(name, value));
    document.body.append(anchor);
    let found = null as ReturnType<typeof itemOfClick>;
    anchor.addEventListener('click', event => {
      found = itemOfClick(event);
      event.preventDefault();
    });
    anchor.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, ...init }));
    anchor.remove();

    return found;
  };

  it('knows an item page and the item of an address', () => {
    expect(parseItemPath('/projects/p1/items/i1')).toEqual({ projectId: 'p1', itemId: 'i1' });
    expect(parseItemPath('/projects/p1/items')).toBeNull();
    expect(parseItemPath('/projects/p1/releases/r1')).toBeNull();
    expect(modalItem('?item=p1%3Ai1&view=2')).toEqual({ projectId: 'p1', itemId: 'i1' });
    expect(modalItem('?item=p1')).toBeNull();
  });

  it('opens a plain click on an item link in the modal, and leaves the others', () => {
    window.history.replaceState(null, '', '/projects/p1/board');

    expect(click('/projects/p1/items/i1')).toEqual({ projectId: 'p1', itemId: 'i1' });
    expect(click('/projects/p1/items/i1', {}, { ctrlKey: true })).toBeNull();
    expect(click('/projects/p1/items/i1', { target: '_blank' })).toBeNull();
    expect(click('/projects/p1/items/i1', { 'data-full-page': '' })).toBeNull();
    expect(click('https://example.com/projects/p1/items/i1')).toBeNull();
    expect(click('/projects/p1/releases/r1')).toBeNull();

    // from an item's own page its links lead to pages, unless the modal is open over it
    window.history.replaceState(null, '', '/projects/p1/items/i2');
    expect(click('/projects/p1/items/i1')).toBeNull();
    window.history.replaceState(null, '', '/projects/p1/items/i2?item=p1%3Ai3');
    expect(click('/projects/p1/items/i1')).toEqual({ projectId: 'p1', itemId: 'i1' });
  });
});
