import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import ItemComments from './ItemComments.svelte';
import { commentModeratorKey } from './commentModerator';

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
  moderatesComments?: boolean;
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
    moderatesComments = false,
  } = overrides || {};

  user.create({
    ...baseUser,
    id: baseUser.id,
  });

  return {
    sendSocketEvent,
    ...render(ItemComments, {
      context: new Map([[commentModeratorKey, () => moderatesComments]]),
      props: {
        item,
        users,
        sendSocketEvent,
      },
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

    await userEvent.click(page.getByTestId('comment-add'));
    await userEvent.click(page.getByRole('textbox'));
    await userEvent.keyboard('New retro comment');
    await userEvent.click(page.getByTestId('comment-submit'));

    expect(sendSocketEvent).toHaveBeenCalledTimes(1);
    const [event, value] = sendSocketEvent.mock.calls[0];
    expect(event).toBe('item_comment_add');
    const sent = JSON.parse(value);
    expect(sent.item_id).toBe('item-1');
    expect(sent.comment).toContain('New retro comment');
    expect(sent.comment).toMatch(/^<p>/);
  });

  it('should reply under a comment and send its parent with the socket event', async () => {
    const sendSocketEvent = vi.fn();
    setup({ sendSocketEvent });

    await userEvent.click(page.getByTestId('comment-reply').first());
    await userEvent.click(page.getByTestId('comment-replies').getByRole('textbox'));
    await userEvent.keyboard('Agreed');
    await userEvent.click(page.getByTestId('comment-replies').getByTestId('comment-submit'));

    expect(sendSocketEvent).toHaveBeenCalledTimes(1);
    const sent = JSON.parse(sendSocketEvent.mock.calls[0][1]);
    expect(sendSocketEvent.mock.calls[0][0]).toBe('item_comment_add');
    expect(sent.parent_id).toBe('comment-1');
    expect(sent.comment).toContain('Agreed');
  });

  it('should show a reply in the thread of its comment', async () => {
    setup({
      item: {
        id: 'item-1',
        comments: [
          baseComments[0],
          { ...baseComments[1], id: 'comment-3', parent_id: 'comment-1', comment: 'An answer' },
        ],
        completed: false,
        content: 'Test Action Item',
        assignees: baseUsers,
        retroId: 'retro-1',
      },
    });

    await expect.element(page.getByTestId('comment-replies').getByText('An answer')).toBeVisible();
    expect(page.getByTestId('comment-thread').elements()).toHaveLength(1);
  });

  it("should only offer actions on the current user's own comments", () => {
    setup();

    expect(page.getByRole('button', { name: 'Edit' }).elements()).toHaveLength(1);
    expect(page.getByRole('button', { name: 'Delete' }).elements()).toHaveLength(1);
  });

  it("should offer actions on everyone's comments to one who moderates them", () => {
    setup({ moderatesComments: true });

    expect(page.getByRole('button', { name: 'Edit' }).elements()).toHaveLength(2);
    expect(page.getByRole('button', { name: 'Delete' }).elements()).toHaveLength(2);
  });

  it('should send edit socket event from comment actions', async () => {
    const sendSocketEvent = vi.fn();
    setup({ sendSocketEvent });

    await userEvent.click(page.getByRole('button', { name: 'Edit' }));
    await userEvent.click(page.getByRole('textbox'));
    await userEvent.keyboard('{Control>}a{/Control}Updated comment');
    await userEvent.click(page.getByTestId('comment-submit'));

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
    setup({ sendSocketEvent });

    await userEvent.click(page.getByRole('button', { name: 'Delete' }));
    await userEvent.click(page.getByRole('button', { name: 'Delete', exact: true }).last());

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'item_comment_delete',
      JSON.stringify({
        comment_id: 'comment-1',
      }),
    );
  });
});
