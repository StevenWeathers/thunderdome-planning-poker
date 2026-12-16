import { mount, unmount } from 'svelte';
import WikiEmbedFrame from './WikiEmbedFrame.svelte';
import { AppConfig } from '../../config';
import type { WikiEmbed, WikiEmbedService } from '../../types/wiki';

/** the language of the code block that holds an embed's link, which Markdown writes as a fenced block */
export const EMBED_LANGUAGE = 'embed';

/** the services this instance lets pages embed, none when embeds are off */
export const embedServices = (): WikiEmbedService[] =>
  AppConfig.FeatureWikiEmbeds && Array.isArray(AppConfig.WikiEmbedServices) ? AppConfig.WikiEmbedServices : [];

/**
 * The link to embed when text is a single https link whose host is one of an allowed service's, none otherwise. The
 * server still decides what is shown, this is only to know a pasted link to offer an embed for.
 */
export function embeddableLink(text: string, services: WikiEmbedService[] = embedServices()): string | null {
  const link = text.trim();
  if (!link || /\s/.test(link) || link.length > 2048) {
    return null;
  }
  try {
    const url = new URL(link);
    const host = url.hostname.toLowerCase();

    return url.protocol === 'https:' && !url.username && !url.port && services.some(s => s.Hosts.includes(host))
      ? link
      : null;
  } catch {
    return null;
  }
}

/** the fenced block that holds an embed's link in Markdown */
export const embedFence = (link: string) => `\`\`\`${EMBED_LANGUAGE}\n${link}\n\`\`\`\n`;

/**
 * Shows the embeds of a page as frames, where the server said where each is shown from, and as a link in place of one
 * where it didn't, as for a service the instance no longer allows. With frames off every embed is a link, as in print.
 * Returns a function that puts the page's own text back.
 */
export function embedFrames(root: HTMLElement, embeds: WikiEmbed[], { frames = true }: { frames?: boolean } = {}) {
  const byLink = new Map(embeds.map(embed => [embed.url, embed]));
  const restore: (() => void)[] = [];
  root.querySelectorAll<HTMLElement>(`pre[data-language="${EMBED_LANGUAGE}"]`).forEach(block => {
    const link =
      (block.textContent ?? '')
        .split('\n')
        .find(line => line.trim())
        ?.trim() ?? '';
    if (!/^https:\/\//i.test(link)) {
      return;
    }
    const target = document.createElement('div');
    target.setAttribute('data-wiki-embed-frame', '');
    block.replaceWith(target);
    const component = mount(WikiEmbedFrame, { target, props: { link, embed: frames ? byLink.get(link) : undefined } });
    restore.push(() => {
      unmount(component);
      target.replaceWith(block);
    });
  });

  return () => restore.forEach(undo => undo());
}
