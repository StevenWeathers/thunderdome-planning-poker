<script lang="ts">
  import '../forms/richContent.css';
  import { frameImage } from '../forms/imageFrame';
  import { hasDrawing } from '../forms/drawnLanguages';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** HTML the server has sanitized, never anything else */
    html: string;
    class?: string;
    testid?: string;
  }

  let { html, class: klass = '', testid = undefined }: Props = $props();

  let root: HTMLDivElement;

  $effect(() => {
    // a link to a wiki file is a download. A target keeps the app's router from taking the click.
    if (html.includes('/wiki/attachments/')) {
      root.querySelectorAll<HTMLAnchorElement>('a[href*="/wiki/attachments/"]').forEach(link => {
        link.target = '_blank';
        link.download = '';
      });
    }
    // an image's title is its caption
    if (html.includes('title=')) {
      root.querySelectorAll<HTMLImageElement>('img[title]:not([title=""])').forEach(image => {
        if (!image.parentElement!.classList.contains('image-figure')) {
          const place = document.createComment('');
          image.before(place);
          place.replaceWith(frameImage(image));
        }
      });
    }
    // the highlighter is only downloaded for text that has code to color
    if (html.includes('data-language=')) {
      import('../forms/codeHighlight').then(({ highlightCode }) => root && highlightCode(root));
    }
    // diagrams and equations are drawn from what they are written as, and their libraries downloaded for those alone
    if (hasDrawing(html)) {
      const labels = {
        diagram: $LL.wikiDiagram(),
        equation: $LL.wikiEquation(),
        failed: (message: string) => $LL.wikiDrawFailed({ message }),
      };
      import('../forms/drawn').then(({ drawAll }) => root && drawAll(root, labels));
    }
  });
</script>

<div bind:this={root} class="rich-content unreset overflow-x-auto break-words {klass}" data-testid={testid}>
  {@html html}
</div>

<style>
  /* cell text is wrapped in paragraphs */
  .rich-content :global(th p),
  .rich-content :global(td p) {
    margin: 0;
  }
</style>
