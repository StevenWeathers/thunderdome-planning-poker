import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import VoteReasonInput from './VoteReasonInput.svelte';

describe('VoteReasonInput', () => {
  it('commits the trimmed reason on leaving the box', async () => {
    const onCommit = vi.fn();
    render(VoteReasonInput, { id: 'r', onCommit });

    await userEvent.fill(page.getByLabelText('Reason for your vote (optional)'), '  too big  ');
    await userEvent.tab();

    expect(onCommit).toHaveBeenCalledWith('too big');
  });

  it('commits on enter without submitting a form', async () => {
    const onCommit = vi.fn();
    render(VoteReasonInput, { id: 'r', onCommit });

    await userEvent.fill(page.getByTestId('vote-reason-input'), 'risky');
    await userEvent.keyboard('{Enter}');

    expect(onCommit).toHaveBeenCalledWith('risky');
  });

  it('limits the reason to 280 characters', async () => {
    render(VoteReasonInput, { id: 'r' });

    await expect.element(page.getByTestId('vote-reason-input')).toHaveAttribute('maxlength', '280');
  });
});
