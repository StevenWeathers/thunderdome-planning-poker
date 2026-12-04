import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { flushSync } from 'svelte';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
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
