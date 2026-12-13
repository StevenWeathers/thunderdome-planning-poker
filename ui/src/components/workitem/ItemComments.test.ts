import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ItemComments from './ItemComments.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';
import type { ItemComment } from '../../types/workitem';

function comment(id: string, authorId: string | null, content: string, replies: ItemComment[] = []): ItemComment {
  return {
    id,
    itemId: 'i1',
    parentId: null,
    author: authorId
      ? { id: authorId, name: authorId === 'me' ? 'Sam' : 'Alex', avatar: '', gravatarHash: '', pictureUrl: '' }
      : null,
    content,
    isDeleted: authorId === null,
    isEdited: false,
    createdAt: new Date().toISOString(),
    reactions: [],
    replies,
  };
}

const thread = [
  comment('c1', 'other', '<p><strong>Looks broken</strong></p>', [comment('r1', 'me', '<p>On it</p>')]),
  comment('c2', null, '', [comment('r2', 'other', '<p>Still here</p>')]),
];

const url = '/api/projects/p1/items/i1/comments';

function setup({ isAdmin = false, failure = '', comments = thread, readOnly = false } = {}) {
  const xfetch = vi.fn((_: string, config?: any) => {
    if (config?.method && failure) {
      return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: failure }) }]);
    }

    return Promise.resolve({ json: () => Promise.resolve({ data: comments }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemComments, { xfetch, notifications, projectPrefix: '/api/projects/p1', itemId: 'i1', isAdmin, readOnly });

  return { xfetch, notifications };
}

const article = (name: string) => page.getByRole('article', { name }).first();
const textbox = (name: string) => page.getByRole('textbox', { name, exact: true });

describe('ItemComments', () => {
  beforeEach(() => {
    user.create({ id: 'me', name: 'Sam', rank: 'REGISTERED' } as any);
    (AppConfig as any).FeatureProjectImageUploads = true;
  });

  it('shows rich comments with their replies, and what was deleted', async () => {
    setup();

    await expect.element(page.getByText('Looks broken')).toBeVisible();
    await expect.element(page.getByText('On it')).toBeVisible();
    await expect.element(page.getByText('This comment was deleted.')).toBeVisible();
    await expect.element(page.getByText('Still here')).toBeVisible();
    // the deleted one is not counted
    await expect.element(page.getByRole('heading', { name: 'Comments 3' })).toBeVisible();
    expect(document.querySelector('[data-testid="comment-content"] strong')?.textContent).toBe('Looks broken');
  });

  it('names the author of an imported comment who has no account, rather than calling them deleted', async () => {
    setup({
      comments: [
        {
          ...comment('c1', 'other', '<p>From Jira</p>'),
          author: null,
          isDeleted: false,
          importedAuthor: 'Rae Reporter',
        },
        { ...comment('c2', 'other', '<p>Written by nobody</p>'), author: null, isDeleted: false },
      ],
    });

    await expect.element(page.getByText('From Jira')).toBeVisible();
    await expect.element(page.getByRole('article', { name: 'Comment by Rae Reporter' })).toBeVisible();
    await expect.element(page.getByRole('article', { name: 'Comment by Deleted user' })).toBeVisible();
  });

  it('offers replying to comments but not to replies, and changes only to those allowed', async () => {
    setup();
    await expect.element(page.getByText('On it')).toBeVisible();

    // one reply button, on the only comment that is not deleted or a reply
    expect(page.getByRole('button', { name: 'Reply' }).elements()).toHaveLength(1);
    // only the session user's own reply can be changed
    expect(page.getByRole('button', { name: 'Edit' }).elements()).toHaveLength(1);
    expect(page.getByRole('button', { name: 'Delete' }).elements()).toHaveLength(1);
  });

  it("lets a project admin delete anyone's but edit only their own", async () => {
    const { xfetch } = setup({ isAdmin: true });
    await expect.element(page.getByText('On it')).toBeVisible();
    expect(page.getByRole('button', { name: 'Delete' }).elements()).toHaveLength(3);
    expect(page.getByRole('button', { name: 'Edit' }).elements()).toHaveLength(1);

    await userEvent.click(page.getByRole('button', { name: 'Delete' }).first());
    await userEvent.click(page.getByTestId('confirm-confirm'));

    expect(xfetch).toHaveBeenCalledWith(`${url}/c1`, { method: 'DELETE' });
  });

  it('posts a rich comment with images offered, then closes the editor', async () => {
    const { xfetch } = setup({ comments: [] });

    await userEvent.click(page.getByTestId('comment-add'));
    await expect.element(textbox('Comment')).toHaveFocus();
    await expect.element(page.getByRole('button', { name: 'Insert image' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Insert table' })).toBeVisible();
    await expect.element(page.getByTestId('comment-submit')).toBeDisabled();

    await userEvent.keyboard('Hello');
    await userEvent.click(page.getByTestId('comment-submit'));

    expect(xfetch).toHaveBeenCalledWith(url, {
      method: 'POST',
      body: { content: expect.stringContaining('Hello') },
    });
    await vi.waitFor(() => expect(page.getByTestId('comment-editor').query()).toBeNull());
  });

  it('replies within the thread, keeping what is typed elsewhere', async () => {
    const { xfetch } = setup();
    await userEvent.click(page.getByTestId('comment-add'));
    await expect.element(textbox('Comment')).toHaveFocus();
    await userEvent.keyboard('a draft');

    await userEvent.click(page.getByRole('button', { name: 'Reply' }));
    await expect.element(textbox('Reply')).toHaveFocus();
    await userEvent.keyboard('agreed');
    await userEvent.click(page.getByRole('button', { name: 'Post reply' }));

    expect(xfetch).toHaveBeenCalledWith(url, {
      method: 'POST',
      body: { content: expect.stringContaining('agreed'), parentId: 'c1' },
    });
    await expect.element(textbox('Comment')).toHaveTextContent('a draft');
  });

  it('edits a reply starting from what it says', async () => {
    const { xfetch } = setup();

    await userEvent.click(article('Comment by Sam').getByRole('button', { name: 'Edit' }));
    await expect.element(textbox('Comment')).toHaveTextContent('On it');
    await userEvent.keyboard('{End}!');
    await userEvent.click(page.getByRole('button', { name: 'Update Comment' }));

    expect(xfetch).toHaveBeenCalledWith(`${url}/r1`, {
      method: 'PUT',
      body: { content: expect.stringContaining('On it!') },
    });
  });

  it('keeps the editor and says why when a comment is refused', async () => {
    const { notifications } = setup({ comments: [], failure: 'COMMENT_EMPTY' });

    await userEvent.click(page.getByTestId('comment-add'));
    await expect.element(textbox('Comment')).toHaveFocus();
    await userEvent.keyboard('   x');
    await userEvent.click(page.getByTestId('comment-submit'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('The comment is empty.'));
    await expect.element(textbox('Comment')).toHaveTextContent('x');
  });

  describe('reactions', () => {
    const reacted = [
      {
        ...comment('c1', 'other', '<p>Looks broken</p>'),
        reactions: [
          { id: 'x1', reaction: '👍', userId: 'other', userName: 'Alex' },
          { id: 'x2', reaction: '👍', userId: 'me', userName: 'Sam' },
          { id: 'x3', reaction: '🪲', userId: 'other', userName: 'Alex' },
        ],
      },
    ];

    it('counts each emoji, says who reacted, and keeps ones the picker does not offer', async () => {
      setup({ comments: reacted });

      const thumbs = page.getByTestId('reaction-thumbsup');
      await expect.element(thumbs).toHaveTextContent('2');
      await expect.element(thumbs).toHaveAttribute('title', 'Alex, Sam');
      await expect.element(page.getByTestId('reaction-other-0')).toHaveTextContent('🪲');
      expect(page.getByTestId('reaction-rocket').elements()).toHaveLength(0);
    });

    it('adds a reaction from the picker', async () => {
      const { xfetch } = setup({ comments: reacted });

      await userEvent.click(page.getByTestId('comment-reaction-picker-toggle').first());
      await userEvent.click(page.getByTestId('reaction-picker-option-rocket'));

      expect(xfetch).toHaveBeenCalledWith(`${url}/c1/reactions`, { method: 'POST', body: { reaction: '🚀' } });
    });

    it('takes back their own reaction by choosing it again, and adds one to a reaction of others', async () => {
      const { xfetch } = setup({ comments: reacted });

      await userEvent.click(page.getByTestId('reaction-thumbsup'));
      expect(xfetch).toHaveBeenCalledWith(`${url}/c1/reactions/x2`, { method: 'DELETE' });

      await userEvent.click(page.getByTestId('reaction-other-0'));
      expect(xfetch).toHaveBeenCalledWith(`${url}/c1/reactions`, { method: 'POST', body: { reaction: '🪲' } });
    });

    it('reads the comments again after reacting, and says when it failed', async () => {
      const { xfetch, notifications } = setup({ comments: reacted, failure: 'COMMENT_NOT_FOUND' });
      const reads = () => xfetch.mock.calls.filter(([, config]) => !config).length;
      await expect.element(page.getByTestId('reaction-thumbsup')).toBeVisible();
      const before = reads();

      await userEvent.click(page.getByTestId('reaction-thumbsup'));

      await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't save the reaction."));
      await vi.waitFor(() => expect(reads()).toBeGreaterThan(before));
    });

    it('offers no reacting to deleted comments', async () => {
      setup();

      await expect.element(page.getByText('This comment was deleted.')).toBeVisible();
      // the deleted comment has none, the two replies and the other comment do
      expect(page.getByTestId('comment-reactions').elements()).toHaveLength(3);
    });

    it('only shows the reactions on an archived item, which can not be changed', async () => {
      setup({ comments: reacted, readOnly: true });

      await expect.element(page.getByTestId('reaction-thumbsup')).toBeDisabled();
      expect(page.getByTestId('comment-reaction-picker-toggle').elements()).toHaveLength(1);
      await expect.element(page.getByTestId('comment-reaction-picker-toggle')).toBeDisabled();
    });

    it('shows no reactions on the comments of an archived item that have none', async () => {
      setup({ readOnly: true });

      await expect.element(page.getByText('Looks broken')).toBeVisible();
      expect(page.getByTestId('comment-reactions').elements()).toHaveLength(0);
    });
  });
});
