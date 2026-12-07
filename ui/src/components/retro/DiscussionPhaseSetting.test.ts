import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import DiscussionPhaseSetting from './DiscussionPhaseSetting.svelte';

describe('DiscussionPhaseSetting component', () => {
  it('is on until it is turned off and says what it does', async () => {
    render(DiscussionPhaseSetting);

    const box = page.getByLabelText('Discussion phase');
    await expect.element(box).toBeChecked();
    await expect.element(page.getByText(/most votes first/)).toBeVisible();

    await userEvent.click(box);

    await expect.element(box).not.toBeChecked();
  });

  it('shows the saved choice', async () => {
    render(DiscussionPhaseSetting, { checked: false });

    await expect.element(page.getByLabelText('Discussion phase')).not.toBeChecked();
  });

  it('can not be changed while it is disabled', async () => {
    render(DiscussionPhaseSetting, { disabled: true });

    await expect.element(page.getByLabelText('Discussion phase')).toBeDisabled();
  });
});
