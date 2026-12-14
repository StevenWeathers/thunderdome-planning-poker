import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import RichTextEditor from './RichTextEditor.svelte';

const body = () => page.getByRole('textbox', { name: 'Body' });
const insert = () => page.getByRole('button', { name: 'Insert toggle section' });

function saved(onChange: ReturnType<typeof vi.fn>) {
  return new DOMParser().parseFromString(onChange.mock.lastCall?.[0] ?? '', 'text/html').body;
}

describe('toggles in the rich text editor', () => {
  it('are made with a title, what it hides and a line after', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true });

    await body().click();
    await insert().click();
    await userEvent.keyboard('Setup{Enter}Run it');

    await vi.waitFor(() => {
      const html = saved(onChange);
      expect(html.querySelector('details > summary')?.textContent).toBe('Setup');
      expect(html.querySelector('details > summary + p')?.textContent).toBe('Run it');
      expect(html.querySelector('details + p')).not.toBeNull();
    });
  });

  it('keeps one already written, open in the editor', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, {
      label: 'Body',
      content: '<details><summary>More</summary><p>Hidden</p></details>',
      onChange,
      fullPage: true,
    });

    await body().getByText('Hidden').click();
    await userEvent.keyboard('{End}!');

    await vi.waitFor(() => expect(saved(onChange).querySelector('details > p')?.textContent).toBe('Hidden!'));
    expect(saved(onChange).querySelector('details > summary')?.textContent).toBe('More');
    expect(saved(onChange).querySelectorAll('details')).toHaveLength(1);
  });

  it('is taken away by Backspace at the start of its title, leaving the text', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, {
      label: 'Body',
      content: '<details><summary>More</summary><p>Hidden</p></details>',
      onChange,
      fullPage: true,
    });

    await body().getByText('More').click();
    await userEvent.keyboard('{Home}{Backspace}');

    await vi.waitFor(() => {
      expect(saved(onChange).querySelector('details')).toBeNull();
      expect(saved(onChange).textContent).toContain('MoreHidden');
    });
  });

  it('is not offered outside a page', async () => {
    render(RichTextEditor, { label: 'Body' });

    await expect.element(body()).toBeInTheDocument();
    expect(insert().query()).toBeNull();
  });
});
