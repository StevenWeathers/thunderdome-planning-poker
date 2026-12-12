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

  it('steps through every card of a deck that replaces the first one after the cards show', async () => {
    // a game shows a default deck until its own arrives
    const { view, radios } = setup({ points: ['1', '2', '3', '5', '8', '13', '?'] });
    const deck = ['0', '1/2', '1', '2', '3', '5', '8', '13', '20', '?'];
    await view.rerender({ points: deck, vote: '', isLocked: false });
    flushSync();

    radios()[0].focus();
    const visited: string[] = [];
    for (let i = 0; i < deck.length - 1; i++) {
      await userEvent.keyboard('{ArrowRight}');
      visited.push((document.activeElement as HTMLElement).textContent?.trim() ?? '');
    }

    expect(visited).toEqual(deck.slice(1));
  });

  it('moves up and down to the card in the row above or below, and stops at the ends', async () => {
    // eleven cards fill more than one row at any width the cards are shown at
    const many = Array.from({ length: 11 }, (_, i) => String(i + 1));
    const { view, radios } = setup({ points: many });
    // the styles of the app aren't loaded here, so the rows are made as the app makes them: four cards across
    const group = view.container.querySelector<HTMLElement>('[role="radiogroup"]')!;
    Object.assign(group.style, { display: 'flex', flexWrap: 'wrap', width: '400px' });
    Array.from(group.children).forEach(child => ((child as HTMLElement).style.width = '25%'));
    const top = (radio: HTMLElement) => Math.round(radio.getBoundingClientRect().top);
    const left = (radio: HTMLElement) => Math.round(radio.getBoundingClientRect().left);
    const perRow = radios().filter(radio => top(radio) === top(radios()[0])).length;
    expect(perRow).toBe(4);

    radios()[1].focus();
    await userEvent.keyboard('{ArrowDown}');
    expect(document.activeElement).toBe(radios()[1 + perRow]);
    expect(left(document.activeElement as HTMLElement)).toBe(left(radios()[1]));

    await userEvent.keyboard('{ArrowUp}');
    expect(document.activeElement).toBe(radios()[1]);
    await userEvent.keyboard('{ArrowUp}');
    expect(document.activeElement).toBe(radios()[1]);

    const last = radios()[10];
    last.focus();
    await userEvent.keyboard('{ArrowDown}');
    expect(document.activeElement).toBe(last);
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
