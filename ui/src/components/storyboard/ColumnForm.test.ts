import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ColumnForm from './ColumnForm.svelte';

describe('ColumnForm component', () => {
  const baseColumn = {
    id: 'column-1',
    name: 'To Do',
    personas: [],
  };

  it('should render successfully', () => {
    render(ColumnForm, {
      column: baseColumn,
    });

    const form = page.getByRole('form', { name: 'addColumn' });
    expect(form).toBeTruthy();
  });

  it('should render the modal dialog', () => {
    const { container } = render(ColumnForm, {
      column: baseColumn,
    });

    const modal = container.querySelector('[role="dialog"]');
    expect(modal).toBeTruthy();
  });

  it('should render column name input field', () => {
    const { container } = render(ColumnForm, {
      column: baseColumn,
    });

    const input = container.querySelector('input[name="columnName"]');
    expect(input).toBeTruthy();
    expect(input?.getAttribute('id')).toBe('columnName');
  });

  it('puts the column in an activity', async () => {
    const sendSocketEvent = vi.fn();
    render(ColumnForm, {
      column: { ...baseColumn },
      activities: [{ id: 'buy', name: 'Buy' }],
      sendSocketEvent,
    });

    await userEvent.selectOptions(page.getByTestId('column-activity'), 'buy');
    await userEvent.click(page.getByRole('button', { name: /save/i }));

    expect(sendSocketEvent).toHaveBeenCalledExactlyOnceWith(
      'set_column_activity',
      JSON.stringify({ columnId: 'column-1', activityId: 'buy' }),
    );
  });

  it('starts a new activity with the column, which first leaves the one it is in', async () => {
    const sendSocketEvent = vi.fn();
    render(ColumnForm, {
      column: { ...baseColumn, activity_id: 'buy' },
      activities: [{ id: 'buy', name: 'Buy' }],
      sendSocketEvent,
    });

    await userEvent.selectOptions(page.getByTestId('column-activity'), 'new');
    await userEvent.fill(page.getByLabelText('Activity name'), 'Pay');
    await userEvent.click(page.getByRole('button', { name: /save/i }));

    expect(sendSocketEvent.mock.calls).toEqual([
      ['set_column_activity', JSON.stringify({ columnId: 'column-1', activityId: '' })],
      ['add_activity', JSON.stringify({ name: 'Pay', columnIds: ['column-1'] })],
    ]);
  });

  it('should submit column updates and close the modal', async () => {
    const handleColumnRevision = vi.fn();
    const toggleColumnEdit = vi.fn();
    const { container } = render(ColumnForm, {
      column: { ...baseColumn },
      handleColumnRevision,
      toggleColumnEdit,
    });

    const input = container.querySelector('input[name="columnName"]') as HTMLInputElement;
    const button = page.getByRole('button', { name: /save/i });

    await userEvent.clear(input);
    await userEvent.fill(input, 'In Progress');
    await userEvent.click(button);

    expect(handleColumnRevision).toHaveBeenCalledWith({
      id: 'column-1',
      name: 'In Progress',
      defaultStoryColor: null,
    });
    expect(handleColumnRevision).toHaveBeenCalledTimes(1);
    expect(toggleColumnEdit).toHaveBeenCalledTimes(1);
  });
});
