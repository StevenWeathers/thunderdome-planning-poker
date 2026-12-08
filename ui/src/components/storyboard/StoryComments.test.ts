import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import StoryComments from './StoryComments.svelte';
import type { StoryboardStory } from '../../types/storyboard';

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

const people = [
  { id: 'user-1', name: 'Alex Doe' },
  { id: 'user-2', name: 'Sam Sage' },
];

const userMap = new Map(people.map(p => [p.id, { id: p.id, name: p.name }]));

const at = new Date(Date.now() - 5 * 60 * 1000).toISOString();
const comment = (id: string, text: string, extra: Record<string, unknown> = {}) => ({
  id,
  story_id: 'story-1',
  user_id: 'user-2',
  comment: `<p>${text}</p>`,
  created_date: at,
  updated_date: at,
  parent_id: null,
  reactions: [],
  ...extra,
});

function setup(comments = [comment('c1', 'Root'), comment('c2', 'Answer', { parent_id: 'c1' })], isAdmin = false) {
  user.create({ ...baseUser });
  const sendSocketEvent = vi.fn();
  render(StoryComments, {
    story: { id: 'story-1', comments } as unknown as StoryboardStory,
    userMap,
    people,
    isAdmin,
    sendSocketEvent,
  });

  return { sendSocketEvent };
}

describe('StoryComments', () => {
  it('shows replies in the thread under the comment they answer', async () => {
    setup();

    const thread = page.getByTestId('comment-thread');
    await expect.element(thread.getByText('Root')).toBeVisible();
    await expect.element(thread.getByTestId('comment-replies').getByText('Answer')).toBeVisible();
    // a reply can't be replied to, threads go one level deep
    expect(page.getByTestId('comment-reply').elements()).toHaveLength(1);
  });

  it('shows an empty state without comments', async () => {
    setup([]);

    await expect.element(page.getByText('Be the first to share your thoughts on this story.')).toBeVisible();
  });

  it('opens a reply editor under the comment', async () => {
    setup();

    await userEvent.click(page.getByTestId('comment-reply'));

    await expect.element(page.getByTestId('comment-replies').getByTestId('comment-editor')).toBeVisible();
    await userEvent.click(page.getByTestId('comment-replies').getByTestId('comment-cancel'));
    expect(page.getByTestId('comment-replies').getByTestId('comment-editor').elements()).toHaveLength(0);
  });

  it('posts a reply to the comment it answers', async () => {
    const { sendSocketEvent } = setup([comment('c1', 'Root')]);

    await userEvent.click(page.getByTestId('comment-reply'));
    await userEvent.click(page.getByTestId('comment-replies').getByRole('textbox'));
    await userEvent.keyboard('Agreed');
    await userEvent.click(page.getByTestId('comment-replies').getByTestId('comment-submit'));

    const [event, value] = sendSocketEvent.mock.calls[0];
    expect(event).toBe('add_story_comment');
    expect(JSON.parse(value)).toEqual({
      storyId: 'story-1',
      comment: expect.stringContaining('Agreed'),
      parentId: 'c1',
    });
  });

  it('adds a comment of its own from the add comment box', async () => {
    const { sendSocketEvent } = setup([]);

    await userEvent.click(page.getByTestId('comment-add'));
    await userEvent.click(page.getByRole('textbox'));
    await userEvent.keyboard('Fresh thought');
    await userEvent.click(page.getByTestId('comment-submit'));

    const [event, value] = sendSocketEvent.mock.calls[0];
    expect(event).toBe('add_story_comment');
    // a comment that starts a thread names no parent
    expect(JSON.parse(value)).toEqual({ storyId: 'story-1', comment: expect.stringContaining('Fresh thought') });
  });

  it('lets a facilitator remove a comment after confirming', async () => {
    const { sendSocketEvent } = setup([comment('c1', 'Root')], true);

    await userEvent.click(page.getByRole('button', { name: 'Delete' }));
    await userEvent.click(page.getByRole('button', { name: 'Delete', exact: true }).last());

    expect(sendSocketEvent).toHaveBeenCalledWith('delete_story_comment', JSON.stringify({ commentId: 'c1' }));
  });

  it('adds a reaction to a comment', async () => {
    const { sendSocketEvent } = setup([comment('c1', 'Root')]);

    await userEvent.click(page.getByTestId('comment-reaction-picker-toggle'));
    await userEvent.click(page.getByTestId('reaction-picker-option-rocket'));

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'story_comment_reaction_add',
      JSON.stringify({ commentId: 'c1', reaction: '🚀' }),
    );
  });

  it('removes the reaction the user made', async () => {
    const { sendSocketEvent } = setup([
      comment('c1', 'Root', {
        reactions: [
          { id: 'r1', comment_id: 'c1', user_id: 'user-1', reaction: '🚀', created_date: at },
          { id: 'r2', comment_id: 'c1', user_id: 'user-2', reaction: '🚀', created_date: at },
        ],
      }),
    ]);

    await expect.element(page.getByTestId('reaction-rocket')).toHaveTextContent('2');
    await userEvent.click(page.getByTestId('reaction-rocket'));

    expect(sendSocketEvent).toHaveBeenCalledWith('story_comment_reaction_delete', JSON.stringify({ reactionId: 'r1' }));
  });
});
