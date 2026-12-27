import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import AffinityBoard from './AffinityBoard.svelte';
import AffinityControls from './AffinityControls.svelte';

import type { PokerStory, PokerUser } from '../../types/poker';

const story = (id: string, name: string, affinityColumn = '') =>
  ({ id, name, type: 'Story', affinityColumn, votes: [] }) as unknown as PokerStory;

const plans = [story('a', 'Login page', '2'), story('b', 'Billing')];
const base = { plans, points: ['1', '2', '☕️'], onMove: () => {}, onHold: () => {} };

describe('AffinityBoard', () => {
  it('shows each story in its column, the others unsized', async () => {
    render(AffinityBoard, base);

    const zones = () =>
      Array.from(document.querySelectorAll('[data-testid="affinity-zone"]')).map(z => [
        z.getAttribute('data-column'),
        Array.from(z.querySelectorAll('[data-testid="affinity-card-name"]')).map(c => c.textContent?.trim()),
      ]);

    await expect.element(page.getByTestId('affinity-unsized-count')).toHaveTextContent('1');
    expect(zones()).toEqual([
      ['', ['Billing']],
      ['1', []],
      ['2', ['Login page']],
      ['?', []],
    ]);
  });

  it("won't take a placed card back while sorting in turns", async () => {
    render(AffinityBoard, { ...base, canMove: true, canUnsize: false });

    const card = page.getByRole('combobox', { name: 'Move Login page to a column' });
    await expect.element(card.getByRole('option', { name: 'Unsized' })).toBeDisabled();
  });

  it('marks contested cards', async () => {
    render(AffinityBoard, { ...base, plans: [{ ...plans[0], contested: true }, plans[1]] });

    await expect.element(page.getByTestId('affinity-card-contested')).toHaveTextContent('Contested');
  });

  it('moves a card without dragging it', async () => {
    const onMove = vi.fn();
    render(AffinityBoard, { ...base, canMove: true, onMove });

    await page.getByRole('combobox', { name: 'Move Billing to a column' }).selectOptions('1');

    expect(onMove).toHaveBeenCalledWith('b', '1');
  });

  it('offers no moves to someone who may not move cards', async () => {
    render(AffinityBoard, base);

    await expect.element(page.getByText('Billing')).toBeVisible();
    await expect.element(page.getByTestId('affinity-card-move')).not.toBeInTheDocument();
  });

  it('shows who else is moving a card and keeps others from moving it', async () => {
    render(AffinityBoard, {
      ...base,
      canMove: true,
      users: [{ id: 'bob', name: 'Bob' }] as PokerUser[],
      holders: { b: { userId: 'bob' } },
    });

    await expect.element(page.getByTestId('affinity-card-held')).toHaveTextContent('Bob is moving this card');
    await expect.element(page.getByRole('combobox', { name: 'Move Billing to a column' })).toBeDisabled();
  });
});

describe('AffinityControls', () => {
  it.each([
    ['setup', 'affinity-start-sorting', 'affinity_phase', '{"phase":"sorting"}'],
    ['sorting', 'affinity-start-review', 'affinity_phase', '{"phase":"review"}'],
    ['review', 'affinity-confirm', 'affinity_confirm', ''],
    ['review', 'affinity-back-to-sorting', 'affinity_phase', '{"phase":"sorting"}'],
    ['confirmed', 'affinity-reopen', 'affinity_phase', '{"phase":"review"}'],
  ])('moves a game on from %s', async (phase, button, event, value) => {
    const sendSocketEvent = vi.fn();
    render(AffinityControls, { phase, plans, points: ['1', '2'], sendSocketEvent });

    await page.getByTestId(button).click();

    expect(sendSocketEvent).toHaveBeenCalledWith(event, value);
  });

  it('prompts for review once no cards are unsized', async () => {
    render(AffinityControls, {
      phase: 'sorting',
      plans: [story('a', 'Login page', '2')],
      points: ['1', '2'],
      sendSocketEvent: () => {},
    });

    await expect.element(page.getByTestId('affinity-all-sized')).toBeVisible();
  });
});

describe('AffinityControls while sorting', () => {
  const sized = [story('a', 'Login page', '2')];

  it('switches the sorting style', async () => {
    const sendSocketEvent = vi.fn();
    render(AffinityControls, { phase: 'sorting', plans: sized, points: ['1', '2'], sendSocketEvent });

    await page.getByRole('radio', { name: 'Turn taking' }).click();
    expect(sendSocketEvent).toHaveBeenCalledWith('affinity_style', '{"style":"turns"}');
  });

  it('waits for everyone to pass before prompting in turns', async () => {
    const props = { phase: 'sorting' as const, plans: sized, points: ['1', '2'], sendSocketEvent: vi.fn() };
    const screen = render(AffinityControls, { ...props, turn: { style: 'turns', userId: 'a', allPassed: false } });
    await expect.element(page.getByTestId('affinity-all-sized')).not.toBeInTheDocument();

    await screen.rerender({ ...props, turn: { style: 'turns', userId: 'a', allPassed: true } });
    await expect.element(page.getByTestId('affinity-all-sized')).toBeVisible();
  });
});

it('shows the sorting style a game will start with while in setup', async () => {
  render(AffinityControls, {
    phase: 'setup',
    plans: [story('a', 'Login page', '')],
    points: ['1', '2'],
    turn: { style: 'turns', userId: '', allPassed: false },
    sendSocketEvent: vi.fn(),
  });

  await expect.element(page.getByRole('radio', { name: 'Turn taking' })).toBeChecked();
});
