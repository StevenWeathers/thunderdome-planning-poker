<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** what holds the page as it is shown */
    root: HTMLElement | undefined;
    /** the page's body, whose headings are listed anew when it changes */
    html: string;
  }

  let { root, html }: Props = $props();

  // a page with fewer is read at a glance
  const FEWEST = 3;

  let headings = $state.raw<{ element: HTMLHeadingElement; text: string; depth: number }[]>([]);

  $effect(() => {
    html;
    const found = [...(root?.querySelectorAll<HTMLHeadingElement>('h1, h2, h3, h4, h5, h6') ?? [])].filter(heading =>
      heading.textContent?.trim(),
    );
    // indented from the biggest the page uses, which need not be h1
    const top = Math.min(...found.map(heading => Number(heading.tagName[1])));
    headings = found.map(element => ({
      element,
      text: element.textContent!.trim(),
      depth: Number(element.tagName[1]) - top,
    }));
  });

  // the address is left alone, the router would take a change to it as going somewhere
  function show(heading: HTMLHeadingElement) {
    // a heading in a closed toggle is nowhere to scroll to
    for (let fold = heading.closest('details'); fold; fold = fold.parentElement?.closest('details') ?? null) {
      fold.open = true;
    }
    heading.tabIndex = -1;
    heading.focus({ preventScroll: true });
    heading.scrollIntoView({ block: 'start' });
  }
</script>

{#if headings.length >= FEWEST}
  <nav
    class="mb-4 rounded-lg border border-gray-300 px-3 py-2 text-sm dark:border-gray-600"
    aria-label={$LL.wikiContents()}
    data-testid="wiki-contents"
  >
    <details open>
      <summary class="cursor-pointer font-semibold dark:text-white">{$LL.wikiContents()}</summary>
      <ul class="mt-1 space-y-1">
        {#each headings as heading, index (index)}
          <li style="padding-inline-start: {heading.depth}rem">
            <button
              type="button"
              class="break-words text-start text-blue-600 hover:underline dark:text-sky-400"
              onclick={() => show(heading.element)}
            >
              {heading.text}
            </button>
          </li>
        {/each}
      </ul>
    </details>
  </nav>
{/if}
