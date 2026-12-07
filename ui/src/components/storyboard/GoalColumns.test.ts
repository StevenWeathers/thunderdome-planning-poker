import { beforeEach, describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import GoalColumns from './GoalColumns.svelte';
import BoardViewHarness from './BoardViewHarness.test.svelte';
import { BoardView } from './boardView.svelte';

const story = (id: string, name: string) => ({
  id,
  name,
  color: 'gray',
  points: '',
  link: '',
  comments: [],
  closed: false,
  sort_order: id,
  content: '',
  status: 'todo',
  notes: [],
});

const goal = () => ({
  id: 'goal-1',
  name: 'Checkout',
  sort_order: 'a1',
  default_story_color: 'gray',
  personas: [],
  columns: [
    {
      id: 'column-1',
      name: 'To Do',
      sort_order: 'a1',
      default_story_color: 'gray',
      personas: [],
      stories: [story('story-1', 'Cart'), story('story-2', 'Payment'), story('story-3', 'Receipt')],
    },
  ],
});

function renderColumns() {
  const sendSocketEvent = vi.fn();
  const testGoal = goal();
  render(GoalColumns, {
    goals: [testGoal],
    goal: testGoal,
    goalIndex: 0,
    columnOrderEditMode: false,
    scale: 1,
    toggleColumnEdit: () => () => {},
    addStory: () => () => {},
    sendSocketEvent,
    notifications: {} as any,
    colorLegend: [],
    users: [],
    personas: [],
  });
  return { sendSocketEvent };
}

async function startSelection() {
  await page.getByTestId('column-actions-menu').click();
  await page.getByTestId('delete-stories-column-action').click();
}

const card = (name: string) => page.getByTestId('column-story').filter({ hasText: name });

describe('GoalColumns empty goal drop target', () => {
  function renderEmptyGoal(columnOrderEditMode: boolean) {
    const sendSocketEvent = vi.fn();
    const emptyGoal = { ...goal(), id: 'goal-2', columns: [] as ReturnType<typeof goal>['columns'] };
    render(GoalColumns, {
      goals: [emptyGoal],
      goal: emptyGoal,
      goalIndex: 0,
      columnOrderEditMode,
      scale: 1,
      toggleColumnEdit: () => () => {},
      addStory: () => () => {},
      sendSocketEvent,
      notifications: {} as any,
      colorLegend: [],
      users: [],
      personas: [],
    });
    return { sendSocketEvent };
  }

  it('shows a drop target with a minimum height in column order edit mode', async () => {
    renderEmptyGoal(true);

    await expect.element(page.getByTestId('column-drop-hint')).toBeVisible();
    // Tailwind is not loaded in component tests, so check the class rather than the rendered height
    const zone = page.getByTestId('goal-columns-dropzone').element();
    expect(zone.classList).toContain('min-h-40');
    expect(zone.children).toHaveLength(0);
  });

  it('shows no drop hint outside column order edit mode', async () => {
    renderEmptyGoal(false);

    expect(page.getByTestId('column-drop-hint').elements()).toHaveLength(0);
  });

  it('moves a column dropped onto an empty goal', async () => {
    const { sendSocketEvent } = renderEmptyGoal(true);
    const column = goal().columns[0];

    page
      .getByTestId('goal-columns-dropzone')
      .element()
      .dispatchEvent(new CustomEvent('finalize', { detail: { items: [column], info: { id: column.id } } }));

    expect(sendSocketEvent).toHaveBeenCalledExactlyOnceWith(
      'move_column',
      JSON.stringify({ goalId: 'goal-2', columnId: 'column-1', placeBefore: '' }),
    );
  });
});
const deleteButton = () => page.getByTestId('story-selection-delete');

describe('GoalColumns bulk story delete', () => {
  it('deletes only the selected stories after confirmation', async () => {
    const { sendSocketEvent } = renderColumns();
    await startSelection();
    await expect.element(deleteButton()).toBeDisabled();

    await card('Cart').click();
    await card('Receipt').click();
    await deleteButton().click();
    expect(sendSocketEvent).not.toHaveBeenCalled();
    await page.getByTestId('confirm-confirm').click();

    expect(sendSocketEvent).toHaveBeenCalledExactlyOnceWith(
      'delete_stories',
      JSON.stringify({ storyIds: ['story-1', 'story-3'] }),
    );
    await expect.element(page.getByTestId('story-add')).toBeVisible();
  });

  it('selects all stories and allows deselecting one', async () => {
    renderColumns();
    await startSelection();

    await page.getByTestId('story-selection-all').click();
    await expect.element(deleteButton()).toHaveTextContent('Delete (3)');

    await card('Payment').click();
    await expect.element(deleteButton()).toHaveTextContent('Delete (2)');
    await expect.element(card('Payment')).toHaveAttribute('aria-pressed', 'false');
  });

  it('selects a story when its comments button area is clicked', async () => {
    renderColumns();
    await startSelection();

    // the card contents are inert, so the click lands on the card itself
    await page.getByTestId('story-comments').first().click({ force: true });

    await expect.element(deleteButton()).toHaveTextContent('Delete (1)');
  });

  it('leaves selection mode on Escape without deleting', async () => {
    const { sendSocketEvent } = renderColumns();
    await startSelection();
    await card('Cart').click();

    await userEvent.keyboard('{Escape}');

    await expect.element(page.getByTestId('story-add')).toBeVisible();
    expect(page.getByTestId('story-select-indicator').elements()).toHaveLength(0);
    expect(sendSocketEvent).not.toHaveBeenCalled();
  });
});

describe('GoalColumns board view', () => {
  beforeEach(() => {
    window.history.replaceState(null, '', window.location.pathname);
    window.localStorage.clear();
  });

  function renderWithView(view: BoardView, testGoal = goal()) {
    const sendSocketEvent = vi.fn();
    render(BoardViewHarness, {
      view,
      component: GoalColumns,
      componentProps: {
        goals: [testGoal],
        goal: testGoal,
        goalIndex: 0,
        columnOrderEditMode: false,
        scale: 1,
        toggleColumnEdit: () => () => {},
        addStory: () => () => {},
        sendSocketEvent,
        notifications: {} as any,
        colorLegend: [],
        users: [],
        personas: [],
      },
    });
    return { sendSocketEvent };
  }

  it('shows only the stories the filter lets through', async () => {
    const testGoal = goal();
    testGoal.columns[0].stories[1].color = 'red';
    const view = new BoardView();
    view.setFilter({ ...view.filter, colors: ['red'] });
    renderWithView(view, testGoal);

    await expect.element(card('Payment')).toBeVisible();
    expect(card('Cart').query()).toBeNull();
    expect(card('Receipt').query()).toBeNull();
  });

  it('shows the closed stories again when they are no longer hidden', async () => {
    const testGoal = goal();
    testGoal.columns[0].stories[0].closed = true;
    const view = new BoardView();
    view.toggleHideClosed();
    renderWithView(view, testGoal);
    expect(card('Cart').query()).toBeNull();

    view.toggleHideClosed();

    await expect.element(card('Cart')).toBeVisible();
  });

  it('collapses a column to a strip with its name, and expands it again', async () => {
    renderWithView(new BoardView());

    await userEvent.click(page.getByTestId('column-collapse'));

    await expect.element(page.getByTestId('column-expand')).toBeVisible();
    expect(card('Cart').query()).toBeNull();
    expect(page.getByTestId('story-add').query()).toBeNull();

    await userEvent.click(page.getByTestId('column-expand'));

    await expect.element(card('Cart')).toBeVisible();
  });

  it('keeps a column collapsed from one visit to the next', async () => {
    window.localStorage.clear();
    renderWithView(new BoardView('board-1'));
    await userEvent.click(page.getByTestId('column-collapse'));

    const again = new BoardView('board-1');

    expect(again.isColumnCollapsed('column-1')).toBe(true);
  });

  it('moves a story down its column with the keyboard', async () => {
    const { sendSocketEvent } = renderWithView(new BoardView());
    (card('Cart').element() as HTMLElement).focus();

    await userEvent.keyboard('{Alt>}{ArrowDown}{/Alt}');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'move_story',
      JSON.stringify({ storyId: 'story-1', goalId: 'goal-1', columnId: 'column-1', placeBefore: 'story-3' }),
    );
  });

  it('moves the last story to the end, and the first to the top, as far as they go', async () => {
    const { sendSocketEvent } = renderWithView(new BoardView());

    (card('Receipt').element() as HTMLElement).focus();
    await userEvent.keyboard('{Alt>}{ArrowDown}{/Alt}');
    (card('Cart').element() as HTMLElement).focus();
    await userEvent.keyboard('{Alt>}{ArrowUp}{/Alt}');
    await userEvent.keyboard('{Alt>}{ArrowLeft}{/Alt}');

    expect(sendSocketEvent).not.toHaveBeenCalled();
  });

  it('says where a story was put, for a screen reader', async () => {
    renderWithView(new BoardView());
    (card('Receipt').element() as HTMLElement).focus();

    await userEvent.keyboard('{Alt>}{ArrowUp}{/Alt}');

    expect(document.getElementById('dnd-action-aria-alert')?.textContent).toBe('Moved Receipt to position 2 in To Do');
  });

  it('moves a story up its column, in front of the one above it', async () => {
    const { sendSocketEvent } = renderWithView(new BoardView());
    (card('Receipt').element() as HTMLElement).focus();

    await userEvent.keyboard('{Alt>}{ArrowUp}{/Alt}');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'move_story',
      JSON.stringify({ storyId: 'story-3', goalId: 'goal-1', columnId: 'column-1', placeBefore: 'story-2' }),
    );
  });

  it('moves a story to the next column with the keyboard', async () => {
    const testGoal = goal();
    testGoal.columns.push({ ...testGoal.columns[0], id: 'column-2', name: 'Doing', stories: [] });
    const { sendSocketEvent } = renderWithView(new BoardView(), testGoal);
    (card('Cart').element() as HTMLElement).focus();

    await userEvent.keyboard('{Alt>}{ArrowRight}{/Alt}');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'move_story',
      JSON.stringify({ storyId: 'story-1', goalId: 'goal-1', columnId: 'column-2', placeBefore: '' }),
    );
  });

  it('steps over the stories the filter hides when moving up or down', async () => {
    const testGoal = goal();
    testGoal.columns[0].stories[1].color = 'red';
    const view = new BoardView();
    view.setFilter({ ...view.filter, colors: ['gray'] });
    const { sendSocketEvent } = renderWithView(view, testGoal);
    (card('Cart').element() as HTMLElement).focus();

    // Cart and Receipt are shown, Payment between them is not: Cart goes after Receipt
    await userEvent.keyboard('{Alt>}{ArrowDown}{/Alt}');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'move_story',
      JSON.stringify({ storyId: 'story-1', goalId: 'goal-1', columnId: 'column-1', placeBefore: '' }),
    );
  });

  it('opens the choice of a place for a story with m', async () => {
    renderWithView(new BoardView());
    (card('Cart').element() as HTMLElement).focus();

    await userEvent.keyboard('m');

    await expect.element(page.getByTestId('move-story-form')).toBeVisible();
  });
});

describe('GoalColumns journey and personas', () => {
  function renderWith(props: object) {
    const testGoal = goal();
    render(GoalColumns, {
      goals: [testGoal],
      goal: testGoal,
      goalIndex: 0,
      columnOrderEditMode: false,
      scale: 1,
      toggleColumnEdit: () => () => {},
      addStory: () => () => {},
      sendSocketEvent: vi.fn(),
      notifications: {} as any,
      colorLegend: [],
      users: [],
      personas: [],
      ...props,
    });
  }

  it('shows no journey rows until the journey is turned on', async () => {
    renderWith({ journey: { enabled: false, cells: [] } });

    await expect.element(page.getByTestId('column-name')).toBeVisible();
    expect(page.getByTestId('journey-rows').query()).toBeNull();
  });

  it('shows the journey rows under the column headers when it is on', async () => {
    renderWith({ journey: { enabled: true, cells: [] } });

    await expect.element(page.getByTestId('journey-rows')).toBeVisible();
    expect(page.getByTestId('journey-cell').elements()).toHaveLength(5);
  });

  it('flags a column with no persona once the board has some', async () => {
    renderWith({ personas: [{ id: 'p1', name: 'Shopper', role: '', description: '' }] });

    await expect.element(page.getByTestId('column-no-persona')).toBeVisible();
  });

  it('does not flag columns when the board has no personas', async () => {
    renderWith({});

    await expect.element(page.getByTestId('column-name')).toBeVisible();
    expect(page.getByTestId('column-no-persona').query()).toBeNull();
  });
});
