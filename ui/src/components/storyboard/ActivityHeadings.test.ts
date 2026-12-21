import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ActivityHeadings from './ActivityHeadings.svelte';

const column = (id: string, activity_id: string | null = null) => ({ id, activity_id });
const goal = {
  id: 'goal-1',
  activities: [{ id: 'buy', name: 'Buy things' }],
  columns: [column('a'), column('b', 'buy'), column('c', 'buy'), column('d')],
} as any;

function renderHeadings() {
  const sendSocketEvent = vi.fn();
  render(ActivityHeadings, { goal, widthOf: () => '10rem', sendSocketEvent });

  return sendSocketEvent;
}

describe('ActivityHeadings', () => {
  it('heads the columns of an activity once', async () => {
    renderHeadings();

    await expect.element(page.getByTestId('activity-name')).toHaveTextContent('Buy things');
    expect(page.getByTestId('activity-heading').elements()).toHaveLength(1);
  });

  it('moves and removes an activity', async () => {
    const send = renderHeadings();

    await page.getByTestId('activity-move-earlier').click();
    expect(send).toHaveBeenLastCalledWith('move_activity', JSON.stringify({ activityId: 'buy', placeBefore: 'a' }));
    await page.getByTestId('activity-move-later').click();
    expect(send).toHaveBeenLastCalledWith('move_activity', JSON.stringify({ activityId: 'buy', placeBefore: '' }));
    await page.getByTestId('activity-remove').click();
    expect(send).toHaveBeenLastCalledWith('delete_activity', 'buy');
  });

  it('renames an activity', async () => {
    const send = renderHeadings();

    await page.getByTestId('activity-rename').click();
    await userEvent.fill(page.getByLabelText('Activity name'), '  Pay  ');
    await page.getByRole('button', { name: 'Save' }).click();

    expect(send).toHaveBeenLastCalledWith('revise_activity', JSON.stringify({ activityId: 'buy', name: 'Pay' }));
  });
});
