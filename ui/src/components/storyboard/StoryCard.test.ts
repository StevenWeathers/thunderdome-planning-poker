import { beforeEach, describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import StoryCard from './StoryCard.svelte';
import BoardViewHarness from './BoardViewHarness.test.svelte';
import { BoardView } from './boardView.svelte';

describe('StoryCard', () => {
  const story = {
    id: 'story-1',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '3',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    sort_order: 'a',
    comments: [],
  };

  const renderCard = () => {
    const open = vi.fn();
    const toggleStoryForm = vi.fn(() => open);
    render(StoryCard, { story, scale: 1, toggleStoryForm });
    return { open, toggleStoryForm };
  };

  it('strikes through the name of a story with a done status, whichever project status it has', async () => {
    const done = { ...story, status: 'done', status_id: 'project-done', closed: true };

    render(StoryCard, { story: done, scale: 1 });
    await expect.element(page.getByTestId('story-name')).toHaveClass('line-through');
  });

  it('does not strike through the name of a story that is not done', async () => {
    render(StoryCard, { story: { ...story, status: 'in_progress', status_id: 'project-review' }, scale: 1 });

    await expect.element(page.getByTestId('story-name')).not.toHaveClass('line-through');
  });

  it('opens the story form once from the points badge', async () => {
    const { open, toggleStoryForm } = renderCard();

    await userEvent.click(page.getByTestId('story-points'));

    expect(toggleStoryForm).toHaveBeenCalledExactlyOnceWith(story);
    expect(open).toHaveBeenCalledOnce();
  });

  it('opens the story form at the discussion from the comments button', async () => {
    const { toggleStoryForm } = renderCard();

    await userEvent.click(page.getByTestId('story-comments'));

    expect(toggleStoryForm).toHaveBeenCalledExactlyOnceWith(story, { showDiscussion: true });
  });

  it('shows the comment count on an unnamed story that has comments', async () => {
    const comments = [
      { id: 'c1', comment: 'Hi', story_id: 'story-1', user_id: 'u', created_date: '', updated_date: '' },
    ];
    render(StoryCard, { story: { ...story, name: '', comments }, scale: 1 });

    await expect.element(page.getByTestId('story-comments')).toHaveAccessibleName('1 comment');
  });

  it('hides the comment count on an unnamed story without comments', () => {
    render(StoryCard, { story: { ...story, name: '' }, scale: 1 });

    expect(page.getByTestId('story-comments').query()).toBeNull();
  });

  it.each(['{Enter}', ' '])('acts once when %j is pressed on the comments button', async key => {
    const { toggleStoryForm } = renderCard();
    (page.getByTestId('story-comments').element() as HTMLElement).focus();

    await userEvent.keyboard(key);

    expect(toggleStoryForm).toHaveBeenCalledExactlyOnceWith(story, { showDiscussion: true });
  });
});

describe('StoryCard board view', () => {
  beforeEach(() => {
    window.history.replaceState(null, '', window.location.pathname);
  });

  const story = {
    id: 'story-1',
    name: 'Reset password',
    content: '<p>Send an email</p>',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    sort_order: 'a',
    comments: [],
  };

  const renderCard = (view: BoardView, over: object = {}) => {
    const onMoveKey = vi.fn();
    const toggleStoryForm = vi.fn(() => vi.fn());
    render(BoardViewHarness, {
      view,
      component: StoryCard,
      componentProps: { story, scale: 1, toggleStoryForm, onMoveKey, ...over },
    });
    return { onMoveKey, toggleStoryForm };
  };

  it('highlights what the search found in the name, and marks the card', async () => {
    const view = new BoardView();
    view.setSearch('pass');
    renderCard(view);

    await expect.element(page.getByTestId('story-name').getByRole('mark')).toHaveTextContent('pass');
    await expect.element(page.getByTestId('story-name')).toHaveTextContent('Reset password');
    await expect.element(page.getByTestId('column-story')).toHaveAttribute('data-hit', 'true');
  });

  it('marks a card whose content has the search, though its name does not', async () => {
    const view = new BoardView();
    view.setSearch('email');
    renderCard(view);

    expect(page.getByTestId('story-name').getByRole('mark').query()).toBeNull();
    await expect.element(page.getByTestId('column-story')).toHaveAttribute('data-hit', 'true');
  });

  it('marks the card the search jumped to', async () => {
    const view = new BoardView();
    view.setSearch('pass');
    view.activeHit = 'story-1';
    renderCard(view);

    await expect.element(page.getByTestId('column-story')).toHaveAttribute('data-activehit', 'true');
  });

  it('shows less of a card when the cards are compact', async () => {
    const view = new BoardView();
    renderCard(view);
    const full = (page.getByTestId('story-name').element().parentElement as HTMLElement).getBoundingClientRect().height;

    view.toggleCompact();

    await expect
      .poll(
        () => (page.getByTestId('story-name').element().parentElement as HTMLElement).getBoundingClientRect().height,
      )
      .toBeLessThan(full);
  });

  it('is selected with the board, not opened', async () => {
    const view = new BoardView();
    view.startSelecting();
    const { toggleStoryForm } = renderCard(view);

    await userEvent.click(page.getByTestId('column-story'));

    expect(view.selected).toEqual(['story-1']);
    expect(toggleStoryForm).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('column-story')).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(page.getByTestId('column-story'));
    expect(view.selected).toEqual([]);
  });

  it('only opens from Enter or Space, so that the shortcuts are left to the board', async () => {
    const { toggleStoryForm } = renderCard(new BoardView());
    (page.getByTestId('column-story').element() as HTMLElement).focus();

    await userEvent.keyboard('m');
    await userEvent.keyboard('n');
    expect(toggleStoryForm).not.toHaveBeenCalled();

    await userEvent.keyboard('{Enter}');
    expect(toggleStoryForm).toHaveBeenCalledOnce();
  });

  it('moves with Alt and the arrow keys, and asks where with m', async () => {
    const { onMoveKey } = renderCard(new BoardView());
    (page.getByTestId('column-story').element() as HTMLElement).focus();

    for (const [keys, move] of [
      ['{Alt>}{ArrowUp}{/Alt}', 'up'],
      ['{Alt>}{ArrowDown}{/Alt}', 'down'],
      ['{Alt>}{ArrowLeft}{/Alt}', 'left'],
      ['{Alt>}{ArrowRight}{/Alt}', 'right'],
      ['m', 'dialog'],
    ] as const) {
      await userEvent.keyboard(keys);
      expect(onMoveKey).toHaveBeenLastCalledWith(story, move);
    }
  });

  it('steps to the other side with the arrow keys when the page reads right to left', async () => {
    const { onMoveKey } = renderCard(new BoardView());
    (page.getByTestId('column-story').element() as HTMLElement).focus();
    document.dir = 'rtl';

    try {
      await userEvent.keyboard('{Alt>}{ArrowLeft}{/Alt}');
      expect(onMoveKey).toHaveBeenLastCalledWith(story, 'right');
      await userEvent.keyboard('{Alt>}{ArrowRight}{/Alt}');
      expect(onMoveKey).toHaveBeenLastCalledWith(story, 'left');
    } finally {
      document.dir = 'ltr';
    }
  });

  it('is named after the story, which is what a screen reader says when it is dragged', async () => {
    renderCard(new BoardView());

    await expect.element(page.getByTestId('column-story')).toHaveAttribute('aria-label', story.name);
  });

  it('does not move while selecting', async () => {
    const view = new BoardView();
    view.startSelecting();
    const { onMoveKey } = renderCard(view);
    (page.getByTestId('column-story').element() as HTMLElement).focus();

    await userEvent.keyboard('m');

    expect(onMoveKey).not.toHaveBeenCalled();
  });

  it('tells the board which card is hovered', async () => {
    const view = new BoardView();
    renderCard(view, { story: { ...story, depends_on: ['story-2'] } });

    await userEvent.hover(page.getByTestId('column-story'));

    expect(view.hovered).toBe('story-1');
    await userEvent.unhover(page.getByTestId('column-story'));
    expect(view.hovered).toBeNull();
  });

  it('shows the badges of a story with details, but not on compact cards', async () => {
    const view = new BoardView();
    renderCard(view, { story: { ...story, due_date: '2999-01-01' } });

    await expect.element(page.getByTestId('story-due')).toBeInTheDocument();
    view.toggleCompact();
    await expect.poll(() => page.getByTestId('story-badges').elements().length).toBe(0);
  });
});

describe('StoryCard sent to Poker Planning', () => {
  const sent = {
    id: 'story-1',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '3',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    sort_order: 'a',
    comments: [],
  };

  it('links to the game the story was sent to', async () => {
    render(StoryCard, { story: { ...sent, poker_game_id: 'game-1' }, scale: 1 });

    await expect
      .element(page.getByTestId('story-poker-link'))
      .toHaveAttribute('href', expect.stringContaining('/game/game-1'));
  });

  it('has no link for a story that was never sent', async () => {
    render(StoryCard, { story: { ...sent, poker_game_id: null }, scale: 1 });

    expect(page.getByTestId('story-poker-link').query()).toBeNull();
  });
});
