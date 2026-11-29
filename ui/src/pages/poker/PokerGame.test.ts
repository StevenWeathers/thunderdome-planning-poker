import { describe, it, expect, vi, beforeEach } from 'vitest';
import { flushSync } from 'svelte';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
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
      { type: 'vote', value: JSON.stringify({ planId: 'b', voteValue: '3', autoFinishVoting: false }) },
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
    expect(sent()).toEqual([{ type: 'finalize_plan', value: JSON.stringify({ planId: 'a', planPoints: '2' }) }]);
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
      { type: 'vote', value: JSON.stringify({ planId: 'b', voteValue: '3', autoFinishVoting: true }) },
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
