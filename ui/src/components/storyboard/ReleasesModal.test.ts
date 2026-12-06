import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ReleasesModal from './ReleasesModal.svelte';
import type { StoryboardRelease } from '../../types/storyboard';

const releases: StoryboardRelease[] = [
  { id: 'r1', name: 'Alpha', description: 'First look', targetDate: '2027-03-01', sortOrder: 'a0' },
  { id: 'r2', name: 'Beta', description: '', targetDate: '', sortOrder: 'a1' },
  { id: 'r3', name: 'GA', description: '', targetDate: '', sortOrder: 'a2' },
];

const renderModal = (list: StoryboardRelease[] = releases) => {
  const sendSocketEvent = vi.fn();
  const closeModal = vi.fn();
  render(ReleasesModal, { releases: list, sendSocketEvent, closeModal });
  return { sendSocketEvent, closeModal };
};

describe('ReleasesModal', () => {
  it('invites adding the first release', async () => {
    renderModal([]);

    await expect.element(page.getByTestId('releases-empty')).toBeVisible();
  });

  it('lists the releases in order', async () => {
    renderModal();

    await expect.element(page.getByTestId('release-item-name').first()).toHaveTextContent('Alpha');
    expect(page.getByTestId('release-item').elements()).toHaveLength(3);
  });

  it('adds a release with its details', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.fill(page.getByLabelText('Name'), 'Launch');
    await userEvent.fill(page.getByLabelText('Description'), 'Go live');
    await userEvent.fill(page.getByLabelText('Target date'), '2027-06-30');
    await userEvent.click(page.getByTestId('release-save'));

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'add_release',
      JSON.stringify({ name: 'Launch', description: 'Go live', targetDate: '2027-06-30' }),
    );
    // ready for the next one
    await expect.element(page.getByLabelText('Name')).toHaveValue('');
  });

  it('does not add a release without a name', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.fill(page.getByLabelText('Name'), '   ');
    await userEvent.click(page.getByTestId('release-save'));

    expect(sendSocketEvent).not.toHaveBeenCalled();
  });

  it('revises a release', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.click(page.getByTestId('release-edit').first());
    await expect.element(page.getByLabelText('Name')).toHaveValue('Alpha');
    await expect.element(page.getByLabelText('Target date')).toHaveValue('2027-03-01');
    await userEvent.fill(page.getByLabelText('Name'), 'Alpha 2');
    await userEvent.click(page.getByTestId('release-save'));

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'revise_release',
      JSON.stringify({ releaseId: 'r1', name: 'Alpha 2', description: 'First look', targetDate: '2027-03-01' }),
    );
  });

  it('moves a release before the one above it, or after the one below it', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.click(page.getByTestId('release-move-up').nth(2));
    expect(sendSocketEvent).toHaveBeenLastCalledWith(
      'move_release',
      JSON.stringify({ releaseId: 'r3', placeBefore: 'r2' }),
    );

    await userEvent.click(page.getByTestId('release-move-down').nth(0));
    expect(sendSocketEvent).toHaveBeenLastCalledWith(
      'move_release',
      JSON.stringify({ releaseId: 'r1', placeBefore: 'r3' }),
    );

    await userEvent.click(page.getByTestId('release-move-down').nth(1));
    expect(sendSocketEvent).toHaveBeenLastCalledWith(
      'move_release',
      JSON.stringify({ releaseId: 'r2', placeBefore: '' }),
    );
  });

  it('can not move the first release up or the last down', async () => {
    renderModal();

    await expect.element(page.getByTestId('release-move-up').first()).toBeDisabled();
    await expect.element(page.getByTestId('release-move-down').nth(2)).toBeDisabled();
  });

  it('deletes a release only after confirmation', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.click(page.getByTestId('release-delete').nth(1));
    expect(sendSocketEvent).not.toHaveBeenCalled();
    await expect.element(page.getByText('Its stories return to Unscheduled', { exact: false })).toBeVisible();

    await userEvent.click(page.getByTestId('confirm-confirm'));

    expect(sendSocketEvent).toHaveBeenCalledWith('delete_release', 'r2');
  });

  it('keeps a release when the deletion is cancelled', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.click(page.getByTestId('release-delete').first());
    await userEvent.click(page.getByTestId('confirm-cancel'));

    expect(sendSocketEvent).not.toHaveBeenCalled();
  });
});
