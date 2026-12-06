import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import MoveStoryModal from './MoveStoryModal.svelte';
import type { StoryboardGoal, StoryboardStory } from '../../types/storyboard';

const story = (id: string) => ({ id, name: `Story ${id}` }) as StoryboardStory;
const goals = [
  {
    id: 'g1',
    name: 'Sign up',
    columns: [
      { id: 'c1', name: 'Start', stories: [story('s1'), story('s2')] },
      { id: 'c2', name: '', stories: [] },
    ],
  },
  { id: 'g2', name: 'Checkout', columns: [{ id: 'c3', name: 'Pay', stories: [story('s3'), story('s4')] }] },
] as unknown as StoryboardGoal[];

function renderModal() {
  const sendSocketEvent = vi.fn();
  const closeModal = vi.fn();
  render(MoveStoryModal, {
    goals,
    story: goals[0].columns[0].stories[0],
    goalId: 'g1',
    columnId: 'c1',
    sendSocketEvent,
    closeModal,
  });
  return { sendSocketEvent, closeModal };
}

describe('MoveStoryModal', () => {
  it('starts at the story, and moves it to the bottom of another column of its goal', async () => {
    const { sendSocketEvent, closeModal } = renderModal();
    await expect.element(page.getByTestId('move-goal')).toHaveValue('g1');
    await expect.element(page.getByText('Story s1')).toBeVisible();

    await userEvent.selectOptions(page.getByTestId('move-column'), 'c2');
    await userEvent.click(page.getByTestId('move-story-submit'));

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'move_story',
      JSON.stringify({ storyId: 's1', goalId: 'g1', columnId: 'c2', placeBefore: '' }),
    );
    expect(closeModal).toHaveBeenCalledOnce();
  });

  it('moves the story to the top of a column of another goal, in front of the first story', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.selectOptions(page.getByTestId('move-goal'), 'g2');
    await expect.element(page.getByTestId('move-column')).toHaveValue('c3');
    await userEvent.selectOptions(page.getByTestId('move-position'), 'top');
    await userEvent.click(page.getByTestId('move-story-submit'));

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'move_story',
      JSON.stringify({ storyId: 's1', goalId: 'g2', columnId: 'c3', placeBefore: 's3' }),
    );
  });

  it('puts the story at the top of its own column in front of the story that is first after it', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.selectOptions(page.getByTestId('move-position'), 'top');
    await userEvent.click(page.getByTestId('move-story-submit'));

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'move_story',
      JSON.stringify({ storyId: 's1', goalId: 'g1', columnId: 'c1', placeBefore: 's2' }),
    );
  });

  it('names the columns that have no name', async () => {
    renderModal();

    await expect.element(page.getByRole('option', { name: 'Column 2' })).toBeInTheDocument();
  });
});
