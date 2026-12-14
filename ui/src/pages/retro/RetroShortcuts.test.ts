import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { flushSync } from 'svelte';
import { get } from 'svelte/store';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';

import { user } from '../../stores';
import { pageActions, setSingleKeys, showShortcutHelp } from '../../components/work/shortcuts';
import Retro from './Retro.svelte';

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
  socket.onmessage({ data: JSON.stringify({ type, value: JSON.stringify(value), userId: '' }) });
  flushSync();
};

const item = (id: string, type: string, groupId: string) => ({
  id,
  groupId,
  type,
  content: `feedback ${id}`,
  userId: 'facilitator',
  comments: [],
  reactions: [],
});

const retro = (overrides = {}) => ({
  id: 'retro-1',
  name: 'Retro',
  phase: 'brainstorm',
  phaseTimeLimits: { brainstorm: 0, group: 0, vote: 0, discuss: 0, action: 0 },
  discussionPhase: true,
  focusGroupId: '',
  phase_time_start: new Date().toISOString(),
  users: ['facilitator', 'voter'].map(id => ({ id, name: id, avatar: '', active: true })),
  facilitators: ['facilitator'],
  groups: [
    { id: 'group-1', name: 'Deploys' },
    { id: 'group-2', name: 'Reviews' },
  ],
  items: [item('a', 'worked', 'group-1'), item('b', 'worked', 'group-1'), item('c', 'improve', 'group-2')],
  votes: [],
  actionItems: [],
  readyUsers: [],
  maxVotes: 3,
  allowCumulativeVoting: false,
  template: {
    format: {
      columns: [
        { name: 'worked', label: 'Worked', color: 'green' },
        { name: 'improve', label: 'Improve', color: 'red' },
      ],
    },
  },
  ...overrides,
});

const setup = (overrides = {}) => {
  const view = render(Retro, {
    retroId: 'retro-1',
    notifications: { success: vi.fn(), danger: vi.fn(), warning: vi.fn() } as any,
    router: { route: vi.fn() },
    xfetch: vi.fn(() => new Promise(() => {})) as any,
  });
  receive('init', retro(overrides));

  return view;
};

const sent = () =>
  socket.send.mock.calls
    .map(([e]) => JSON.parse(e))
    .map(({ type, value }) => [type, value && typeof value === 'string' ? value : '']);
const types = () => sent().map(([type]) => type);
const press = (keys: string) => userEvent.keyboard(keys);
const focusedItem = () => (document.activeElement as HTMLElement | null)?.closest<HTMLElement>('[data-itemid]');
const focusedGroup = () => document.activeElement?.querySelector('h2')?.textContent?.trim();

const signIn = (id: string) => user.create({ id, name: id, rank: 'REGISTERED', locale: 'en' } as any);

beforeEach(() => {
  socket.send.mockClear();
  signIn('voter');
});

afterEach(() => {
  user.delete();
  setSingleKeys(true);
});

describe('Retro shortcuts while brainstorming', () => {
  it('writes in a column by its number, leaves it with Escape, and types keys as text', async () => {
    setup();

    await press('2');
    expect(document.activeElement?.id).toBe('newimprove');
    await press('r');
    expect((document.activeElement as HTMLTextAreaElement).value).toBe('r');
    expect(types()).not.toContain('user_ready');

    await press('{Escape}');
    expect(document.activeElement).toBe(document.body);
    await press('n');
    expect(document.activeElement?.id).toBe('newworked');
  });

  it('moves between the cards and the columns', async () => {
    setup();

    await press('j');
    expect(focusedItem()?.dataset.itemid).toBe('a');
    await press('{ArrowDown}');
    expect(focusedItem()?.dataset.itemid).toBe('b');
    await press('{ArrowRight}');
    expect(focusedItem()?.dataset.itemid).toBe('c');
    await press('{ArrowLeft}');
    expect(focusedItem()?.dataset.itemid).toBe('a');
    await press('k');
    expect(focusedItem()?.dataset.itemid).toBe('a');
  });

  it('marks the person ready', async () => {
    setup();

    await press('r');

    expect(types()).toEqual(['user_ready']);
  });

  it('does nothing while single keys are off', async () => {
    setSingleKeys(false);
    setup();

    await press('nr?');

    expect(document.activeElement).toBe(document.body);
    expect(types()).toEqual([]);
    expect(get(showShortcutHelp)).toBe(false);
  });

  it('asks for the list of shortcuts', async () => {
    const view = setup();

    await press('?');
    expect(get(showShortcutHelp)).toBe(true);

    view.unmount();
    expect(get(showShortcutHelp)).toBe(false);
    expect(get(pageActions)).toEqual([]);
  });
});

describe('Retro shortcuts while voting', () => {
  it('adds and removes a vote on the focused group', async () => {
    setup({ phase: 'vote' });

    await press('v');
    expect(types()).toEqual([]);

    await press('j');
    expect(focusedGroup()).toBe('Deploys');
    await press('v');
    expect(sent()).toEqual([['group_vote', JSON.stringify({ groupId: 'group-1' })]]);

    socket.send.mockClear();
    receive('votes_updated', [{ userId: 'voter', groupId: 'group-1', count: 1 }]);
    // one vote to a group, so there is nothing more to add
    await press('v');
    expect(types()).toEqual([]);
    await press('{Shift>}V{/Shift}');
    expect(sent()).toEqual([['group_vote_subtract', JSON.stringify({ groupId: 'group-1' })]]);
  });
});

describe('Retro shortcuts for the facilitator', () => {
  beforeEach(() => signIn('facilitator'));

  it('moves to the next phase', async () => {
    setup();

    await press(']');

    expect(sent()).toEqual([['advance_phase', JSON.stringify({ phase: 'group' })]]);
  });

  it('asks before going back over the votes, as the buttons do', async () => {
    setup({ phase: 'vote' });

    await press('[[');

    expect(document.querySelector('[role="dialog"], [role="alertdialog"]')).not.toBeNull();
    expect(types()).toEqual([]);
  });

  it('brings everyone to the next group of the discussion', async () => {
    setup({ phase: 'discuss' });

    await press('j');

    expect(sent()).toEqual([['focus_group', JSON.stringify({ groupId: 'group-2' })]]);
  });
});

describe('Retro shortcuts for a participant', () => {
  it('leaves the phases to the facilitator', async () => {
    setup();

    await press('][[');

    expect(types()).toEqual([]);
    expect(get(pageActions).some(action => action.key === ']')).toBe(false);
  });

  it('looks at the next group of the discussion alone', async () => {
    const { container } = setup({ phase: 'discuss' });

    await press('j');

    expect(types()).toEqual([]);
    expect(container.querySelector('[data-testid="retro-discuss-looking"]')).not.toBeNull();
  });

  it('starts an action item', async () => {
    setup({ phase: 'action' });

    await press('a');

    expect(document.activeElement?.id).toBe('actionItem');
  });
});

describe('Retro shortcuts for a viewer', () => {
  it('only offers moving about', async () => {
    signIn('viewer');
    setup({ phase: 'brainstorm' });
    receive('view_only', '');

    const ids = get(pageActions).map(action => action.id);
    expect(ids).toContain('retro-next');
    expect(ids).not.toContain('retro-add-feedback');
    expect(ids).not.toContain('retro-ready');

    await press('j');
    expect(focusedItem()?.dataset.itemid).toBe('a');
  });
});
