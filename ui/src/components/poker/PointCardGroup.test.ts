import { describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';
import { render } from 'vitest-browser-svelte';
import { userEvent } from 'vitest/browser';

import PointCardGroup from './PointCardGroup.svelte';

const points = ['1', '2', '3', '5'];

const setup = (props = {}) => {
  const onVote = vi.fn();
  const onRetract = vi.fn();
  const view = render(PointCardGroup, { points, vote: '', isLocked: false, onVote, onRetract, ...props });
  flushSync();
  const radios = () => Array.from(view.container.querySelectorAll('[role="radio"]')) as HTMLButtonElement[];
  return { view, onVote, onRetract, radios };
};

describe('PointCardGroup', () => {
  it('is one radiogroup with a single tab stop', () => {
    const { view, radios } = setup();
    expect(view.container.querySelector('[role="radiogroup"]')).not.toBeNull();
    expect(radios().map(r => r.tabIndex)).toEqual([0, -1, -1, -1]);
  });

  it('moves focus with the arrow keys and wraps', async () => {
    const { radios } = setup();
    radios()[0].focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(document.activeElement).toBe(radios()[1]);
    await userEvent.keyboard('{ArrowLeft}{ArrowLeft}');
    expect(document.activeElement).toBe(radios()[3]);
  });

  it('votes with Enter and Space', async () => {
    const { radios, onVote } = setup();
    radios()[1].focus();
    await userEvent.keyboard('{Enter}');
    expect(onVote).toHaveBeenCalledWith('2');
    await userEvent.keyboard(' ');
    expect(onVote).toHaveBeenCalledTimes(2);
  });

  it('retracts the vote with Escape and marks the vote checked', async () => {
    const { radios, onRetract } = setup({ vote: '3' });
    expect(radios()[2].getAttribute('aria-checked')).toBe('true');
    expect(radios()[2].tabIndex).toBe(0);
    radios()[2].focus();
    await userEvent.keyboard('{Escape}');
    expect(onRetract).toHaveBeenCalledOnce();
  });

  it('ignores votes and Escape when locked, and says so', async () => {
    const { radios, onVote, onRetract } = setup({ isLocked: true, vote: '3' });
    expect(radios()[0].getAttribute('aria-disabled')).toBe('true');
    radios()[0].focus();
    await userEvent.keyboard('{Enter}');
    await userEvent.keyboard('{Escape}');
    expect(onVote).not.toHaveBeenCalled();
    expect(onRetract).not.toHaveBeenCalled();
  });
});
