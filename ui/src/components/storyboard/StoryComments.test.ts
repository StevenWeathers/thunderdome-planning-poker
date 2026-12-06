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

function setup(comments = [comment('c1', 'Root'), comment('c2', 'Answer', { parent_id: 'c1' })]) {
  user.create({ ...baseUser });
  const sendSocketEvent = vi.fn();
  render(StoryComments, {
    story: { id: 'story-1', comments } as unknown as StoryboardStory,
    userMap,
    people,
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
