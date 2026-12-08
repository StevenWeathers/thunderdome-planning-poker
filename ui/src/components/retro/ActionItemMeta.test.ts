import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ActionItemMeta from './ActionItemMeta.svelte';
import { today } from './actionDueDate';

const action = (overrides: object = {}) => ({
  id: 'a1',
  retroId: 'r1',
  content: 'Fix deploys',
  completed: false,
  assignees: [],
  comments: [],
  ...overrides,
});

const daysFromToday = (days: number) => {
  const date = new Date();
  date.setDate(date.getDate() + days);

  return today(date);
};

describe('ActionItemMeta component', () => {
  it('shows nothing for an action with no details and no comments to open', async () => {
    render(ActionItemMeta, { action: action() });

    await expect.element(page.getByTestId('action-due-date')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('action-group')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('action-comments')).not.toBeInTheDocument();
  });

  it('shows the due date without a warning while it is not past', async () => {
    render(ActionItemMeta, { action: action({ dueDate: daysFromToday(3) }) });

    await expect.element(page.getByTestId('action-due-date')).toHaveTextContent('Due');
    await expect.element(page.getByText('Overdue')).not.toBeInTheDocument();
  });

  it('marks an open action as overdue once its day has passed', async () => {
    render(ActionItemMeta, { action: action({ dueDate: daysFromToday(-2) }) });

    await expect.element(page.getByText('Overdue')).toBeInTheDocument();
  });

  it('does not mark a finished action as overdue', async () => {
    render(ActionItemMeta, { action: action({ dueDate: daysFromToday(-2), completed: true }) });

    await expect.element(page.getByTestId('action-due-date')).toBeInTheDocument();
    await expect.element(page.getByText('Overdue')).not.toBeInTheDocument();
  });

  it('names the group the action came out of', async () => {
    render(ActionItemMeta, { action: action({ groupId: 'g1', groupName: 'Slow CI' }) });

    await expect.element(page.getByTestId('action-group')).toHaveTextContent('Slow CI');
  });

  it('shows a group nobody named as Group', async () => {
    render(ActionItemMeta, { action: action({ groupId: 'g1', groupName: '' }) });

    await expect.element(page.getByTestId('action-group')).toHaveTextContent('Group');
  });

  it('counts the comments and opens them', async () => {
    const onComments = vi.fn();
    render(ActionItemMeta, {
      action: action({
        comments: [
          { id: 'c1', comment: 'one' },
          { id: 'c2', comment: 'two' },
        ],
      }),
      onComments,
    });

    const button = page.getByRole('button', { name: 'Action Comments (2)' });
    await expect.element(button).toHaveTextContent('2');
    await button.click();

    expect(onComments).toHaveBeenCalledOnce();
  });
});
