import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import Comments from './Comments.svelte';

const baseUser = {
  id: 'user-1',
  name: 'Alex Doe',
  createdDate: '2024-01-01T00:00:00.000Z',
  updatedDate: '2024-01-01T00:00:00.000Z',
  lastActive: '2024-01-01T00:00:00.000Z',
  locale: 'en',
  rank: 'warrior',
  subscribed: true,
};

const at = new Date(Date.now() - 5 * 60 * 1000).toISOString();
const comment = (id: string, userId: string, text: string, extra: Record<string, unknown> = {}) => ({
  id,
  checkin_id: 'checkin-1',
  user_id: userId,
  comment: `<p>${text}</p>`,
  created_date: at,
  updated_date: at,
  parent_id: null,
  reactions: [],
  ...extra,
});

const baseComments = [
  comment('comment-1', 'user-1', 'First comment'),
  comment('comment-2', 'user-2', 'Second comment'),
];

const baseUserMap = new Map([
  ['user-1', { id: 'user-1', name: 'Alex Doe' }],
  ['user-2', { id: 'user-2', name: 'Sam Sage' }],
]);

const setup = (overrides?: { comments?: ReturnType<typeof comment>[]; userId?: string; isAdmin?: boolean }) => {
  const { comments = baseComments, userId = 'user-1', isAdmin = false } = overrides || {};
  const handleCreate = vi.fn();
  const handleEdit = vi.fn();
  const handleDelete = vi.fn();
  const handleReaction = vi.fn();

  user.create({
    ...baseUser,
    id: userId,
  });

  return {
    handleCreate,
    handleEdit,
    handleDelete,
    handleReaction,
    ...render(Comments, {
      checkin: { id: 'checkin-1', comments },
      userMap: baseUserMap,
      isAdmin,
      handleCreate,
      handleEdit,
      handleDelete,
      handleReaction,
    }),
  };
};

const open = async (container: HTMLElement) => {
  await (container.querySelector('[data-testid="checkin-comments-toggle"]') as HTMLButtonElement).click();
};

describe('Comments component', () => {
  it('should render the toggle button with comment count', () => {
    const { container } = setup({ comments: [baseComments[0]] });

    const toggleButton = container.querySelector('[data-testid="checkin-comments-toggle"]') as HTMLButtonElement;
    expect(toggleButton).toBeTruthy();
    expect(toggleButton.textContent).toMatch(/1\s+comment/i);
  });

  it('should open and close the comments modal', async () => {
    const { container } = setup({ comments: [baseComments[0]] });

    expect(container.querySelector('[role="dialog"]')).toBeNull();

    await open(container);

    expect(page.getByRole('dialog', { name: 'Check-in Comments' })).toBeTruthy();

    await page.getByRole('button', { name: 'Close modal' }).click();

    expect(container.querySelector('[role="dialog"]')).toBeNull();
  });

  it('should show empty state when there are no comments', async () => {
    const { container } = setup({ comments: [] });

    await open(container);

    await expect.element(page.getByText('Be the first to share your thoughts on this check-in.')).toBeVisible();
  });

  it('should render comment items when comments exist', async () => {
    const { container } = setup();

    await open(container);

    expect(container.ownerDocument.querySelectorAll('[data-commentid]')).toHaveLength(2);
    await expect.element(page.getByText('First comment')).toBeVisible();
  });

  it('shows replies in the thread under the comment they answer', async () => {
    const { container } = setup({
      comments: [baseComments[0], comment('comment-3', 'user-2', 'An answer', { parent_id: 'comment-1' })],
    });

    await open(container);

    const thread = page.getByTestId('comment-thread');
    await expect.element(thread.getByTestId('comment-replies').getByText('An answer')).toBeVisible();
    // a reply can't be replied to, threads go one level deep
    expect(page.getByTestId('comment-reply').elements()).toHaveLength(1);
  });

  it('posts a new comment from the rich text editor', async () => {
    const { container, handleCreate } = setup();

    await open(container);
    await userEvent.click(page.getByTestId('comment-add'));
    await userEvent.click(page.getByRole('textbox'));
    await userEvent.keyboard('New check-in comment');
    await userEvent.click(page.getByTestId('comment-submit'));

    expect(handleCreate).toHaveBeenCalledTimes(1);
    expect(handleCreate).toHaveBeenCalledWith('checkin-1', {
      comment: expect.stringContaining('New check-in comment'),
      parentId: undefined,
    });
  });

  it('posts a reply with the comment it answers', async () => {
    const { container, handleCreate } = setup();

    await open(container);
    await userEvent.click(page.getByTestId('comment-reply').first());
    await userEvent.click(page.getByTestId('comment-replies').getByRole('textbox'));
    await userEvent.keyboard('Agreed');
    await userEvent.click(page.getByTestId('comment-replies').getByTestId('comment-submit'));

    expect(handleCreate).toHaveBeenCalledWith('checkin-1', {
      comment: expect.stringContaining('Agreed'),
      parentId: 'comment-1',
    });
  });

  it('edits only the comment the user wrote', async () => {
    const { container } = setup();

    await open(container);

    // the first comment is the user's own, the second is not
    expect(page.getByRole('button', { name: 'Edit' }).elements()).toHaveLength(1);
  });

  it('lets an admin remove a comment they did not write, after confirming', async () => {
    const { container, handleDelete } = setup({ isAdmin: true });

    await open(container);
    expect(page.getByRole('button', { name: 'Delete' }).elements()).toHaveLength(2);

    await userEvent.click(page.getByRole('button', { name: 'Delete' }).nth(1));
    await userEvent.click(page.getByRole('button', { name: 'Delete', exact: true }).last());

    expect(handleDelete).toHaveBeenCalledWith('checkin-1', 'comment-2');
  });

  it('adds a reaction to a comment', async () => {
    const { container, handleReaction } = setup({ comments: [baseComments[1]] });

    await open(container);
    await userEvent.click(page.getByTestId('comment-reaction-picker-toggle'));
    await userEvent.click(page.getByTestId('reaction-picker-option-rocket'));

    expect(handleReaction).toHaveBeenCalledWith(
      'checkin-1',
      'comment-2',
      expect.objectContaining({ value: '🚀', currentUserReactionId: undefined }),
    );
  });

  it('takes back the reaction the user made', async () => {
    const { container, handleReaction } = setup({
      comments: [
        comment('comment-2', 'user-2', 'Second comment', {
          reactions: [
            { id: 'r1', comment_id: 'comment-2', user_id: 'user-1', reaction: '🚀', created_date: at },
            { id: 'r2', comment_id: 'comment-2', user_id: 'user-2', reaction: '🚀', created_date: at },
          ],
        }),
      ],
    });

    await open(container);
    await expect.element(page.getByTestId('reaction-rocket')).toHaveTextContent('2');
    await userEvent.click(page.getByTestId('reaction-rocket'));

    expect(handleReaction).toHaveBeenCalledWith(
      'checkin-1',
      'comment-2',
      expect.objectContaining({ currentUserReactionId: 'r1' }),
    );
  });
});
