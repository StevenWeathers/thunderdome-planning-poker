import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import RichTextEditor from './RichTextEditor.svelte';

const CONTENT = '<p>First</p><p>Second</p><p>Third</p>';

const body = () => page.getByRole('textbox', { name: 'Body' });
const handle = () => page.getByRole('button', { name: 'Move block' });

function order(onChange: ReturnType<typeof vi.fn>) {
  const html = onChange.mock.lastCall?.[0] ?? '';

  return [...new DOMParser().parseFromString(html, 'text/html').body.children].map(block => block.textContent);
}

describe('moving blocks in a page', () => {
  it('drags one by its handle', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', content: CONTENT, onChange, fullPage: true });

    await body().getByText('Third').hover();
    await handle().dropTo(body().getByText('First'), { targetPosition: { x: 5, y: 2 } });

    await vi.waitFor(() => expect(order(onChange)).toEqual(['Third', 'First', 'Second']));
  });

  it('moves the one with the cursor from the keyboard', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', content: CONTENT, onChange, fullPage: true });

    await body().getByText('First').click();
    await userEvent.keyboard('{Alt>}{Shift>}{ArrowDown}{ArrowDown}{/Shift}{/Alt}');

    await vi.waitFor(() => expect(order(onChange)).toEqual(['Second', 'Third', 'First']));
  });

  it('is not offered outside a page', async () => {
    render(RichTextEditor, { label: 'Body', content: CONTENT });

    await body().getByText('First').hover();

    expect(handle().query()).toBeNull();
  });
});
