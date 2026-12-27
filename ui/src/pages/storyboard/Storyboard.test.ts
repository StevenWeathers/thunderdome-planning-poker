import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { flushSync } from 'svelte';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import { AppConfig } from '../../config';
import Storyboard from './Storyboard.svelte';

const socket = vi.hoisted(() => ({
  onmessage: (_: { data: string }) => {},
  send: vi.fn(),
}));

vi.mock('../../lib/sockette', () => ({
  default: class {
    constructor(_: string, options: { onmessage: (e: { data: string }) => void }) {
      socket.onmessage = options.onmessage;
    }
    send = socket.send;
    close() {}
  },
}));

const receive = (type: string, value: unknown) => {
  socket.onmessage({ data: JSON.stringify({ type, value: JSON.stringify(value) }) });
  flushSync();
};

const column = (id: string, name: string) => ({
  id,
  name,
  sort_order: id,
  default_story_color: null,
  personas: [],
  stories: [],
});

const goals = (...columns: ReturnType<typeof column>[]) => [
  { id: 'goal-1', name: 'Checkout', sort_order: 'a1', default_story_color: null, personas: [], columns },
];

const allColumns = [column('column-1', 'To Do'), column('column-2', 'Doing'), column('column-3', 'Done')];

const setup = () => {
  render(Storyboard, {
    storyboardId: 'storyboard-1',
    notifications: { success: vi.fn(), danger: vi.fn(), warning: vi.fn() } as any,
    router: { route: vi.fn() },
    xfetch: vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: [] }) })) as any,
  });
  receive('init', {
    id: 'storyboard-1',
    name: 'Board',
    goals: goals(...allColumns),
    users: [],
    color_legend: [],
    personas: [],
    facilitators: ['facilitator'],
  });
};

async function startColumnSelection() {
  await page.getByTestId('goal-settings').click();
  await page.getByTestId('goal-delete-columns').click();
}

const columnToggle = (name: string) => page.getByRole('button', { name, exact: true });
const deleteButton = () => page.getByTestId('column-selection-delete');
const sentEvents = () => socket.send.mock.calls.map(([event]) => JSON.parse(event));

describe('Storyboard bulk column delete', () => {
  beforeEach(() => {
    socket.send.mockClear();
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED', locale: 'en' } as any);
  });

  it('deletes only the selected columns after confirmation', async () => {
    setup();
    await startColumnSelection();
    await expect.element(deleteButton()).toBeDisabled();

    await columnToggle('To Do').click();
    await columnToggle('Done').click();
    await expect.element(columnToggle('To Do')).toHaveAttribute('aria-pressed', 'true');
    await deleteButton().click();
    expect(sentEvents()).toEqual([]);
    await page.getByTestId('confirm-confirm').click();

    expect(sentEvents()).toEqual([
      { type: 'delete_columns', value: JSON.stringify({ columnIds: ['column-1', 'column-3'] }) },
    ]);
    await expect.element(page.getByTestId('column-add')).toBeVisible();
    expect(page.getByTestId('column-select').elements()).toHaveLength(0);
  });

  it('selects all columns and drops ones that another user deleted', async () => {
    setup();
    await startColumnSelection();

    await page.getByTestId('column-selection-all').click();
    await expect.element(deleteButton()).toHaveTextContent('Delete (3)');

    receive('story_deleted', goals(allColumns[0], allColumns[2]));

    await expect.element(deleteButton()).toHaveTextContent('Delete (2)');
  });

  it('leaves selection mode on Escape without deleting', async () => {
    setup();
    await startColumnSelection();
    await columnToggle('Doing').click();

    await userEvent.keyboard('{Escape}');

    await expect.element(page.getByTestId('column-add')).toBeVisible();
    expect(page.getByTestId('column-select').elements()).toHaveLength(0);
    expect(sentEvents()).toEqual([]);
  });

  it('does not resume selection after the goal is collapsed', async () => {
    setup();
    await startColumnSelection();

    await page.getByTestId('goal-expand').click();
    await page.getByTestId('goal-expand').click();

    await expect.element(page.getByTestId('column-add')).toBeVisible();
    expect(page.getByTestId('column-select').elements()).toHaveLength(0);
  });
});

describe('Storyboard accessibility', () => {
  it('names the goal toggle and says whether the goal is open', async () => {
    setup();
    const toggle = page.getByTestId('goal-expand');

    await expect.element(toggle).toHaveAttribute('aria-expanded', 'true');
    await expect.element(toggle).toHaveAttribute('aria-label', expect.stringContaining('Collapse goal'));
    await toggle.click();
    await expect.element(toggle).toHaveAttribute('aria-expanded', 'false');
    await expect.element(toggle).toHaveAttribute('aria-label', expect.stringContaining('Expand goal'));
  });

  it('words the announcements of dragging in the language of the page', async () => {
    setup();

    await vi.waitFor(() =>
      expect(document.getElementById('dnd-zone-active')?.textContent).toContain('Tab to one of the items'),
    );
  });
});

describe('Storyboard for a viewer', () => {
  beforeEach(() => {
    user.create({ id: 'viewer', name: 'viewer', rank: 'REGISTERED', locale: 'en' } as any);
  });

  it('shows the board without anything to change it with', async () => {
    setup();
    await expect.element(page.getByTestId('goal-add')).toBeVisible();

    receive('view_only', '');

    await expect.element(page.getByTestId('view-only')).toBeVisible();
    await expect.element(page.getByText('To Do')).toBeVisible();
    expect(page.getByTestId('goal-add').query()).toBeNull();
    expect(page.getByTestId('story-add').query()).toBeNull();
    expect(page.getByTestId('column-actions-menu').query()).toBeNull();
  });
});

describe('Storyboard watchers', () => {
  it('names who is watching without opening the users panel', async () => {
    setup();

    receive('watchers_updated', [{ id: 'v1', name: 'Val Viewer', avatar: '', gravatarHash: '', pictureUrl: '' }]);

    await page.getByTestId('participants-toggle').click();
    await expect.element(page.getByTestId('watchers').getByText('Val Viewer')).toBeVisible();
  });
});

describe('Storyboard view only link', () => {
  beforeEach(() => {
    AppConfig.FeatureStoryboardPublicLinks = true;
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    AppConfig.FeatureStoryboardPublicLinks = false;
  });

  const show = (share: () => Promise<unknown>) => {
    const xfetch = vi.fn((url: string) =>
      url.endsWith('/share') ? share() : Promise.resolve({ json: () => Promise.resolve({ data: [] }) }),
    );
    render(Storyboard, {
      storyboardId: 'storyboard-1',
      notifications: { success: vi.fn(), danger: vi.fn(), warning: vi.fn() } as any,
      router: { route: vi.fn() },
      xfetch: xfetch as any,
    });
    receive('init', {
      id: 'storyboard-1',
      name: 'Board',
      goals: goals(...allColumns),
      users: [],
      color_legend: [],
      personas: [],
      facilitators: ['facilitator'],
    });

    return xfetch;
  };

  it('is offered to those the server lets manage it', async () => {
    show(() => Promise.resolve({ json: () => Promise.resolve({ data: { token: '', canCreate: true } }) }));

    await page.getByTestId('storyboard-settings').click();

    await expect.element(page.getByTestId('storyboard-share-open')).toBeVisible();
  });

  it('is offered while an admin has locked sharing, to say why', async () => {
    const data = { token: '', canCreate: false, locked: true, lockReason: 'spam' };
    show(() => Promise.resolve({ json: () => Promise.resolve({ data }) }));

    await page.getByTestId('storyboard-settings').click();

    await expect.element(page.getByTestId('storyboard-share-open')).toBeVisible();
  });

  it('is not offered to a facilitator the server refuses', async () => {
    const xfetch = show(() => Promise.reject([new Error('no'), { status: 403 }]));
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/storyboards/storyboard-1/share'));

    await page.getByTestId('storyboard-settings').click();

    expect(page.getByTestId('storyboard-share-open').query()).toBeNull();
  });
});

describe('Storyboard release swimlanes', () => {
  beforeEach(() => {
    window.localStorage.clear();
    socket.send.mockClear();
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED', locale: 'en' } as any);
  });

  const releases = [{ id: 'r1', name: 'MVP', description: '', targetDate: '', sortOrder: 'a0' }];
  const story = (releaseId: string | null) => ({
    id: 'story-1',
    name: 'Cart',
    color: 'gray',
    points: '',
    link: '',
    comments: [],
    closed: false,
    sort_order: 'a0',
    content: '',
    status: 'todo',
    notes: [],
    release_id: releaseId,
  });
  const withStory = (releaseId: string | null) =>
    goals({ ...column('column-1', 'To Do'), stories: [story(releaseId)] as never[] });

  const open = async () => {
    setup();
    receive('releases_updated', releases);
    receive('story_moved', withStory('r1'));
    await page.getByTestId('swimlanes-toggle').click();
  };

  it('offers the swimlanes once the storyboard has releases', async () => {
    setup();
    await expect.element(page.getByTestId('view-goals')).toBeVisible();
    expect(page.getByTestId('swimlanes-toggle').query()).toBeNull();

    receive('releases_updated', releases);

    await expect.element(page.getByTestId('swimlanes-toggle')).toHaveAttribute('aria-pressed', 'false');
  });

  it('adds a story in the row of the focused cell with n', async () => {
    await open();
    (page.getByTestId('column-story').element() as HTMLElement).focus();

    await userEvent.keyboard('n');

    expect(sentEvents()).toContainEqual({
      type: 'add_story',
      value: JSON.stringify({ goalId: 'goal-1', columnId: 'column-1', releaseId: 'r1' }),
    });
  });

  it('puts a story back in its release when the move is undone', async () => {
    await open();
    const moved = story('r1');
    page
      .getByTestId('column-dropzone')
      .nth(1)
      .element()
      .dispatchEvent(
        new CustomEvent('finalize', {
          detail: { items: [moved], info: { id: 'story-1', trigger: 'droppedIntoZone', source: 'pointer' } },
        }),
      );
    receive('story_moved', withStory(null));

    await page.getByTestId('undo').click();

    expect(sentEvents().at(-1)).toEqual({
      type: 'move_story',
      value: JSON.stringify({
        storyId: 'story-1',
        goalId: 'goal-1',
        columnId: 'column-1',
        placeBefore: '',
        releaseId: 'r1',
      }),
    });
  });
});

describe('Storyboard story links', () => {
  const story = {
    id: 'story-1',
    name: 'Reset password',
    content: '',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    comments: [],
    sort_order: 'a1',
  };

  beforeEach(() => {
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED', locale: 'en' } as any);
    (AppConfig as any).FeatureDiagram = true;
  });
  afterEach(() => {
    (AppConfig as any).FeatureDiagram = false;
  });

  it('marks the cards of stories with links, and reads them again when told', async () => {
    let counts: Record<string, number> = { 'story-1': 2 };
    const xfetch = vi.fn((url: string) =>
      Promise.resolve({
        json: () =>
          Promise.resolve({
            data: url.endsWith('/story-link-counts') ? counts : { links: [], restricted: 0 },
          }),
      }),
    );
    render(Storyboard, {
      storyboardId: 'storyboard-1',
      notifications: { success: vi.fn(), danger: vi.fn(), warning: vi.fn() } as any,
      router: { route: vi.fn() },
      xfetch: xfetch as any,
    });
    receive('init', {
      id: 'storyboard-1',
      name: 'Board',
      goals: goals({ ...column('column-1', 'To Do'), stories: [story] as any }),
      users: [],
      color_legend: [],
      personas: [],
      facilitators: ['facilitator'],
    });

    await expect.element(page.getByTestId('story-link-count')).toHaveTextContent('2');

    counts = {};
    receive('links_changed', '');

    await expect.element(page.getByTestId('story-link-count')).not.toBeInTheDocument();

    counts = { 'story-1': 1 };
    receive('stories_restored', goals({ ...column('column-1', 'To Do'), stories: [story] as any }));

    await expect.element(page.getByTestId('story-link-count')).toHaveTextContent('1');
  });
});
