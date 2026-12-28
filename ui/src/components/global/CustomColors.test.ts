import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import CustomColors from './CustomColors.svelte';

function open(value?: string) {
  const onpick = vi.fn();
  render(CustomColors, { label: 'Fill', value, used: ['#aa0000', '#00bb00'], onpick });

  return { onpick, hex: page.getByRole('textbox', { name: 'Fill: Hex color' }) };
}

describe('CustomColors', () => {
  it('picks a color typed as hex, with or without its #', async () => {
    const { onpick, hex } = open();

    await userEvent.fill(hex, 'AABBCC');
    await userEvent.keyboard('{Enter}');

    expect(onpick).toHaveBeenCalledExactlyOnceWith('#aabbcc');
  });

  it('picks nothing from what is not a color, and says it is not one', async () => {
    const { onpick, hex } = open();

    await userEvent.fill(hex, '#abc');
    await userEvent.tab();

    expect(onpick).not.toHaveBeenCalled();
    await expect.element(hex).toHaveAttribute('aria-invalid', 'true');
  });

  it('shows the custom color chosen, and offers those already used', async () => {
    const { onpick, hex } = open('#00bb00');

    await expect.element(hex).toHaveValue('#00bb00');
    await expect.element(page.getByLabelText('Fill: Custom color', { exact: true })).toHaveValue('#00bb00');
    await expect.element(page.getByRole('button', { name: 'Fill: #00bb00' })).toHaveAttribute('aria-pressed', 'true');

    await page.getByRole('button', { name: 'Fill: #aa0000' }).click();
    expect(onpick).toHaveBeenCalledExactlyOnceWith('#aa0000');
  });
});
