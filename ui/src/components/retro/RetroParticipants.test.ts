import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import RetroParticipants from './RetroParticipants.svelte';

const signIn = (id = 'user-1') => user.create({ id, name: 'Alex Doe', rank: 'warrior', locale: 'en' } as any);

const people = (count = 2) =>
  Array.from({ length: count }, (_, i) => ({ id: `user-${i + 1}`, name: `Person ${i + 1}`, active: true }));

const toggle = () => page.getByTestId('retro-participants-toggle');

describe('RetroParticipants', () => {
  it('lists only those present once opened, and closes on Escape', async () => {
    signIn();
    render(RetroParticipants, { users: [...people(2), { id: 'gone', name: 'Gone', active: false }] });

    expect(page.getByTestId('retro-participants').elements()).toHaveLength(0);
    await toggle().click();
    expect(page.getByTestId('retro-participant').elements()).toHaveLength(2);

    await userEvent.keyboard('{Escape}');
    expect(page.getByTestId('retro-participants').elements()).toHaveLength(0);
  });

  it('counts those there is no room to picture', async () => {
    signIn();
    render(RetroParticipants, { users: people(8) });

    await expect.element(toggle()).toHaveTextContent('+3');
  });

  it('lets a facilitator make and remove facilitators', async () => {
    signIn();
    const add = vi.fn();
    const remove = vi.fn();
    render(RetroParticipants, {
      users: people(2),
      facilitators: ['user-1'],
      handleAddFacilitator: (id: string) => () => add(id),
      handleRemoveFacilitator: (id: string) => () => remove(id),
    });

    await toggle().click();
    await page.getByRole('button', { name: 'Make Facilitator' }).click();
    await page.getByRole('button', { name: 'Remove' }).click();

    expect(add).toHaveBeenCalledWith('user-2');
    expect(remove).toHaveBeenCalledWith('user-1');
  });

  it('offers no facilitator actions to others', async () => {
    signIn('user-2');
    render(RetroParticipants, { users: people(2), facilitators: ['user-1'] });

    await toggle().click();

    expect(page.getByRole('button', { name: 'Make Facilitator' }).elements()).toHaveLength(0);
  });

  it('marks ready from the bar without opening the list', async () => {
    signIn();
    const ready = vi.fn();
    render(RetroParticipants, {
      users: people(3),
      phase: 'brainstorm',
      readyUsers: ['user-2'],
      handleUserReady: (id: string) => () => ready(id),
    });

    await expect.element(page.getByTestId('retro-ready-count')).toHaveTextContent('1 of 3 ready');
    expect(page.getByTestId('retro-participant-done').elements()).toHaveLength(1);
    await page.getByTestId('retro-ready').click();

    expect(ready).toHaveBeenCalledWith('user-1');
  });

  it('offers viewers no ready button', () => {
    signIn();
    render(RetroParticipants, { users: people(2), phase: 'brainstorm', viewOnly: true });

    expect(page.getByTestId('retro-ready').elements()).toHaveLength(0);
  });

  const groups = (count: number) => Array.from({ length: count }, (_, i) => ({ groupId: `group-${i}` }));

  it('shows how many have finished voting and the votes each has left', async () => {
    signIn();
    render(RetroParticipants, {
      users: people(2),
      items: groups(3),
      phase: 'vote',
      maxVotes: 3,
      votes: [{ userId: 'user-1', count: 3 }],
    });

    await expect.element(page.getByTestId('retro-voted-count')).toHaveTextContent('1 of 2 done voting');
    await toggle().click();

    await expect.element(page.getByText('All votes in')).toBeVisible();
    await expect.element(page.getByText('3 votes left')).toBeVisible();
  });

  it('counts someone as done once there is nothing left to vote on', async () => {
    signIn();
    render(RetroParticipants, {
      users: people(2),
      items: groups(2),
      phase: 'vote',
      maxVotes: 3,
      votes: [
        { userId: 'user-1', count: 1 },
        { userId: 'user-1', count: 1 },
      ],
    });

    await expect.element(page.getByTestId('retro-voted-count')).toHaveTextContent('1 of 2 done voting');
    await toggle().click();
    await expect.element(page.getByText('2 votes left')).toBeVisible();
  });
});
