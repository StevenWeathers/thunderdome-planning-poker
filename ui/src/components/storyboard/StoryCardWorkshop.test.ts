import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import StoryCard from './StoryCard.svelte';
import WorkshopHarness from './WorkshopHarness.test.svelte';
import { WorkshopState } from './workshop.svelte';
import { BoardView } from './boardView.svelte';
import type { StoryboardGoal } from '../../types/storyboard';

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

const renderCard = (workshop: WorkshopState, changes = {}) => {
  const toggleStoryForm = vi.fn(() => vi.fn());
  render(WorkshopHarness, {
    workshop,
    component: StoryCard,
    componentProps: { story: { ...story, ...changes }, scale: 1, toggleStoryForm },
  });

  return { toggleStoryForm };
};

describe('StoryCard in a workshop', () => {
  it('casts and takes back dots while the voting is open, and counts the dots left', async () => {
    const workshop = new WorkshopState();
    workshop.dotState = 'voting';
    workshop.dotsPerUser = 2;
    workshop.myDots = { 'story-1': 1 };
    const send = vi.fn();
    workshop.send = send;
    renderCard(workshop);

    await expect.element(page.getByTestId('story-dot-mine')).toHaveTextContent('1');
    await userEvent.click(page.getByTestId('story-dot-add'));
    await userEvent.click(page.getByTestId('story-dot-remove'));

    expect(send).toHaveBeenNthCalledWith(1, 'add_dot', 'story-1');
    expect(send).toHaveBeenNthCalledWith(2, 'remove_dot', 'story-1');
  });

  it('does not let a person who has used all their dots add another', async () => {
    const workshop = new WorkshopState();
    workshop.dotState = 'voting';
    workshop.dotsPerUser = 1;
    workshop.myDots = { other: 1 };
    renderCard(workshop);

    await expect.element(page.getByTestId('story-dot-add')).toBeDisabled();
    await expect.element(page.getByTestId('story-dot-remove')).toBeDisabled();
  });

  it('gives a viewer no dots to cast', async () => {
    const workshop = new WorkshopState();
    workshop.dotState = 'voting';
    workshop.participant = false;
    renderCard(workshop);

    expect(page.getByTestId('story-dots').query()).toBeNull();
  });

  it('shows the votes of a story once they are revealed, and not before', async () => {
    const workshop = new WorkshopState();
    workshop.dotState = 'voting';
    workshop.counts = { 'story-1': 4 };
    workshop.participant = false;
    renderCard(workshop);
    expect(page.getByTestId('story-dot-count').query()).toBeNull();
  });

  it('shows the votes of a revealed round', async () => {
    const workshop = new WorkshopState();
    workshop.dotState = 'revealed';
    workshop.counts = { 'story-1': 4 };
    renderCard(workshop);

    await expect.element(page.getByTestId('story-dot-count')).toHaveTextContent('4');
  });

  it('shows that someone else has the story open', async () => {
    const workshop = new WorkshopState();
    workshop.setEditing('someone', 'story-1', true);
    renderCard(workshop);

    await expect.element(page.getByTestId('story-editing')).toBeVisible();
  });

  it('shows that someone else is dragging the story', async () => {
    const workshop = new WorkshopState();
    workshop.setDragging('someone', 'story-1', true);
    renderCard(workshop);

    await expect.element(page.getByTestId('story-dragging')).toBeVisible();
    await expect.element(page.getByTestId('story-dragging')).toHaveTextContent('moving');
  });

  it('keeps a story that is hidden from the person closed', async () => {
    const workshop = new WorkshopState();
    const { toggleStoryForm } = renderCard(workshop, { name: '', points: '', hidden: true, masked: true });

    await userEvent.click(page.getByTestId('column-story'));

    expect(toggleStoryForm).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('story-masked')).toBeVisible();
  });
});

describe('BoardView sorted by votes', () => {
  const goal = {
    id: 'g1',
    name: 'Goal',
    sort_order: 'a',
    personas: [],
    columns: [],
  } as unknown as StoryboardGoal;
  const column = {
    id: 'c1',
    name: 'One',
    sort_order: 'a',
    personas: [],
    stories: [{ id: 's1' }, { id: 's2' }, { id: 's3' }, { id: 's4' }],
  } as any;

  it('puts the stories with the most dots first, and keeps the order among those with as many', () => {
    const view = new BoardView('board-votes');
    expect(view.visibleStories(goal, column).map(s => s.id)).toEqual(['s1', 's2', 's3', 's4']);

    view.sortVotes = { s3: 5, s2: 1, s4: 1 };

    expect(view.visibleStories(goal, column).map(s => s.id)).toEqual(['s3', 's2', 's4', 's1']);
    expect(column.stories.map((s: { id: string }) => s.id)).toEqual(['s1', 's2', 's3', 's4']);
  });
});
