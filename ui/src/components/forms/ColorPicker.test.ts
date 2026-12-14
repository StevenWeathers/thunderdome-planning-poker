import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ColorPicker from './ColorPicker.svelte';

describe('ColorPicker', () => {
  it('offers gray and the 17 label colors', () => {
    const { container } = render(ColorPicker, {});

    expect(container.querySelectorAll('input[type="radio"]').length).toBe(18);
  });

  it('has the current color chosen', async () => {
    render(ColorPicker, { value: 'teal' });

    await expect.element(page.getByRole('radio', { name: 'Teal' })).toBeChecked();
    await expect.element(page.getByRole('radio', { name: 'Gray' })).not.toBeChecked();
  });

  it('chooses another color', async () => {
    render(ColorPicker, { value: 'gray' });

    await page.getByRole('radio', { name: 'Rose' }).click({ force: true });

    await expect.element(page.getByRole('radio', { name: 'Rose' })).toBeChecked();
  });
});
