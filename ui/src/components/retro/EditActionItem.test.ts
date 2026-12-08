import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ActionItemEdit from './ActionItemEdit.svelte';

const baseAction = {
  id: 'action-1',
  retroId: 'retro-1',
  content: 'Ship the modal fix',
  completed: false,
  assignees: [],
  comments: [],
};

describe('ActionItemEdit component', () => {
  it('renders the current action content and completion state', async () => {
    render(ActionItemEdit, {
      toggleEdit: vi.fn(),
      handleEdit: vi.fn(),
      handleDelete: vi.fn(),
      action: baseAction,
    });

    await expect.element(page.getByLabelText('Action Item', { exact: true })).toHaveValue('Ship the modal fix');
    await expect.element(page.getByLabelText('Completed')).not.toBeChecked();
  });

  it('submits updated content and completion state', async () => {
    const handleEdit = vi.fn();

    render(ActionItemEdit, {
      toggleEdit: vi.fn(),
      handleEdit,
      handleDelete: vi.fn(),
      action: baseAction,
    });

    const textbox = page.getByLabelText('Action Item', { exact: true });
    const completed = page.getByLabelText('Completed');
    const saveButton = page.getByRole('button', { name: 'Save' });

    await userEvent.clear(textbox);
    await userEvent.fill(textbox, 'Updated action');
    await completed.click();
    await saveButton.click();

    expect(handleEdit).toHaveBeenCalledWith({
      id: 'action-1',
      retroId: 'retro-1',
      content: 'Updated action',
      completed: true,
      dueDate: '',
    });
  });

  it('shows the due date and the group the action came from, and saves a changed date', async () => {
    const handleEdit = vi.fn();

    render(ActionItemEdit, {
      toggleEdit: vi.fn(),
      handleEdit,
      handleDelete: vi.fn(),
      action: { ...baseAction, dueDate: '2027-03-01', groupId: 'g1', groupName: 'Slow CI' },
    });

    await expect.element(page.getByLabelText('Due date')).toHaveValue('2027-03-01');
    await expect.element(page.getByTestId('action-edit-group')).toHaveTextContent('Slow CI');

    await userEvent.fill(page.getByLabelText('Due date'), '2027-04-02');
    await page.getByRole('button', { name: 'Save' }).click();

    expect(handleEdit).toHaveBeenCalledWith(expect.objectContaining({ id: 'action-1', dueDate: '2027-04-02' }));
  });

  it('clears the due date', async () => {
    const handleEdit = vi.fn();

    render(ActionItemEdit, {
      toggleEdit: vi.fn(),
      handleEdit,
      handleDelete: vi.fn(),
      action: { ...baseAction, dueDate: '2027-03-01' },
    });

    await userEvent.clear(page.getByLabelText('Due date'));
    await page.getByRole('button', { name: 'Save' }).click();

    expect(handleEdit).toHaveBeenCalledWith(expect.objectContaining({ dueDate: '' }));
    await expect.element(page.getByTestId('action-edit-group')).not.toBeInTheDocument();
  });
});
