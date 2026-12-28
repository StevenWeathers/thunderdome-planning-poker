import { describe, it, expect } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ParticipantsMenu from './ParticipantsMenu.svelte';

const people = (count: number) =>
  Array.from({ length: count }, (_, i) => ({ id: `user-${i + 1}`, name: `Person ${i + 1}`, active: true }));

const toggle = () => page.getByTestId('participants-toggle');

describe('ParticipantsMenu', () => {
  it('lists only those present once opened, and closes on Escape', async () => {
    render(ParticipantsMenu, { users: [...people(2), { id: 'gone', name: 'Gone', active: false }] });

    expect(page.getByTestId('participants').elements()).toHaveLength(0);
    await toggle().click();
    expect(page.getByTestId('participant').elements()).toHaveLength(2);

    await userEvent.keyboard('{Escape}');
    expect(page.getByTestId('participants').elements()).toHaveLength(0);
  });

  it('counts those there is no room to picture', async () => {
    render(ParticipantsMenu, { users: people(8) });

    await expect.element(toggle()).toHaveTextContent('+3');
  });
});
