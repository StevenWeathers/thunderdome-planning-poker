import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import ItemComments from './ItemComments.svelte';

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

const baseUsers = [
  {
    id: 'user-1',
    name: 'Alex Doe',
    avatar: '',
    gravatarHash: '',
    active: true,
  },
  {
    id: 'user-2',
    name: 'Sam Sage',
    avatar: '',
    gravatarHash: '',
    active: true,
  },
];

const baseComments = [
  {
    id: 'comment-1',
    user_id: 'user-1',
    retro_id: 'retro-1',
    comment: 'First comment',
    created_date: new Date(Date.now() - 5 * 60 * 1000).toISOString(),
    updated_date: new Date(Date.now() - 5 * 60 * 1000).toISOString(),
  },
  {
    id: 'comment-2',
    user_id: 'user-2',
    retro_id: 'retro-1',
    comment: 'Second comment',
    created_date: new Date(Date.now() - 2 * 60 * 1000).toISOString(),
    updated_date: new Date(Date.now() - 2 * 60 * 1000).toISOString(),
  },
];

const setup = (overrides?: {
  item?: {
    id: string;
    comments: typeof baseComments;
    completed: boolean;
    content: string;
    assignees: typeof baseUsers;
    retroId: string;
  };
  users?: typeof baseUsers;
  sendSocketEvent?: (event: string, value: any) => void;
}) => {
  const {
    item = {
      id: 'item-1',
      comments: baseComments,
      completed: false,
      content: 'Test Action Item',
      assignees: baseUsers,
      retroId: 'retro-1',
    },
    users = baseUsers,

    sendSocketEvent = vi.fn(),
  } = overrides || {};

  user.create({
    ...baseUser,
    id: baseUser.id,
  });

  return {
    sendSocketEvent,
    ...render(ItemComments, {
      item,
      users,
      sendSocketEvent,
    }),
  };
};

describe('ItemComments component', () => {
  it('should render the modal and comments header', () => {
    setup();

    const modal = page.getByRole('dialog');
    expect(modal).toBeTruthy();

    const header = page.getByText(/2\s+comments/i);
    expect(header).toBeTruthy();
  });

  it('should show empty state when there are no comments', () => {
    setup({
      item: {
        id: 'item-1',
        comments: [],
        completed: false,
        content: 'Test Action Item',
        assignees: baseUsers,
        retroId: 'retro-1',
      },
    });

    const emptyState = page.getByText('Be the first to share your thoughts on this retro feedback item.');
    expect(emptyState).toBeTruthy();
  });

  it('should render comment items when comments exist', () => {
    const { container } = setup();

    const commentItems = container.querySelectorAll('[data-commentid]');
    expect(commentItems.length).toBe(2);
  });

  it('should submit comment and send socket event', async () => {
    const sendSocketEvent = vi.fn();
    setup({ sendSocketEvent });

    await userEvent.click(page.getByRole('textbox', { name: 'Write a comment...' }));
    await userEvent.keyboard('New retro comment');
    await page.getByRole('button', { name: 'Post Comment' }).click();

    expect(sendSocketEvent).toHaveBeenCalledTimes(1);
    const [event, value] = sendSocketEvent.mock.calls[0];
    expect(event).toBe('item_comment_add');
    const sent = JSON.parse(value);
    expect(sent.item_id).toBe('item-1');
    expect(sent.comment).toContain('New retro comment');
    expect(sent.comment).toMatch(/^<p>/);
  });

  it("should only offer actions on the current user's own comments", () => {
    const { container } = setup();

    expect(container.querySelectorAll('button[aria-label="Comment actions"]').length).toBe(1);
    expect(container.querySelector('[data-commentid="comment-1"] button[aria-label="Comment actions"]')).not.toBeNull();
  });

  it('should send edit socket event from comment actions', async () => {
    const sendSocketEvent = vi.fn();
    const { container } = setup({ sendSocketEvent });

    const actionsButtons = container.querySelectorAll('button[aria-label="Comment actions"]');
    await (actionsButtons[0] as HTMLButtonElement).click();

    const editButton = page.getByRole('button', { name: /edit/i });
    await editButton.click();

    await userEvent.click(page.getByRole('textbox', { name: 'Update Comment' }));
    await userEvent.keyboard('{Control>}a{/Control}Updated comment');
    await page.getByRole('button', { name: 'Update Comment' }).click();

    expect(sendSocketEvent).toHaveBeenCalledTimes(1);
    const sent = JSON.parse(sendSocketEvent.mock.calls[0][1]);
    expect(sendSocketEvent.mock.calls[0][0]).toBe('item_comment_edit');
    expect(sent.comment_id).toBe('comment-1');
    expect(sent.comment).toContain('Updated comment');
    expect(sent.comment).not.toContain('First comment');
  });

  it('should send add reaction socket event for a new reaction', async () => {
    const sendSocketEvent = vi.fn();
    setup({ sendSocketEvent });

    await userEvent.click(page.getByTestId('comment-reaction-picker-toggle').first());
    await userEvent.click(page.getByTestId('reaction-picker-option-thumbsdown').first());

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'item_comment_reaction_add',
      JSON.stringify({
        comment_id: 'comment-1',
        reaction: '👎',
      }),
    );
  });

  it('should show reaction counts and send delete socket event for the current user reaction', async () => {
    const sendSocketEvent = vi.fn();
    const reaction = (id: string, userId: string) => ({
      id,
      comment_id: 'comment-1',
      user_id: userId,
      reaction: '🚀',
      created_date: '2024-01-01T00:00:00.000Z',
      updated_date: '2024-01-01T00:00:00.000Z',
    });
    setup({
      sendSocketEvent,
      item: {
        id: 'item-1',
        comments: [
          { ...baseComments[0], reactions: [reaction('reaction-1', 'user-2'), reaction('reaction-2', 'user-1')] },
        ],
        completed: false,
        content: 'Test Action Item',
        assignees: baseUsers,
        retroId: 'retro-1',
      },
    });

    const rocketReaction = page.getByTestId('reaction-rocket');
    expect(rocketReaction).toHaveTextContent('🚀 2');

    await userEvent.click(rocketReaction);

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'item_comment_reaction_delete',
      JSON.stringify({
        reaction_id: 'reaction-2',
      }),
    );
  });

  it('should send delete socket event from comment actions', async () => {
    const sendSocketEvent = vi.fn();
    const { container } = setup({ sendSocketEvent });

    const actionsButtons = container.querySelectorAll('button[aria-label="Comment actions"]');
    await (actionsButtons[0] as HTMLButtonElement).click();

    const deleteButton = page.getByRole('button', { name: /delete/i });
    await deleteButton.click();

    const confirmButton = page.getByTestId('confirm-confirm');
    await confirmButton.click();

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'item_comment_delete',
      JSON.stringify({
        comment_id: 'comment-1',
      }),
    );
  });
});
