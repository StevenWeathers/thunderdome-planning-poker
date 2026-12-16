import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AppConfig } from '../../config';
import RichTextEditor from './RichTextEditor.svelte';
import MarkdownEditor from '../wiki/MarkdownEditor.svelte';

const video = 'https://youtu.be/dQw4w9WgXcQ';
const body = () => page.getByRole('textbox', { name: 'Body' });

const blocks = (onChange: ReturnType<typeof vi.fn>) =>
  [
    ...new DOMParser()
      .parseFromString(onChange.mock.lastCall?.[0] ?? '', 'text/html')
      .body.querySelectorAll('pre[data-language="embed"]'),
  ].map(block => block.textContent);

const paste = (text: string) => {
  const clipboardData = new DataTransfer();
  clipboardData.setData('text/plain', text);
  body()
    .element()
    .dispatchEvent(new ClipboardEvent('paste', { clipboardData, bubbles: true, cancelable: true }));
};

describe('embeds in the editors', () => {
  afterEach(() => {
    AppConfig.FeatureWikiEmbeds = false;
    AppConfig.WikiEmbedServices = [];
  });

  const allow = () => {
    AppConfig.FeatureWikiEmbeds = true;
    AppConfig.WikiEmbedServices = [{ Key: 'youtube', Name: 'YouTube', Hosts: ['youtu.be', 'www.youtube.com'] }];
  };

  it('puts a pasted link of an allowed service into an empty paragraph as an embed', async () => {
    allow();
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true, onEmbed: vi.fn() });

    await body().click();
    paste(video);

    await vi.waitFor(() => expect(blocks(onChange)).toEqual([video]));
  });

  it('leaves a pasted link of any other service, or in the middle of words, as it is', async () => {
    allow();
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true, onEmbed: vi.fn() });

    await body().click();
    paste('https://evil.example/watch');
    await userEvent.keyboard('Watch ');
    paste(video);

    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
    expect(blocks(onChange)).toEqual([]);
  });

  it('is not offered without embeds', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true });

    await body().click();
    await userEvent.keyboard('/embed');

    expect(page.getByRole('option', { name: 'Embed content' }).elements()).toHaveLength(0);
    expect(page.getByTestId('rich-text-insert-embed').elements()).toHaveLength(0);
  });

  it('is asked for from the slash menu, and put in as the link it is given', async () => {
    allow();
    const onChange = vi.fn();
    const onEmbed = vi.fn((apply: (link: string) => void) => apply(video));
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true, onEmbed });

    await body().click();
    await userEvent.keyboard('/embed');
    await page.getByRole('listbox').getByRole('option', { name: 'Embed content' }).click();

    await vi.waitFor(() => expect(blocks(onChange)).toEqual([video]));
    expect(onEmbed).toHaveBeenCalledOnce();
  });

  it('is written in Markdown as a fenced block', async () => {
    allow();
    const onChange = vi.fn();
    const onEmbed = vi.fn((apply: (link: string) => void) => apply(video));
    render(MarkdownEditor, { content: 'Intro', onChange, preview: () => Promise.resolve(''), onEmbed } as any);

    await page.getByTestId('wiki-insert-embed').click();

    await vi.waitFor(() => expect(onChange.mock.lastCall?.[0]).toContain(`\`\`\`embed\n${video}\n\`\`\`\n`));
  });
});
