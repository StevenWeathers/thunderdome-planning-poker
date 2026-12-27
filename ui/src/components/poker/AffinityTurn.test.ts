import { describe, it, expect, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import AffinityTurn from './AffinityTurn.svelte';

const users = [
  { id: 'alice', name: 'Alice' },
  { id: 'bob', name: 'Bob' },
] as any;
const props = (overrides = {}) => ({
  turn: { style: 'turns' as const, userId: 'alice', allPassed: false },
  users,
  userId: 'bob',
  isFacilitator: false,
  sendSocketEvent: vi.fn(),
  ...overrides,
});

describe('AffinityTurn', () => {
  it('says whose turn it is to those waiting', async () => {
    render(AffinityTurn, props());

    await expect.element(page.getByTestId('affinity-turn')).toHaveTextContent("Alice's turn");
    await expect.element(page.getByTestId('affinity-pass')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('affinity-skip')).not.toBeInTheDocument();
  });

  it('lets the person on turn pass', async () => {
    const sendSocketEvent = vi.fn();
    render(AffinityTurn, props({ userId: 'alice', sendSocketEvent }));

    await expect.element(page.getByTestId('affinity-turn')).toHaveTextContent('Your turn');
    await page.getByTestId('affinity-pass').click();
    expect(sendSocketEvent).toHaveBeenCalledWith('affinity_pass', '');
  });

  it('lets the facilitator skip whoever is on turn', async () => {
    const sendSocketEvent = vi.fn();
    render(AffinityTurn, props({ isFacilitator: true, sendSocketEvent }));

    await page.getByTestId('affinity-skip').click();
    expect(sendSocketEvent).toHaveBeenCalledWith('affinity_skip', '{"userId":"alice"}');
  });

  it('says so when nobody can take a turn', async () => {
    render(AffinityTurn, props({ turn: { style: 'turns', userId: '', allPassed: false }, isFacilitator: true }));

    await expect.element(page.getByTestId('affinity-turn')).toHaveTextContent('Nobody can take a turn');
    await expect.element(page.getByTestId('affinity-skip')).not.toBeInTheDocument();
  });
});
