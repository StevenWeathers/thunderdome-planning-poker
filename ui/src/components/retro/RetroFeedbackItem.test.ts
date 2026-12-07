import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import RetroFeedbackItem from './RetroFeedbackItem.svelte';
import { showAuthorsKey } from './showAuthors';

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

const baseItem = {
  id: 'item-1',
  type: 'worked_well',
  content: 'Ship it',
  userId: 'user-1',
  groupId: 'group-1',
  comments: [],
  reactions: [
    {
      id: 'reaction-1',
      item_id: 'item-1',
      user_id: 'user-2',
      reaction: '🚀',
      created_date: '2024-01-01T00:00:00.000Z',
      updated_date: '2024-01-01T00:00:00.000Z',
    },
  ],
};

const setup = (overrides?: {
  item?: typeof baseItem;
  phase?: string;
  feedbackVisibility?: string;
  isFacilitator?: boolean;
  showAuthors?: boolean;
  sendSocketEvent?: (event: string, value: any) => void;
}) => {
  const {
    item = baseItem,
    phase = 'group',
    feedbackVisibility = 'visible',
    isFacilitator = false,
    showAuthors = false,
    sendSocketEvent = vi.fn(),
  } = overrides || {};

  user.create({
    ...baseUser,
    id: baseUser.id,
  });

  return {
    sendSocketEvent,
    ...render(RetroFeedbackItem, {
      context: new Map([[showAuthorsKey, () => showAuthors]]),
      props: {
        item,
        phase,
        feedbackVisibility,
        isFacilitator,
        sendSocketEvent,
        users: [
          { id: 'user-1', name: 'Alex Doe' },
          { id: 'user-2', name: 'Sam Roe' },
        ],
        columnColors: {},
      },
    }),
  };
};

describe('RetroFeedbackItem component reactions', () => {
  it('renders only active reaction counts by default', () => {
    setup();

    const rocketReaction = page.getByTestId('reaction-rocket');
    expect(rocketReaction).toHaveTextContent('🚀 1');
    expect(page.getByTestId('reaction-picker-toggle')).toBeTruthy();
  });

  it('opens the picker and sends add reaction socket event for a new reaction', async () => {
    const sendSocketEvent = vi.fn();
    setup({ sendSocketEvent });

    const reactionPickerToggle = page.getByTestId('reaction-picker-toggle');
    await userEvent.click(reactionPickerToggle);

    const reactionPopover = page.getByTestId('reaction-picker-popover');
    expect(reactionPopover).toBeTruthy();

    const thumbsDownReaction = page.getByTestId('reaction-picker-option-thumbsdown');
    await userEvent.click(thumbsDownReaction);

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'item_reaction_add',
      JSON.stringify({
        item_id: 'item-1',
        reaction: '👎',
      }),
    );
  });

  it('sends delete reaction socket event when toggling an existing user reaction', async () => {
    const sendSocketEvent = vi.fn();
    setup({
      sendSocketEvent,
      item: {
        ...baseItem,
        reactions: [
          ...baseItem.reactions,
          {
            id: 'reaction-2',
            item_id: 'item-1',
            user_id: 'user-1',
            reaction: '🚀',
            created_date: '2024-01-01T00:00:00.000Z',
            updated_date: '2024-01-01T00:00:00.000Z',
          },
        ],
      },
    });

    const rocketReaction = page.getByTestId('reaction-rocket');
    await userEvent.click(rocketReaction);

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'item_reaction_delete',
      JSON.stringify({
        reaction_id: 'reaction-2',
      }),
    );
  });

  it('disables picker options for reactions already used by the current user', async () => {
    setup({
      item: {
        ...baseItem,
        reactions: [
          {
            id: 'reaction-2',
            item_id: 'item-1',
            user_id: 'user-1',
            reaction: '👎',
            created_date: '2024-01-01T00:00:00.000Z',
            updated_date: '2024-01-01T00:00:00.000Z',
          },
        ],
      },
    });

    await userEvent.click(page.getByTestId('reaction-picker-toggle'));

    const thumbsDownReaction = page.getByTestId('reaction-picker-option-thumbsdown');
    expect(thumbsDownReaction).toBeDisabled();
  });
});

describe('RetroFeedbackItem component tags', () => {
  const taggedItem = { ...baseItem, tags: ['Blocked'] };

  it('shows tags on the item', () => {
    setup({ item: taggedItem });

    expect(page.getByTestId('retro-item-tag').element()).toHaveTextContent('Blocked');
  });

  it('lets only the facilitator edit tags', () => {
    setup({ item: taggedItem, isFacilitator: true });

    expect(page.getByTestId('retro-item-tag-toggle').query()).not.toBeNull();
    expect(page.getByLabelText('Remove tag Blocked').query()).not.toBeNull();
  });

  it('shows participants the tags without editing controls', () => {
    setup({ item: taggedItem });

    expect(page.getByTestId('retro-item-tag').element()).toHaveTextContent('Blocked');
    expect(page.getByTestId('retro-item-tag-toggle').query()).toBeNull();
    expect(page.getByLabelText('Remove tag Blocked').query()).toBeNull();
  });

  it('hides tags on feedback from others while it is hidden during brainstorming', () => {
    setup({ item: { ...taggedItem, userId: 'user-2' }, phase: 'brainstorm', feedbackVisibility: 'hidden' });

    expect(page.getByTestId('retro-item-tag').query()).toBeNull();
  });
});

describe('RetroFeedbackItem component hidden feedback', () => {
  it('shows others only that their feedback is hidden, and none of it is in the page', () => {
    setup({
      item: { ...baseItem, userId: 'user-2', content: '' },
      phase: 'brainstorm',
      feedbackVisibility: 'hidden',
    });

    const content = page.getByTestId('retro-feedback-item-content').element();
    expect(content.textContent?.trim()).toBe('Feedback Hidden');
  });

  it('shows the author their own feedback', () => {
    setup({ item: { ...baseItem, content: 'My words' }, phase: 'brainstorm', feedbackVisibility: 'hidden' });

    expect(page.getByTestId('retro-feedback-item-content').element()).toHaveTextContent('My words');
  });

  it('stops others commenting on feedback they cannot read', () => {
    setup({
      item: { ...baseItem, userId: 'user-2', content: '' },
      phase: 'brainstorm',
      feedbackVisibility: 'hidden',
    });

    expect(page.getByTestId('retro-feedback-item-comments').element().closest('button')).toBeDisabled();
  });

  it('lets the author comment on their own feedback', () => {
    setup({ item: { ...baseItem, content: 'My words' }, phase: 'brainstorm', feedbackVisibility: 'hidden' });

    expect(page.getByTestId('retro-feedback-item-comments').element().closest('button')).toBeEnabled();
  });

  it('lets others comment once brainstorming is over', () => {
    setup({ item: { ...baseItem, userId: 'user-2' }, phase: 'group', feedbackVisibility: 'hidden' });

    expect(page.getByTestId('retro-feedback-item-comments').element().closest('button')).toBeEnabled();
  });
});

describe('RetroFeedbackItem component editing', () => {
  const edit = () => page.getByTestId('retro-feedback-item-edit');
  const remove = () => page.getByRole('button', { name: 'Delete feedback' });

  it.each([
    ['brainstorm', false, 'user-1', true],
    ['brainstorm', true, 'user-2', false],
    ['brainstorm', false, 'user-2', false],
    ['group', false, 'user-1', false],
    ['group', true, 'user-2', true],
    ['vote', true, 'user-2', true],
    ['vote', false, 'user-1', false],
    ['action', true, 'user-2', true],
    ['action', false, 'user-1', false],
    ['completed', true, 'user-1', false],
    ['intro', true, 'user-1', false],
  ])('in %s (facilitator %s, item by %s) can be changed: %s', (phase, isFacilitator, author, canChange) => {
    setup({ phase, isFacilitator, item: { ...baseItem, userId: author } });

    expect(edit().elements().length).toBe(canChange ? 1 : 0);
    expect(remove().elements().length).toBe(canChange ? 1 : 0);
  });

  it('sends the changed content and closes the form', async () => {
    const sendSocketEvent = vi.fn();
    setup({ phase: 'brainstorm', sendSocketEvent });

    await edit().click();
    await page.getByTestId('retro-feedback-item-edit-input').fill('  Ship it twice  ');
    await page.getByTestId('retro-feedback-item-edit-save').click();

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'update_item',
      JSON.stringify({ id: 'item-1', content: 'Ship it twice' }),
    );
    expect(page.getByTestId('retro-feedback-item-edit-form').elements().length).toBe(0);
  });

  it('starts from the current content', async () => {
    setup({ phase: 'brainstorm' });

    await edit().click();

    await expect.element(page.getByTestId('retro-feedback-item-edit-input')).toHaveValue('Ship it');
  });

  it('sends nothing when the content did not change', async () => {
    const sendSocketEvent = vi.fn();
    setup({ phase: 'brainstorm', sendSocketEvent });

    await edit().click();
    await page.getByTestId('retro-feedback-item-edit-save').click();

    expect(sendSocketEvent).not.toHaveBeenCalled();
    expect(page.getByTestId('retro-feedback-item-edit-form').elements().length).toBe(0);
  });

  it('does not send blank content', async () => {
    const sendSocketEvent = vi.fn();
    setup({ phase: 'brainstorm', sendSocketEvent });

    await edit().click();
    await page.getByTestId('retro-feedback-item-edit-input').fill('   ');
    await page.getByTestId('retro-feedback-item-edit-save').click();

    expect(sendSocketEvent).not.toHaveBeenCalled();
    expect(page.getByTestId('retro-feedback-item-edit-form').elements().length).toBe(1);
  });

  it('discards the edit on cancel', async () => {
    const sendSocketEvent = vi.fn();
    setup({ phase: 'brainstorm', sendSocketEvent });

    await edit().click();
    await page.getByTestId('retro-feedback-item-edit-input').fill('Something else');
    await page.getByTestId('retro-feedback-item-edit-cancel').click();

    expect(sendSocketEvent).not.toHaveBeenCalled();
    expect(page.getByTestId('retro-feedback-item-content')).toHaveTextContent('Ship it');
  });

  it('keeps the form open when the edit could not be sent', async () => {
    setup({ phase: 'group', isFacilitator: true, sendSocketEvent: vi.fn(() => false) as any });

    await edit().click();
    await page.getByTestId('retro-feedback-item-edit-input').fill('Lost words');
    await page.getByTestId('retro-feedback-item-edit-save').click();

    await expect.element(page.getByTestId('retro-feedback-item-edit-input')).toHaveValue('Lost words');
  });
});

describe('RetroFeedbackItem component author', () => {
  const author = () => page.getByTestId('retro-feedback-item-author').query();

  it('names who wrote the card', () => {
    setup({ item: { ...baseItem, userId: 'user-2' }, showAuthors: true });

    expect(page.getByTestId('retro-feedback-item-author').element()).toHaveTextContent('Sam Roe');
  });

  it('names no one when the retro is anonymous', () => {
    setup({ item: { ...baseItem, userId: 'user-2' }, showAuthors: false });

    expect(author()).toBeNull();
  });

  it('names no one when the server left the author off', () => {
    setup({ item: { ...baseItem, userId: '' }, showAuthors: true });

    expect(author()).toBeNull();
  });

  it('names no one it does not know', () => {
    setup({ item: { ...baseItem, userId: 'user-9' }, showAuthors: true });

    expect(author()).toBeNull();
  });
});
