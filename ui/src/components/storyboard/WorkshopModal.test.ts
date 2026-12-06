import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import WorkshopModal from './WorkshopModal.svelte';
import WorkshopHarness from './WorkshopHarness.test.svelte';
import { WorkshopState } from './workshop.svelte';

const renderModal = (workshop = new WorkshopState()) => {
  const sendSocketEvent = vi.fn();
  render(WorkshopHarness, {
    workshop,
    component: WorkshopModal,
    componentProps: { sendSocketEvent, closeModal: vi.fn() },
  });

  return { workshop, sendSocketEvent };
};

describe('WorkshopModal', () => {
  it('starts a timer of a preset length', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.click(page.getByTestId('workshop-timer-preset').nth(2));

    expect(sendSocketEvent).toHaveBeenCalledWith('start_timer', JSON.stringify({ seconds: 300 }));
  });

  it('starts a timer of a length of the facilitator’s own', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.fill(page.getByLabelText('Minutes'), '2');
    await userEvent.click(page.getByTestId('workshop-timer-start'));

    expect(sendSocketEvent).toHaveBeenCalledWith('start_timer', JSON.stringify({ seconds: 120 }));
  });

  it('pauses editing and starts a brainstorm', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.click(page.getByTestId('workshop-pause-toggle'));
    await userEvent.click(page.getByTestId('workshop-brainstorm-toggle'));

    expect(sendSocketEvent).toHaveBeenCalledWith('set_editing_paused', JSON.stringify({ paused: true }));
    expect(sendSocketEvent).toHaveBeenCalledWith('set_brainstorm', JSON.stringify({ enabled: true }));
  });

  it('starts a round of dot voting with the dots each person has', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.click(page.getByTestId('workshop-dots-start'));

    const [type, value] = sendSocketEvent.mock.calls.at(-1)!;
    expect(type).toBe('start_dot_voting');
    expect(JSON.parse(value)).toEqual({ dots: 5 });
  });

  it('shares the view of the facilitator on request', async () => {
    const { workshop } = renderModal();

    await userEvent.click(page.getByTestId('workshop-share-toggle'));

    expect(workshop.sharing).toBe(true);
  });
});
