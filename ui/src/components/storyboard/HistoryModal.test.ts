import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import HistoryModal from './HistoryModal.svelte';

const events = [
  {
    id: 2,
    userId: 'u1',
    userName: 'Alex',
    type: 'move_story',
    storyId: 's1',
    subject: 'Login',
    detail: '',
    createdAt: '2027-01-02T10:00:00Z',
  },
  {
    id: 1,
    userId: 'u1',
    userName: 'Alex',
    type: 'delete_stories',
    subject: '',
    detail: '3',
    createdAt: '2027-01-01T10:00:00Z',
  },
];
const snapshot = {
  id: 'snap-1',
  name: 'Before review',
  createdBy: 'u1',
  createdByName: 'Alex',
  createdAt: '2027-01-01T09:00:00Z',
  goals: 2,
  stories: 7,
};
const archived = {
  id: 's9',
  name: 'Old idea',
  goalName: 'Goal',
  columnName: 'Column',
  archivedBy: 'u1',
  archivedByName: 'Alex',
  archivedAt: '2027-01-01T08:00:00Z',
};

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);

describe('HistoryModal', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  let calls: Array<[string, any]>;
  let xfetch: ReturnType<typeof vi.fn>;
  let sendSocketEvent: ReturnType<typeof vi.fn>;
  let closeModal: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    calls = [];
    sendSocketEvent = vi.fn();
    closeModal = vi.fn();
    xfetch = vi.fn((endpoint: string, config?: any) => {
      calls.push([endpoint, config]);
      if (endpoint.includes('/history')) return respond(events);
      if (endpoint.endsWith('/archive')) return respond([archived]);
      if (endpoint.endsWith('/snapshots') && config?.method === 'POST') return respond(snapshot);
      if (endpoint.endsWith('/snapshots')) return respond([snapshot]);
      return respond(null);
    });
  });

  afterEach(() => vi.clearAllMocks());

  const open = (isFacilitator = true) =>
    render(HistoryModal, {
      storyboardId: 'board-1',
      isFacilitator,
      archiveVersion: 0,
      xfetch,
      notifications,
      sendSocketEvent,
      closeModal,
    });

  it('tells what was done and by whom', async () => {
    open();

    const rows = page.getByTestId('history-event');
    await expect.element(rows.nth(0)).toHaveTextContent('Alex moved Login');
    await expect.element(rows.nth(1)).toHaveTextContent('Alex deleted 3 stories');
  });

  it('shows only the activity and the archive to someone who is not a facilitator', async () => {
    open(false);

    await expect.element(page.getByTestId('history-tab-activity')).toBeVisible();
    await expect.element(page.getByTestId('history-tab-archive')).toBeVisible();
    expect(page.getByTestId('history-tab-snapshots').elements()).toHaveLength(0);
    expect(calls.some(([endpoint]) => endpoint.endsWith('/snapshots'))).toBe(false);
  });

  it('restores an archived story', async () => {
    open();
    await userEvent.click(page.getByTestId('history-tab-archive'));

    await expect.element(page.getByTestId('archived-story')).toHaveTextContent('Old idea');
    await userEvent.click(page.getByTestId('archive-restore'));

    expect(sendSocketEvent).toHaveBeenCalledWith('restore_stories', JSON.stringify({ storyIds: ['s9'] }));
  });

  it('deletes an archived story for good only once confirmed', async () => {
    open();
    await userEvent.click(page.getByTestId('history-tab-archive'));

    await userEvent.click(page.getByTestId('archive-delete'));
    expect(sendSocketEvent).not.toHaveBeenCalled();
    await userEvent.click(page.getByRole('button', { name: 'Delete forever' }).last());

    expect(sendSocketEvent).toHaveBeenCalledWith('delete_story', 's9');
  });

  it('saves a snapshot under the name that was given', async () => {
    open();
    await userEvent.click(page.getByTestId('history-tab-snapshots'));

    await userEvent.fill(page.getByTestId('snapshot-name'), '  Planning  ');
    await userEvent.click(page.getByTestId('snapshot-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/storyboards/board-1/snapshots', {
        method: 'POST',
        body: { name: 'Planning' },
      }),
    );
    expect(notifications.success).toHaveBeenCalled();
  });

  it('puts the board back to a snapshot once confirmed, and closes', async () => {
    open();
    await userEvent.click(page.getByTestId('history-tab-snapshots'));
    await expect.element(page.getByTestId('snapshot')).toHaveTextContent('Before review');

    await userEvent.click(page.getByTestId('snapshot-restore'));
    expect(calls.some(([endpoint]) => endpoint.endsWith('/restore'))).toBe(false);
    await userEvent.click(page.getByRole('button', { name: 'Restore' }).last());

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/storyboards/board-1/snapshots/snap-1/restore', { method: 'POST' }),
    );
    await vi.waitFor(() => expect(closeModal).toHaveBeenCalled());
  });

  it('says so when the most snapshots are saved', async () => {
    xfetch.mockImplementation((endpoint: string, config?: any) => {
      if (endpoint.endsWith('/snapshots') && !config) {
        return respond(Array.from({ length: 20 }, (_, i) => ({ ...snapshot, id: `snap-${i}` })));
      }
      return respond([]);
    });
    open();
    await userEvent.click(page.getByTestId('history-tab-snapshots'));

    await expect.element(page.getByTestId('snapshot-limit')).toBeVisible();
    await expect.element(page.getByTestId('snapshot-save')).toBeDisabled();
  });
});
