import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import StoryColumn from './StoryColumn.svelte';
import BoardViewHarness from './BoardViewHarness.test.svelte';
import { BoardView } from './boardView.svelte';

const story = (id: string) => ({
  id,
  name: `Story ${id}`,
  content: '',
  color: 'gray',
  points: '',
  link: '',
  closed: false,
  status: 'todo',
  notes: [],
  sort_order: id,
  comments: [],
});

function renderColumn(view: BoardView) {
  const goalColumn = {
    default_story_color: 'gray',
    id: 'column-1',
    name: 'To Do',
    sort_order: 'a1',
    personas: [],
    stories: [story('a'), story('b')],
  };
  const goal = {
    id: 'goal-1',
    name: 'Checkout',
    sort_order: 'a1',
    default_story_color: 'gray',
    personas: [],
    columns: [goalColumn],
  };

  return render(BoardViewHarness, {
    view,
    component: StoryColumn,
    componentProps: {
      goals: [goal],
      goal,
      goalIndex: 0,
      goalColumn,
      columnIndex: 0,
      columnOrderEditMode: false,
      columnWidth: '10rem',
      scale: 1,
      sendSocketEvent: vi.fn(),
      notifications: {} as any,
      colorLegend: [],
      users: [],
    },
  });
}

const storyForm = () => page.getByRole('dialog', { name: /storyboard story/i });

describe('opening a story from a link', () => {
  it('opens the story the board was asked to, once', async () => {
    const view = new BoardView();
    view.openStoryId = 'b';

    renderColumn(view);

    await expect.element(storyForm()).toBeVisible();
    await expect.element(page.getByLabelText('Story name')).toHaveValue('Story b');
    expect(view.openStoryId).toBeNull();
  });

  it('opens nothing for a story that is not in the column, and keeps asking for it', async () => {
    const view = new BoardView();
    view.openStoryId = 'elsewhere';

    renderColumn(view);

    expect(storyForm().query()).toBeNull();
    expect(view.openStoryId).toBe('elsewhere');
  });
});
