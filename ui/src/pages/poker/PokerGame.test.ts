import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { flushSync } from 'svelte';
import { render } from 'vitest-browser-svelte';

import { get } from 'svelte/store';
import { user } from '../../stores';
import { pageActions } from '../../components/work/shortcuts';
import PokerGame from './PokerGame.svelte';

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

const chime = vi.hoisted(() => ({ chimeIfAway: vi.fn(), setVotingSound: vi.fn(), unlockChime: vi.fn() }));

vi.mock('../../components/poker/votingChime', () => ({ ...chime, votingSoundEnabled: () => false }));

const receive = (type: string, value: unknown, userId = '') => {
  socket.onmessage({ data: JSON.stringify({ type, value: JSON.stringify(value), userId }) });
  flushSync();
};

const story = (id: string, votes: Record<string, string> = {}, overrides = {}) => ({
  id,
  name: `Story ${id}`,
  type: 'Story',
  referenceId: '',
  link: '',
  description: '',
  acceptanceCriteria: '',
  priority: 99,
  points: '',
  active: false,
  skipped: false,
  votes: Object.entries(votes).map(([warriorId, vote]) => ({ warriorId, vote })),
  ...overrides,
});

const game = (overrides = {}) => ({
  id: 'game-1',
  name: 'Game',
  votingMode: 'async',
  asyncPhase: 'voting',
  votingLocked: true,
  activePlanId: '',
  pointValuesAllowed: ['1', '2', '3', '?'],
  leaders: ['facilitator'],
  users: ['facilitator', 'voter'].map(id => ({ id, name: id, avatar: '', active: true, spectator: false })),
  plans: [story('a'), story('b')],
  ...overrides,
});

const setup = (userId: string, overrides = {}) => {
  user.create({ id: userId, name: userId, rank: 'REGISTERED', locale: 'en' } as any);
  const { container } = render(PokerGame, {
    battleId: 'game-1',
    notifications: { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any,
    router: { route: vi.fn() },
    xfetch: vi.fn() as any,
  });
  receive('init', game(overrides));

  return container;
};

const find = (container: Element, testId: string) => container.querySelector(`[data-testid="${testId}"]`);
const click = (container: Element, selector: string) => {
  (container.querySelector(selector) as HTMLButtonElement).click();
  flushSync();
};
const row = (storyId: string) => `[data-testid="async-story"][data-storyid="${storyId}"]`;
const point = (storyId: string, value: string) => `${row(storyId)} [data-point="${value}"]`;
const pressed = (container: Element, storyId: string, value: string) =>
  container.querySelector(point(storyId, value))?.getAttribute('aria-pressed');
const sent = () => socket.send.mock.calls.map(([e]) => JSON.parse(e));

describe('Async poker game', () => {
  beforeEach(() => {
    socket.send.mockClear();
  });

  it('votes on any story and shows it once the server has it', () => {
    const container = setup('voter');

    click(container, point('b', '3'));

    expect(sent()).toEqual([
      { type: 'vote', value: JSON.stringify({ planId: 'b', voteValue: '3', autoFinishVoting: false, comment: '' }) },
    ]);
    expect(pressed(container, 'b', '3')).toBe('false');

    receive('vote_activity', [story('a'), story('b', { voter: '' })], 'voter');

    expect(pressed(container, 'b', '3')).toBe('true');
    expect(find(container, 'async-summary')?.textContent).toContain("You've voted on 1 of 2 stories");
  });

  it("keeps your own vote when someone else's vote hides it", () => {
    const container = setup('voter', { plans: [story('a', { voter: '2' }), story('b')] });

    receive('vote_activity', [story('a', { voter: '', facilitator: '' }), story('b')], 'facilitator');

    expect(pressed(container, 'a', '2')).toBe('true');
  });

  it('retracts a vote by choosing it again', () => {
    const container = setup('voter', { plans: [story('a', { voter: '2' })] });

    click(container, point('a', '2'));

    expect(sent()).toEqual([{ type: 'retract_vote', value: 'a' }]);
  });

  it('shows progress and controls to the facilitator only', () => {
    expect(find(setup('voter'), 'async-controls')).toBeNull();

    const container = setup('facilitator', { plans: [story('a', { voter: '' }), story('b')] });

    expect(find(container, 'async-progress')?.textContent).toContain('0 of 2 players have voted on every story');
    expect(container.querySelector('[data-userid="voter"][data-testid="async-progress-user"]')?.textContent).toContain(
      '1 / 2',
    );
    click(container, '[data-testid="async-close"]');
    expect(sent()).toEqual([{ type: 'end_async_voting', value: '' }]);
  });

  it('opens voting from setup', () => {
    const container = setup('facilitator', { asyncPhase: 'setup' });

    expect(find(container, 'async-point')).toBeNull();
    expect(find(container, 'pointCard')).toBeNull();
    click(container, '[data-testid="async-open"]');

    expect(sent()).toEqual([{ type: 'start_async_voting', value: JSON.stringify({ deadline: null }) }]);
  });

  it('lists every story once, with its results, when voting closes', () => {
    const container = setup('facilitator');

    receive('voting_phase_updated', {
      asyncPhase: 'review',
      votingDeadline: null,
      votingLocked: true,
      activePlanId: '',
      plans: [story('a', { voter: '2', facilitator: '2' }), story('b', { voter: '1', facilitator: '3' })],
    });

    expect(container.querySelectorAll('[data-testid="plan-name"]')).toHaveLength(2);
    expect(find(container, 'async-point')).toBeNull();
    expect(find(container, 'async-summary')?.textContent).toContain('1 of 2 stories need discussion');
    // the agreed value is suggested
    click(container, `${row('a')} [data-testid="async-save-points"]`);
    expect(sent()).toEqual([
      { type: 'finalize_plan', value: JSON.stringify({ planId: 'a', planPoints: '2', rationale: '' }) },
    ]);
  });

  it('shows only the final score once a story is pointed', () => {
    const container = setup('facilitator', {
      asyncPhase: 'review',
      plans: [
        story('a', { voter: '1', facilitator: '3' }, { points: '2' }),
        story('b', { voter: '1', facilitator: '3' }),
        story('c', { voter: '2', facilitator: '2' }),
      ],
    });

    // decided after discussion: no vote tiles, no flag, just the score
    expect(container.querySelector(`${row('a')} [data-testid="async-result"]`)).toBeNull();
    expect(container.querySelector(`${row('a')} [data-testid="async-needs-discussion"]`)).toBeNull();
    expect(container.querySelector(`${row('a')} [data-testid="plan-points"]`)?.textContent?.trim()).toBe('2');
    // still open for discussion, or agreed but not yet pointed
    expect(container.querySelectorAll(`${row('b')} [data-testid="async-result"]`)).toHaveLength(2);
    expect(container.querySelector(`${row('b')} [data-testid="async-needs-discussion"]`)).not.toBeNull();
    expect(container.querySelectorAll(`${row('c')} [data-testid="async-result"]`)).toHaveLength(1);
    // a pointed story no longer counts as needing discussion
    expect(find(container, 'async-summary')?.textContent).toContain('1 of 3 stories need discussion');
    // the facilitator can still revote it
    expect(container.querySelector(`${row('a')} [data-testid="async-revote"]`)).not.toBeNull();
  });

  it('shows every story in full until it is collapsed', () => {
    const container = setup('facilitator', { asyncPhase: 'review' });
    const details = () => container.querySelectorAll('[data-testid="async-story-details"]');

    expect(details()).toHaveLength(2);

    click(container, `${row('a')} [data-testid="async-story-toggle"]`);

    expect(details()).toHaveLength(1);
    expect(container.querySelector(`${row('a')} [data-testid="async-story-details"]`)).toBeNull();
  });

  const revoting = {
    asyncPhase: 'review',
    activePlanId: 'b',
    votingLocked: false,
    autoFinishVoting: true,
    plans: [story('a', { voter: '1' }), story('b', {}, { active: true })],
  };

  it("revotes inside the story's row", () => {
    const container = setup('facilitator', revoting);

    expect(container.querySelectorAll('[data-testid="plan-name"]')).toHaveLength(2);
    expect(find(container, 'pointCard')).toBeNull();
    expect(container.querySelectorAll('[data-testid="async-point"]')).toHaveLength(4);
    expect(container.querySelector(row('b'))?.getAttribute('data-live')).toBe('true');
    expect(find(container, 'async-voted-count')?.textContent).toContain('0 of 2 voted');

    click(container, point('b', '3'));
    click(container, `${row('b')} [data-testid="voting-finish"]`);

    expect(sent()).toEqual([
      { type: 'vote', value: JSON.stringify({ planId: 'b', voteValue: '3', autoFinishVoting: true, comment: '' }) },
      { type: 'end_voting', value: 'b' },
    ]);
  });

  it('shows the new results in the same row when a revote finishes', () => {
    const container = setup('facilitator', revoting);

    receive('voting_ended', [story('a', { voter: '1' }), story('b', { voter: '3', facilitator: '3' })]);

    expect(find(container, 'async-point')).toBeNull();
    expect(container.querySelector(`${row('b')} [data-testid="async-result"]`)?.textContent).toContain('3');
    expect(container.querySelector(`${row('b')} [data-testid="async-save-points"]`)).not.toBeNull();
  });

  it('keeps a revote open while another story is pointed', () => {
    const container = setup('facilitator', revoting);

    receive('plan_finalized', [story('a', {}, { points: '2' }), story('b', {}, { active: true })]);

    expect(container.querySelector(row('b'))?.getAttribute('data-live')).toBe('true');

    receive('plan_finalized', [story('a', {}, { points: '2' }), story('b', {}, { points: '3' })]);

    expect(find(container, 'async-point')).toBeNull();
  });

  it('only lets the facilitator manage stories in review', () => {
    const container = setup('voter', revoting);

    expect(find(container, 'async-story-details')).not.toBeNull();
    for (const control of ['async-revote', 'async-save-points', 'voting-finish', 'plan-delete', 'plans-add']) {
      expect(find(container, control)).toBeNull();
    }
  });

  it('leaves live games unchanged', () => {
    const container = setup('facilitator', { votingMode: 'sync', asyncPhase: undefined });

    expect(find(container, 'pointCard')).not.toBeNull();
    expect(find(container, 'plan-activate')).not.toBeNull();
    expect(find(container, 'async-controls')).toBeNull();
    expect(find(container, 'async-stories')).toBeNull();
  });
});

describe('Poker vote timer', () => {
  const start = new Date('2026-05-09T12:00:00.000Z');
  const liveStory = (overrides = {}) =>
    story('a', {}, { active: true, voteStartTime: start.toISOString(), ...overrides });
  const timed = (overrides = {}) => ({
    votingMode: 'sync',
    asyncPhase: undefined,
    votingLocked: false,
    activePlanId: 'a',
    voteTimeLimitSec: 120,
    voteTimeAutoEnd: false,
    plans: [liveStory()],
    ...overrides,
  });

  const open = (userId: string, overrides = {}, notificationsEnabled = true) => {
    user.create({ id: userId, name: userId, rank: 'REGISTERED', locale: 'en', notificationsEnabled } as any);
    const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };
    const { container } = render(PokerGame, {
      battleId: 'game-1',
      notifications: notifications as any,
      router: { route: vi.fn() },
      xfetch: vi.fn() as any,
    });
    receive('init', game(timed(overrides)));

    return { container, notifications };
  };

  const timerText = (container: Element) => find(container, 'vote-timer')?.textContent?.trim();
  const advance = async (seconds: number) => {
    await vi.advanceTimersByTimeAsync(seconds * 1000);
    flushSync();
  };
  const timeouts = () => sent().filter(e => e.type === 'vote_time_ran_out');

  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(start);
    socket.send.mockClear();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('warns without ending voting when auto end is off', async () => {
    const { notifications } = open('facilitator');

    await advance(90);
    expect(notifications.warning).toHaveBeenCalledWith('Time is almost up', 5000);

    await advance(30);
    expect(notifications.warning).toHaveBeenCalledWith("Time's up", 5000);
    expect(timeouts()).toHaveLength(0);
  });

  it('has the facilitator end voting when time runs out with auto end on', async () => {
    open('facilitator', { voteTimeAutoEnd: true });

    await advance(120);

    expect(timeouts()).toEqual([{ type: 'vote_time_ran_out', value: 'a' }]);
  });

  it('leaves ending voting to the facilitator', async () => {
    const { container } = open('voter', { voteTimeAutoEnd: true });

    await advance(120);

    expect(timeouts()).toHaveLength(0);
    expect(find(container, 'vote-timer-add-30')).toBeNull();
  });

  it('shows the timer running out to users who turned notifications off', async () => {
    const { container, notifications } = open('voter', {}, false);

    await advance(120);

    expect(notifications.warning).not.toHaveBeenCalled();
    expect(find(container, 'vote-timer')?.getAttribute('data-status')).toBe('ended');
    expect(container.querySelector('[role="status"]')?.textContent).toContain("Time's up");
  });

  it('lets the facilitator add time and counts down to the new end', async () => {
    const { container } = open('facilitator');
    await advance(120);

    click(container, '[data-testid="vote-timer-add-30"]');
    expect(sent()).toContainEqual({
      type: 'extend_vote_time',
      value: JSON.stringify({ planId: 'a', seconds: 30 }),
    });

    receive('vote_time_extended', [liveStory({ voteTimeExtensionSec: 30 })]);
    await advance(1);

    expect(timerText(container)).toBe('00:29');
  });

  it('applies a changed time limit to the story being voted on', async () => {
    const { container } = open('voter');

    receive('battle_revised', { battleName: 'Game', pointValuesAllowed: ['1'], voteTimeLimitSec: 300 });
    await advance(1);

    expect(timerText(container)).toBe('04:59');
  });
});

describe('Poker game for a viewer', () => {
  it('offers no points to vote with and no way to leave', () => {
    const container = setup('viewer', { votingMode: 'live', asyncPhase: '', votingLocked: false });
    expect(container.querySelector('[data-testid="pointCard"]')).not.toBeNull();

    receive('view_only', '');

    expect(find(container, 'view-only')).not.toBeNull();
    expect(container.querySelector('[data-testid="pointCard"]')).toBeNull();
    expect(find(container, 'battle-abandon')).toBeNull();
    expect(find(container, 'plans-add')).toBeNull();
  });
});

describe('Poker game watchers', () => {
  it('names who is watching', () => {
    const container = setup('voter');

    receive('watchers_updated', [{ id: 'v1', name: 'Val Viewer', avatar: '', gravatarHash: '', pictureUrl: '' }]);

    expect(find(container, 'watchers')?.textContent).toContain('Val Viewer');
  });
});

describe('Poker game keyboard shortcuts', () => {
  const live = (overrides = {}) => ({
    votingMode: 'sync',
    asyncPhase: undefined,
    votingLocked: false,
    activePlanId: 'a',
    plans: [story('a', {}, { active: true, voteStartTime: new Date().toISOString() }), story('b')],
    ...overrides,
  });
  const press = (key: string) => {
    window.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
    flushSync();
  };

  beforeEach(() => {
    socket.send.mockClear();
  });

  it('goes to the cards with c, and retracts a vote with Backspace', () => {
    const container = setup('voter', live({ autoFinishVoting: false }));
    const card = (value: string) => container.querySelector<HTMLElement>(`[data-point="${value}"] [role="radio"]`);

    press('c');
    expect(document.activeElement).toBe(container.querySelector('[role="radio"]'));

    card('3')?.click();
    flushSync();
    press('Backspace');

    expect(sent()).toEqual([
      { type: 'vote', value: JSON.stringify({ planId: 'a', voteValue: '3', autoFinishVoting: false, comment: '' }) },
      { type: 'retract_vote', value: 'a' },
    ]);
  });

  it('sends the reason typed for a vote with it, and again when it is changed', () => {
    const container = setup('voter', live({ autoFinishVoting: false }));
    const input = container.querySelector<HTMLInputElement>('[data-testid="vote-reason-input"]')!;

    input.value = ' too big ';
    input.dispatchEvent(new Event('input', { bubbles: true }));
    flushSync();
    container.querySelector<HTMLElement>('[data-point="3"] [role="radio"]')?.click();
    flushSync();
    input.value = 'too big, touches billing';
    input.dispatchEvent(new Event('input', { bubbles: true }));
    input.dispatchEvent(new FocusEvent('blur'));
    flushSync();

    expect(sent().map(e => JSON.parse(e.value).comment)).toEqual(['too big', 'too big, touches billing']);
  });

  it('sends no reason before there is a vote to give it to, and none when it is unchanged', () => {
    const container = setup('voter', live({ autoFinishVoting: false }));
    const input = container.querySelector<HTMLInputElement>('[data-testid="vote-reason-input"]')!;

    input.value = 'early';
    input.dispatchEvent(new Event('input', { bubbles: true }));
    input.dispatchEvent(new FocusEvent('blur'));
    flushSync();
    expect(sent()).toEqual([]);

    container.querySelector<HTMLElement>('[data-point="3"] [role="radio"]')?.click();
    flushSync();
    input.dispatchEvent(new FocusEvent('blur'));
    flushSync();

    expect(sent()).toHaveLength(1);
  });

  it('has no key that votes for a card', () => {
    setup('voter', live());

    ['1', '2', '3', '0', 'x'].forEach(press);

    expect(sent()).toEqual([]);
  });

  it('ignores the keys while typing, with a dialog open or with votes revealed', () => {
    const container = setup('voter', live());
    const radio = () => container.querySelector('[role="radio"]');
    const input = document.createElement('input');
    container.appendChild(input);
    input.focus();
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'c', bubbles: true }));
    expect(document.activeElement).toBe(input);

    const dialog = document.createElement('div');
    dialog.setAttribute('role', 'dialog');
    document.body.appendChild(dialog);
    press('c');
    dialog.remove();
    expect(document.activeElement).not.toBe(radio());

    receive('voting_ended', [story('a', { voter: '2' }, { active: true }), story('b')]);
    press('c');
    expect(document.activeElement).not.toBe(radio());
  });

  it('lets the facilitator reveal, restart and skip, and no one else', () => {
    setup('facilitator', live());

    press('r');
    receive('voting_ended', [story('a', { voter: '2' }, { active: true }), story('b')]);
    press('v');
    press('s');

    expect(sent()).toEqual([
      { type: 'end_voting', value: 'a' },
      { type: 'activate_plan', value: 'a' },
      { type: 'skip_plan', value: 'a' },
    ]);

    socket.send.mockClear();
    setup('voter', live());
    press('r');
    press('s');
    expect(sent()).toEqual([]);
  });

  it('opens the details of the story being pointed from beside its name', async () => {
    const container = setup('voter', live());

    // beside the type and the reference, above the title and not in it
    const details = find(container, 'currentplan-details');
    expect(details?.contains(find(container, 'currentplan-view'))).toBe(true);
    expect(find(container, 'currentplan-name')?.closest('h1')?.contains(find(container, 'currentplan-view'))).toBe(
      false,
    );
    click(container, '[data-testid="currentplan-view"]');

    expect(container.ownerDocument.querySelector('[role="dialog"]')?.textContent).toContain('Story a');
  });

  it('puts the game name and the progress on the right of the header, apart from the story', () => {
    const container = setup('voter', live());

    const name = find(container, 'battle-name');
    const progress = find(container, 'story-progress');
    const side = name?.parentElement;
    const story = find(container, 'currentplan-name')?.closest('h1')?.parentElement;

    expect(progress?.parentElement).toBe(side);
    expect(side?.className).toContain('md:text-right');
    expect(side).not.toBe(story);
    expect(story?.contains(name ?? null)).toBe(false);
  });

  it('does not say every story is estimated while a skipped one is not', () => {
    const container = setup(
      'voter',
      live({ activePlanId: '', plans: [story('a', {}, { skipped: true }), story('b', {}, { points: '3' })] }),
    );

    expect(find(container, 'currentplan-done')).toBeNull();
    expect(find(container, 'currentplan-skipped')?.textContent).toContain('Skipped stories left to estimate: 1');
  });

  it('says every story is estimated once none is left, skipped or not', () => {
    const container = setup(
      'voter',
      live({
        activePlanId: '',
        plans: [story('a', {}, { points: '2', skipped: true }), story('b', {}, { points: '3' })],
      }),
    );

    expect(find(container, 'currentplan-skipped')).toBeNull();
    expect(find(container, 'currentplan-done')?.textContent).toContain('All stories estimated');
  });

  it('has no details to open before a story is active', () => {
    const container = setup('voter', live({ activePlanId: '', plans: [story('b')] }));

    expect(find(container, 'currentplan-view')).toBeNull();
  });

  it('puts no hints on the cards, and opens the help with ?', () => {
    const container = setup('voter', live());

    expect(container.querySelector('[data-testid="pointCard"] kbd')).toBeNull();
    expect(container.querySelector('[role="radio"]')?.hasAttribute('aria-keyshortcuts')).toBe(false);

    press('?');
    expect(container.ownerDocument.querySelector('[data-testid="shortcuts-list"]')).not.toBeNull();
    expect(get(pageActions).find(action => action.id === 'poker-help')?.key).toBe('?');
  });

  it('offers the command palette what the player can do in this round', () => {
    const ids = () => get(pageActions).map(action => action.id);

    setup('facilitator', live());
    expect(ids()).toEqual(expect.arrayContaining(['poker-reveal', 'poker-skip', 'poker-add-story', 'poker-help']));
    expect(ids()).not.toContain('poker-restart');

    receive('voting_ended', [story('a', { voter: '2' }, { active: true }), story('b')]);
    expect(ids()).toContain('poker-restart');
    expect(ids()).not.toContain('poker-reveal');

    get(pageActions)
      .find(action => action.id === 'poker-restart')
      ?.run();
    expect(sent()).toEqual([{ type: 'activate_plan', value: 'a' }]);
  });

  it('offers a player only the commands that are theirs', () => {
    setup('voter', live());

    expect(get(pageActions).map(action => action.id)).toEqual(['poker-cards', 'poker-retract', 'poker-help']);
  });

  it('goes to the cards of the focused story of an async game', () => {
    const container = setup('voter');

    container.querySelector<HTMLElement>(`${row('b')} [data-testid="async-story-toggle"]`)?.focus();
    document.activeElement?.dispatchEvent(new KeyboardEvent('keydown', { key: 'c', bubbles: true, cancelable: true }));
    flushSync();

    expect(document.activeElement).toBe(container.querySelector(`${row('b')} [data-testid="async-point"]`));
    expect(sent()).toEqual([]);
  });
});

describe('Poker game summary and export', () => {
  const ended = { votingMode: 'sync', endTime: '2026-01-01T10:00:00Z', endReason: 'Completed', asyncPhase: undefined };
  const summaryTexts = (c: Element) => find(c, 'game-summary')?.textContent ?? '';

  it('summarizes an ended game for everyone', () => {
    const container = setup('voter', {
      ...ended,
      plans: [story('a', { voter: '3' }, { points: '3' }), story('b', {}, { skipped: true }), story('c')],
    });

    expect(summaryTexts(container)).toContain('Game summary');
    expect(find(container, 'summary-pointed')?.textContent).toContain('1');
    expect(find(container, 'summary-points')?.textContent).toContain('3');
  });

  it('has no summary while the game is running', () => {
    const container = setup('voter', { votingMode: 'sync' });

    expect(find(container, 'game-summary')).toBeNull();
  });

  it('offers a facilitator the exports while the game runs', () => {
    const facilitator = setup('facilitator', { votingMode: 'sync' });
    click(facilitator, '[data-testid="poker-settings"] button, button[data-testid="poker-settings"]');

    expect(find(facilitator, 'battle-export-csv')).not.toBeNull();
    expect(find(facilitator, 'battle-copy-markdown')).not.toBeNull();
  });
});

describe('Completing a game once every story is estimated', () => {
  const estimated = [story('a', {}, { points: '2' }), story('b', {}, { points: '3' })];
  const prompt = 'complete-game-prompt';

  beforeEach(() => {
    socket.send.mockClear();
  });

  it('prompts the facilitator, and no one else', () => {
    const facilitator = setup('facilitator', { votingMode: 'sync', plans: estimated });
    expect(find(facilitator, prompt)?.textContent).toContain('Ready to complete the game?');

    expect(find(setup('voter', { votingMode: 'sync', plans: estimated }), prompt)).toBeNull();
  });

  it('waits while a story is left, skipped or not', () => {
    expect(find(setup('facilitator', { votingMode: 'sync', plans: [estimated[0], story('b')] }), prompt)).toBeNull();
    expect(
      find(
        setup('facilitator', { votingMode: 'sync', plans: [estimated[0], story('b', {}, { skipped: true })] }),
        prompt,
      ),
    ).toBeNull();
    expect(find(setup('facilitator', { votingMode: 'sync', plans: [] }), prompt)).toBeNull();
  });

  it('waits for the review of an async game', () => {
    expect(find(setup('facilitator', { asyncPhase: 'voting', plans: estimated }), prompt)).toBeNull();
    expect(find(setup('facilitator', { asyncPhase: 'review', plans: estimated }), prompt)).not.toBeNull();
  });

  it('ends the game as completed through the end game dialog', () => {
    const container = setup('facilitator', { votingMode: 'sync', plans: estimated });

    click(container, '[data-testid="complete-game-action"]');
    expect((container.querySelector('select[name="endGameReason"]') as HTMLSelectElement).value).toBe('Completed');
    click(container, 'button[type="submit"]');

    expect(sent()).toEqual([{ type: 'end_game', value: JSON.stringify({ endReason: 'Completed' }) }]);
  });

  it('can be dismissed, and stays away when stories change', () => {
    const container = setup('facilitator', { votingMode: 'sync', plans: estimated });

    click(container, '[data-testid="complete-game-dismiss"]');
    expect(find(container, prompt)).toBeNull();

    receive('plan_added', [...estimated, story('c')]);
    receive('plan_revised', estimated);
    expect(find(container, prompt)).toBeNull();
    expect(sent()).toEqual([]);
  });
});

describe('Poker voting sound', () => {
  beforeEach(() => {
    Object.values(chime).forEach(fn => fn.mockClear());
  });

  it('can be turned on and off', () => {
    const container = setup('voter');
    const pressed = () => find(container, 'poker-voting-sound')?.getAttribute('aria-pressed');

    expect(pressed()).toBe('false');
    click(container, '[data-testid="poker-voting-sound"]');
    expect(pressed()).toBe('true');
    click(container, '[data-testid="poker-voting-sound"]');

    expect(chime.setVotingSound.mock.calls).toEqual([[true], [false]]);
  });

  it('chimes when voting ends', () => {
    setup('voter', { votingMode: 'sync', asyncPhase: undefined, votingLocked: false, activePlanId: 'a' });
    expect(chime.chimeIfAway).not.toHaveBeenCalled();

    receive('voting_ended', [story('a', { voter: '2' }, { active: true }), story('b')]);

    expect(chime.chimeIfAway).toHaveBeenCalledOnce();
  });
});
