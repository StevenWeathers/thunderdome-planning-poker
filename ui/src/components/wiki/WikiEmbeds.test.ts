import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AppConfig } from '../../config';
import WikiEmbedDialog from './WikiEmbedDialog.svelte';
import { embedFence, embedFrames, embeddableLink } from './embeds';

const services = [
  { Key: 'youtube', Name: 'YouTube', Hosts: ['youtube.com', 'www.youtube.com', 'youtu.be'] },
  { Key: 'figma', Name: 'Figma', Hosts: ['figma.com', 'www.figma.com'] },
];
const video = 'https://youtu.be/dQw4w9WgXcQ';
const resolved = {
  service: 'youtube',
  name: 'YouTube',
  url: video,
  embedUrl: 'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ',
};

describe('knowing a link to embed', () => {
  it('is a single https link of an allowed service', () => {
    expect(embeddableLink(video, services)).toBe(video);
    expect(embeddableLink(`  ${video}\n`, services)).toBe(video);
    expect(embeddableLink('https://www.figma.com/design/abc/File', services)).not.toBeNull();
  });

  it('is nothing for any other link, text or scheme', () => {
    for (const text of [
      'http://youtu.be/dQw4w9WgXcQ',
      'https://evil.example/watch',
      'https://youtu.be.evil.example/x',
      'https://user:pass@youtu.be/x',
      'https://youtu.be:8443/x',
      `see ${video}`,
      'javascript:alert(1)',
      'not a link',
      '',
    ]) {
      expect(embeddableLink(text, services), text).toBeNull();
    }
  });

  it('is nothing when the instance allows no service', () => {
    expect(embeddableLink(video, [])).toBeNull();
  });

  it('is written in Markdown as a fenced block', () => {
    expect(embedFence(video)).toBe(`\`\`\`embed\n${video}\n\`\`\`\n`);
  });
});

describe('embeds in a shown page', () => {
  const show = (html: string, embeds: unknown[], options?: { frames?: boolean }) => {
    const root = document.createElement('div');
    root.innerHTML = html;
    document.body.append(root);
    const stop = embedFrames(root, embeds as any, options);

    return { root, stop };
  };
  afterEach(() => document.body.replaceChildren());

  it('is a sandboxed, lazy frame of the address the server gave', async () => {
    const { root } = show(`<pre data-language="embed">${video}</pre>`, [resolved]);

    await expect.poll(() => root.querySelector('iframe')).not.toBeNull();
    const frame = root.querySelector('iframe')!;
    expect(frame.getAttribute('src')).toBe(resolved.embedUrl);
    expect(frame.getAttribute('loading')).toBe('lazy');
    expect(frame.getAttribute('sandbox')).toContain('allow-scripts');
    expect(frame.getAttribute('sandbox')).not.toContain('allow-top-navigation');
    expect(frame.getAttribute('referrerpolicy')).toBe('strict-origin-when-cross-origin');
    expect(root.querySelector('pre')).toBeNull();
    expect(root.querySelector('a')?.getAttribute('href')).toBe(video);
  });

  it('is a link where the server did not resolve it, and never a frame of the link itself', async () => {
    const { root } = show(`<pre data-language="embed">${video}</pre>`, []);

    await expect.poll(() => root.querySelector('a')).not.toBeNull();
    expect(root.querySelector('iframe')).toBeNull();
    expect(root.querySelector('a')?.getAttribute('rel')).toContain('noopener');
  });

  it('is a link where frames are off, as in print', async () => {
    const { root } = show(`<pre data-language="embed">${video}</pre>`, [resolved], { frames: false });

    await expect.poll(() => root.querySelector('a')).not.toBeNull();
    expect(root.querySelector('iframe')).toBeNull();
  });

  it('leaves what is not a link of https, and other code, as it is', () => {
    const { root } = show(
      '<pre data-language="embed">javascript:alert(1)</pre><pre data-language="go">https://youtu.be/x</pre>',
      [],
    );

    expect(root.querySelectorAll('pre')).toHaveLength(2);
    expect(root.querySelector('a, iframe')).toBeNull();
  });

  it('puts the page text back when stopped', async () => {
    const { root, stop } = show(`<pre data-language="embed">${video}</pre>`, [resolved]);
    await expect.poll(() => root.querySelector('iframe')).not.toBeNull();

    stop();

    expect(root.querySelector('iframe')).toBeNull();
    expect(root.querySelector('pre')?.textContent).toBe(video);
  });
});

describe('the embed dialog', () => {
  const setup = (xfetch: any) => {
    AppConfig.FeatureWikiEmbeds = true;
    AppConfig.WikiEmbedServices = services;
    const onApply = vi.fn();
    const onClose = vi.fn();
    render(WikiEmbedDialog, { xfetch, onApply, onClose } as any);

    return { onApply, onClose };
  };

  it('embeds a link once the server has accepted it, and lists the services', async () => {
    const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: resolved }) }));
    const { onApply } = setup(xfetch);

    await expect.element(page.getByText('YouTube, Figma', { exact: false })).toBeInTheDocument();
    await userEvent.fill(page.getByTestId('wiki-embed-link'), video);
    await page.getByTestId('wiki-embed-apply').click();

    await expect.poll(() => onApply.mock.calls.length).toBe(1);
    expect(onApply).toHaveBeenCalledWith(video);
    expect(xfetch).toHaveBeenCalledWith(`/api/wiki-embeds/resolve?url=${encodeURIComponent(video)}`);
  });

  it('says so when the server refuses the link, and embeds nothing', async () => {
    const { onApply } = setup(vi.fn(() => Promise.reject([new Error('x'), { status: 400 }])));

    await userEvent.fill(page.getByTestId('wiki-embed-link'), 'https://evil.example/x');
    await page.getByTestId('wiki-embed-apply').click();

    await expect.element(page.getByTestId('wiki-embed-refused')).toBeInTheDocument();
    expect(onApply).not.toHaveBeenCalled();
  });
});
