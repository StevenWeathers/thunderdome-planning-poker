import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import TransferStories from './TransferStories.svelte';

const targets = [
  { id: 'sb1', name: 'This one', goals: [{ id: 'g1', name: 'Goal 1', columns: [{ id: 'c1', name: 'Column 1' }] }] },
  {
    id: 'sb2',
    name: 'Another',
    goals: [
      {
        id: 'g2',
        name: 'Goal 2',
        columns: [
          { id: 'c2', name: 'Column 2' },
          { id: 'c3', name: 'Column 3' },
        ],
      },
      { id: 'g3', name: 'Empty goal', columns: [] },
    ],
  },
];

function setup(list: unknown = targets, post: () => Promise<unknown> = () => Promise.resolve({})) {
  const xfetch = vi.fn((url: string) =>
    url.endsWith('/transfer-targets') ? Promise.resolve({ json: () => Promise.resolve({ data: list }) }) : post(),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const closeModal = vi.fn();
  const onTransferred = vi.fn();
  render(TransferStories, {
    storyboardId: 'sb1',
    storyIds: ['s1', 's2'],
    xfetch,
    notifications,
    closeModal,
    onTransferred,
  });

  return { xfetch, notifications, closeModal, onTransferred };
}

describe('TransferStories', () => {
  it('starts with the first place of the first storyboard', async () => {
    setup();

    await expect.element(page.getByTestId('transfer-board')).toHaveValue('sb1');
    await expect.element(page.getByTestId('transfer-goal')).toHaveValue('g1');
    await expect.element(page.getByTestId('transfer-column')).toHaveValue('c1');
  });

  it('copies the stories to the place chosen', async () => {
    const { xfetch, notifications, closeModal, onTransferred } = setup();
    await expect.element(page.getByTestId('transfer-board')).toHaveValue('sb1');

    await userEvent.selectOptions(page.getByTestId('transfer-board'), 'sb2');
    await expect.element(page.getByTestId('transfer-column')).toHaveValue('c2');
    await userEvent.selectOptions(page.getByTestId('transfer-column'), 'c3');
    await userEvent.click(page.getByTestId('transfer-run'));

    await vi.waitFor(() => expect(closeModal).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith('/api/storyboards/sb1/stories/transfer', {
      method: 'POST',
      body: { targetStoryboardId: 'sb2', goalId: 'g2', columnId: 'c3', storyIds: ['s1', 's2'], move: false },
    });
    expect(notifications.success).toHaveBeenCalledWith('The stories were copied.');
    expect(onTransferred).toHaveBeenCalledWith(false);
  });

  it('moves them, and not within the storyboard they are on', async () => {
    const { xfetch, notifications } = setup();
    await expect.element(page.getByTestId('transfer-board')).toHaveValue('sb1');

    await userEvent.click(page.getByTestId('transfer-move'));

    await expect.element(page.getByTestId('transfer-board')).toHaveValue('sb2');
    await expect.element(page.getByTestId('transfer-move-note')).toBeVisible();
    await userEvent.click(page.getByTestId('transfer-run'));
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('The stories were moved.'));
    expect(xfetch.mock.calls.at(-1)?.[1]).toMatchObject({ body: { targetStoryboardId: 'sb2', move: true } });
  });

  it('can not copy to a goal without a column', async () => {
    setup();
    await expect.element(page.getByTestId('transfer-board')).toHaveValue('sb1');

    await userEvent.selectOptions(page.getByTestId('transfer-board'), 'sb2');
    await userEvent.selectOptions(page.getByTestId('transfer-goal'), 'g3');

    await expect.element(page.getByTestId('transfer-no-place')).toBeVisible();
    await expect.element(page.getByTestId('transfer-run')).toBeDisabled();
  });

  it('says when there is nowhere to go', async () => {
    setup([]);

    await expect.element(page.getByTestId('transfer-none')).toBeVisible();
    await expect.element(page.getByTestId('transfer-run')).toBeDisabled();
  });

  it('says when it fails, and stays open', async () => {
    const { notifications, closeModal } = setup(targets, () => Promise.reject([new Error('no'), { status: 400 }]));
    await expect.element(page.getByTestId('transfer-column')).toHaveValue('c1');

    await userEvent.click(page.getByTestId('transfer-run'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('The stories could not be copied or moved.'),
    );
    expect(closeModal).not.toHaveBeenCalled();
  });
});
