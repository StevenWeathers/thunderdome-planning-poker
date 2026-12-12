import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import VotingControls from './VotingControls.svelte';

const plans = [
  { id: 's1', points: '', active: true },
  { id: 's2', points: '3' },
  { id: 's3', points: '' },
];

const baseProps = { planId: 's1', points: ['1', '3', '5'], votingLocked: true, highestVote: '3', plans };

describe('VotingControls', () => {
  it('shows the suggested final points', async () => {
    render(VotingControls, { ...baseProps, sendSocketEvent: vi.fn() });

    await expect.element(page.getByTestId('voting-suggested')).toHaveTextContent('Suggested: 3');
  });

  it('finalizes then activates the next unpointed story', async () => {
    const sendSocketEvent = vi.fn();
    render(VotingControls, { ...baseProps, sendSocketEvent });

    await page.getByTestId('voting-save-next').click();

    expect(sendSocketEvent).toHaveBeenNthCalledWith(
      1,
      'finalize_plan',
      JSON.stringify({ planId: 's1', planPoints: '3', rationale: '' }),
    );
    expect(sendSocketEvent).toHaveBeenNthCalledWith(2, 'activate_plan', 's3');
  });

  it('plain save does not activate another story', async () => {
    const sendSocketEvent = vi.fn();
    render(VotingControls, { ...baseProps, sendSocketEvent });

    await page.getByTestId('voting-save').click();

    expect(sendSocketEvent).toHaveBeenCalledTimes(1);
    expect(sendSocketEvent.mock.calls[0][0]).toBe('finalize_plan');
  });

  it('hides save and start next when no story is left', () => {
    render(VotingControls, { ...baseProps, plans: [plans[0], plans[1]], sendSocketEvent: vi.fn() });

    expect(page.getByTestId('voting-save-next').query()).toBeNull();
  });
});

describe('VotingControls final rationale', () => {
  it('sends the reason the points were chosen with them', async () => {
    const sendSocketEvent = vi.fn();
    render(VotingControls, { ...baseProps, sendSocketEvent });

    await userEvent.fill(page.getByLabelText('Why this value (optional)'), '  the riskier estimate  ');
    await page.getByTestId('voting-save').click();

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'finalize_plan',
      JSON.stringify({ planId: 's1', planPoints: '3', rationale: 'the riskier estimate' }),
    );
  });
});
