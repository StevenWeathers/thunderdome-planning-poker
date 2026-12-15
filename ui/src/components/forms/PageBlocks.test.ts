import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import RichTextEditor from './RichTextEditor.svelte';

const body = () => page.getByRole('textbox', { name: 'Body' });

const paragraphs = (onChange: ReturnType<typeof vi.fn>) =>
  [...new DOMParser().parseFromString(onChange.mock.lastCall?.[0] ?? '', 'text/html').body.querySelectorAll('p')].map(
    p => p.textContent,
  );

describe('the blocks of a page in the rich text editor', () => {
  it('are put in from the slash menu, a block as paragraphs of its own', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true });

    await body().click();
    await userEvent.keyboard('/columns');
    await page.getByRole('option', { name: 'Three columns' }).click();

    await vi.waitFor(() =>
      expect(paragraphs(onChange)).toEqual(['{{columns}}', '', '{{column}}', '', '{{column}}', '', '{{/columns}}']),
    );
  });

  it('put a date or a status among the words', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true });

    await body().click();
    await userEvent.keyboard('Now /done');
    await page.getByRole('option', { name: 'Status: Done' }).click();

    await vi.waitFor(() => expect(paragraphs(onChange)).toEqual(['Now {{status:green:Done}}']));
  });

  it('are left out of the small editors', async () => {
    render(RichTextEditor, { label: 'Body', onChange: vi.fn() });

    await body().click();
    await userEvent.keyboard('/toc');

    expect(page.getByRole('option', { name: 'On this page' }).query()).toBeNull();
  });
});
