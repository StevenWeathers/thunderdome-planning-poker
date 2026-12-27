import { describe, expect, test, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Feedback from './Feedback.svelte';
import type { SprintReviewFeedback } from '../../types/sprintreview';

const entry = (id: string, itemId: string, userId: string, content: string): SprintReviewFeedback => ({
  id,
  itemId,
  userId,
  userName: userId,
  content,
  reactions: [],
  createdDate: '2026-12-27T00:00:00Z',
});

const feedback = [entry('one', 'item', 'ana', 'Love it'), entry('two', '', 'lee', 'Great sprint')];

function show(props: Partial<{ userId: string; facilitator: boolean; readOnly: boolean }> = {}) {
  const send = vi.fn(() => true);
  render(Feedback, {
    title: 'Feedback on this item',
    itemId: 'item',
    feedback,
    userId: 'ana',
    facilitator: false,
    readOnly: false,
    send,
    ...props,
  });

  return send;
}

describe('Sprint Review feedback', () => {
  test('lists the feedback of its item with who gave it', async () => {
    show();

    await expect.element(page.getByText('Love it')).toBeVisible();
    await expect.element(page.getByText('Great sprint')).not.toBeInTheDocument();
  });

  test('sends what was typed for the item', async () => {
    const send = show();

    await page.getByRole('textbox', { name: 'Feedback on this item' }).fill('Ship it');
    await page.getByRole('button', { name: 'Add feedback' }).click();

    expect(send).toHaveBeenCalledWith('feedback_add', { itemId: 'item', content: 'Ship it' });
  });

  test('only authors and facilitators can delete', async () => {
    show({ userId: 'lee' });

    await expect.element(page.getByRole('button', { name: 'Delete' })).not.toBeInTheDocument();
  });

  test('a facilitator can delete but not edit what others wrote', async () => {
    const send = show({ userId: 'lee', facilitator: true });

    await expect.element(page.getByRole('button', { name: 'Edit' })).not.toBeInTheDocument();
    await page.getByRole('button', { name: 'Delete' }).click();

    expect(send).toHaveBeenCalledWith('feedback_delete', { feedbackId: 'one' });
  });

  test('is read only once the review is completed', async () => {
    show({ readOnly: true, facilitator: true });

    await expect.element(page.getByText('Love it')).toBeVisible();
    await expect.element(page.getByRole('textbox')).not.toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Delete' })).not.toBeInTheDocument();
  });
});
