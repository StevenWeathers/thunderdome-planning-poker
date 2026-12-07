import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import WorkshopBanner from './WorkshopBanner.svelte';
import WorkshopHarness from './WorkshopHarness.test.svelte';
import { WorkshopState } from './workshop.svelte';

const renderBanner = (setup: (workshop: WorkshopState) => void, facilitator = false) => {
  const workshop = new WorkshopState();
  workshop.isFacilitator = facilitator;
  setup(workshop);
  const sendSocketEvent = vi.fn();
  const notifications = { success: vi.fn(), warning: vi.fn(), danger: vi.fn(), info: vi.fn() };
  render(WorkshopHarness, {
    workshop,
    component: WorkshopBanner,
    componentProps: { sendSocketEvent, notifications },
  });

  return { workshop, sendSocketEvent, notifications };
};

describe('WorkshopBanner', () => {
  beforeEach(() => {
    // the follow choice is remembered in localStorage, which other test files share
    window.localStorage.clear();
  });

  it('shows nothing while nothing is going on', async () => {
    renderBanner(() => {});

    expect(page.getByTestId('workshop-banner').query()).toBeNull();
  });

  it('shows the time left, with a way to stop it to the facilitator only', async () => {
    const running = (workshop: WorkshopState) => {
      workshop.timerEndsAt = Date.now() + 125_000;
    };
    const { sendSocketEvent } = renderBanner(running, true);

    await expect.element(page.getByTestId('workshop-timer')).toBeVisible();
    await expect.element(page.getByRole('timer')).toHaveAttribute('aria-label', expect.stringMatching(/2:0\d left/));
    await userEvent.click(page.getByTestId('workshop-timer-stop'));
    expect(sendSocketEvent).toHaveBeenCalledWith('stop_timer', '');
  });

  it('gives a person who is not the facilitator no way to stop the timer', async () => {
    renderBanner(workshop => {
      workshop.timerEndsAt = Date.now() + 60_000;
    });

    await expect.element(page.getByTestId('workshop-timer')).toBeVisible();
    expect(page.getByTestId('workshop-timer-stop').query()).toBeNull();
  });

  it('says so when editing is paused, and lets the facilitator resume it', async () => {
    const { sendSocketEvent } = renderBanner(workshop => {
      workshop.editingPaused = true;
    }, true);

    await expect.element(page.getByTestId('workshop-paused')).toBeVisible();
    await userEvent.click(page.getByTestId('workshop-resume'));
    expect(sendSocketEvent).toHaveBeenCalledWith('set_editing_paused', JSON.stringify({ paused: false }));
  });

  it('lets the facilitator reveal the stories a brainstorm hid', async () => {
    const { sendSocketEvent } = renderBanner(workshop => {
      workshop.hiddenCount = 3;
    }, true);

    await userEvent.click(page.getByTestId('workshop-reveal-stories'));

    expect(sendSocketEvent).toHaveBeenCalledWith('reveal_stories', '');
  });

  it('counts the dots a person has left while voting, and offers the facilitator to reveal them', async () => {
    const { sendSocketEvent } = renderBanner(workshop => {
      workshop.dotState = 'voting';
      workshop.dotsPerUser = 5;
      workshop.myDots = { a: 2 };
    }, true);

    await expect.element(page.getByTestId('workshop-dots-left')).toHaveTextContent('3 of 5');
    await userEvent.click(page.getByTestId('workshop-reveal-dots'));
    expect(sendSocketEvent).toHaveBeenCalledWith('reveal_dots', '');
  });

  it('sorts by votes once they are revealed', async () => {
    const { workshop } = renderBanner(state => {
      state.dotState = 'revealed';
    });

    await userEvent.click(page.getByTestId('workshop-sort-votes'));

    expect(workshop.sortByVotes).toBe(true);
  });

  it('warns once when a countdown that was running runs out', async () => {
    const { notifications } = renderBanner(workshop => {
      workshop.timerEndsAt = Date.now() + 600;
    });

    await vi.waitFor(() => expect(notifications.warning).toHaveBeenCalledTimes(1), { timeout: 3000 });
  });

  it('lets a person stop following a facilitator who is sharing their view', async () => {
    const { workshop } = renderBanner(state => {
      state.receiveView({ x: 0, y: 0, scale: 1 });
    });

    await expect.element(page.getByTestId('workshop-follow-toggle')).toBeChecked();
    await userEvent.click(page.getByTestId('workshop-follow-toggle'));
    await expect.element(page.getByTestId('workshop-follow-toggle')).not.toBeChecked();

    expect(workshop.following).toBe(false);
  });
});
