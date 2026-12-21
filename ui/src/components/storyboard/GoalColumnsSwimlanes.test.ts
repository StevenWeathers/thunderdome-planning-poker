import { beforeEach, describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import GoalColumns from './GoalColumns.svelte';
import BoardViewHarness from './BoardViewHarness.test.svelte';
import { BoardView } from './boardView.svelte';
import type { StoryboardGoal, StoryboardRelease, StoryboardStory } from '../../types/storyboard';

const story = (id: string, name: string, releaseId: string | null): StoryboardStory => ({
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
  release_id: releaseId,
});

const column = (id: string, name: string, stories: StoryboardStory[]) => ({
  id,
  name,
  sort_order: id,
  default_story_color: 'gray',
  personas: [],
  stories,
});

const releases: StoryboardRelease[] = [
  { id: 'r1', name: 'MVP', description: '', targetDate: '', sortOrder: 'a0' },
  { id: 'r2', name: 'Later', description: '', targetDate: '', sortOrder: 'a1' },
];

// Pay has nothing in the first release, which is what the rows have to show
const goal = (): StoryboardGoal =>
  ({
    id: 'goal-1',
    name: 'Checkout',
    sort_order: 'a1',
    default_story_color: 'gray',
    personas: [],
    columns: [
      column('column-1', 'Cart', [
        story('s1', 'Add item', 'r1'),
        story('s2', 'Save cart', 'r2'),
        story('s3', 'Gift', 'r1'),
      ]),
      column('column-2', 'Pay', [
        story('s4', 'Wallet', 'r2'),
        story('s5', 'Coupon', null),
        story('s6', 'Lost', 'gone'),
      ]),
    ],
  }) as StoryboardGoal;

function renderSwimlanes(over: { view?: BoardView; testGoal?: StoryboardGoal } & Record<string, unknown> = {}) {
  const { view: given, testGoal = goal(), ...props } = over;
  const view = given ?? new BoardView('', () => releases);
  if (!view.swimlanes) {
    view.toggleSwimlanes();
  }
  const sendSocketEvent = vi.fn();
  const addStory = vi.fn();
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
      addStory: (goalId: string, columnId: string, releaseId?: string) => () => addStory(goalId, columnId, releaseId),
      sendSocketEvent,
      notifications: {} as any,
      colorLegend: [],
      users: [],
      personas: [],
      ...props,
    },
  });
  return { sendSocketEvent, addStory, view };
}

const rows = () => page.getByTestId('swimlane').elements();
const cellsOf = (row: number) => [...rows()[row].querySelectorAll('[data-testid="swimlane-cell"]')];
const namesIn = (cell: Element) =>
  [...cell.querySelectorAll('[data-testid="column-story"]')].map(card => card.getAttribute('data-storyid'));
const grid = () => rows().map((_, row) => cellsOf(row).map(namesIn));
const zone = (row: number, col: number) => cellsOf(row)[col].querySelector('[data-testid="column-dropzone"]')!;
const card = (name: string) => page.getByTestId('column-story').filter({ hasText: name });

const drop = (target: Element, items: StoryboardStory[], id: string) =>
  target.dispatchEvent(
    new CustomEvent('finalize', { detail: { items, info: { id, trigger: 'droppedIntoZone', source: 'pointer' } } }),
  );

beforeEach(() => {
  window.history.replaceState(null, '', window.location.pathname);
  window.localStorage.clear();
});

describe('GoalColumns release swimlanes', () => {
  it('splits the columns into a row for each release and one for unscheduled stories', async () => {
    renderSwimlanes();

    await expect.element(page.getByTestId('swimlane-name').nth(0)).toHaveTextContent('MVP');
    await expect.element(page.getByTestId('swimlane-name').nth(1)).toHaveTextContent('Later');
    await expect.element(page.getByTestId('swimlane-name').nth(2)).toHaveTextContent('Unscheduled');
    expect(grid()).toEqual([
      [['s1', 's3'], []],
      [['s2'], ['s4']],
      [[], ['s5', 's6']],
    ]);
  });

  it('keeps the columns whole on a storyboard without releases', async () => {
    renderSwimlanes({ view: new BoardView() });

    await expect.element(card('Add item')).toBeVisible();
    expect(page.getByTestId('swimlane').query()).toBeNull();
  });

  it('keeps the columns whole while they are reordered or selected', async () => {
    renderSwimlanes({ columnSelectionMode: true });

    await expect.element(page.getByTestId('column-select').first()).toBeVisible();
    expect(page.getByTestId('swimlane').query()).toBeNull();
  });

  it('gives a story added in a cell the release of its row', async () => {
    const { addStory } = renderSwimlanes();

    await page.getByRole('button', { name: 'Add a story to Pay in MVP' }).click();
    await page.getByRole('button', { name: 'Add a story to Cart in Unscheduled' }).click();

    expect(addStory.mock.calls).toEqual([
      ['goal-1', 'column-2', 'r1'],
      ['goal-1', 'column-1', ''],
    ]);
  });

  it('schedules a story dropped into another row', async () => {
    const { sendSocketEvent } = renderSwimlanes();
    const [addItem, saveCart] = goal().columns[0].stories;

    drop(zone(1, 0), [saveCart, addItem], 's1');

    expect(sendSocketEvent).toHaveBeenCalledExactlyOnceWith(
      'move_story',
      // at the end of the cell: before whatever follows the story it was put after
      JSON.stringify({ storyId: 's1', goalId: 'goal-1', columnId: 'column-1', placeBefore: 's3', releaseId: 'r2' }),
    );
  });

  it('unschedules a story dropped into the unscheduled row of another column', async () => {
    const { sendSocketEvent } = renderSwimlanes();

    drop(zone(2, 0), [goal().columns[1].stories[0]], 's4');

    expect(sendSocketEvent).toHaveBeenCalledExactlyOnceWith(
      'move_story',
      JSON.stringify({ storyId: 's4', goalId: 'goal-1', columnId: 'column-1', placeBefore: '', releaseId: '' }),
    );
  });

  it('names no release when a story stays in its row', async () => {
    const { sendSocketEvent } = renderSwimlanes();

    drop(zone(0, 1), [goal().columns[0].stories[0]], 's1');

    expect(sendSocketEvent).toHaveBeenCalledExactlyOnceWith(
      'move_story',
      JSON.stringify({ storyId: 's1', goalId: 'goal-1', columnId: 'column-2', placeBefore: '' }),
    );
  });

  it('leaves the order of the column alone when a story changes only its row', async () => {
    const { sendSocketEvent } = renderSwimlanes();

    // Add item is first in its column, and the Unscheduled cell it goes to is empty
    drop(zone(2, 0), [goal().columns[0].stories[0]], 's1');

    expect(sendSocketEvent).toHaveBeenCalledExactlyOnceWith(
      'move_story',
      JSON.stringify({ storyId: 's1', goalId: 'goal-1', columnId: 'column-1', placeBefore: 's2', releaseId: '' }),
    );
  });

  it('sends nothing when a story is dropped back where it was', async () => {
    const { sendSocketEvent } = renderSwimlanes();
    const [addItem, saveCart, gift] = goal().columns[0].stories;

    drop(zone(0, 0), [addItem, gift], 's1');
    drop(zone(1, 0), [saveCart], 's2');

    expect(sendSocketEvent).not.toHaveBeenCalled();
  });

  it('moves a story within its cell with the keyboard', async () => {
    const { sendSocketEvent } = renderSwimlanes();
    (card('Gift').element() as HTMLElement).focus();

    await userEvent.keyboard('{Alt>}{ArrowUp}{/Alt}');

    expect(sendSocketEvent).toHaveBeenCalledExactlyOnceWith(
      'move_story',
      JSON.stringify({ storyId: 's3', goalId: 'goal-1', columnId: 'column-1', placeBefore: 's1' }),
    );
  });

  it('shows only what the filter lets through, in its row', async () => {
    const view = new BoardView('', () => releases);
    view.setFilter({ ...view.filter, release: 'r2' });
    renderSwimlanes({ view });

    await expect.element(card('Save cart')).toBeVisible();
    expect(grid()).toEqual([
      [[], []],
      [['s2'], ['s4']],
      [[], []],
    ]);
  });

  it('leaves a collapsed column empty in every row', async () => {
    const view = new BoardView('', () => releases);
    view.toggleColumn('column-2');
    renderSwimlanes({ view });

    await expect.element(card('Add item')).toBeVisible();
    expect(card('Wallet').query()).toBeNull();
    expect(page.getByTestId('swimlane-cell').elements()).toHaveLength(6);
  });

  it('is remembered for the storyboard', async () => {
    new BoardView('board-1').toggleSwimlanes();

    expect(new BoardView('board-1').swimlanes).toBe(true);
    expect(new BoardView('board-2').swimlanes).toBe(false);
  });
});
