import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import BetProgress from './BetProgress.svelte';

const lookups = {
  types: [],
  priorities: [],
  statuses: [
    { id: 'todo', category: 'todo' },
    { id: 'done', category: 'done' },
  ],
} as any;

const scope = (statusId: string, niceToHave = false) => ({ id: `${statusId}${niceToHave}`, statusId, niceToHave });

const open = (scopes: unknown[], startedAt?: string) => {
  const onDone = vi.fn();
  render(BetProgress, {
    pitch: { statusId: 'todo', pitch: { startedAt } } as any,
    scopes: scopes as any,
    lookups,
    weeks: 2,
    sprintEnd: '',
    onDone,
  });

  return onDone;
};

describe('BetProgress', () => {
  it('has not started before any work has', async () => {
    open([scope('todo')]);

    await expect.element(page.getByTestId('bet-time-left')).toHaveTextContent('Not started');
    expect(page.getByTestId('bet-done-offer').query()).toBeNull();
  });

  it('warns of running over', async () => {
    open([scope('todo')], '2020-01-06T12:00:00Z');

    await expect.element(page.getByTestId('bet-time-left')).toHaveTextContent('Over the appetite by');
  });

  it('offers to mark the pitch done once every must-have is, whatever the nice to haves', async () => {
    const onDone = open([scope('done'), scope('todo', true)]);

    await page.getByTestId('bet-mark-done').click();

    expect(onDone).toHaveBeenCalledWith('done');
  });
});
