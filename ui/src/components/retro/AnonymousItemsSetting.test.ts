import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import AnonymousItemsSetting from './AnonymousItemsSetting.svelte';

describe('AnonymousItemsSetting component', () => {
  it('is off until it is turned on and says who it hides authors from', async () => {
    render(AnonymousItemsSetting);

    const box = page.getByLabelText('Anonymous feedback');
    await expect.element(box).not.toBeChecked();
    await expect.element(page.getByText(/facilitators included/)).toBeVisible();

    await userEvent.click(box);

    await expect.element(box).toBeChecked();
  });

  it('shows the saved choice', async () => {
    render(AnonymousItemsSetting, { checked: true });

    await expect.element(page.getByLabelText('Anonymous feedback')).toBeChecked();
  });
});
