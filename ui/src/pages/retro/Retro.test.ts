import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { flushSync } from 'svelte';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import Retro from './Retro.svelte';
import { CLAIM_TTL_MS } from '../../components/retro/claims';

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

const users = (...inactive: string[]) =>
  ['facilitator', 'voter'].map(id => ({ id, name: id, avatar: '', active: !inactive.includes(id) }));

const votes = (...userIds: string[]) => userIds.map(userId => ({ userId, groupId: 'group-1', count: 1 }));

const receive = (type: string, value: unknown, userId = '') => {
  socket.onmessage({ data: JSON.stringify({ type, value: JSON.stringify(value), userId }) });
  flushSync();
};

const retro = (overrides = {}) => ({
  id: 'retro-1',
  name: 'Retro',
  phase: 'vote',
  phase_auto_advance: true,
  phase_time_limit_min: 0,
  phase_time_start: new Date().toISOString(),
  users: users(),
  facilitators: ['facilitator'],
  groups: [{ id: 'group-1', name: 'Deploys' }],
  items: [{ id: 'item-1', groupId: 'group-1', content: 'Ship it', type: 'worked', comments: [], reactions: [] }],
  votes: [],
  actionItems: [],
  readyUsers: [],
  maxVotes: 1,
  allowCumulativeVoting: false,
  template: { format: { columns: [{ name: 'worked', label: 'Worked', color: 'green' }] } },
  ...overrides,
});

const autoAdvances = () => socket.send.mock.calls.filter(([e]) => JSON.parse(e).type === 'phase_all_ready').length;

const setup = (overrides = {}) => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn() };
  const view = render(Retro, {
    retroId: 'retro-1',
    notifications: notifications as any,
    router: { route: vi.fn() },
    xfetch: vi.fn() as any,
  });
  receive('init', retro(overrides));

  return { ...view, notifications };
};

const sent = (type: string) => socket.send.mock.calls.map(([e]) => JSON.parse(e)).filter(e => e.type === type);

describe('Retro phase timer', () => {
  const start = new Date('2026-05-09T12:00:00.000Z');
  const timed = (overrides = {}) => ({
    phase: 'brainstorm',
    phase_time_limit_min: 5,
    phase_time_start: start.toISOString(),
    phase_auto_advance: false,
    ...overrides,
  });

  const timerText = (container: HTMLElement) =>
    container.querySelector('[data-testid="phase-timer"]')?.textContent?.replace(/\s+/g, '');

  const advance = async (seconds: number) => {
    await vi.advanceTimersByTimeAsync(seconds * 1000);
    flushSync();
  };

  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(start);
    socket.send.mockClear();
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('warns without advancing when auto advance is off', async () => {
    const { notifications } = setup(timed());

    await advance(240);
    expect(notifications.warning).toHaveBeenCalledWith('Time is almost up', 5000);

    await advance(60);
    expect(notifications.warning).toHaveBeenCalledWith("Time's up", 5000);
    expect(sent('phase_time_ran_out')).toHaveLength(0);
  });

  it('advances when time runs out with auto advance on', async () => {
    setup(timed({ phase_auto_advance: true }));

    await advance(300);

    expect(sent('phase_time_ran_out')).toHaveLength(1);
  });

  it('lets the facilitator add time', () => {
    const { container } = setup(timed());

    (container.querySelector('[data-testid="phase-timer-add-5"]') as HTMLButtonElement).click();

    expect(sent('phase_time_extend')).toEqual([{ type: 'phase_time_extend', value: '{"minutes":5}' }]);
  });

  it('does not offer participants more time', () => {
    const { container } = setup(timed({ facilitators: ['voter'] }));

    expect(timerText(container)).toContain('05m00s');
    expect(container.querySelector('[data-testid="phase-timer-add-1"]')).toBeNull();
  });

  it('counts down to the new end when time is added', async () => {
    const { container } = setup(timed());
    await advance(300);

    receive('phase_time_updated', new Date(start.getTime() + 60000).toISOString());
    await advance(1);

    expect(timerText(container)).toContain('00m59s');
  });

  it('keeps the countdown running when the retro is edited', async () => {
    const { container } = setup(timed());

    receive('retro_edited', { retroName: 'Renamed', phaseTimeLimitMin: 10, phase_auto_advance: false });
    await advance(1);

    expect(timerText(container)).toContain('09m59s');
  });
});

describe('Retro phase auto advance', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    socket.send.mockClear();
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('advances when the last vote is cast', () => {
    setup({ votes: votes('facilitator') });

    receive('votes_updated', votes('facilitator', 'voter'));

    expect(autoAdvances()).toBe(1);
  });

  it('does not advance on page load, even when everyone has voted', () => {
    setup({ votes: votes('facilitator', 'voter') });

    expect(autoAdvances()).toBe(0);
  });

  it('does not advance when going back to a phase everyone already finished', () => {
    setup({ phase: 'action', votes: votes('facilitator', 'voter') });

    receive('phase_updated', retro({ votes: votes('facilitator', 'voter') }));
    receive('user_left', users('voter'), 'voter');
    vi.advanceTimersByTime(10000);

    expect(autoAdvances()).toBe(0);
  });

  it('advances once the user being waited on has been gone for the grace period', () => {
    setup({ votes: votes('facilitator') });

    receive('user_left', users('voter'), 'voter');
    vi.advanceTimersByTime(9999);
    expect(autoAdvances()).toBe(0);

    vi.advanceTimersByTime(1);
    expect(autoAdvances()).toBe(1);
  });

  it('does not advance when the user being waited on rejoins in time', () => {
    setup({ votes: votes('facilitator') });

    receive('user_left', users('voter'), 'voter');
    receive('user_joined', users(), 'voter');
    vi.advanceTimersByTime(10000);

    expect(autoAdvances()).toBe(0);
  });

  it('keeps waiting for a refreshing user when someone else votes', () => {
    setup();

    receive('user_left', users('voter'), 'voter');
    receive('votes_updated', votes('facilitator'));

    expect(autoAdvances()).toBe(0);
  });
});

describe('Retro for a viewer', () => {
  beforeEach(() => {
    user.create({ id: 'viewer', name: 'viewer', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    user.delete();
  });

  it('shows the feedback without anything to add it with', () => {
    const { container } = setup({ phase: 'brainstorm' });
    expect(container.querySelector('#newworked')).not.toBeNull();

    receive('view_only', '');

    expect(container.querySelector('[data-testid="view-only"]')).not.toBeNull();
    expect(container.querySelector('#newworked')).toBeNull();
    expect(container.querySelector('[data-testid="retro-settings"]')).toBeNull();
    expect(container.textContent).toContain('Ship it');
  });

  it('has no voting controls', () => {
    const { container } = setup();

    receive('view_only', '');

    expect(container.querySelector('[data-testid="vote-summary"]')).toBeNull();
    expect(container.querySelector('button[aria-label="Vote for Deploys"]')).toBeNull();
  });
});

describe('Retro watchers', () => {
  beforeEach(() => {
    user.create({ id: 'voter', name: 'voter', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    user.delete();
  });

  it('names who is watching, apart from the participants', () => {
    const { container } = setup();
    expect(container.querySelector('[data-testid="watchers"]')).toBeNull();

    receive('watchers_updated', [{ id: 'v1', name: 'Val Viewer', avatar: '', gravatarHash: '', pictureUrl: '' }]);
    const watchers = container.querySelector('[data-testid="watchers"]');
    expect(watchers?.textContent).toContain('Watching (1)');
    expect(watchers?.textContent).toContain('Val Viewer');

    receive('watchers_updated', []);
    expect(container.querySelector('[data-testid="watchers"]')).toBeNull();
  });
});

describe('Retro done phase', () => {
  beforeEach(() => {
    user.create({ id: 'voter', name: 'voter', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    user.delete();
  });

  const toggle = (container: HTMLElement) =>
    container.querySelector<HTMLButtonElement>('[data-testid="retro-view-toggle"]');

  it('opens on the results to export, with the board a toggle away', () => {
    const { container } = setup({ phase: 'completed' });

    expect(container.querySelector('[data-retro-export]')).not.toBeNull();
    expect(container.textContent).toContain('Ship it');
    expect(toggle(container)?.textContent).toContain('Retro Board');

    toggle(container)?.click();
    flushSync();
    expect(container.querySelector('[data-retro-export]')).toBeNull();
    expect(toggle(container)?.textContent).toContain('Export');

    toggle(container)?.click();
    flushSync();
    expect(container.querySelector('[data-retro-export]')).not.toBeNull();
  });

  it('shows the board for the phases before it', () => {
    const { container } = setup({ phase: 'action' });

    expect(container.querySelector('[data-retro-export]')).toBeNull();
    expect(toggle(container)).toBeNull();
  });
});

describe('Retro socket errors', () => {
  beforeEach(() => {
    socket.send.mockReset();
    user.create({ id: 'voter', name: 'voter', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    socket.send.mockReset();
    user.delete();
  });

  it.each([
    ['RETRO_VOTE_LIMIT_EXCEEDED', 'warning', 'You have used all of your votes.'],
    ['RETRO_VOTE_ALREADY_CAST', 'warning', 'You have already voted for this group.'],
    ['RETRO_VOTE_PHASE_NOT_ACTIVE', 'warning', 'Voting is not open right now.'],
    ['ONLY_FACILITATOR', 'danger', "Can't remove the only facilitator"],
    ['INCORRECT_FACILITATOR_CODE', 'danger', 'Incorrect facilitator code.'],
    ['INTERNAL_ERROR', 'danger', 'That action could not be completed. Please try again.'],
  ])('tells the user why %s was refused', (code, level, message) => {
    const { notifications } = setup();

    receive('event_error', { event: 'group_vote', code });

    expect((notifications as any)[level]).toHaveBeenCalledWith(message);
  });

  it('puts a card back when its move was refused', () => {
    const { container } = setup({ phase: 'group' });
    expect(container.textContent).toContain('Ship it');

    receive('event_error', { event: 'group_item', code: 'INTERNAL_ERROR' });

    expect(container.textContent).toContain('Ship it');
  });

  it('ignores a move of an item that was deleted meanwhile', () => {
    const { container, notifications } = setup({ phase: 'group' });

    expect(() => receive('item_moved', { id: 'gone', groupId: 'group-1' })).not.toThrow();

    expect(container.textContent).toContain('Ship it');
    expect(notifications.danger).not.toHaveBeenCalled();
  });

  it('ignores a group rename for a group that no longer exists', () => {
    const { container } = setup({ phase: 'group' });

    expect(() => receive('group_name_updated', { id: 'gone', name: 'Nope' })).not.toThrow();

    // group names are inputs while grouping
    const names = [...container.querySelectorAll('input')].map(input => input.value);
    expect(names).toContain('Deploys');
    expect(names).not.toContain('Nope');
  });

  it('copes with events about users it does not know', () => {
    setup({ phase: 'brainstorm' });

    expect(() => receive('user_marked_ready', ['stranger'], 'stranger')).not.toThrow();
    expect(() => receive('user_marked_unready', [], 'stranger')).not.toThrow();
    expect(() => receive('user_left', users(), 'stranger')).not.toThrow();
  });

  it('keeps what was typed when the feedback could not be sent', () => {
    const { container, notifications } = setup({ phase: 'brainstorm' });
    const textarea = container.querySelector('#newworked') as HTMLTextAreaElement;
    textarea.value = 'Pairing helped';
    textarea.dispatchEvent(new Event('input', { bubbles: true }));
    flushSync();
    socket.send.mockImplementation(() => {
      throw new Error('socket closed');
    });

    textarea.form?.requestSubmit();
    flushSync();

    expect(notifications.danger).toHaveBeenCalledWith(
      'Not connected to the retro. Your change was not sent, try again once reconnected.',
    );
    expect(textarea.value).toBe('Pairing helped');
  });

  it('clears the feedback once it was sent', () => {
    const { container } = setup({ phase: 'brainstorm' });
    const textarea = container.querySelector('#newworked') as HTMLTextAreaElement;
    textarea.value = 'Pairing helped';
    textarea.dispatchEvent(new Event('input', { bubbles: true }));
    flushSync();

    textarea.form?.requestSubmit();
    flushSync();

    expect(sent('create_item')).toHaveLength(1);
    expect(textarea.value).toBe('');
  });
});

describe('Retro auto advance beaten by another facilitator', () => {
  it('stays quiet when the phase was already advanced', () => {
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED', locale: 'en' } as any);
    const { notifications } = setup({ phase: 'brainstorm' });

    receive('event_error', { event: 'phase_all_ready', code: 'RETRO_PHASE_ALREADY_CHANGED' });

    expect(notifications.danger).not.toHaveBeenCalled();
    expect(notifications.warning).not.toHaveBeenCalled();
    user.delete();
  });
});

describe('Retro claims', () => {
  const claimed = (container: HTMLElement) => container.querySelector('[data-testid="retro-item-claimed"]');

  beforeEach(() => {
    socket.send.mockReset();
    user.create({ id: 'voter', name: 'voter', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    vi.useRealTimers();
    user.delete();
  });

  it('shows who is dragging a card until they drop it', () => {
    const { container } = setup({ phase: 'group' });

    receive('item_drag_started', { itemId: 'item-1' }, 'facilitator');

    expect(claimed(container)?.textContent).toContain('facilitator is moving this card');

    receive('item_drag_ended', { itemId: 'item-1' }, 'facilitator');

    expect(claimed(container)).toBeNull();
  });

  it('does not show a card as claimed by the user dragging it', () => {
    const { container } = setup({ phase: 'group' });

    receive('item_drag_started', { itemId: 'item-1' }, 'voter');

    expect(claimed(container)).toBeNull();
  });

  it('lets go of the card once it has moved', () => {
    const { container } = setup({ phase: 'group' });
    receive('item_drag_started', { itemId: 'item-1' }, 'facilitator');

    receive('item_moved', { id: 'item-1', groupId: 'group-1' });

    expect(claimed(container)).toBeNull();
  });

  it('lets go of what a user was holding when they leave', () => {
    const { container } = setup({ phase: 'group' });
    receive('item_drag_started', { itemId: 'item-1' }, 'facilitator');

    receive('user_left', users('facilitator'), 'facilitator');

    expect(claimed(container)).toBeNull();
  });

  it('lets go of a card that is no longer renewed', async () => {
    vi.useFakeTimers();
    const { container } = setup({ phase: 'group' });
    receive('item_drag_started', { itemId: 'item-1' }, 'facilitator');

    await vi.advanceTimersByTimeAsync(CLAIM_TTL_MS - 100);
    expect(claimed(container)).not.toBeNull();

    // a renewal keeps it
    receive('item_drag_started', { itemId: 'item-1' }, 'facilitator');
    await vi.advanceTimersByTimeAsync(CLAIM_TTL_MS - 100);
    expect(claimed(container)).not.toBeNull();

    await vi.advanceTimersByTimeAsync(200);
    flushSync();
    expect(claimed(container)).toBeNull();
  });

  it('lets go of everything when the phase changes', () => {
    const { container } = setup({ phase: 'group' });
    receive('item_drag_started', { itemId: 'item-1' }, 'facilitator');

    receive('phase_updated', { ...retro({ phase: 'vote' }), actionItems: [] });

    expect(claimed(container)).toBeNull();
  });

  it('shows who is renaming a group', () => {
    const { container } = setup({ phase: 'group' });

    receive('group_edit_started', { groupId: 'group-1' }, 'facilitator');

    expect(container.querySelector('[data-testid="retro-group-claimed"]')?.textContent).toContain(
      'facilitator is renaming this group',
    );

    receive('group_edit_ended', { groupId: 'group-1' }, 'facilitator');

    expect(container.querySelector('[data-testid="retro-group-claimed"]')).toBeNull();
  });

  it.each([
    ['RETRO_ITEM_LOCKED', 'Someone else is moving that card.'],
    ['RETRO_GROUP_LOCKED', 'Someone else is renaming that group.'],
  ])('tells the user %s', (code, message) => {
    const { notifications } = setup({ phase: 'group' });

    receive('event_error', { event: 'group_item', code });

    expect(notifications.warning).toHaveBeenCalledWith(message);
  });
});
