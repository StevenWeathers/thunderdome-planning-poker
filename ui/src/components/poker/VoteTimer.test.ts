import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';
import { render } from 'vitest-browser-svelte';

import VoteTimer from './VoteTimer.svelte';

const voteStartTime = new Date('2026-05-09T12:00:00.000Z');

const setup = (props = {}) => {
  vi.useFakeTimers();
  vi.setSystemTime(voteStartTime);
  const callbacks = { onWarning: vi.fn(), onEnded: vi.fn() };
  const initial = {
    currentStoryId: 'story-1',
    votingLocked: false,
    voteStartTime,
    timeLimitSec: 120,
    ...callbacks,
    ...props,
  };
  const view = render(VoteTimer, initial);
  flushSync();
  const timer = view.container.querySelector('[data-testid="vote-timer"]') as HTMLElement;
  const text = () => view.container.textContent?.replace(/\s+/g, ' ').trim();
  const advance = async (seconds: number) => {
    await vi.advanceTimersByTimeAsync(seconds * 1000);
    flushSync();
  };
  const update = async (changed: object) => {
    await view.rerender({ ...initial, ...changed });
    flushSync();
  };

  return { ...view, ...callbacks, timer, text, advance, update };
};

describe('VoteTimer component', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it('counts how long voting has been open without a limit', async () => {
    const { timer, text, advance, onEnded } = setup({ timeLimitSec: 0 });

    await advance(65);

    expect(text()).toBe('01:05');
    expect(timer.dataset.status).toBe('idle');
    expect(onEnded).not.toHaveBeenCalled();
  });

  it('warns 30 seconds before the limit and then reports that time is up', async () => {
    const { timer, text, advance, onWarning, onEnded } = setup();

    expect(text()).toBe('02:00');
    await advance(89);
    expect(timer.dataset.status).toBe('running');

    await advance(1);
    expect(text()).toBe('00:30 Time is almost up');
    expect(onWarning).toHaveBeenCalledTimes(1);
    expect(onEnded).not.toHaveBeenCalled();

    await advance(60);
    expect(text()).toBe("00:00 Time's up");
    expect(onWarning).toHaveBeenCalledTimes(1);
    expect(onEnded).toHaveBeenCalledTimes(1);
  });

  it('warns halfway through a limit of 30 seconds or less', async () => {
    const { advance, onWarning } = setup({ timeLimitSec: 20 });

    await advance(9);
    expect(onWarning).not.toHaveBeenCalled();

    await advance(1);
    expect(onWarning).toHaveBeenCalledTimes(1);
  });

  it('counts down again when time is added', async () => {
    const { text, advance, update, onEnded } = setup();
    await advance(120);

    await update({ extensionSec: 30 });
    expect(text()).toBe('00:30 Time is almost up');

    await advance(30);
    expect(onEnded).toHaveBeenCalledTimes(2);
  });

  it('shows nothing and reports nothing while voting is locked', async () => {
    const { text, advance, onWarning, onEnded } = setup({ votingLocked: true });

    await advance(300);

    expect(text()).toBe('');
    expect(onWarning).not.toHaveBeenCalled();
    expect(onEnded).not.toHaveBeenCalled();
  });

  it('offers to add time only when onExtend is provided', () => {
    const onExtend = vi.fn();
    const { getByRole } = setup({ onExtend });

    (getByRole('button', { name: 'Add 30 seconds' }).element() as HTMLButtonElement).click();
    (getByRole('button', { name: 'Add 1 minute' }).element() as HTMLButtonElement).click();

    expect(onExtend.mock.calls).toEqual([[30], [60]]);
  });

  it('does not show add time buttons without onExtend', () => {
    const { container } = setup();

    expect(container.querySelector('button')).toBeNull();
  });
});
