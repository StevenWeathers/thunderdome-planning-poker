<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import type { WikiEmbed } from '../../types/wiki';

  // Content of another service in a page: a frame of what the server resolved, or the link where there is none. The
  // frame is sandboxed, loads when it nears the screen, and the service's own address is the only one it loads from.
  interface Props {
    /** the link as the page holds it */
    link: string;
    /** where it is shown from, none where it can't be embedded */
    embed?: WikiEmbed;
  }

  let { link, embed }: Props = $props();

  // a player is wide, a design or document is tall
  const video = $derived(embed ? ['youtube', 'vimeo', 'loom'].includes(embed.service) : false);
  const size = $derived(
    video
      ? 'aspect-video'
      : embed?.service === 'spotify'
        ? // a track or an episode is a bar, anything longer a list
          /\/embed\/(track|episode)\//.test(embed.embedUrl)
          ? 'h-[152px]'
          : 'h-[352px]'
        : 'h-[28rem]',
  );
</script>

{#if embed}
  <figure class="not-prose my-3" style="margin-inline: 0" data-testid="wiki-embed">
    <iframe
      class="w-full rounded border border-gray-300 bg-white dark:border-gray-600 {size}"
      src={embed.embedUrl}
      title={$LL.wikiEmbedFrameTitle({ service: embed.name })}
      loading="lazy"
      sandbox="allow-scripts allow-same-origin allow-popups allow-popups-to-escape-sandbox allow-presentation"
      referrerpolicy="strict-origin-when-cross-origin"
      allow="fullscreen; picture-in-picture"
      allowfullscreen
      data-testid="wiki-embed-frame"
    ></iframe>
    <figcaption class="mt-1 text-sm">
      <a
        class="text-blue-600 hover:underline dark:text-sky-400"
        href={link}
        target="_blank"
        rel="noopener noreferrer"
        data-testid="wiki-embed-open"
      >
        {$LL.wikiEmbedOpen({ service: embed.name })}
      </a>
    </figcaption>
  </figure>
{:else}
  <p class="my-2" data-testid="wiki-embed-link">
    <a
      class="break-all text-blue-600 hover:underline dark:text-sky-400"
      href={link}
      target="_blank"
      rel="noopener noreferrer"
    >
      {link}
    </a>
  </p>
{/if}
