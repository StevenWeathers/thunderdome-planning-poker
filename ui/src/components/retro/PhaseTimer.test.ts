import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';
import { render } from 'vitest-browser-svelte';

import PhaseTimer from './PhaseTimer.svelte';

const timeStart = new Date('2026-05-09T12:00:00.000Z');
const minutesAfterStart = (minutes: number) => new Date(timeStart.getTime() + minutes * 60000);

const setup = (props = {}) => {
  vi.useFakeTimers();
  vi.setSystemTime(timeStart);
  const callbacks = { onWarning: vi.fn(), onEnded: vi.fn() };
  const view = render(PhaseTimer, { retroId: 'retro-1', timeLimitMin: 5, timeStart, ...callbacks, ...props });
  flushSync();
  const timer = view.container.querySelector('[data-testid="phase-timer"]') as HTMLElement;
  const text = () => timer.textContent?.replace(/\s+/g, '');
  const advance = async (seconds: number) => {
    await vi.advanceTimersByTimeAsync(seconds * 1000);
    flushSync();
  };

  return { ...view, ...callbacks, timer, text, advance };
};

describe('PhaseTimer component', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it('should call onEnded when the countdown reaches zero', () => {
    const { onEnded, onWarning } = setup({ timeLimitMin: 0 });

    expect(onEnded).toHaveBeenCalledTimes(1);
    expect(onWarning).not.toHaveBeenCalled();
  });

  it('should update the countdown when timeLimitMin changes after mount', async () => {
    const { text, rerender, advance } = setup({ timeLimitMin: 10 });

    expect(text()).toContain('10m00s');

    await rerender({ retroId: 'retro-1', timeLimitMin: 5, timeStart });

    expect(text()).toContain('05m00s');

    await advance(1);

    expect(text()).toContain('04m59s');
  });

  it('should warn in the last minute and then report that time is up', async () => {
    const { timer, text, advance, onWarning, onEnded } = setup();

    await advance(239);
    expect(timer.dataset.status).toBe('running');
    expect(onWarning).not.toHaveBeenCalled();

    await advance(1);
    expect(timer.dataset.status).toBe('warning');
    expect(text()).toContain('Timeisalmostup');

    await advance(30);
    expect(onWarning).toHaveBeenCalledTimes(1);
    expect(onEnded).not.toHaveBeenCalled();

    await advance(60);
    expect(timer.dataset.status).toBe('ended');
    expect(text()).toContain("Time'sup");
    expect(onEnded).toHaveBeenCalledTimes(1);
  });

  it('should warn for the last 30 seconds of a one minute timer', async () => {
    const { advance, onWarning } = setup({ timeLimitMin: 1 });

    await advance(29);
    expect(onWarning).not.toHaveBeenCalled();

    await advance(1);
    expect(onWarning).toHaveBeenCalledTimes(1);
  });

  it('should count down and report again after time is added', async () => {
    const { timer, text, rerender, advance, onEnded } = setup();
    await advance(300);

    // the server moves timeStart forward so the phase ends 5 minutes from now
    await rerender({ retroId: 'retro-1', timeLimitMin: 5, timeStart: minutesAfterStart(5) });
    await advance(1);

    expect(timer.dataset.status).toBe('running');
    expect(text()).toContain('04m59s');

    await advance(299);
    expect(onEnded).toHaveBeenCalledTimes(2);
  });

  it('should show total minutes when added time goes past an hour', () => {
    const { text } = setup({ timeLimitMin: 59, timeStart: minutesAfterStart(5) });

    expect(text()).toContain('64m00s');
  });

  it('should offer to add time only when onExtend is provided', async () => {
    const onExtend = vi.fn();
    const { getByRole } = setup({ onExtend });

    (getByRole('button', { name: 'Add 1 minute', exact: true }).element() as HTMLButtonElement).click();
    (getByRole('button', { name: 'Add 5 minutes' }).element() as HTMLButtonElement).click();

    expect(onExtend.mock.calls).toEqual([[1], [5]]);
  });

  it('should not show add time buttons without onExtend', () => {
    const { container } = setup();

    expect(container.querySelector('button')).toBeNull();
  });
});
