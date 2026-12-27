import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { flushSync } from 'svelte';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import Retro from './Retro.svelte';
import { CLAIM_TTL_MS } from '../../claims.svelte';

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
  phaseTimeLimits: { brainstorm: 0, group: 0, vote: 0, discuss: 0, action: 0 },
  discussionPhase: true,
  focusGroupId: '',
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
    phaseTimeLimits: { brainstorm: 5, group: 0, vote: 0, action: 0 },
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

    receive('retro_edited', {
      retroName: 'Renamed',
      phaseTimeLimits: { brainstorm: 10, group: 0, vote: 0, action: 0 },
      phase_auto_advance: false,
    });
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
    container.querySelector<HTMLButtonElement>('[data-testid="retro-participants-toggle"]')?.click();
    flushSync();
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
    ['RETRO_PHASE_LOCKED', 'warning', 'That is not available during this phase.'],
    ['RETRO_ITEM_NOT_ALLOWED', 'warning', 'Only a facilitator can change feedback after Brainstorm.'],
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

describe('Retro anonymity', () => {
  const badge = (container: HTMLElement) => container.querySelector('[data-testid="retro-anonymous-badge"]');

  beforeEach(() => {
    user.create({ id: 'voter', name: 'voter', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    user.delete();
  });

  describe('who wrote a card', () => {
    const written = {
      id: 'item-1',
      groupId: 'group-1',
      content: 'Ship it',
      type: 'worked',
      comments: [],
      reactions: [],
    };
    const authors = (container: HTMLElement) =>
      [...container.querySelectorAll('[data-testid="retro-feedback-item-author"]')].map(e => e.textContent?.trim());

    it('names the author on each card', () => {
      const { container } = setup({ phase: 'group', items: [{ ...written, userId: 'voter' }] });

      expect(authors(container)).toEqual(['voter']);
    });

    it('names no one when the retro is anonymous', () => {
      const { container } = setup({
        phase: 'group',
        anonymousItems: true,
        items: [{ ...written, userId: '' }],
      });

      expect(authors(container)).toEqual([]);
    });

    it('stops naming authors when the retro is made anonymous', () => {
      const { container } = setup({ phase: 'group', items: [{ ...written, userId: 'voter' }] });

      receive('retro_edited', { retroName: 'Retro', anonymousItems: true, items: [{ ...written, userId: '' }] });

      expect(authors(container)).toEqual([]);
    });
  });

  it('tells everyone when feedback is anonymous', () => {
    const { container } = setup({ anonymousItems: true });

    expect(badge(container)).not.toBeNull();
  });

  it('has no badge when authors are shown', () => {
    const { container } = setup();

    expect(badge(container)).toBeNull();
  });

  it('turns the badge on and brings in the items as now shown when the retro is edited', () => {
    const { container } = setup();

    receive('retro_edited', {
      retroName: 'Retro',
      anonymousItems: true,
      items: [
        {
          id: 'item-1',
          groupId: 'group-1',
          content: 'Ship it',
          userId: '',
          type: 'worked',
          comments: [],
          reactions: [],
        },
      ],
    });

    expect(badge(container)).not.toBeNull();
  });

  it('keeps what it had when an edit says nothing about anonymity', () => {
    const { container } = setup({ anonymousItems: true });

    receive('retro_edited', { retroName: 'Renamed' });

    expect(badge(container)).not.toBeNull();
  });
});

describe('Retro facilitator controls', () => {
  const start = new Date('2026-05-09T12:00:00.000Z');
  const timer = (container: HTMLElement) => container.querySelector('[data-testid="phase-timer"]');
  const step = (container: HTMLElement, phase: string) =>
    container.querySelector(`[data-testid="retro-phase-${phase}"]`) as HTMLButtonElement;
  const advance = async (seconds: number) => {
    await vi.advanceTimersByTimeAsync(seconds * 1000);
    flushSync();
  };

  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(start);
    socket.send.mockReset();
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    vi.useRealTimers();
    user.delete();
  });

  describe('phase timers', () => {
    const timed = (overrides = {}) => ({
      phase: 'group',
      phaseTimeLimits: { brainstorm: 0, group: 3, vote: 0, action: 0 },
      phase_time_start: start.toISOString(),
      phase_auto_advance: true,
      ...overrides,
    });

    it.each([['brainstorm'], ['group'], ['vote'], ['action']])('times the %s phase from its own limit', phase => {
      const { container } = setup({ phase, phaseTimeLimits: { ...retro().phaseTimeLimits, [phase]: 5 } });

      expect(timer(container)?.textContent?.replace(/\s+/g, '')).toContain('05m00s');
    });

    it('does not time a phase that has no limit of its own', () => {
      const { container } = setup(
        timed({ phase: 'vote', phaseTimeLimits: { brainstorm: 5, group: 0, vote: 0, action: 0 } }),
      );

      expect(timer(container)).toBeNull();
    });

    it('does not time the intro or the completed retro', () => {
      for (const phase of ['intro', 'completed']) {
        const { container } = setup(timed({ phase, phaseTimeLimits: { brainstorm: 5, group: 0, vote: 5, action: 0 } }));
        expect(timer(container)).toBeNull();
      }
    });

    it.each([
      ['brainstorm', 'group'],
      ['group', 'vote'],
      ['vote', 'discuss'],
    ])('moves on from %s to %s when time runs out', async (phase, next) => {
      setup(timed({ phase, phaseTimeLimits: { brainstorm: 3, group: 3, vote: 3, discuss: 0, action: 0 } }));

      await advance(180);

      expect(sent('phase_time_ran_out')).toEqual([
        { type: 'phase_time_ran_out', value: JSON.stringify({ phase: next }) },
      ]);
    });

    it('moves on from vote to action when the retro has no discussion', async () => {
      setup(
        timed({
          phase: 'vote',
          discussionPhase: false,
          phaseTimeLimits: { brainstorm: 0, group: 0, vote: 3, discuss: 0, action: 0 },
        }),
      );

      await advance(180);

      expect(sent('phase_time_ran_out')).toEqual([
        { type: 'phase_time_ran_out', value: JSON.stringify({ phase: 'action' }) },
      ]);
    });

    it('leaves the discussion to the facilitator when its time runs out', async () => {
      const { notifications } = setup(
        timed({ phase: 'discuss', phaseTimeLimits: { brainstorm: 0, group: 0, vote: 0, discuss: 3, action: 0 } }),
      );

      await advance(180);

      expect(notifications.warning).toHaveBeenCalledWith("Time's up", 5000);
      expect(sent('phase_time_ran_out')).toHaveLength(0);
    });

    it('never completes the retro when the action phase time runs out', async () => {
      const { notifications } = setup(
        timed({ phase: 'action', phaseTimeLimits: { brainstorm: 0, group: 0, vote: 0, action: 3 } }),
      );

      await advance(180);

      expect(notifications.warning).toHaveBeenCalledWith("Time's up", 5000);
      expect(sent('phase_time_ran_out')).toHaveLength(0);
    });

    it('shows a timer once a limit is added to the current phase', () => {
      const { container } = setup(timed({ phaseTimeLimits: { brainstorm: 0, group: 0, vote: 0, action: 0 } }));
      expect(timer(container)).toBeNull();

      receive('retro_edited', {
        retroName: 'Retro',
        phaseTimeLimits: { brainstorm: 0, group: 2, vote: 0, action: 0 },
      });

      expect(timer(container)).not.toBeNull();
    });

    it('starts the next phase with its own countdown', () => {
      const { container } = setup(
        timed({ phase: 'brainstorm', phaseTimeLimits: { brainstorm: 1, group: 7, vote: 0, action: 0 } }),
      );
      expect(timer(container)?.textContent?.replace(/\s+/g, '')).toContain('01m00s');

      receive('phase_updated', { ...retro({ phase: 'group', phase_time_start: start.toISOString() }) });

      expect(timer(container)?.textContent?.replace(/\s+/g, '')).toContain('07m00s');
    });
  });

  describe('phase navigation', () => {
    it('lets a facilitator jump to a phase', () => {
      const { container } = setup({ phase: 'brainstorm' });

      step(container, 'group').click();

      expect(sent('advance_phase')).toEqual([{ type: 'advance_phase', value: '{"phase":"group"}' }]);
    });

    it('marks the current phase for assistive technology', () => {
      const { container } = setup({ phase: 'group' });

      expect(container.querySelector('nav[data-testid="retro-phase-nav"]')?.getAttribute('aria-label')).toBe(
        'Retro phases',
      );
      expect(step(container, 'group').getAttribute('aria-current')).toBe('step');
      expect(step(container, 'vote').getAttribute('aria-current')).toBeNull();
    });

    it('does not let participants change the phase and explains why', () => {
      user.create({ id: 'voter', name: 'voter', rank: 'REGISTERED', locale: 'en' } as any);
      const { container } = setup({ phase: 'brainstorm' });

      expect(step(container, 'group').disabled).toBe(true);
      expect(step(container, 'group').title).toBe('Only a facilitator can change the phase.');
      step(container, 'group').click();
      expect(sent('advance_phase')).toHaveLength(0);
    });

    it('tells participants the facilitator moves the retro on', () => {
      user.create({ id: 'voter', name: 'voter', rank: 'REGISTERED', locale: 'en' } as any);
      const { container } = setup({ phase: 'group' });

      expect(container.querySelector('[data-testid="retro-phase-guidance"]')?.textContent).toContain(
        'The facilitator moves the retro on to the next phase.',
      );
    });

    it('does not show facilitators the participant guidance', () => {
      const { container } = setup({ phase: 'group' });

      expect(container.querySelector('[data-testid="retro-phase-guidance"]')).toBeNull();
    });

    it.each([
      ['vote', 'group'],
      ['vote', 'brainstorm'],
      ['action', 'group'],
      ['completed', 'intro'],
    ])('asks before going back from %s to %s', (from, to) => {
      const { container } = setup({ phase: from });

      step(container, to).click();
      flushSync();

      expect(sent('advance_phase')).toHaveLength(0);
      expect(document.querySelector('[data-testid="confirm-confirm"]')).not.toBeNull();
    });

    it('goes back once the facilitator confirms', () => {
      const { container } = setup({ phase: 'vote' });

      step(container, 'group').click();
      flushSync();
      (document.querySelector('[data-testid="confirm-confirm"]') as HTMLButtonElement).click();
      flushSync();

      expect(sent('advance_phase')).toEqual([{ type: 'advance_phase', value: '{"phase":"group"}' }]);
      expect(document.querySelector('[data-testid="confirm-confirm"]')).toBeNull();
    });

    it('stays put when the facilitator cancels going back', () => {
      const { container } = setup({ phase: 'vote' });

      step(container, 'group').click();
      flushSync();
      (document.querySelector('[data-testid="confirm-cancel"]') as HTMLButtonElement).click();
      flushSync();

      expect(sent('advance_phase')).toHaveLength(0);
      expect(document.querySelector('[data-testid="confirm-confirm"]')).toBeNull();
    });

    it.each([
      ['group', 'brainstorm'],
      ['vote', 'action'],
      ['action', 'vote'],
      ['brainstorm', 'intro'],
    ])('does not ask for %s to %s', (from, to) => {
      const { container } = setup({ phase: from });

      step(container, to).click();
      flushSync();

      expect(sent('advance_phase')).toEqual([{ type: 'advance_phase', value: JSON.stringify({ phase: to }) }]);
      expect(document.querySelector('[data-testid="confirm-confirm"]')).toBeNull();
    });
  });

  describe('voting after the limit is lowered', () => {
    it('shows how far over the limit a participant is', () => {
      const { container } = setup({
        phase: 'vote',
        maxVotes: 3,
        allowCumulativeVoting: true,
        votes: [{ userId: 'facilitator', groupId: 'group-1', count: 3 }],
      });
      expect(container.querySelector('[data-testid="vote-over-limit"]')).toBeNull();

      receive('retro_edited', { retroName: 'Retro', maxVotes: 1 });

      expect(container.querySelector('[data-testid="vote-over-limit"]')?.textContent).toBe(
        'You are 2 over the vote limit. Remove votes to vote again.',
      );
    });
  });
});

describe('Retro discussion', () => {
  const item = (id: string, groupId: string, content: string) => ({
    id,
    groupId,
    content,
    type: 'worked',
    userId: 'voter',
    comments: [],
    reactions: [],
    tags: [],
  });
  const discussing = (overrides = {}) => ({
    phase: 'discuss',
    groups: [
      { id: 'group-1', name: 'Deploys', discussed: false },
      { id: 'group-2', name: 'Meetings', discussed: false },
    ],
    items: [item('item-1', 'group-1', 'Deploys are slow'), item('item-2', 'group-2', 'Too many meetings')],
    votes: [
      { userId: 'facilitator', groupId: 'group-1', count: 1 },
      { userId: 'voter', groupId: 'group-2', count: 3 },
    ],
    focusGroupId: 'group-2',
    ...overrides,
  });
  const step = (container: HTMLElement, phase: string) =>
    container.querySelector(`[data-testid="retro-phase-${phase}"]`) as HTMLButtonElement | null;
  const shown = (container: HTMLElement) => container.querySelector('[data-testid="retro-discuss"]');
  const listed = (container: HTMLElement) =>
    [...container.querySelectorAll('[data-testid="retro-discuss-group"]')].map(e => e.getAttribute('data-groupid'));

  beforeEach(() => {
    socket.send.mockReset();
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    user.delete();
  });

  it('puts the discussion between voting and the action items', () => {
    const { container } = setup({ phase: 'vote' });

    const phases = [...container.querySelectorAll('[data-testid^="retro-phase-"]')]
      .map(e => e.getAttribute('data-testid'))
      .filter(id => /-(vote|discuss|action)$/.test(id ?? ''));
    expect(phases).toEqual(['retro-phase-vote', 'retro-phase-discuss', 'retro-phase-action']);
  });

  it('leaves the discussion out of a retro that has none', () => {
    const { container } = setup({ phase: 'vote', discussionPhase: false });

    expect(step(container, 'discuss')).toBeNull();
    expect(step(container, 'action')).not.toBeNull();
  });

  it('moves on from voting to the discussion', () => {
    const { container } = setup({ phase: 'vote' });

    container.querySelector<HTMLButtonElement>('[data-testid="retro-nextphase"]')?.click();

    expect(sent('advance_phase')).toEqual([{ type: 'advance_phase', value: '{"phase":"discuss"}' }]);
  });

  it('moves on from voting to the action items when the retro has no discussion', () => {
    const { container } = setup({ phase: 'vote', discussionPhase: false });

    container.querySelector<HTMLButtonElement>('[data-testid="retro-nextphase"]')?.click();

    expect(sent('advance_phase')).toEqual([{ type: 'advance_phase', value: '{"phase":"action"}' }]);
  });

  it('moves on from the discussion to the action items', () => {
    const { container } = setup(discussing());

    container.querySelector<HTMLButtonElement>('[data-testid="retro-nextphase"]')?.click();

    expect(sent('advance_phase')).toEqual([{ type: 'advance_phase', value: '{"phase":"action"}' }]);
  });

  it('walks the groups with the most votes first and shows the one in focus', () => {
    const { container } = setup(discussing());

    expect(listed(container)).toEqual(['group-2', 'group-1']);
    expect(shown(container)?.textContent).toContain('Too many meetings');
    expect(shown(container)?.textContent).not.toContain('Deploys are slow');
  });

  it('lets the action items be added while discussing', () => {
    const { container } = setup(discussing());

    expect(container.querySelector('textarea[name="actionItem"]')).not.toBeNull();
  });

  it('starts an action item with the name of the group', () => {
    const { container } = setup(discussing());

    container.querySelector<HTMLButtonElement>('[data-testid="retro-discuss-add-action"]')?.click();
    flushSync();

    const field = container.querySelector<HTMLTextAreaElement>('textarea[name="actionItem"]');
    expect(field?.value).toBe('Meetings: ');
  });

  it('follows the facilitator to the next group', () => {
    const { container } = setup(discussing());

    receive('focus_updated', { groupId: 'group-1', phaseTimeStart: new Date().toISOString() });

    expect(shown(container)?.textContent).toContain('Deploys are slow');
  });

  it('shows a group as discussed once the facilitator says so', () => {
    const { container } = setup(discussing());

    receive('group_discussed', { groupId: 'group-2', discussed: true });

    expect(container.querySelectorAll('[data-testid="retro-discuss-done"]')).toHaveLength(1);
  });

  it('starts over with the group when its time restarts', async () => {
    vi.useFakeTimers();
    const start = new Date('2027-02-05T12:00:00Z');
    vi.setSystemTime(start);
    try {
      const { container } = setup(
        discussing({
          phaseTimeLimits: { brainstorm: 0, group: 0, vote: 0, discuss: 3, action: 0 },
          phase_time_start: start.toISOString(),
        }),
      );
      await vi.advanceTimersByTimeAsync(120_000);
      flushSync();
      const timer = () => container.querySelector('[data-testid="phase-timer"]')?.textContent?.replace(/\s+/g, '');
      expect(timer()).toContain('01m00s');

      receive('focus_updated', { groupId: 'group-1', phaseTimeStart: new Date(Date.now()).toISOString() });
      await vi.advanceTimersByTimeAsync(1000);
      flushSync();

      expect(timer()).toContain('02m59s');
    } finally {
      vi.useRealTimers();
    }
  });

  it('comes in with the groups and which one is in focus', () => {
    const { container } = setup(discussing({ focusGroupId: 'group-1' }));

    expect(shown(container)?.textContent).toContain('Deploys are slow');
  });
});

describe('Retro action items', () => {
  const action = (overrides = {}) => ({
    id: 'action-1',
    retroId: 'retro-1',
    content: 'Speed up deploys',
    completed: false,
    dueDate: '',
    groupId: '',
    groupName: '',
    assignees: [],
    comments: [],
    ...overrides,
  });
  const acting = (overrides = {}) => ({
    phase: 'action',
    groups: [
      { id: 'group-1', name: 'Deploys', discussed: false },
      { id: 'group-2', name: 'Meetings', discussed: false },
    ],
    items: [
      {
        id: 'item-1',
        groupId: 'group-1',
        content: 'Slow',
        type: 'worked',
        userId: 'voter',
        comments: [],
        reactions: [],
      },
      {
        id: 'item-2',
        groupId: 'group-2',
        content: 'Long',
        type: 'worked',
        userId: 'voter',
        comments: [],
        reactions: [],
      },
    ],
    actionItems: [action()],
    ...overrides,
  });

  beforeEach(() => {
    socket.send.mockReset();
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED', locale: 'en' } as any);
  });

  afterEach(() => {
    user.delete();
  });

  it('sends the due date and the group an action item is added with', () => {
    const { container } = setup(acting());

    const field = container.querySelector<HTMLTextAreaElement>('textarea[name="actionItem"]')!;
    field.value = 'Cut meetings';
    field.dispatchEvent(new Event('input', { bubbles: true }));
    const due = container.querySelector<HTMLInputElement>('input[name="actionItemDueDate"]')!;
    due.value = '2027-03-01';
    due.dispatchEvent(new Event('input', { bubbles: true }));
    const group = container.querySelector<HTMLSelectElement>('select[name="actionItemGroup"]')!;
    group.value = 'group-2';
    group.dispatchEvent(new Event('change', { bubbles: true }));
    [...container.querySelectorAll<HTMLButtonElement>('[data-testid="action-form-assignee"]')]
      .find(b => b.textContent?.includes('voter'))
      ?.click();
    flushSync();
    container.querySelector('form')?.requestSubmit();
    flushSync();

    expect(JSON.parse(sent('create_action')[0].value)).toEqual({
      content: 'Cut meetings',
      dueDate: '2027-03-01',
      groupId: 'group-2',
      assignees: ['voter'],
    });
  });

  it('offers everyone who has been in the retro as an assignee, those who are here first', () => {
    const { container } = setup({ ...acting(), users: users('facilitator') });

    const names = [...container.querySelectorAll('[data-testid="action-form-assignee"]')].map(b =>
      b.textContent?.trim(),
    );

    expect(names).toEqual(['voter', 'facilitator']);
  });

  it('links an action item started from a group to that group', () => {
    const { container } = setup({
      ...acting({ phase: 'discuss', focusGroupId: 'group-2' }),
      votes: [{ userId: 'voter', groupId: 'group-2', count: 1 }],
    });

    container.querySelector<HTMLButtonElement>('[data-testid="retro-discuss-add-action"]')?.click();
    flushSync();

    expect(container.querySelector<HTMLSelectElement>('select[name="actionItemGroup"]')?.value).toBe('group-2');
  });

  it('shows when an action is due and which group it came from', () => {
    const { container } = setup(
      acting({ actionItems: [action({ dueDate: '2020-01-01', groupId: 'group-1', groupName: 'Deploys' })] }),
    );

    expect(container.querySelector('[data-testid="action-due-date"]')?.textContent).toContain('Overdue');
    expect(container.querySelector('[data-testid="action-group"]')?.textContent).toContain('Deploys');
  });

  it('does not send the due date when an action is only ticked off', () => {
    const { container } = setup(acting({ actionItems: [action({ dueDate: '2027-03-01' })] }));

    container.querySelector<HTMLInputElement>('input[type="checkbox"]')?.click();
    flushSync();

    const update = JSON.parse(sent('update_action')[0].value);
    expect(update).toEqual({ id: 'action-1', completed: true, content: 'Speed up deploys' });
  });

  it('has no edit or assignee buttons for a viewer', () => {
    const { container } = setup(acting());
    receive('view_only', '');

    expect(container.querySelector('[data-testid="action-edit"]')).toBeNull();
    expect(container.querySelector('[data-testid="action-assignees"]')).toBeNull();
  });

  it('opens the assignees of an action item from its card', () => {
    const { container } = setup(acting());

    container.querySelector<HTMLButtonElement>('[data-testid="action-assignees"]')?.click();
    flushSync();

    expect(document.body.textContent).toContain('Add Assignee');
  });

  it('opens the comments of an action item and shows what was said', () => {
    const { container } = setup(
      acting({
        actionItems: [
          action({
            comments: [
              {
                id: 'c1',
                user_id: 'voter',
                comment: 'On it',
                retro_id: 'retro-1',
                created_date: new Date().toISOString(),
                updated_date: new Date().toISOString(),
              },
            ],
          }),
        ],
      }),
    );

    container.querySelector<HTMLButtonElement>('[data-testid="action-comments"]')?.click();
    flushSync();

    expect(document.body.textContent).toContain('On it');
    expect(document.querySelector('[data-testid="comment-add"]')).not.toBeNull();
  });

  it('adds a comment to the action item as it arrives from another user', () => {
    const { container } = setup(acting());
    container.querySelector<HTMLButtonElement>('[data-testid="action-comments"]')?.click();
    flushSync();

    receive('action_updated', [
      action({
        comments: [
          {
            id: 'c2',
            user_id: 'voter',
            comment: 'Added live',
            retro_id: 'retro-1',
            created_date: new Date().toISOString(),
            updated_date: new Date().toISOString(),
          },
        ],
      }),
    ]);

    expect(document.body.textContent).toContain('Added live');
  });

  it('keeps comments readable but closed to a viewer', () => {
    const { container } = setup(acting());
    receive('view_only', '');

    container.querySelector<HTMLButtonElement>('[data-testid="action-comments"]')?.click();
    flushSync();

    expect(document.body.textContent).toContain('Action Comments');
    expect(document.querySelector('[data-testid="comment-add"]')).toBeNull();
  });

  describe('carried over from earlier retros', () => {
    const team = { id: 'team-1', name: 'Team' };
    const withTeam = (overrides = {}) => {
      const xfetch = vi.fn((url: string) =>
        Promise.resolve(
          new Response(
            JSON.stringify(
              url.includes('retro-actions')
                ? { data: [action({ id: 'old-1', retroId: 'old-retro', content: 'Still open' })], meta: { count: 1 } }
                : { data: { team } },
            ),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        ),
      );
      const view = render(Retro, {
        retroId: 'retro-1',
        notifications: { success: vi.fn(), danger: vi.fn(), warning: vi.fn() } as any,
        router: { route: vi.fn() },
        xfetch: xfetch as any,
      });
      receive('init', retro({ teamId: 'team-1', ...overrides }));

      return { ...view, xfetch };
    };

    it('lists the open actions of the team on the first screen', async () => {
      const { container } = withTeam({ phase: 'intro' });

      await vi.waitFor(() => expect(container.querySelector('[data-testid="carry-over-actions"]')).not.toBeNull());
      expect(container.textContent).toContain('Still open');
    });

    it('lists them while discussing', async () => {
      const { container } = withTeam(acting({ phase: 'discuss' }));

      await vi.waitFor(() => expect(container.querySelector('[data-testid="carry-over-actions"]')).not.toBeNull());
    });

    it('has no list for a retro without a team', () => {
      const { container } = setup({ phase: 'intro' });

      expect(container.querySelector('[data-testid="carry-over-actions"]')).toBeNull();
    });
  });
});
