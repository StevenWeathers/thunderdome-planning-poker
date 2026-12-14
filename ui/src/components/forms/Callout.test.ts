import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import RichTextEditor from './RichTextEditor.svelte';

const body = () => page.getByRole('textbox', { name: 'Body' });
const style = () => page.getByRole('combobox', { name: 'Paragraph style' });

describe('callouts in the rich text editor', () => {
  it('keeps the kind of one already written', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, {
      label: 'Body',
      content: '<blockquote data-callout="warning">Careful</blockquote>',
      onChange,
      fullPage: true,
    });

    await body().getByText('Careful').click();
    await expect.element(style()).toHaveValue('callout-warning');
    await userEvent.keyboard('{End}!');

    await vi.waitFor(() =>
      expect(onChange).toHaveBeenLastCalledWith(expect.stringContaining('data-callout="warning"')),
    );
  });

  it('makes one from the style list, and changes its kind', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', content: '<p>Read me</p>', onChange, fullPage: true });

    await body().getByText('Read me').click();
    await style().selectOptions('callout-note');
    await vi.waitFor(() => expect(onChange).toHaveBeenLastCalledWith(expect.stringContaining('data-callout="note"')));

    await style().selectOptions('callout-tip');
    await vi.waitFor(() => expect(onChange).toHaveBeenLastCalledWith(expect.stringContaining('data-callout="tip"')));
  });

  it('offers none outside a page', async () => {
    render(RichTextEditor, { label: 'Body' });

    await expect.element(style()).toBeInTheDocument();
    expect(page.getByRole('option', { name: 'Callout: Note' }).query()).toBeNull();
  });
});
