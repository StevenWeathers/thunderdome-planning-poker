import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import BulkBar from './BulkBar.svelte';
import BoardViewHarness from './BoardViewHarness.test.svelte';
import SendToPokerHarness from './SendToPokerHarness.test.svelte';
import { BoardView } from './boardView.svelte';

const colorLegend = [
  { color: 'red', legend: 'Risky' },
  { color: 'blue', legend: '' },
];
const releases = [{ id: 'r1', name: 'MVP', description: '', targetDate: '', sortOrder: 'a' }];

function renderBar(selected: string[] = ['s1', 's2'], over: object = {}) {
  const view = new BoardView();
  view.startSelecting();
  view.selectStories(selected);
  const sendSocketEvent = vi.fn();
  render(BoardViewHarness, {
    view,
    component: BulkBar,
    componentProps: { colorLegend, releases, visibleIds: ['s1', 's2', 's3'], sendSocketEvent, ...over },
  });
  return { view, sendSocketEvent };
}

describe('BulkBar', () => {
  it('counts the selected stories', async () => {
    renderBar();

    await expect.element(page.getByTestId('bulk-count')).toHaveTextContent('2 selected');
  });

  it('has nothing to change until stories are selected', async () => {
    renderBar([]);

    await expect.element(page.getByText('Select stories to change them together.')).toBeVisible();
    await expect.element(page.getByTestId('bulk-color')).toBeDisabled();
    await expect.element(page.getByTestId('bulk-close')).toBeDisabled();
    await expect.element(page.getByTestId('bulk-delete')).toBeDisabled();
    await expect.element(page.getByTestId('bulk-archive')).toBeDisabled();
  });

  it('archives the selected stories and leaves selecting', async () => {
    const { view, sendSocketEvent } = renderBar();

    await userEvent.click(page.getByTestId('bulk-archive'));

    expect(sendSocketEvent).toHaveBeenCalledWith('archive_stories', JSON.stringify({ storyIds: ['s1', 's2'] }));
    expect(view.selecting).toBe(false);
  });

  it('sets the color of the selected stories', async () => {
    const { sendSocketEvent } = renderBar();

    await userEvent.selectOptions(page.getByTestId('bulk-color'), 'red');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'bulk_update_stories',
      JSON.stringify({ storyIds: ['s1', 's2'], color: 'red' }),
    );
    // ready for another change
    await expect.element(page.getByTestId('bulk-color')).toHaveValue('');
  });

  it('sets the status of the selected stories', async () => {
    const { sendSocketEvent } = renderBar();

    await userEvent.selectOptions(page.getByTestId('bulk-status'), 'in_progress');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'bulk_update_stories',
      JSON.stringify({ storyIds: ['s1', 's2'], status: 'in_progress' }),
    );
  });

  it('schedules the selected stories into a release, or back to unscheduled', async () => {
    const { sendSocketEvent } = renderBar();

    await userEvent.selectOptions(page.getByTestId('bulk-release'), 'r1');
    expect(sendSocketEvent).toHaveBeenLastCalledWith(
      'bulk_update_stories',
      JSON.stringify({ storyIds: ['s1', 's2'], releaseId: 'r1' }),
    );

    await userEvent.selectOptions(page.getByTestId('bulk-release'), 'unscheduled');
    expect(sendSocketEvent).toHaveBeenLastCalledWith(
      'bulk_update_stories',
      JSON.stringify({ storyIds: ['s1', 's2'], releaseId: '' }),
    );
  });

  it('has no release to choose when there are none', async () => {
    renderBar(['s1'], { releases: [] });

    expect(page.getByTestId('bulk-release').query()).toBeNull();
  });

  it('closes and reopens the selected stories', async () => {
    const { sendSocketEvent } = renderBar();

    await userEvent.click(page.getByTestId('bulk-close'));
    expect(sendSocketEvent).toHaveBeenLastCalledWith(
      'bulk_update_stories',
      JSON.stringify({ storyIds: ['s1', 's2'], status: 'done' }),
    );
    await userEvent.click(page.getByTestId('bulk-reopen'));
    expect(sendSocketEvent).toHaveBeenLastCalledWith(
      'bulk_update_stories',
      JSON.stringify({ storyIds: ['s1', 's2'], status: 'todo' }),
    );
  });

  it('leaves out selected stories that are no longer there', async () => {
    const { sendSocketEvent } = renderBar(['s1', 'gone']);

    await expect.element(page.getByTestId('bulk-count')).toHaveTextContent('1 selected');
    await userEvent.click(page.getByTestId('bulk-close'));

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'bulk_update_stories',
      JSON.stringify({ storyIds: ['s1'], status: 'done' }),
    );
  });

  it('selects all the stories that can be selected', async () => {
    const { view } = renderBar([]);

    await userEvent.click(page.getByTestId('bulk-select-all'));

    expect(view.selected).toEqual(['s1', 's2', 's3']);
  });

  it('deletes the selected stories only after confirmation', async () => {
    const { sendSocketEvent, view } = renderBar();

    await userEvent.click(page.getByTestId('bulk-delete'));
    expect(sendSocketEvent).not.toHaveBeenCalled();
    await userEvent.click(page.getByTestId('confirm-confirm'));

    expect(sendSocketEvent).toHaveBeenCalledWith('delete_stories', JSON.stringify({ storyIds: ['s1', 's2'] }));
    expect(view.selecting).toBe(false);
  });

  it('keeps the stories when the deletion is cancelled', async () => {
    const { sendSocketEvent, view } = renderBar();

    await userEvent.click(page.getByTestId('bulk-delete'));
    await userEvent.click(page.getByTestId('confirm-cancel'));

    expect(sendSocketEvent).not.toHaveBeenCalled();
    expect(view.selecting).toBe(true);
  });

  it('stops selecting', async () => {
    const { view } = renderBar();

    await userEvent.click(page.getByTestId('bulk-done'));

    expect(view.selecting).toBe(false);
    expect(view.selected).toEqual([]);
  });
});

describe('BulkBar sending to Poker Planning', () => {
  const renderWithSend = (selected: string[], send: ReturnType<typeof vi.fn> | null) => {
    const view = new BoardView();
    view.startSelecting();
    view.selectStories(selected);
    render(SendToPokerHarness, {
      send,
      view,
      component: BulkBar,
      componentProps: { colorLegend, releases, visibleIds: ['s1', 's2', 's3'], sendSocketEvent: vi.fn() },
    });
  };

  it('sends the selected stories', async () => {
    const send = vi.fn();
    renderWithSend(['s1', 's2'], send);

    await userEvent.click(page.getByTestId('bulk-send-to-poker'));

    expect(send).toHaveBeenCalledWith('Selected stories', ['s1', 's2']);
  });

  it('has nothing to send until stories are selected', async () => {
    renderWithSend([], vi.fn());

    await expect.element(page.getByTestId('bulk-send-to-poker')).toBeDisabled();
  });

  it('offers nothing where stories can not be sent', async () => {
    renderWithSend(['s1'], null);

    expect(page.getByTestId('bulk-send-to-poker').query()).toBeNull();
  });
});

describe('BulkBar transfer', () => {
  it('offers copying and moving to facilitators, who can reach the server', async () => {
    renderBar(['s1'], { canTransfer: true, xfetch: vi.fn(), notifications: {}, storyboardId: 'sb1' });

    await expect.element(page.getByTestId('bulk-transfer')).toBeEnabled();
  });

  it('leaves it out for everyone else', async () => {
    renderBar(['s1']);

    expect(page.getByTestId('bulk-transfer').query()).toBeNull();
  });

  it('has nothing to copy until stories are selected', async () => {
    renderBar([], { canTransfer: true, xfetch: vi.fn(), notifications: {}, storyboardId: 'sb1' });

    await expect.element(page.getByTestId('bulk-transfer')).toBeDisabled();
  });
});
