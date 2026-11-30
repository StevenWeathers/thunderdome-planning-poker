import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import RichTextEditor from './RichTextEditor.svelte';

function setup(content = '') {
  const onChange = vi.fn();
  render(RichTextEditor, { content, label: 'Description', onChange });

  return { onChange, textbox: page.getByRole('textbox', { name: 'Description' }) };
}

const latest = (onChange: ReturnType<typeof vi.fn>) => {
  const html = onChange.mock.lastCall?.[0] ?? '';
  const container = document.createElement('div');
  container.innerHTML = html;

  return { html, container };
};

describe('RichTextEditor', () => {
  it('reports typed text as HTML, and nothing once emptied', async () => {
    const { onChange, textbox } = setup();

    await userEvent.click(textbox);
    await userEvent.keyboard('Hello');
    await vi.waitFor(() => expect(latest(onChange).container.querySelector('p')?.textContent).toBe('Hello'));

    await userEvent.keyboard('{Control>}a{/Control}{Backspace}');
    await vi.waitFor(() => expect(latest(onChange).html).toBe(''));
  });

  it('applies formatting from the toolbar', async () => {
    const { onChange, textbox } = setup();

    await userEvent.click(textbox);
    await userEvent.click(page.getByRole('button', { name: 'Bold' }));
    await userEvent.click(textbox);
    await userEvent.keyboard('strong words');

    await vi.waitFor(() =>
      expect(latest(onChange).container.querySelector('b, strong')?.textContent).toBe('strong words'),
    );
  });

  it('keeps existing formatting through an edit', async () => {
    const { onChange, textbox } = setup(
      '<h2>Title</h2><p><strong>bold</strong> <em>italic</em> <u>under</u> <s>struck</s> ' +
        '<a href="https://example.com">link</a></p><ul><li>one</li></ul><ol><li>first</li></ol>' +
        '<blockquote>quoted</blockquote><pre>code()</pre>',
    );
    await expect.element(textbox.getByText('quoted')).toBeVisible();
    // loading is not a change
    expect(onChange.mock.calls.every(([html]) => html.includes('Title'))).toBe(true);

    await userEvent.click(textbox.getByText('Title'));
    await userEvent.keyboard('{End}!');

    await vi.waitFor(() => expect(latest(onChange).container.querySelector('h2')?.textContent).toContain('!'));
    const { container } = latest(onChange);
    const text = (selector: string) => container.querySelector(selector)?.textContent;
    expect(text('b, strong')).toBe('bold');
    expect(text('i, em')).toBe('italic');
    expect(text('u')).toBe('under');
    expect(text('s')).toBe('struck');
    expect(container.querySelector('a')?.getAttribute('href')).toBe('https://example.com');
    expect(text('ul li')).toBe('one');
    expect(text('ol li')).toBe('first');
    expect(text('blockquote')).toBe('quoted');
    expect(text('pre')).toBe('code()');
  });

  it('adds only web and mail links', async () => {
    const { onChange, textbox } = setup('<p>docs</p>');

    await userEvent.click(textbox.getByText('docs'));
    await userEvent.keyboard('{Control>}a{/Control}');
    await userEvent.click(page.getByRole('button', { name: 'Link', exact: true }));
    const address = page.getByRole('textbox', { name: 'Link address' });
    await userEvent.fill(address, 'javascript:alert(1)');
    await userEvent.keyboard('{Enter}');
    await expect.element(address).toBeVisible();

    await userEvent.fill(address, 'https://example.com/docs');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() =>
      expect(latest(onChange).container.querySelector('a')?.getAttribute('href')).toBe('https://example.com/docs'),
    );
  });
});
