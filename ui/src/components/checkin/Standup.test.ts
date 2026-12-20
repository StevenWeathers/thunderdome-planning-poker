import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { createRawSnippet } from 'svelte';

import StandupMode from './StandupMode.svelte';
import StandupStart from './StandupStart.svelte';

const people = [
  { id: 'u1', name: 'Thor' },
  { id: 'u2', name: 'Loki' },
] as any;
const snippet = (text: string) => createRawSnippet(() => ({ render: () => `<div>${text}</div>` }));

function show(standup: object, props: object = {}) {
  const handlers = { onStep: vi.fn(), onEnd: vi.fn(), onLeave: vi.fn() };
  render(StandupMode, {
    standup: { date: '2026-03-02', userIds: ['u1', 'u2'], position: 0, timerSeconds: 0, elapsedSeconds: 0, ...standup },
    people,
    checkins: [{ id: 'c1', user: people[0] }] as any,
    card: snippet('the check-in') as any,
    parkingLot: snippet('the parking lot'),
    ...handlers,
    ...props,
  });
  return handlers;
}

describe('StandupMode', () => {
  it('shows whose turn it is and moves on', async () => {
    const { onStep } = show({});

    await expect.element(page.getByTestId('standup-person')).toHaveTextContent('Thor');
    await expect.element(page.getByText('1 of 2')).toBeVisible();
    await expect.element(page.getByText('the check-in')).toBeVisible();
    await expect.element(page.getByTestId('standup-previous')).toBeDisabled();
    await page.getByTestId('standup-next').click();

    expect(onStep).toHaveBeenCalledWith(1);
  });

  it('counts the turn down, and past it', async () => {
    show({ position: 1, timerSeconds: 60, elapsedSeconds: 75 });

    await expect.element(page.getByText("Hasn't checked in")).toBeVisible();
    await expect.element(page.getByRole('timer', { name: 'Over time' })).toHaveTextContent('+0:15');
    await expect.element(page.getByTestId('standup-next')).toHaveTextContent('Go to parking lot');
  });

  it('ends on the parking lot', async () => {
    const { onStep, onEnd } = show({ position: 2, timerSeconds: 60 });

    await expect.element(page.getByText('the parking lot')).toBeVisible();
    expect(page.getByTestId('standup-next').query()).toBeNull();
    expect(page.getByRole('timer').query()).toBeNull();
    await page.getByTestId('standup-previous').click();
    await page.getByTestId('standup-end').click();

    expect(onStep).toHaveBeenCalledWith(1);
    expect(onEnd).toHaveBeenCalled();
  });

  it('lets a viewer only follow or leave', async () => {
    const { onLeave } = show({}, { readOnly: true });

    await page.getByTestId('standup-leave').click();

    expect(onLeave).toHaveBeenCalled();
    expect(page.getByTestId('standup-next').query()).toBeNull();
    expect(page.getByTestId('standup-end').query()).toBeNull();
  });
});

describe('StandupStart', () => {
  it('starts with the chosen time per person', async () => {
    const onStart = vi.fn();
    render(StandupStart, { onStart });

    await page.getByTestId('standup-start').click();
    await page.getByLabelText('Time per person').selectOptions('3 min');
    await page.getByTestId('standup-begin').click();

    expect(onStart).toHaveBeenCalledWith(180);
  });
});
