import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import RichTextEditor from './RichTextEditor.svelte';

const bar = () => page.getByRole('toolbar', { name: 'Selected text' });

async function type(fullPage: boolean, text = 'Ship it') {
  const onChange = vi.fn();
  render(RichTextEditor, { label: 'Page', onChange, fullPage });
  const textbox = page.getByRole('textbox', { name: 'Page' });
  await userEvent.click(textbox);
  await userEvent.keyboard(text);

  return { onChange, textbox };
}

const selectLine = () => userEvent.keyboard('{Shift>}{Home}{/Shift}');

describe('the toolbar over a selection', () => {
  it('formats what is selected, which stays selected', async () => {
    const { onChange } = await type(true);
    expect(bar().query()).toBeNull();

    await selectLine();
    await expect.element(bar()).toBeVisible();
    await bar().getByRole('button', { name: 'Bold' }).click();
    await expect.element(bar().getByRole('button', { name: 'Bold' })).toHaveAttribute('aria-pressed', 'true');
    await bar().getByRole('button', { name: 'Italic' }).click();

    await vi.waitFor(() => {
      const html = onChange.mock.lastCall![0];
      expect(html).toContain('Ship it');
      expect(html).toMatch(/<(b|strong)\b/);
      expect(html).toMatch(/<(i|em)\b/);
    });
  });

  it('sits above the selection, or below it where there is no room', async () => {
    const { textbox } = await type(true, `First${'{Enter}'.repeat(8)}Last`);
    const line = (index: number) => textbox.element().querySelectorAll('p')[index].getBoundingClientRect();

    await selectLine();
    await vi.waitFor(() => expect(bar().element().getBoundingClientRect().bottom).toBeLessThanOrEqual(line(8).top));

    await userEvent.keyboard(`${'{ArrowUp}'.repeat(8)}{End}`);
    await selectLine();
    await vi.waitFor(() => expect(bar().element().getBoundingClientRect().top).toBeGreaterThanOrEqual(line(0).bottom));
  });

  it('goes once nothing is selected or the editor is left', async () => {
    await type(true);
    await selectLine();
    await expect.element(bar()).toBeVisible();

    await userEvent.keyboard('{ArrowRight}');
    await expect.element(bar()).not.toBeInTheDocument();

    await selectLine();
    await expect.element(bar()).toBeVisible();
    await userEvent.click(document.body, { position: { x: 1, y: 1 } });
    await expect.element(bar()).not.toBeInTheDocument();
  });

  it('is only in the page editor, the small fields having their toolbar at hand', async () => {
    await type(false);
    await selectLine();

    await expect.element(page.getByRole('button', { name: 'Bold' })).toBeVisible();
    expect(bar().query()).toBeNull();
  });
});
