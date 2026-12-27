import { describe, expect, test, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Feedback from './Feedback.svelte';
import { user } from '../../stores';
import type { SprintReviewFeedback } from '../../types/sprintreview';

const entry = (id: string, itemId: string, userId: string, content: string, parentId = ''): SprintReviewFeedback => ({
  id,
  itemId,
  parentId,
  userId,
  userName: userId,
  content,
  reactions: [],
  createdDate: '2026-12-27T00:00:00Z',
  updatedDate: '2026-12-27T00:00:00Z',
});

const feedback = [
  entry('one', 'item', 'ana', '<p>Love <strong>it</strong></p>'),
  entry('two', '', 'lee', '<p>Great sprint</p>'),
  entry('three', 'item', 'lee', '<p>Agreed</p>', 'one'),
];

function show(props: Partial<{ userId: string; facilitator: boolean; readOnly: boolean }> = {}) {
  const { userId = 'ana', ...rest } = props;
  user.create({ id: userId, name: userId, rank: 'REGISTERED' });
  const send = vi.fn(() => true);
  render(Feedback, {
    title: 'Feedback on this item',
    itemId: 'item',
    feedback,
    facilitator: false,
    readOnly: false,
    send,
    ...rest,
  });

  return send;
}

describe('Sprint Review feedback', () => {
  test('threads the formatted feedback of its item', async () => {
    show();

    await expect.element(page.getByText('it', { exact: true })).toBeVisible();
    await expect.element(page.getByTestId('comment-replies').getByText('Agreed')).toBeVisible();
    await expect.element(page.getByText('Great sprint')).not.toBeInTheDocument();
  });

  test('others can reply but not edit or delete', async () => {
    show({ userId: 'kim' });

    await expect.element(page.getByRole('button', { name: 'Reply', exact: true })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Edit' })).not.toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Delete' })).not.toBeInTheDocument();
  });

  test('a facilitator can delete what others wrote', async () => {
    const send = show({ userId: 'kim', facilitator: true });

    await page.getByRole('button', { name: 'Delete' }).first().click();
    await page.getByRole('dialog').getByRole('button', { name: 'Delete' }).click();

    expect(send).toHaveBeenCalledWith('feedback_delete', { feedbackId: 'one' });
  });

  test('is read only once the review is completed', async () => {
    show({ readOnly: true, facilitator: true });

    await expect.element(page.getByText('Agreed')).toBeVisible();
    await expect.element(page.getByTestId('comment-add')).not.toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Reply', exact: true })).not.toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Delete' })).not.toBeInTheDocument();
  });
});
